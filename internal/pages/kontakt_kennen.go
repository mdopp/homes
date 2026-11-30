package pages

import (
	"cmp"
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/texte"
)

// Kennengelernt über, bei, and the Zusatz (owner 2026-11-29) on one's own contact's page: only the
// contact's owner sees and edits them — they are the owner's notes about a person, never on a form
// someone else fills. „Über“ is a person, picked from one's own contacts, its name a link to that
// contact's page; that page lists whom one knows through them. „Bei“ are the contact's groups as
// chips. The Zusatz stands after the name in every list; empty, Homes suggests one (the first
// group, else „über <Vorname>“). Each change, made, is a correction for the phone
// (kontaktantwort.FuersTelefon); until the phone wrote it, the page says it waits.

// kennenTeil is the part on ct's page; all are the viewer's own contacts, action the page.
func kennenTeil(r *http.Request, cfg StartConfig, ct caldav.Contact, all []caldav.Contact, action string) string {
	if !cfg.pruefenAn() || ct.UID == "" {
		return ""
	}
	sp, esc := texte.Von(r), html.EscapeString
	form := func(was, inhalt string) string {
		return `<form method=post class=kennen action="` + esc(action) + `"><input type=hidden name=uid value="` + esc(ct.UID) + `"><input type=hidden name=kennen value=` + was + `>` + inhalt + `</form>`
	}
	knopf := func(id texte.ID) string {
		return `<button data-laeuft="` + esc(sp.T(texte.KennenLaeuft)) + `">` + esc(sp.T(id)) + `</button>`
	}
	var b strings.Builder
	b.WriteString(gruppenStyle + kennenStyle + "<h2>" + esc(sp.T(texte.Kennen)) + "</h2>" + kennenWartet(r, cfg, ct.UID))
	// über: the person, a link when it is one of the viewer's contacts
	b.WriteString(`<p class=unter>` + esc(sp.T(texte.KennenUeber)) + `</p>`)
	if u := kontaktantwort.UeberVon(ct, all); u != nil {
		b.WriteString(`<p><a href="` + esc(kontaktPfad(kontaktantwort.Privat, u.UID)) + `">` + esc(kontaktName(*u)) + `</a></p>`)
	} else if ct.Ueber != "" {
		b.WriteString(`<p>` + esc(ct.Ueber) + `</p>`)
	}
	opts := `<option value="">` + esc(sp.T(texte.KennenNiemand)) + `</option>`
	for _, o := range all {
		if n := oneLine(o.Name); o.UID != ct.UID && n != "" {
			opts += `<option` + map[bool]string{true: " selected"}[namen.Plain(n) == namen.Plain(ct.Ueber)] + `>` + esc(n) + `</option>`
		}
	}
	b.WriteString(form("ueber", `<label class=zeile>`+esc(sp.T(texte.KennenUeberWahl))+`<select name=ueber>`+opts+`</select></label>`+knopf(texte.KennenSpeichern)))
	// bei: the groups
	b.WriteString(`<p class=unter>` + esc(sp.T(texte.KennenBei)) + `</p>`)
	var chips strings.Builder
	for _, g := range haushalt.Gruppen(ct) {
		chips.WriteString(`<li><a href="` + esc(MeineKontaktePath+"?gruppe="+url.QueryEscape(g)) + `">` + esc(g) + `</a><button name=bei-weg value="` + esc(g) + `" aria-label="` +
			esc(fmt.Sprintf(sp.T(texte.GruppeWeg), g)) + `" data-laeuft="` + esc(sp.T(texte.GruppeWegLauf)) + `">✕</button></li>`)
	}
	b.WriteString(form("bei", `<ul class=chips>`+chips.String()+`</ul>`))
	liste := ""
	for _, g := range haushalt.AlleGruppen(all) {
		if !haushalt.InGruppe(ct, g) {
			liste += `<option value="` + esc(g) + `">`
		}
	}
	b.WriteString(form("bei", `<label class=zeile>`+esc(sp.T(texte.GruppeDazu))+`<input name=bei-dazu list=kennen-gruppen required maxlength=60 placeholder="`+esc(sp.T(texte.KennenBeiBeispiel))+
		`"></label><datalist id=kennen-gruppen>`+liste+`</datalist>`+knopf(texte.GruppeDazuKnopf)))
	// the Zusatz, suggested while there is none
	z, hinweis := ct.Suffix, ""
	if z == "" {
		if z = kontaktantwort.Zusatzvorschlag(ct); z != "" {
			hinweis = `<small class=k>` + esc(sp.T(texte.KennenVorschlag)) + `</small>`
		}
	}
	b.WriteString(form("zusatz", `<label class=zeile>`+esc(sp.T(texte.KennenZusatz))+`<input name=zusatz value="`+esc(z)+`" maxlength=40 placeholder="`+esc(sp.T(texte.KennenZusatzBeispiel))+`">`+hinweis+`</label>`+knopf(texte.KennenSpeichern)))
	if ks := kontaktantwort.KenntUeber(ct, all); len(ks) > 0 {
		var ls []string
		for _, k := range ks {
			ls = append(ls, `<a href="`+esc(kontaktPfad(kontaktantwort.Privat, k.UID))+`">`+esc(kontaktName(k))+`</a>`)
		}
		b.WriteString(`<p class=ueber-du>` + esc(fmt.Sprintf(sp.T(texte.KennenUeberDu), cmp.Or(ct.Given, kontaktName(ct)))) + " " + strings.Join(ls, ", ") + `</p>`)
	}
	return b.String()
}

const kennenStyle = `<style>.kennen{margin:6px 0 12px}.kennen .zeile{display:flex;flex-wrap:wrap;gap:8px;align-items:flex-end}.kennen .zeile select,.kennen .zeile input{flex:1 1 12em;min-height:44px}
.kennen button{min-height:44px}.unter{margin:14px 0 4px;font-weight:600}.wartet-tel{color:var(--muted)}</style>`

// kennenWartet says the changes of ct (uid) that wait for the phone; "" none.
func kennenWartet(r *http.Request, cfg StartConfig, uid string) string {
	var ws []string
	for _, f := range cfg.Antworten.FuersHandy(r.Header.Get("Remote-User")) {
		if f.UID != uid || f.Hash != "" {
			continue
		}
		for _, a := range f.Aenderungen {
			if a.Stand == kontaktantwort.Angenommen {
				ws = append(ws, kennenText(r, a))
			}
		}
	}
	if len(ws) == 0 {
		return ""
	}
	return `<p class=wartet-tel role=status>` + html.EscapeString(fmt.Sprintf(texte.Von(r).T(texte.KennenWartet), strings.Join(ws, ", "))) + `</p>`
}

// kennenText is one change as the page says it: „Zusatz Kita“, „ohne Gruppe Yoga“.
func kennenText(r *http.Request, a kontaktantwort.Aenderung) string {
	sp := texte.Von(r)
	wort := artText[a.Art]
	if wort == "" {
		return a.Nachher
	}
	if a.Nachher == "" {
		return fmt.Sprintf(sp.T(texte.KennenOhne), sp.T(wort), a.Vorher)
	}
	return sp.T(wort) + " „" + a.Nachher + "“"
}

// kennenAendern takes a change of Über, bei or the Zusatz posted from one's own contact's page; how it ended.
func kennenAendern(r *http.Request, cfg StartConfig) (said, problem string) {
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
	var as []kontaktantwort.Aenderung
	switch pf.Get("kennen") {
	case "ueber":
		if neu := oneLine(pf.Get("ueber")); neu != ct.Ueber && (neu == "" || slices.ContainsFunc(all, func(o caldav.Contact) bool { return oneLine(o.Name) == neu })) {
			as = append(as, kontaktantwort.Aenderung{Art: kontaktantwort.ArtUeber, Vorher: ct.Ueber, Nachher: neu})
		}
	case "bei":
		weg, dazu := oneLine(pf.Get("bei-weg")), oneLine(pf.Get("bei-dazu"))
		if _, nein := haushalt.GruppeKorrektur(dazu, weg); nein != "" {
			return "", sp.T(nein)
		}
		if weg != "" {
			as = append(as, kontaktantwort.Aenderung{Art: kontaktantwort.ArtGruppe, Vorher: weg})
		} else if !haushalt.InGruppe(ct, dazu) {
			as = append(as, kontaktantwort.Aenderung{Art: kontaktantwort.ArtGruppe, Nachher: dazu})
		}
	case "zusatz":
		z := strings.TrimSpace(pf.Get("zusatz"))
		if !kontaktantwort.Zusatzform(z) {
			return "", sp.T(texte.KennenZusatzForm)
		}
		if z != ct.Suffix {
			as = append(as, kontaktantwort.Aenderung{Art: kontaktantwort.ArtZusatz, Vorher: ct.Suffix, Nachher: z})
		}
	}
	if len(as) == 0 {
		return sp.T(texte.KennenSchon), ""
	}
	if _, err := cfg.Antworten.FuersTelefon(wer, ct, as); err != nil {
		log.Printf("homes: kennen: not kept: %v", err)
		return "", sp.T(texte.KennenFehler)
	}
	return fmt.Sprintf(sp.T(texte.KennenGesagt), kennenText(r, as[0])), ""
}

// MeineAufraeumenPath is „Namen aufräumen“ (owner 2026-11-29).
const MeineAufraeumenPath = MeineKontaktePath + "/aufraeumen"

// aufraeumenVorschlaege are the viewer's suggestions, each with where its „Passt“ stands (field bug
// 2026-11-30, kontaktantwort.Gesandt of its Zusatz): "" open, Angenommen waiting for the phone,
// Uebersprungen the phone could not write it. None for a contact said „So lassen“ to, one the phone
// wrote it into (Uebernommen: the mirror may lag, Spiegeln), or one with other changes waiting.
func aufraeumenVorschlaege(r *http.Request, cfg StartConfig, all []caldav.Contact) ([]kontaktantwort.Vorschlag, map[string]string) {
	wer := r.Header.Get("Remote-User")
	lassen, stand := cfg.Antworten.Gelassen(wer), map[string]string{}
	zusatz := func(a kontaktantwort.Aenderung) bool { return a.Art == kontaktantwort.ArtZusatz }
	for _, f := range cfg.Antworten.FuersHandy(wer) {
		lassen[f.UID] = lassen[f.UID] || !slices.ContainsFunc(f.Aenderungen, zusatz)
	}
	vs := kontaktantwort.Aufraeumen(all, lassen)
	vs = slices.DeleteFunc(vs, func(v kontaktantwort.Vorschlag) bool {
		stand[v.UID] = cfg.Antworten.Gesandt(wer, v.UID, zusatz)
		return stand[v.UID] == kontaktantwort.Uebernommen
	})
	return vs, stand
}

// aufraeumenLink is Meine Kontakte's way to „Namen aufräumen (n)“, the open ones; "" while nothing is to tidy.
func aufraeumenLink(r *http.Request, cfg StartConfig, all []caldav.Contact) string {
	if !cfg.pruefenAn() {
		return ""
	}
	vs, stand := aufraeumenVorschlaege(r, cfg, all)
	n := 0
	for _, v := range vs {
		if stand[v.UID] != kontaktantwort.Angenommen {
			n++
		}
	}
	if n == 0 {
		return ""
	}
	return `<p class=weiter-in><a href="` + MeineAufraeumenPath + `">` + html.EscapeString(fmt.Sprintf(texte.Von(r).T(texte.AufraeumenLink), n)) + `</a></p>`
}

// aufraeumenSeite is the review: one row each, what lands in which field (vorschau), „Passt“ and
// „So lassen“, „Alle passenden übernehmen“ on top. A row taken says so in place of its buttons until
// the phone wrote it; one the phone could not write is open again, with why.
func aufraeumenSeite(w http.ResponseWriter, r *http.Request, cfg StartConfig, all []caldav.Contact, e entschieden) {
	sp, esc := texte.Von(r), html.EscapeString
	b := kontakteHead(r, cfg, sp.T(texte.Aufraeumen), MeineKontaktePath, sp.T(texte.KontakteMeine), MeineKontaktePath, sp.T(texte.Aufraeumen))
	b.WriteString(kontakteStyle + kennenStyle + vorschauStyle + "<h1>" + esc(sp.T(texte.Aufraeumen)) + "</h1>" + gesagt(e.said, e.problem) + "<p class=k>" + esc(sp.T(texte.AufraeumenWozu)) + "</p>")
	vs, stand := aufraeumenVorschlaege(r, cfg, all)
	if len(vs) == 0 {
		b.WriteString("<p>" + esc(sp.T(texte.AufraeumenNichts)) + "</p>")
		writePage(w, http.StatusOK, b)
		return
	}
	lauf := `" data-laeuft="` + esc(sp.T(texte.KennenLaeuft)) + `">`
	b.WriteString(`<form method=post action="` + MeineAufraeumenPath + `"><button name=alle-passt value=1` + lauf + esc(sp.T(texte.AufraeumenAlle)) + `</button></form><ul class="karte aufraeumen">`)
	for _, v := range vs {
		b.WriteString(`<li><p><b>` + esc(kontaktName(v.Contact)) + `</b></p>`)
		switch stand[v.UID] {
		case kontaktantwort.Angenommen: // taken: the row folds to one line until the phone wrote it
			b.WriteString(`<p class=wartet-tel role=status>` + esc(sp.T(texte.AufraeumenWartet)) + `</p></li>`)
			continue
		case kontaktantwort.Uebersprungen:
			b.WriteString(`<p class=fehler role=status>` + esc(sp.T(texte.AufraeumenNicht)) + `</p>`)
		}
		b.WriteString(vorschau(r, aufraeumenFelder(v), listenName(v.Vorname, v.Nachname, v.Zusatz)))
		b.WriteString(`<form method=post action="` + MeineAufraeumenPath + `" class=zeile><input type=hidden name=uid value="` + esc(v.UID) +
			`"><button name=aufraeumen value=passt` + lauf + esc(sp.T(texte.AufraeumenPasst)) + `</button><button name=aufraeumen value=lassen class=zweit` + lauf + esc(sp.T(texte.AufraeumenLassen)) + `</button></form></li>`)
	}
	b.WriteString("</ul>")
	writePage(w, http.StatusOK, b)
}

// aufraeumenPost takes a row's Passt or So lassen (uid), or „Alle passenden übernehmen“; how it ended.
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
	if r.PostForm.Get("aufraeumen") == "lassen" {
		if err := cfg.Antworten.Lassen(wer, uid); err != nil {
			return "", sp.T(texte.KennenFehler)
		}
		return sp.T(texte.AufraeumenGelassen), ""
	}
	n := 0
	vs, stand := aufraeumenVorschlaege(r, cfg, all)
	for _, v := range vs {
		if (!alle && v.UID != uid) || stand[v.UID] == kontaktantwort.Angenommen { // taken already: never twice
			continue
		}
		if _, err := cfg.Antworten.FuersTelefon(wer, v.Contact, v.Aenderungen()); err != nil {
			log.Printf("homes: aufraeumen: not kept: %v", err)
			return "", sp.T(texte.KennenFehler)
		}
		n++
	}
	if n == 0 {
		return "", sp.T(texte.MeineKontakteWeg)
	}
	return fmt.Sprintf(sp.T(texte.AufraeumenGesagt), n), ""
}
