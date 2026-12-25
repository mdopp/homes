package pages

import (
	"context"
	"errors"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// mixBands is „Was magst du?“ asked again.
const mixBands = MixPath + "?bands=1"

const mixWahlStyle = `<style>.bands{display:flex;flex-wrap:wrap;gap:8px;margin:18px 0 0}.bands button{min-height:44px;padding:0 16px;border-radius:999px;background:var(--card);color:var(--ink);font-weight:400}
.bands button[aria-checked=true]{background:var(--accent);color:var(--accent-ink);font-weight:600}.bands button.mehr{background:none;color:var(--accent)}.band-suche{display:flex;gap:8px;margin:16px 0 0}.band-suche input{flex:1;width:auto;min-width:0}.mix-los{margin:26px 0 0}</style>`

// mixFragen shows the choice, offering the first bands where none are yet.
func mixFragen(w http.ResponseWriter, r *http.Request, cfg StartConfig, person string, st mix.Stand) {
	if len(st.Bands) > 0 {
		writeWahl(w, r, cfg, http.StatusOK, "", "")
		return
	}
	writeWahl(w, r, cfg, http.StatusOK, "", mixMehr(r, cfg, person))
}

// mixMehr offers more bands; what to say when it cannot.
func mixMehr(r *http.Request, cfg StartConfig, person string) string {
	ctx, cancel := context.WithTimeout(r.Context(), mixWait)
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
		problem = mixMehr(r, cfg, person)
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
	default:
		return false
	}
	writeWahl(w, r, cfg, code, done, problem)
	return true
}

// writeWahl is „Was magst du?“: the bands to tap, a search, and on to the mix.
func writeWahl(w http.ResponseWriter, r *http.Request, cfg StartConfig, code int, done, problem string) {
	st, err := cfg.Mix.Von(r.Header.Get("Remote-User"))
	if err != nil {
		writeMix(w, r, cfg, http.StatusServiceUnavailable, "", saysMixSpeich)
		return
	}
	b := familyHead(r, cfg, texte.Von(r).T("bereich.musikmix"))
	b.WriteString(noteStyle + mixWahlStyle + "<h1>Was magst du?</h1><p class=k>" + saysMixWahl + "</p>" + gesagt(done, problem))
	form := `<form class=notizform method=post action="` + mixBands + `"><input type=hidden name=tun value=`
	b.WriteString(strings.Replace(form, "notizform", "band-suche", 1) + `suchen><input type=search name=name required maxlength=100 placeholder="Band suchen" aria-label="Band suchen" autocomplete=off> <button data-laeuft="Sucht …">Dazu</button></form>`)
	b.WriteString(`<div class=bands role=group aria-label="Bands">`)
	for _, x := range st.Bands {
		n := html.EscapeString(x.Name)
		b.WriteString(`<form method=post action="` + mixBands + `" data-teil="` + n + `"><input type=hidden name=tun value=band><input type=hidden name=band value="` + n +
			`"><button role=switch aria-checked=` + strconv.FormatBool(x.Mag) + `>` + n + `</button></form>`)
	}
	b.WriteString(form + `mehr><button class=mehr data-laeuft="Sucht …">Andere Bands zeigen</button></form></div><div class=mix-los>`)
	switch n := len(st.Mag()); n {
	case 0:
		b.WriteString(mixForm("mischen", "Ohne Auswahl mischen", "Mischt …", " class=leise"))
	case 1:
		b.WriteString(mixForm("mischen", "Mix aus 1 Band anlegen", "Mischt …", ""))
	default:
		b.WriteString(mixForm("mischen", "Mix aus "+strconv.Itoa(n)+" Bands anlegen", "Mischt …", ""))
	}
	b.WriteString("</div><p class=k>" + saysMixFremd + "</p>")
	writePage(w, code, b)
}
