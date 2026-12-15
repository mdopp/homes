package pages

import (
	"context"
	"html"
	"net/http"
	"strconv"

	"github.com/mdopp/homes/internal/warten"
)

// Wartet is the page /wartet (owner 2026-12-11: „… aber wo und welche …
// finde ich nirgends“): exactly what the badge, the notification and
// Start's row count (internal/warten, one function for all), by its parts,
// each item with its question and the one tap that opens it — Laib's Inbox
// entry, the app's card, Homes' own request. Deine Aufgaben is what the
// person can set up or do, and is linked as that.
func Wartet(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != warten.Pfad {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/start", "Zur Startseite"}.write(w, r, cfg)
			return
		}
		if !showOnly(w, r, "Wartet auf dich") {
			return
		}
		var st warten.Stand
		fetch(r, func(ctx context.Context) { st = cfg.Wartet.Fuer(ctx, r.Header.Get("Remote-User"), isAdmin(r)) })
		b := familyHead(r, cfg, "Wartet auf dich")
		b.WriteString(aufgabenStyle + deineAufgabenStyle + "<h1>Wartet auf dich" + zahl(st.Anzahl) + "</h1>")
		for _, s := range st.Stumm {
			b.WriteString("<p class=gelb role=status>" + html.EscapeString(s) + "</p>")
		}
		if st.Anzahl == 0 {
			b.WriteString("<p class=k>Gerade wartet nichts auf dich.</p>")
		} else {
			b.WriteString("<p class=k data-satz>" + html.EscapeString(st.Satz) + ". Was erst weitergeht, wenn du es sagst; ist es erledigt, verschwindet es von selbst.</p>")
		}
		for _, t := range st.Teile {
			b.WriteString(`<section class=karte data-art="` + t.Art + `"><h2>` + html.EscapeString(t.Text) + `</h2><ul class=aufgaben>`)
			for _, e := range st.Eintraege {
				if e.Art == t.Art {
					b.WriteString(wartetEintrag(e))
				}
			}
			b.WriteString("</ul></section>")
		}
		b.WriteString(`<p class=k>Was du selbst einrichten oder erledigen kannst, steht unter <a href=` + aufgabenPath + `>Deine Aufgaben</a>.</p>`)
		writePage(w, http.StatusOK, b)
	}
}

// wartetKnopf is an item's button, by where it opens.
var wartetKnopf = map[string]string{warten.Entscheidung: "In Laib entscheiden", warten.Frage: "In der App antworten",
	warten.Fehler: "In der App ansehen", warten.Pruefung: "In der App prüfen", warten.Anfrage: "Beantworten", warten.Pflege: "Ansehen"}

// wartetEintrag is one item: its title the tap, why it waits, its button.
func wartetEintrag(e warten.Eintrag) string {
	t := "<b>" + html.EscapeString(e.Titel) + "</b>"
	knopf := ""
	if e.Link != "" {
		t = `<b><a href="` + html.EscapeString(e.Link) + `">` + html.EscapeString(e.Titel) + `</a></b>`
		knopf = `<a class=knopf href="` + html.EscapeString(e.Link) + `">` + html.EscapeString(wartetKnopf[e.Art]) + `</a>`
	}
	return `<li data-wartet="` + html.EscapeString(e.ID) + `">` + t + "<span class=text>" + mitLinks(e.Warum) + "</span>" + knopf + "</li>"
}

// wartetZeile is Start's row of what waits, the same number as the badge,
// leading to /wartet; "" while nothing waits. Its style is aufgabenZeileStyle.
func wartetZeile(st warten.Stand) string {
	if st.Anzahl == 0 {
		return ""
	}
	return `<a class="karte aufgaben-zeile wartet-zeile" href=` + warten.Pfad + `><span class=was><b>Wartet auf dich</b><span class=naechste>` +
		html.EscapeString(st.Satz) + `</span></span><span class="zahl dringend" data-anzahl>` + strconv.Itoa(st.Anzahl) + `</span></a>`
}
