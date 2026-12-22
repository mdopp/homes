package pages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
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
		for i, a := range f.Aenderungen {
			if a.Stand == kontaktantwort.Angenommen && !f.Gehalten(i) {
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
	if v, n := a.VorherTeile, a.NachherTeile; a.Art == kontaktantwort.ArtName && v != nil && n != nil && v.Suffix != n.Suffix && v.Text() == n.Text() {
		a = kontaktantwort.Aenderung{Art: kontaktantwort.ArtZusatz, Vorher: v.Suffix, Nachher: n.Suffix} // the Zusatz, the name's suffix (Namen-Entwurf 2026-11-30)
	}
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
		if z != ct.Suffix { // the name's suffix: one change of the name 1:1 (Namen-Entwurf 2026-11-30)
			as = append(as, kontaktantwort.ZusatzAenderung(ct, z))
		}
	}
	if len(as) == 0 {
		return sp.T(texte.KennenSchon), ""
	}
	if _, err := cfg.Antworten.FuersTelefon(wer, ct, as); errors.Is(err, kontaktantwort.ErrNamen) { // Schutz 2026-11-30
		n, _ := kontaktantwort.Ziel(kontaktantwort.TeileVon(ct), as)
		return kontaktantwort.NamenPause(sp, n), ""
	} else if err != nil {
		protokoll.Printf("homes: kennen: not kept: %v", err)
		return "", sp.T(texte.KennenFehler)
	}
	return fmt.Sprintf(sp.T(texte.KennenGesagt), kennenText(r, as[0])), ""
}
