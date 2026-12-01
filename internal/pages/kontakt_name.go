package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"slices"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/texte"
)

// A name the phone did not write (Namen-Entwurf 2026-11-30, owner „Ja“, decisions 4 and 5): on one's
// own contact's page both names side by side — „Auf deinem Telefon steht jetzt: A. Björn hat
// geschrieben: B.“ — and one tap each way, „B eintragen“ (the change goes to the phone again, made
// against A) and „A lassen“. Nothing is written by itself, and there is no third way: „Trotzdem so
// eintragen“, „Anpassen“ and „Name reparieren“ are these two buttons now. A name in the form before
// the redesign still waiting comes here too, to be looked at again; it is never sent as it was.

// namensKonflikte are the blocks of the viewer's answers about their own contact ct with a name to
// decide, posted to action; "" none.
func namensKonflikte(r *http.Request, cfg StartConfig, ct caldav.Contact, action string) string {
	if !cfg.pruefenAn() || ct.UID == "" {
		return ""
	}
	var b []byte
	for _, f := range cfg.Antworten.Konflikte(r.Header.Get("Remote-User"), ct.UID) {
		b = append(b, namensKonflikt(r, f, kontaktantwort.TeileVon(ct), action)...)
	}
	return string(b)
}

// namensKonflikt is f's: what the phone has (jetzt, or what it said), what was to be written, the two buttons.
func namensKonflikt(r *http.Request, f kontaktantwort.Frage, jetzt namen.Name, action string) string {
	sp, esc := texte.Von(r), html.EscapeString
	a, b, ok := f.KonfliktNamen(jetzt)
	if !ok {
		return ""
	}
	alt := slices.ContainsFunc(f.Konflikt(), func(i int) bool { return kontaktantwort.AltesFormat(f.Aenderungen[i]) })
	wer := fmt.Sprintf(sp.T(texte.NameKonfliktHomes), b.Text())
	if f.Hash != "" {
		wer = fmt.Sprintf(sp.T(texte.NameKonfliktGast), f.Name(), b.Text())
	}
	satz := `<p>` + esc(fmt.Sprintf(sp.T(texte.NameKonfliktJetzt), cmpText(a))) + ` ` + esc(wer) + `</p>`
	if alt {
		satz = `<p>` + esc(sp.T(texte.NameKonfliktAlt)) + `</p>` + satz
	}
	if !kontaktantwort.NamenAnsTelefon { // Schutz 2026-11-30: the name to set by hand, no button that would send it
		return `<div class="achtung namen-konflikt" role=status>` + satz + namenPauseZeile(r, kontaktantwort.GanzVon(b)) + `</div>`
	}
	knopf := func(wie, text string) string {
		return `<button name=name-konflikt value=` + wie + ` data-laeuft="` + esc(sp.T(texte.NameLaeuft)) + `">` + esc(text) + `</button>`
	}
	return `<div class="achtung namen-konflikt" role=status>` + satz + `<form method=post action="` + esc(action) + `" class=knoepfe>` +
		`<input type=hidden name=uid value="` + esc(f.UID) + `"><input type=hidden name=name-frage value="` + esc(f.ID) + `">` +
		knopf("eintragen", fmt.Sprintf(sp.T(texte.NameKonfliktEintragen), b.Text())) + knopf("lassen", fmt.Sprintf(sp.T(texte.NameKonfliktLassen), cmpText(a))) + `</form></div>`
}

// cmpText is n as the conflict says it; „(kein Name)“ for none.
func cmpText(n namen.Name) string {
	if t := n.Text(); t != "" {
		return t
	}
	return texte.T(texte.NameKeiner)
}

// konfliktSetzen takes „B eintragen“ or „A lassen“ (name-konflikt) of the viewer's answer name-frage
// about their own contact uid; how it ended.
func konfliktSetzen(r *http.Request, cfg StartConfig) (said, problem string) {
	sp, pf, wer := texte.Von(r), r.PostForm, r.Header.Get("Remote-User")
	if !cfg.pruefenAn() || wer == "" {
		return "", sp.T(texte.KennenNicht)
	}
	f, err := cfg.Antworten.Eine(pf.Get("name-frage"), wer)
	if err != nil || f.UID == "" || f.UID != pf.Get("uid") {
		return "", sp.T(texte.AntwortWeg)
	}
	var all []caldav.Contact
	fetch(r, func(ctx context.Context) { all, err = meineKontakte(ctx, cfg, wer) })
	i := slices.IndexFunc(all, func(c caldav.Contact) bool { return c.UID == f.UID })
	if err != nil || i < 0 {
		return "", sp.T(texte.MeineKontakteWeg)
	}
	jetzt := kontaktantwort.TeileVon(all[i])
	a, b, _ := f.KonfliktNamen(jetzt)
	if pf.Get("name-konflikt") == "lassen" {
		_, err = cfg.Antworten.NameLassen(f.ID, wer)
		said = fmt.Sprintf(sp.T(texte.NameKonfliktGelassen), cmpText(a))
	} else {
		_, err = cfg.Antworten.NameNochmal(f.ID, wer, a)
		said = fmt.Sprintf(sp.T(texte.NameKonfliktGeht), b.Text())
		if !kontaktantwort.NamenAnsTelefon { // Schutz 2026-11-30
			said = kontaktantwort.NamenPause(sp, kontaktantwort.GanzVon(b))
		}
	}
	switch {
	case errors.Is(err, kontaktantwort.ErrWeg):
		return "", sp.T(texte.AntwortWeg)
	case err != nil:
		log.Printf("homes: name: not kept: %v", err)
		return "", sp.T(texte.NameNicht)
	}
	return said, ""
}

// namenPauseZeile is the line where a name would have gone to the phone (Schutz 2026-11-30,
// kontaktantwort.NamenPause).
func namenPauseZeile(r *http.Request, n kontaktantwort.GanzerName) string {
	return `<p class=namen-pause role=status>` + html.EscapeString(kontaktantwort.NamenPause(texte.Von(r), n)) + `</p>`
}
