package pages

import (
	"context"
	"errors"
	"html"
	"net/http"
	"strconv"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// mixBands is „Was magst du?“ asked again.
const mixBands = MixPath + "?bands=1"

// mixFragen shows the choice, offering the first bands where none are yet.
func mixFragen(w http.ResponseWriter, r *http.Request, cfg StartConfig, person string, st mix.Stand) {
	if len(st.Bands) > 0 {
		writeWahl(w, r, cfg, http.StatusOK, "", "")
		return
	}
	writeWahl(w, r, cfg, http.StatusOK, "", mixMehr(r.Context(), cfg, person))
}

// mixMehr offers more bands; what to say when it cannot.
func mixMehr(ctx context.Context, cfg StartConfig, person string) string {
	ctx, cancel := context.WithTimeout(ctx, mixWait)
	defer cancel()
	err := cfg.Mix.Anbieten(ctx, person)
	switch {
	case errors.Is(err, jellyfin.ErrNoUser):
		return saysMixKonto
	case err != nil:
		protokoll.Printf("homes: mix: offering bands to %s: %v", person, err)
		return saysMixLeer
	}
	return ""
}

// mixWahl answers the choice's own POSTs: a band tapped, more offered, one
// looked for.
func mixWahl(w http.ResponseWriter, r *http.Request, cfg StartConfig, person, tun string) bool {
	ctx, cancel := context.WithTimeout(r.Context(), mixWait)
	defer cancel()
	code, done, problem := http.StatusOK, "", ""
	switch tun {
	case "band":
		if err := cfg.Mix.Tippen(ctx, person, r.PostForm.Get("band")); err != nil {
			protokoll.Printf("homes: mix: %s taps a band: %v", person, err)
			code, problem = http.StatusServiceUnavailable, saysMixSpeich
		}
	case "mehr":
		problem = mixMehr(r.Context(), cfg, person)
	case "suchen":
		name, err := cfg.Mix.Suchen(ctx, person, r.PostForm.Get("name"))
		switch {
		case errors.Is(err, mix.ErrUnbekannt):
			problem = saysMixOhne
		case err != nil:
			protokoll.Printf("homes: mix: %s looks for a band: %v", person, err)
			problem = saysMixSuche
		default:
			done = "„" + name + "“ ist dabei."
		}
	case "verlauf", "vergessen":
		code, done, problem = mixVerlauf(ctx, r.PostForm.Get("lieder"), cfg, person, tun)
	default:
		return false
	}
	writeWahl(w, r, cfg, code, done, problem)
	return true
}

// writeWahl is „Was magst du?“: the bands to tap, a search, and on to the mix.
func writeWahl(w http.ResponseWriter, r *http.Request, cfg StartConfig, code int, done, problem string) {
	cfg.Mix.Richten(r.Context(), r.Header.Get("Remote-User"))
	st, err := cfg.Mix.Von(r.Header.Get("Remote-User"))
	if err != nil {
		writeMix(w, r, cfg, http.StatusServiceUnavailable, "", saysMixSpeich)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	bild := cfg.Mix.Bilder(ctx)
	b := familyHead(r, cfg, texte.Von(r).T("bereich.musikmix"))
	b.WriteString(noteStyle + mixStyle + "<h1>Was magst du?</h1><p class=k>" + saysMixWahl + "</p>" + gesagt(done, problem))
	form := ` method=post action="` + mixBands + `"><input type=hidden name=tun value=`
	b.WriteString(`<form class=mf-suche` + form + `suchen><input type=search name=name required maxlength=100 placeholder="Band suchen" aria-label="Band suchen" autocomplete=off><button data-laeuft="Sucht …">Dazu</button></form>`)
	b.WriteString(verlaufTeil(cfg, r.Header.Get("Remote-User")))
	b.WriteString(`<div class=mf-wahl role=group aria-label="Bands">`)
	for _, x := range st.Bands {
		n := html.EscapeString(x.Name)
		b.WriteString(`<form data-teil="` + n + `"` + form + `band><input type=hidden name=band value="` + n +
			`"><button role=switch aria-checked=` + strconv.FormatBool(x.Mag) + `>` + mixBild(bild(x.Name), x.Name) + `<span class=mf-name>` + n + `</span></button></form>`)
	}
	b.WriteString(`</div><form class=mf-mitte` + form + `mehr><button data-laeuft="Sucht …">Andere Bands zeigen</button></form>`)
	if n := len(st.Mag()); n > 0 {
		b.WriteString(`<div class=mf-fertig>` + mixForm("mischen", "Fertig ("+strconv.Itoa(n)+" gewählt)", "Mischt …", "") + `</div>`)
	} else {
		b.WriteString(`<div class=mf-mitte>` + mixForm("mischen", "Ohne Auswahl weiter", "Mischt …", " class=leise") + `</div>`)
	}
	b.WriteString("<p class=k>" + saysMixFremd + "</p>")
	writePage(w, code, b)
}
