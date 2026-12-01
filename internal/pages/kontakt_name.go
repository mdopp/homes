package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/texte"
)

// A name is one unit (field bug 2026-11-30: the phone wrote „Björn“ and refused „Würfel geb.
// Siebrands“, and the contact read „Björn Siebrands)“). On one's own contact's page: a whole name
// the phone did not write says what the phone has instead, with „Trotzdem so eintragen“ (one tap,
// written whatever the phone has) and „Anpassen“ (the name's three fields, prefilled); a name that
// looks broken offers „Name reparieren“, the same fields prefilled with a suggestion. Each goes to
// the phone as one whole name (kontaktantwort.NameFuersTelefon); the page follows it as it follows
// an answer (amHandy).

// nameNicht is the block for f's whole name the phone did not write; "" when it wrote it, or f has none.
func nameNicht(r *http.Request, f kontaktantwort.Frage, action string) string {
	a, _, ok := f.Namensaenderung(kontaktantwort.Uebersprungen)
	if !ok || f.Buch != kontaktantwort.Privat || f.UID == "" {
		return ""
	}
	a = kontaktantwort.MitGanzem(a)
	sp, esc := texte.Von(r), html.EscapeString
	satz, n := sp.T(texte.NameUnbekannt), *a.NachherName // the fields: the name as it should be
	if a.AmHandy != nil {
		satz = fmt.Sprintf(sp.T(texte.NameAmHandy), a.AmHandy.Text(), a.VorherName.Text())
		if n.Zusatz == nil {
			n.Zusatz = a.AmHandy.Zusatz
		}
	}
	if !kontaktantwort.NamenAnsTelefon { // Schutz 2026-11-30: no Trotzdem, no Anpassen
		return `<div class=achtung role=status><p>` + esc(satz) + `</p>` + namenPauseZeile(r, n) + `</div>`
	}
	return nameStyle + `<div class=achtung role=status><p>` + esc(satz) + `</p><form method=post action="` + esc(action) + `" class=knoepfe>` + nameVersteckt(f.UID, f.ID) +
		`<button name=ganzer-name value=trotzdem data-laeuft="` + esc(sp.T(texte.NameLaeuft)) + `">` + esc(sp.T(texte.NameTrotzdem)) + `</button></form>` +
		nameFelder(r, sp.T(texte.NameAnpassen), "anpassen", f.UID, f.ID, n, action) + `</div>`
}

// nameReparieren is „Name reparieren“ for ct when its name looks broken and none of it waits for
// the phone or is said not written above (nameNicht); "" otherwise.
func nameReparieren(r *http.Request, cfg StartConfig, ct caldav.Contact, action string) string {
	if !cfg.pruefenAn() || ct.UID == "" || ct.IsFirm() || !kontaktantwort.NameKaputt(ct) {
		return ""
	}
	if f, ok := cfg.Antworten.AmHandy(r.Header.Get("Remote-User"), ct.UID); ok {
		if _, _, nicht := f.Namensaenderung(kontaktantwort.Uebersprungen); nicht || f.WartetAufsHandy() {
			return ""
		}
	}
	sp, esc := texte.Von(r), html.EscapeString
	if !kontaktantwort.NamenAnsTelefon { // Schutz 2026-11-30: the suggestion, to set on the phone
		return `<div class=achtung role=note><p>` + esc(fmt.Sprintf(sp.T(texte.NameKaputtPause), kontaktName(ct))) + `</p>` + namenPauseZeile(r, kontaktantwort.NameVorschlag(ct)) + `</div>`
	}
	return nameStyle + `<div class=achtung role=note><p>` + esc(fmt.Sprintf(sp.T(texte.NameKaputt), kontaktName(ct))) + `</p>` +
		nameFelder(r, sp.T(texte.NameReparieren), "reparieren", ct.UID, "", kontaktantwort.NameVorschlag(ct), action) + `</div>`
}

// nameVersteckt are the form's hidden fields: the contact, and the answer whose name it is ("" none).
func nameVersteckt(uid, frage string) string {
	esc := html.EscapeString
	return `<input type=hidden name=uid value="` + esc(uid) + `"><input type=hidden name=name-frage value="` + esc(frage) + `">`
}

// nameFelder is a fold-out titled titel with the name's three fields prefilled with n, posted to
// action as ganzer-name=wie.
func nameFelder(r *http.Request, titel, wie, uid, frage string, n kontaktantwort.GanzerName, action string) string {
	sp, esc := texte.Von(r), html.EscapeString
	feld := func(name string, wort texte.ID, wert string, max int) string {
		return `<label>` + esc(sp.T(wort)) + `<input name=` + name + ` value="` + esc(wert) + `" maxlength=` + fmt.Sprint(max) + ` autocomplete=off></label>`
	}
	z := ""
	if n.Zusatz != nil {
		z = *n.Zusatz
	}
	return `<details class=name-felder><summary>` + esc(titel) + `</summary><form method=post action="` + esc(action) + `">` + nameVersteckt(uid, frage) +
		feld("vorname", texte.ArtVorname, n.Vorname, 100) + feld("nachname", texte.ArtNachname, n.Nachname, 100) + feld("zusatz", texte.KennenZusatz, z, kontaktantwort.GrenzeZusatz) +
		`<button name=ganzer-name value=` + wie + ` data-laeuft="` + esc(sp.T(texte.NameLaeuft)) + `">` + esc(sp.T(texte.NameEintragen)) + `</button></form></details>`
}

// namenPauseZeile is the line where a name would have gone to the phone (Schutz 2026-11-30,
// kontaktantwort.NamenPause).
func namenPauseZeile(r *http.Request, n kontaktantwort.GanzerName) string {
	return `<p class=namen-pause role=status>` + html.EscapeString(kontaktantwort.NamenPause(texte.Von(r), n)) + `</p>`
}

// nameStyle is the fold-out's fields, phone first.
const nameStyle = `<style>.name-felder summary{min-height:44px;cursor:pointer}.name-felder form{display:flex;flex-direction:column;gap:10px;margin:8px 0}
.name-felder label{display:flex;flex-direction:column;gap:4px}.name-felder input{min-height:44px;font-size:1rem}.name-felder button{min-height:44px}</style>`

// nameSetzen takes „Trotzdem so eintragen“, „Anpassen“ or „Name reparieren“ (ganzer-name) for
// one's own contact uid: the whole name kept for the phone; how it ended.
func nameSetzen(r *http.Request, cfg StartConfig) (said, problem string) {
	sp, pf, wer := texte.Von(r), r.PostForm, r.Header.Get("Remote-User")
	if !cfg.pruefenAn() || wer == "" || cfg.Contacts == nil {
		return "", sp.T(texte.KennenNicht)
	}
	var all []caldav.Contact
	var err error
	fetch(r, func(ctx context.Context) { all, err = meineKontakte(ctx, cfg, wer) })
	i := slices.IndexFunc(all, func(c caldav.Contact) bool { return c.UID != "" && c.UID == pf.Get("uid") })
	if err != nil || i < 0 {
		return "", sp.T(texte.MeineKontakteWeg)
	}
	ct := all[i]
	vorher, nachher, erzwingen := kontaktantwort.NameVon(ct), kontaktantwort.GanzerName{}, false
	if id := pf.Get("name-frage"); id != "" { // a name the phone did not write: what it has is the name before
		f, err := cfg.Antworten.Eine(id, wer)
		a, _, ok := f.Namensaenderung(kontaktantwort.Uebersprungen)
		if err != nil || !ok || f.UID != ct.UID {
			return "", sp.T(texte.AntwortWeg)
		}
		a = kontaktantwort.MitGanzem(a)
		vorher, nachher = *a.VorherName, *a.NachherName
		if a.AmHandy != nil {
			vorher = *a.AmHandy
		}
		erzwingen = pf.Get("ganzer-name") == "trotzdem"
	}
	if pf.Get("ganzer-name") != "trotzdem" {
		z := strings.TrimSpace(pf.Get("zusatz"))
		nachher = kontaktantwort.GanzerName{Vorname: oneLine(pf.Get("vorname")), Nachname: oneLine(pf.Get("nachname")), Zusatz: &z}
		switch {
		case nachher.Vorname+nachher.Nachname == "":
			return "", sp.T(texte.NameFehlt)
		case !kontaktantwort.Zusatzform(z):
			return "", sp.T(texte.KennenZusatzForm)
		}
	}
	_, err = cfg.Antworten.NameFuersTelefon(wer, ct.UID, vorher, nachher, erzwingen)
	if errors.Is(err, kontaktantwort.ErrNamen) { // Schutz 2026-11-30
		return kontaktantwort.NamenPause(sp, nachher), ""
	}
	if err != nil {
		log.Printf("homes: name: not kept: %v", err)
		return "", sp.T(texte.NameNicht)
	}
	return sp.T(texte.NameGesagt), ""
}
