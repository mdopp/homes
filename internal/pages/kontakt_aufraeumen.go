package pages

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Namen aufräumen (owner 2026-11-29): one row per name that carries where one knows the person
// from, what lands in which field (vorschau), „Passt“, „So lassen“ and „Anpassen“ (field bug
// 2026-11-30: „wenn etwas nicht passt … kann ich nichts machen“): the row's fields inline, prefilled
// with the suggestion, the list's name following her typing; „Übernehmen“ sends exactly what she
// set, the same way as Passt. Rows said „So lassen“ to stay reachable under „Erledigte anzeigen“.

// aufraeumenVorschlaege are the viewer's suggestions, each with where its „Passt“ stands (field bug
// 2026-11-30, kontaktantwort.Gesandt of its Zusatz): "" open, Angenommen waiting for the phone,
// Uebersprungen the phone could not write it. None for a contact said „So lassen“ to, one the phone
// wrote it into (Uebernommen: the mirror may lag, Spiegeln), or one with other changes waiting.
func aufraeumenVorschlaege(r *http.Request, cfg StartConfig, all []caldav.Contact) ([]kontaktantwort.Vorschlag, map[string]string) {
	wer := r.Header.Get("Remote-User")
	lassen, stand := cfg.Antworten.Gelassen(wer), map[string]string{}
	for _, f := range cfg.Antworten.FuersHandy(wer) {
		lassen[f.UID] = lassen[f.UID] || !slices.ContainsFunc(f.Aenderungen, aufraeumenZusatz)
	}
	vs := kontaktantwort.Aufraeumen(all, lassen)
	vs = slices.DeleteFunc(vs, func(v kontaktantwort.Vorschlag) bool {
		stand[v.UID] = cfg.Antworten.Gesandt(wer, v.UID, aufraeumenZusatz)
		return stand[v.UID] == kontaktantwort.Uebernommen || aufraeumenNamen(v)
	})
	return vs, stand
}

// aufraeumenNamen says whether v changes a name while names do not go to the phone (Schutz
// 2026-11-30): its row is hidden behind aufraeumenPause.
func aufraeumenNamen(v kontaktantwort.Vorschlag) bool {
	_, ok := kontaktantwort.Ziel(kontaktantwort.TeileVon(v.Contact), v.Aenderungen())
	return ok && !kontaktantwort.NamenAnsTelefon
}

// aufraeumenGehalten are the viewer's open suggestions hidden while names wait (aufraeumenNamen).
func aufraeumenGehalten(r *http.Request, cfg StartConfig, all []caldav.Contact) []kontaktantwort.Vorschlag {
	vs := kontaktantwort.Aufraeumen(all, cfg.Antworten.Gelassen(r.Header.Get("Remote-User")))
	return slices.DeleteFunc(vs, func(v kontaktantwort.Vorschlag) bool { return !aufraeumenNamen(v) })
}

// aufraeumenZusatz marks a change as Namen aufräumen's: each carries the name 1:1, its Zusatz in it.
func aufraeumenZusatz(a kontaktantwort.Aenderung) bool {
	return a.Art == kontaktantwort.ArtName && a.NachherTeile != nil
}

// aufraeumenErledigt are the suggestions of the contacts the viewer said „So lassen“ to, to be
// reopened (field bug 2026-11-30); none once its name changed.
func aufraeumenErledigt(r *http.Request, cfg StartConfig, all []caldav.Contact) []kontaktantwort.Vorschlag {
	gelassen := cfg.Antworten.Gelassen(r.Header.Get("Remote-User"))
	if len(gelassen) == 0 {
		return nil
	}
	return slices.DeleteFunc(kontaktantwort.Aufraeumen(all, nil), func(v kontaktantwort.Vorschlag) bool { return !gelassen[v.UID] || aufraeumenNamen(v) })
}

// aufraeumenPost takes a row's Passt, So lassen or Anpassen (uid), or „Alle passenden übernehmen“; how it ended.
func aufraeumenPost(r *http.Request, cfg StartConfig) (said, problem string) {
	sp, wer := texte.Von(r), r.Header.Get("Remote-User")
	if !cfg.pruefenAn() || wer == "" || cfg.Contacts == nil {
		return "", sp.T(texte.KennenNicht)
	}
	var all []caldav.Contact
	var err error
	fetch(r, func(ctx context.Context) { all, err = meineKontakte(ctx, cfg, wer) })
	if err != nil {
		return "", saysNoContacts
	}
	uid, alle := r.PostForm.Get("uid"), r.PostForm.Has("alle-passt")
	switch r.PostForm.Get("aufraeumen") {
	case "lassen":
		if err := cfg.Antworten.Lassen(wer, uid); err != nil {
			return "", sp.T(texte.KennenFehler)
		}
		return sp.T(texte.AufraeumenGelassen), ""
	case "anpassen":
		return aufraeumenAnpassen(r, cfg, all)
	}
	n := 0
	vs, stand := aufraeumenVorschlaege(r, cfg, all)
	for _, v := range vs {
		if (!alle && v.UID != uid) || stand[v.UID] == kontaktantwort.Angenommen { // taken already: never twice
			continue
		}
		if _, err := cfg.Antworten.FuersTelefon(wer, v.Contact, v.Aenderungen()); err != nil {
			protokoll.Printf("homes: aufraeumen: not kept: %v", err)
			return "", sp.T(texte.KennenFehler)
		}
		n++
	}
	if n == 0 {
		return "", sp.T(texte.MeineKontakteWeg)
	}
	return fmt.Sprintf(sp.T(texte.AufraeumenGesagt), n), ""
}

// aufraeumenAnpassen takes what she set in a row's Anpassen as the correction for the phone, the
// same way as Passt; a contact said „So lassen“ to is open again. Setting it back to the card as
// it is is „So lassen“.
func aufraeumenAnpassen(r *http.Request, cfg StartConfig, all []caldav.Contact) (said, problem string) {
	sp, pf, wer := texte.Von(r), r.PostForm, r.Header.Get("Remote-User")
	i := slices.IndexFunc(all, func(c caldav.Contact) bool { return c.UID != "" && c.UID == pf.Get("uid") && !c.IsFirm() })
	if i < 0 {
		return "", sp.T(texte.MeineKontakteWeg)
	}
	if cfg.Antworten.Gesandt(wer, all[i].UID, aufraeumenZusatz) == kontaktantwort.Angenommen { // taken already: never twice
		return sp.T(texte.AufraeumenWartet), ""
	}
	v, nein := angepasst(all[i], pf)
	if nein != "" {
		return "", sp.T(nein)
	}
	if !v.Aendert() {
		if err := cfg.Antworten.Lassen(wer, v.UID); err != nil {
			return "", sp.T(texte.KennenFehler)
		}
		return sp.T(texte.AufraeumenGelassen), ""
	}
	if err := cfg.Antworten.Oeffnen(wer, v.UID); err != nil {
		return "", sp.T(texte.KennenFehler)
	}
	pause := "" // Schutz 2026-11-30: a name she set goes nowhere; the rest goes
	if n, ok := kontaktantwort.Ziel(kontaktantwort.TeileVon(v.Contact), v.Aenderungen()); ok && !kontaktantwort.NamenAnsTelefon {
		pause = kontaktantwort.NamenPause(sp, n)
	}
	if _, err := cfg.Antworten.FuersTelefon(wer, v.Contact, v.Aenderungen()); errors.Is(err, kontaktantwort.ErrNamen) {
		return pause, ""
	} else if err != nil {
		protokoll.Printf("homes: aufraeumen: not kept: %v", err)
		return "", sp.T(texte.KennenFehler)
	}
	return strings.TrimSpace(fmt.Sprintf(sp.T(texte.AufraeumenGesagt), 1) + " " + pause), ""
}

// angepasst is the suggestion as she set it for ct; the text that says why it cannot be when it cannot.
func angepasst(ct caldav.Contact, pf url.Values) (kontaktantwort.Vorschlag, texte.ID) {
	v := kontaktantwort.Vorschlag{Contact: ct, Vorname: oneLine(pf.Get("vorname")), Nachname: oneLine(pf.Get("nachname")), Zusatz: strings.TrimSpace(pf.Get("zusatz")),
		Notiz: oneLine(pf.Get("notiz")), Gruppen: []string{}}
	switch {
	case v.Vorname+v.Nachname == "":
		return v, texte.AufraeumenNameFehlt
	case !kontaktantwort.Zusatzform(v.Zusatz):
		return v, texte.KennenZusatzForm
	case utf8.RuneCountInString(v.Notiz) > kontaktantwort.GrenzeNotiz:
		return v, texte.AufraeumenNotizForm
	}
	for _, g := range append(pf["gruppe"], pf.Get("gruppe-neu")) { // a group typed but not added goes along
		if g = oneLine(g); g == "" || slices.ContainsFunc(v.Gruppen, func(o string) bool { return strings.EqualFold(o, g) }) {
			continue
		}
		if _, nein := haushalt.GruppeKorrektur(g, ""); nein != "" {
			return v, nein
		}
		v.Gruppen = append(v.Gruppen, g)
	}
	return v, ""
}
