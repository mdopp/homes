package pages

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/warten"
)

// „Für dich“ as the app's own screen (owner 2026-12-26: „Alles auf dem
// Handy. Alles Android.“): the page's parts, rows, words and buttons, so the
// app only draws them.
type (
	fdAntwort struct {
		Titel  string    `json:"titel,omitempty"` // the page's name (seite_app.go)
		Karten []fdKarte `json:"karten"`
		Stumm  []string  `json:"stumm,omitempty"` // a source that did not answer, in a sentence
		Satz   string    `json:"satz,omitempty"`  // what the button did
	}
	fdKarte struct {
		Titel  string    `json:"titel,omitempty"`
		Zu     bool      `json:"zu,omitempty"`   // folded until tapped: „Weggelegt“
		Dazu   bool      `json:"dazu,omitempty"` // the ways something is added: one button under the thumb
		Zeilen []fdZeile `json:"zeilen"`
		Wartet bool      `json:"wartet,omitempty"` // something here is under way: the app asks again in a moment
	}
	fdZeile struct {
		Titel   string    `json:"titel,omitempty"`
		Text    string    `json:"text,omitempty"`
		Mehr    string    `json:"mehr,omitempty"`   // the worker's report, folded
		Bilder  [][]byte  `json:"bilder,omitempty"` // faces, small
		Knoepfe []fdKnopf `json:"knoepfe,omitempty"`
	}
	// fdKnopf opens Link, or sends Tun, ID and Name back, after Frage when there is one;
	// on seite_app.go's pages it opens the Seite, or sends Mit and what Felder ask for.
	fdKnopf struct {
		Wort   string `json:"wort"`
		Haupt  bool   `json:"haupt,omitempty"`
		Laeuft string `json:"laeuft,omitempty"`
		Frage  string `json:"frage,omitempty"`
		Link   string `json:"link,omitempty"`
		Tun    string `json:"tun,omitempty"`
		ID     int    `json:"id,omitempty"`
		Name   string `json:"name,omitempty"`
		Wert   string `json:"wert,omitempty"` // a guest's choice for the thing Name (gast_app.go)

		Seite   string     `json:"seite,omitempty"`
		Mit     url.Values `json:"mit,omitempty"`
		Felder  []fdFeld   `json:"felder,omitempty"`
		Rueck   url.Values `json:"rueck,omitempty"`   // sent, it undoes the button
		Zurueck bool       `json:"zurueck,omitempty"` // done, this page is no more
	}
)

// FuerDichApp answers GET and POST /napi/fuer-dich for the device's person.
func FuerDichApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		r = alsPerson(r, cfg, person)
		sagt := ""
		if r.Method == http.MethodPost {
			var k fdKnopf
			nein, code := "Das geht hier nicht.", http.StatusBadRequest
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&k) == nil {
				nein, code = fuerDichTat(r, cfg, k.Tun, k.Name, k.ID)
			}
			if nein != "" {
				fdSagen(w, code, map[string]string{"fehler": nein})
				return
			}
			sagt = fd(r)("sagt." + k.Tun)
		}
		fdSagen(w, http.StatusOK, fdLesen(r, cfg, sagt))
	}
}

func fdSagen(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fdLesen(r *http.Request, cfg StartConfig, sagt string) fdAntwort {
	st, zeit, weg, stumm := fuerDichLesen(r, cfg)
	t := fd(r)
	out := fdAntwort{Karten: []fdKarte{}, Stumm: stumm, Satz: sagt}
	dazu := func(titel string, zu bool, zeilen []fdZeile) {
		if len(zeilen) > 0 {
			out.Karten = append(out.Karten, fdKarte{Titel: titel, Zu: zu, Zeilen: zeilen})
		}
	}
	var warten, spaeter, fort []fdZeile
	for _, e := range st.Eintraege {
		warten = append(warten, fdEintrag(t, e))
	}
	for _, a := range zeit {
		spaeter = append(spaeter, fdAufgabe(t, strings.TrimRight(cfg.PublicURL, "/"), a))
	}
	for _, a := range weg {
		fort = append(fort, fdZeile{Titel: a.titel, Knoepfe: []fdKnopf{fdTun(t, "zurueck", a)}})
	}
	if len(warten)+len(spaeter)+len(stumm) == 0 {
		dazu("", false, []fdZeile{{Text: t("nichts")}})
	}
	dazu(t("entscheiden"), false, warten)
	dazu(t("zeit"), false, spaeter)
	dazu(t("weggelegt"), true, fort)
	return out
}

// fdEintrag is what waits for her: entscheidenKarte's words and buttons.
func fdEintrag(t func(string) string, e warten.Eintrag) fdZeile {
	z := fdZeile{Titel: e.Titel, Text: e.Warum, Mehr: e.Mehr}
	if wer, ok := strings.CutPrefix(e.ID, warten.GastVor); ok {
		rein := fdTun(t, "herein", aufgabe{name: wer})
		rein.Haupt = true
		z.Knoepfe = []fdKnopf{rein, fdTun(t, "hinaus", aufgabe{name: wer})}
		return z
	}
	if e.Art != warten.Fehler {
		if e.Link != "" {
			z.Knoepfe = []fdKnopf{{Wort: t(entscheidenWort[e.Art]), Haupt: true, Link: e.Link}}
		}
		return z
	}
	weiter, ende := fdTun(t, "weiter", aufgabe{name: e.ID}), fdTun(t, "beenden", aufgabe{name: e.ID})
	weiter.Haupt, ende.Frage = true, fmt.Sprintf(t("beenden.frage"), e.Titel)
	z.Knoepfe = []fdKnopf{weiter, ende}
	if e.Link != "" {
		z.Knoepfe = append(z.Knoepfe, fdKnopf{Wort: t("auftrag"), Link: e.Link})
	}
	return z
}

// fdAufgabe is a thing for another day: zeitZeilen's words and buttons; what
// is done together with the assistant opens on the page.
func fdAufgabe(t func(string) string, basis string, a aufgabe) fdZeile {
	z := fdZeile{Titel: a.titel, Text: a.sagt()}
	link := a.href
	if a.gespraech > 0 {
		link = warten.Pfad + "#aufgabe-" + strconv.Itoa(a.laib)
	}
	if strings.HasPrefix(link, "/") {
		link = basis + link
	}
	switch {
	case link != "":
		z.Knoepfe = []fdKnopf{{Wort: cmp.Or(a.extern, t(map[bool]string{true: "einrichten", false: "ansehen"}[a.art == artEinrichten && a.laib == 0])), Haupt: true, Link: link}}
	case a.laib > 0 && a.fertigWenn == "":
		k := fdTun(t, "erledigt", a)
		k.Haupt = true
		z.Knoepfe = []fdKnopf{k}
	}
	nicht := fdTun(t, "nicht", a)
	if a.laib > 0 { // Laib closes it for everyone it was for: asked once
		nicht.Frage = fmt.Sprintf(t("nicht.frage"), a.titel)
	}
	z.Knoepfe = append(z.Knoepfe, fdTun(t, "spaeter", a), nicht)
	return z
}

func fdTun(t func(string) string, tun string, a aufgabe) fdKnopf {
	return fdKnopf{Wort: t(tun), Laeuft: t(tun + ".laeuft"), Tun: tun, ID: a.laib, Name: a.schluessel()}
}
