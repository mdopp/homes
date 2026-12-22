package pages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"slices"
	"strconv"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// A name the phone did not write (Namen-Entwurf 2026-11-30, owner „Ja“, decisions 4 and 5): on one's
// own contact's page both names side by side — „Auf deinem Telefon steht jetzt: A. Björn hat
// geschrieben: B.“ — and one tap each way, „B eintragen“ (the change goes to the phone again, made
// against A) and „A lassen“. Nothing is written by itself, and there is no third way: „Trotzdem so
// eintragen“, „Anpassen“ and „Name reparieren“ are these two buttons now. A value the phone's fresh
// card no longer had (owner 2026-12-01, frisch vor dem Schreiben) comes the same way, one block each;
// so does a name held during the pause (decision 5).

// namensKonflikte are the blocks of the viewer's answers about their own contact ct with a name or
// a value to decide, posted to action; "" none.
func namensKonflikte(r *http.Request, cfg StartConfig, ct caldav.Contact, action string) string {
	if !cfg.pruefenAn() || ct.UID == "" {
		return ""
	}
	var b []byte
	for _, f := range cfg.Antworten.Konflikte(r.Header.Get("Remote-User"), ct.UID) {
		b = append(b, namensKonflikt(r, f, kontaktantwort.TeileVon(ct), action)...)
		for _, i := range f.WertKonflikte() {
			b = append(b, wertKonflikt(r, f, i, action)...)
		}
	}
	return string(b)
}

// konfliktSatz is „Auf deinem Telefon steht jetzt: A. <wer> hat geschrieben: B.“ of f.
func konfliktSatz(r *http.Request, f kontaktantwort.Frage, a, b string) string {
	sp := texte.Von(r)
	wer := fmt.Sprintf(sp.T(texte.NameKonfliktHomes), b)
	if f.Hash != "" {
		wer = fmt.Sprintf(sp.T(texte.NameKonfliktGast), f.Name(), b)
	}
	return html.EscapeString(fmt.Sprintf(sp.T(texte.NameKonfliktJetzt), a) + " " + wer)
}

// konfliktKnopf is one of a conflict's two buttons, named feld.
func konfliktKnopf(r *http.Request, feld, wie, text string) string {
	return `<button name=` + feld + ` value=` + wie + ` data-laeuft="` + html.EscapeString(texte.Von(r).T(texte.NameLaeuft)) + `">` + html.EscapeString(text) + `</button>`
}

// namensKonflikt is f's: what the phone has (jetzt, or what it said), what was to be written, the two buttons.
func namensKonflikt(r *http.Request, f kontaktantwort.Frage, jetzt namen.Name, action string) string {
	sp, esc := texte.Von(r), html.EscapeString
	a, b, ok := f.KonfliktNamen(jetzt)
	if !ok {
		return ""
	}
	satz := `<p>` + konfliktSatz(r, f, cmpText(a), b.Text()) + `</p>`
	if !kontaktantwort.NamenAnsTelefon { // HOMES_NAMEN_ANS_TELEFON=aus: the name to set by hand, no button that would send it
		return `<div class="achtung namen-konflikt" role=status>` + satz + namenPauseZeile(r, b) + `</div>`
	}
	return `<div class="achtung namen-konflikt" role=status>` + satz + `<form method=post action="` + esc(action) + `" class=knoepfe>` +
		`<input type=hidden name=uid value="` + esc(f.UID) + `"><input type=hidden name=name-frage value="` + esc(f.ID) + `">` +
		konfliktKnopf(r, "name-konflikt", "eintragen", fmt.Sprintf(sp.T(texte.NameKonfliktEintragen), b.Text())) +
		konfliktKnopf(r, "name-konflikt", "lassen", fmt.Sprintf(sp.T(texte.NameKonfliktLassen), cmpText(a))) + `</form></div>`
}

// wertTexte are f's value conflict i as it says them: what the phone has now, what was to be written.
func wertTexte(f kontaktantwort.Frage, i int) (string, string) {
	a := f.Aenderungen[i]
	return wertText(a, f.WertJetzt(i), "", false), wertText(a, a.Nachher, a.NachherArt, a.NachherHaupt)
}

// wertKonflikt is f's change i, a value its phone no longer had: its field, both values, the two buttons.
func wertKonflikt(r *http.Request, f kontaktantwort.Frage, i int, action string) string {
	sp, esc := texte.Von(r), html.EscapeString
	a, b := wertTexte(f, i)
	leer := sp.T(texte.KonfliktLeer)
	ein, lass := fmt.Sprintf(sp.T(texte.NameKonfliktEintragen), b), fmt.Sprintf(sp.T(texte.NameKonfliktLassen), a)
	if b == "" {
		ein = sp.T(texte.KonfliktEntfernen)
	}
	if a == "" {
		lass = sp.T(texte.KonfliktLeerLassen)
	}
	return `<div class="achtung wert-konflikt" role=status><p><span class=art>` + esc(sp.T(artText[f.Aenderungen[i].Art])) + `</span><br>` +
		konfliktSatz(r, f, cmp.Or(a, leer), cmp.Or(b, leer)) + `</p><form method=post action="` + esc(action) + `" class=knoepfe>` +
		`<input type=hidden name=uid value="` + esc(f.UID) + `"><input type=hidden name=name-frage value="` + esc(f.ID) + `"><input type=hidden name=wert-nr value=` + strconv.Itoa(i) + `>` +
		konfliktKnopf(r, "wert-konflikt", "eintragen", ein) + konfliktKnopf(r, "wert-konflikt", "lassen", lass) + `</form></div>`
}

// cmpText is n as the conflict says it; „(kein Name)“ for none.
func cmpText(n namen.Name) string {
	if t := n.Text(); t != "" {
		return t
	}
	return texte.T(texte.NameKeiner)
}

// konfliktSetzen takes „B eintragen“ or „A lassen“ (name-konflikt, or wert-konflikt with wert-nr) of
// the viewer's answer name-frage about their own contact uid; how it ended.
func konfliktSetzen(r *http.Request, cfg StartConfig) (said, problem string) {
	sp, pf, wer := texte.Von(r), r.PostForm, r.Header.Get("Remote-User")
	if !cfg.pruefenAn() || wer == "" {
		return "", sp.T(texte.KennenNicht)
	}
	f, err := cfg.Antworten.Eine(pf.Get("name-frage"), wer)
	if err != nil || f.UID == "" || f.UID != pf.Get("uid") {
		return "", sp.T(texte.AntwortWeg)
	}
	if pf.Has("wert-konflikt") {
		said, err = wertSetzen(r, cfg, f)
	} else {
		said, err = nameSetzen(r, cfg, f)
	}
	switch {
	case errors.Is(err, kontaktantwort.ErrWeg):
		return "", sp.T(texte.AntwortWeg)
	case errors.Is(err, errKontaktWeg):
		return "", sp.T(texte.MeineKontakteWeg)
	case err != nil:
		protokoll.Printf("homes: konflikt: not kept: %v", err)
		return "", sp.T(texte.NameNicht)
	}
	return said, ""
}

// errKontaktWeg is a conflict's contact that is not in the viewer's mirror any more.
var errKontaktWeg = protokoll.Errorf("kontakt weg")

// nameSetzen is konfliktSetzen of a name.
func nameSetzen(r *http.Request, cfg StartConfig, f kontaktantwort.Frage) (string, error) {
	sp, wer := texte.Von(r), r.Header.Get("Remote-User")
	var all []caldav.Contact
	var err error
	fetch(r, func(ctx context.Context) { all, err = meineKontakte(ctx, cfg, wer) })
	i := slices.IndexFunc(all, func(c caldav.Contact) bool { return c.UID == f.UID })
	if err != nil || i < 0 {
		return "", errKontaktWeg
	}
	a, b, _ := f.KonfliktNamen(kontaktantwort.TeileVon(all[i]))
	if r.PostForm.Get("name-konflikt") == "lassen" {
		_, err = cfg.Antworten.NameLassen(f.ID, wer)
		return fmt.Sprintf(sp.T(texte.NameKonfliktGelassen), cmpText(a)), err
	}
	_, err = cfg.Antworten.NameNochmal(f.ID, wer, a)
	if !kontaktantwort.NamenAnsTelefon { // HOMES_NAMEN_ANS_TELEFON=aus
		return kontaktantwort.NamenPause(sp, b), err
	}
	return fmt.Sprintf(sp.T(texte.NameKonfliktGeht), b.Text()), err
}

// wertSetzen is konfliktSetzen of a value (wert-nr).
func wertSetzen(r *http.Request, cfg StartConfig, f kontaktantwort.Frage) (string, error) {
	sp, wer := texte.Von(r), r.Header.Get("Remote-User")
	nr, err := strconv.Atoi(r.PostForm.Get("wert-nr"))
	if err != nil || !slices.Contains(f.WertKonflikte(), nr) {
		return "", kontaktantwort.ErrWeg
	}
	a, b := wertTexte(f, nr)
	if r.PostForm.Get("wert-konflikt") == "lassen" {
		_, err = cfg.Antworten.WertLassen(f.ID, wer, nr)
		return fmt.Sprintf(sp.T(texte.NameKonfliktGelassen), cmp.Or(a, sp.T(texte.KonfliktLeer))), err
	}
	_, err = cfg.Antworten.WertNochmal(f.ID, wer, nr)
	return fmt.Sprintf(sp.T(texte.NameKonfliktGeht), cmp.Or(b, sp.T(texte.KonfliktLeer))), err
}

// namenPauseZeile is the line where a name would have gone to the phone (Schutz 2026-11-30,
// kontaktantwort.NamenPause).
func namenPauseZeile(r *http.Request, n namen.Name) string {
	return `<p class=namen-pause role=status>` + html.EscapeString(kontaktantwort.NamenPause(texte.Von(r), n)) + `</p>`
}
