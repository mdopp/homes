package pages

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/texte"
)

// „Wer ist das?“ (owner 2026-11-09): on „Dieselbe Person?“, up to five faces Immich sees often and
// knows no name for (gesichter.Wer), each with its photos, places and company, a name field (it suggests
// the household's people and the owner's Handy-Kontakte, firms not) with Speichern (to Immich), Kenne ich nicht (never asked again) and Kein Mensch (hidden in Immich, owner 2026-11-14).
// The same card, „Wer ist das dann?“, for the unnamed face of a pair just answered Nein (owner 2026-11-11).
// A face Immich holds for the one on a Haushalts-Kontakt's photo offers that name first, saved with one tap (homes#352).

// werKarten are the faces to name, posted to action: dann (werDann) under
// „Wer ist das dann?“, then wer (none of dann) under „Wer ist das?“; "" without one.
func werKarten(r *http.Request, cfg StartConfig, dann, wer []gesichter.Seite, action string) string {
	if len(dann)+len(wer) == 0 {
		return ""
	}
	return werNamen(r, cfg) + werTeil(cfg, dann, wer, action)
}

// werNamen are the names the name field offers: the household's contacts
// and the key owner's Handy-Kontakte, firms aside.
func werNamen(r *http.Request, cfg StartConfig) string {
	var b strings.Builder
	for _, n := range werLeute(r, cfg) {
		b.WriteString(`<option value="` + html.EscapeString(n) + `">`)
	}
	return "<datalist id=wernamen>" + b.String() + "</datalist>"
}

// werLeute are those names, each once.
func werLeute(r *http.Request, cfg StartConfig) (out []string) {
	var all, eigene []caldav.Contact
	if cfg.Contacts != nil { // the page is the key owner's alone (privatEigen): their Handy-Kontakte too (owner 2026-11-10)
		fetch(r, func(ctx context.Context) { all, _, _ = cfg.Contacts.Contacts(ctx) },
			func(ctx context.Context) { eigene, _ = meineKontakte(ctx, cfg, r.Header.Get("Remote-User")) })
	}
	seen := map[string]bool{"": true}
	for _, c := range append(all, eigene...) {
		if !seen[c.Name] && !c.IsFirm() {
			seen[c.Name] = true
			out = append(out, c.Name)
		}
	}
	return out
}

// werTeil is the face after a pair's Nein („Wer ist das dann?“) and the
// faces to name, each under its heading, posted to action.
func werTeil(cfg StartConfig, dann, wer []gesichter.Seite, action string) string {
	t := func(id texte.ID) string { return html.EscapeString(texte.T(id)) }
	var b strings.Builder
	if len(dann) > 0 {
		b.WriteString("<h2>" + t(texte.WerDann) + "</h2><p class=k>" + t(texte.WerDannHinweis) + "</p>" + werKarte(cfg, dann[0], action))
	}
	if len(wer) > 0 {
		b.WriteString("<h2>" + t(texte.WerIstDas) + "</h2><p class=k>" + t(texte.WerHinweis) + "</p>")
	}
	for _, s := range wer {
		b.WriteString(werKarte(cfg, s, action))
	}
	return b.String()
}

// werKarte is one face to name, the contact's name its photo suggests as
// one tap, its name field and two buttons, posted to action.
func werKarte(cfg StartConfig, s gesichter.Seite, action string) string {
	t := func(id texte.ID) string { return html.EscapeString(texte.T(id)) }
	vorschlag := ""
	if n := html.EscapeString(s.Vorschlag); n != "" {
		vorschlag = `<form method=post class=vorschlag action="` + html.EscapeString(action) + `"><input type=hidden name=wer value="` + html.EscapeString(s.ID) +
			`"><input type=hidden name=name value="` + n + `"><p>` + fmt.Sprintf(t(texte.WerVorschlag), "<b>"+n+"</b>") +
			`</p><button name=antwort value=ja data-laeuft="` + t(texte.WerSpeichernLaeuft) + `">` + fmt.Sprintf(t(texte.WerVorschlagJa), n) + `</button></form>`
	}
	return `<section class="paar wer">` + dieselbeGesicht(cfg, s) + vorschlag + `<form method=post action="` + html.EscapeString(action) +
		`"><input type=hidden name=wer value="` + html.EscapeString(s.ID) + `"><input name=name list=wernamen required maxlength=120 autocomplete=off aria-label="` + t(texte.WerName) + `" placeholder="` + t(texte.WerName) +
		`"><button name=antwort value=ja data-laeuft="` + t(texte.WerSpeichernLaeuft) + `">` + t(texte.WerSpeichern) +
		`</button><button name=antwort value=nein class=leise formnovalidate data-laeuft="` + t(texte.WerUnbekanntLauft) + `">` + t(texte.WerUnbekannt) +
		`</button><button name=antwort value=kein class=leise formnovalidate data-laeuft="` + t(texte.WerKeinMenschLauft) + `">` + t(texte.WerKeinMensch) + `</button></form></section>`
}

// werGesagtZeile is the outcome line: after „Kein Mensch“ „Ausgeblendet.“
// with its Rückgängig beside it, posted to action (every answer undoable
// where it was given, owner 2026-11-14); else as gesagt.
func werGesagtZeile(r *http.Request, said, problem, action string) string {
	if said == "" || problem != "" || r.PostForm.Get("antwort") != "kein" {
		return gesagt(said, problem)
	}
	t := func(id texte.ID) string { return html.EscapeString(texte.Von(r).T(id)) }
	return `<div class=gut role=status><span class=punkt></span><p>` + html.EscapeString(said) + `</p><form method=post class=rueck action="` + html.EscapeString(action) +
		`"><input type=hidden name=wer value="` + html.EscapeString(r.PostForm.Get("wer")) + `"><button name=antwort value=zurueck class=leise data-laeuft="` + t(texte.WerRueckLauft) + `">` + t(texte.WerRueckgaengig) + `</button></form></div>`
}

// werDann is the unnamed face of the pair just answered Nein, or of a name
// for it just refused, to name right there; none after anything else.
func werDann(r *http.Request, cfg StartConfig, problem string) []gesichter.Seite {
	f, id := r.PostForm, ""
	switch {
	case f.Get("wer") != "" && problem != "":
		id = f.Get("wer")
	case f.Get("antwort") == "nein" && f.Get("a") != "" && f.Get("kontakt") == "" && problem == "":
		id = f.Get("b")
	case f.Get("antwort") == "zurueck": // a „Kein Mensch“ taken back: its question again
		id = f.Get("wer")
	}
	if s, ok := cfg.Gesichter.Dann(id); ok {
		return []gesichter.Seite{s}
	}
	return nil
}

// werGesagt are the answers about a face as the page says them.
var werGesagt = map[string]texte.ID{"ja": texte.WerGenannt, "nein": texte.WerGemerkt, "kein": texte.WerAusgeblendet, "zurueck": texte.WerWiederDa, "stumm": texte.WerStumm}

// werAntwort passes the owner's answer about the face id on: "ja" with
// the name typed, "nein" „Kenne ich nicht“, "kein" „Kein Mensch“ (hidden
// in Immich) and "zurueck" its Rückgängig.
func werAntwort(r *http.Request, cfg StartConfig, id string) (said, problem string) {
	antwort, name := r.PostForm.Get("antwort"), trimRunes(oneLine(r.PostForm.Get("name")), 120)
	if verstecken := map[string]func(context.Context, string) error{"kein": cfg.Gesichter.Ausblenden, "zurueck": cfg.Gesichter.Einblenden}[antwort]; verstecken != nil {
		return dieselbeAntworten(r.Context(), antwort, func(ctx context.Context) (string, error) { return "", verstecken(ctx, id) }, werGesagt)
	}
	if antwort != "ja" {
		antwort, name = "nein", ""
	} else if name == "" {
		return "", texte.Von(r).T(texte.WerOhneName)
	}
	doch, genannt := false, ""
	said, problem = dieselbeAntworten(r.Context(), antwort, func(ctx context.Context) (string, error) {
		var err error
		genannt, doch, err = cfg.Gesichter.Benennen(ctx, id, name)
		return genannt, err
	}, werGesagt)
	if doch && problem == "" { // the named side's own name after a Nein: the same person after all, said so
		said = fmt.Sprintf(texte.Von(r).T(texte.WerDoch), genannt)
	}
	return said, problem
}
