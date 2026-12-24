package pages

import (
	"context"
	"errors"
	"html"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/protokoll"
)

// GesehenPath is Gesehen & Gehört (haus#152): what the person signed in
// watched in Jellyfin and listened to in Audiobookshelf, last first, and
// „Was als Nächstes?“ — a title onto the film and book wish list, unless
// the box has it already or they have seen it.
const GesehenPath = "/gesehen"

const (
	saysGesehenHow = "Was du zuletzt geschaut und gehört hast. Die Box liest das selbst; eintragen musst du nichts."
	saysGesehenWho = "Diese Seite zeigt, was du geschaut und gehört hast; dafür musst du angemeldet sein."
)

// Gesehen is the page and its one POST, tun=wuenschen (titel, art), for
// the person signed in.
func Gesehen(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Gesehen == nil || r.URL.Path != GesehenPath {
			modulAus(w, r, cfg, "gesehen", GesehenPath)
			return
		}
		if r.Method == http.MethodPost {
			r.ParseForm()
			if r.PostForm.Get("tun") != "wuenschen" {
				http.Error(w, "Das geht hier nicht.", http.StatusBadRequest)
				return
			}
			person, titel := r.Header.Get("Remote-User"), r.PostForm.Get("titel")
			art := gesehen.ArtVon(r.PostForm.Get("art"))
			ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
			defer cancel()
			res, err := cfg.Gesehen.Wuenschen(ctx, person, titel, art)
			if err != nil {
				if !errors.Is(err, gesehen.ErrNoTitle) {
					protokoll.Printf("homes: gesehen: wish %s: %v", person, err)
					err = errors.New(gesehen.SagtWunschDown)
				}
				writeGesehen(w, r, cfg, http.StatusBadRequest, gesehenForm{problem: err.Error(), titel: titel, art: art})
				return
			}
			protokoll.Printf("homes: gesehen: %s wished a %s (on the list: %v)", person, protokoll.Wort(art), res.Dazu)
			writeGesehen(w, r, cfg, http.StatusOK, gesehenForm{done: res.Satz, art: art})
			return
		}
		if !showOnly(w, r, "Gesehen & Gehört") {
			return
		}
		writeGesehen(w, r, cfg, http.StatusOK, gesehenForm{art: gesehen.Film})
	}
}

// gesehenForm is what the page says after a wish: done, or the problem and
// the title kept.
type gesehenForm struct {
	done, problem, titel string
	art                  gesehen.Art
}

func writeGesehen(w http.ResponseWriter, r *http.Request, cfg StartConfig, code int, f gesehenForm) {
	person := r.Header.Get("Remote-User")
	svc := cfg.Gesehen
	b := familyHead(r, cfg, "Gesehen & Gehört")
	b.WriteString(noteStyle + "<h1>Gesehen &amp; Gehört</h1><p class=k>" + html.EscapeString(saysGesehenHow) + "</p>")
	b.WriteString(gesagt(f.done, f.problem))
	if person == "" {
		b.WriteString("<p class=k>" + saysGesehenWho + "</p>")
		writePage(w, code, b)
		return
	}
	now, loc := cfg.clock()
	var filme, buecher, wuensche gesehen.Karte
	var reads []func(context.Context)
	if svc.Filme != nil {
		reads = append(reads, func(ctx context.Context) { filme = svc.Geschaut(ctx, person, now, loc) })
	}
	if svc.Buecher != nil {
		reads = append(reads, func(ctx context.Context) { buecher = svc.Gehoert(ctx, person, now, loc) })
	}
	if svc.DAV != nil {
		reads = append(reads, func(ctx context.Context) { wuensche = svc.Gewuenschtes(ctx) })
	}
	fetch(r, reads...)
	if svc.Filme != nil {
		b.WriteString(gesehenKarte(filme))
	}
	if svc.Buecher != nil {
		b.WriteString(gesehenKarte(buecher))
	}
	if svc.DAV != nil {
		b.WriteString(`<section class=karte aria-labelledby=k-naechstes><h2 id=k-naechstes>Was als Nächstes?</h2><form class=notizform method=post action=` + GesehenPath + `>` +
			`<input type=hidden name=tun value=wuenschen><label for=titel>Titel</label><input id=titel name=titel required maxlength=200 autocomplete=off placeholder="z. B. Der Herr der Ringe" value="` + html.EscapeString(f.titel) + `">` +
			`<fieldset class=tagwahl><legend>Was ist es?</legend>`)
		for _, a := range gesehen.Arten {
			chk := ""
			if a == f.art {
				chk = " checked"
			}
			b.WriteString(`<label class=tag><input type=radio name=art value=` + string(a) + chk + `> ` + string(a) + `</label>`)
		}
		b.WriteString(`</fieldset><button data-laeuft="Schaut nach …">Auf die Wunschliste</button></form><p class=k>` + html.EscapeString(gesehen.SagtNaechstes) + `</p></section>`)
		b.WriteString(gesehenKarte(wuensche))
	}
	writePage(w, code, b)
}

// gesehenKarte is one service's card: its rows, else why there are none.
func gesehenKarte(k gesehen.Karte) string {
	c := cards.Card{Title: k.Titel}
	if k.Satz != "" {
		c.Add(k.Satz, "")
	}
	for _, z := range k.Zeilen {
		c.Add(z.Titel, z.Text)
	}
	return c.HTML()
}
