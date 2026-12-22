package pages

import (
	"cmp"
	"context"
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Kontakt is one contact's own page (haus#28), the page a contacts widget
// row opens; its two fixed links are kontakt_sprung.go's. Radicale not
// answering is one plain line (haus#33).
func Kontakt(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, was := kontaktSprungPfad(strings.TrimPrefix(r.URL.Path, cards.ContactPages))
		e, ok := kontaktPost(w, r, cfg, was != "")
		if !ok {
			return
		}
		if cfg.Contacts == nil {
			notSetContacts.write(w, r, cfg, "Kontakte")
			return
		}
		var all []caldav.Contact
		var err error
		if uid != "" {
			fetch(r, func(ctx context.Context) { all, _, err = cfg.Contacts.Contacts(ctx) })
		}
		if err != nil {
			protokoll.Printf("homes: kontakt page: %q: %v", uid, err)
			missing{http.StatusOK, saysNoContacts, "Kontakt", KontaktePath, "Kontakte"}.write(w, r, cfg)
			return
		}
		for _, ct := range all {
			if uid == "" || ct.UID != uid {
				continue
			}
			if was != "" {
				kontaktSprung(w, r, cfg, ct, kontaktName(ct), was)
				return
			}
			kontaktSeite(w, r, cfg, ct, kontaktantwort.Haushalt, KontaktePath, kontaktSpruenge(cfg, ct), kontaktGruppen(r, ct, haushalt.AlleGruppen(all)), e)
			return
		}
		kontaktWeg(w, r, cfg, e, kontaktantwort.Haushalt, uid, "Diesen Kontakt gibt es nicht.")
	}
}

// kontaktWeg is a contact not (or no longer) in its book: one sentence,
// or, while an answer waits about it, its name and the answer.
func kontaktWeg(w http.ResponseWriter, r *http.Request, cfg StartConfig, e entschieden, buch, uid, say string) {
	f, da := offenFuer(r, cfg).antworten[buch+"/"+uid]
	if e.antwort != nil {
		f, da = *e.antwort, true
	}
	if !da || uid == "" {
		missing{http.StatusNotFound, say, "Kontakt", KontaktePath, "Kontakte"}.write(w, r, cfg)
		return
	}
	kontaktSeite(w, r, cfg, caldav.Contact{UID: uid, Name: f.Name()}, buch, "", "", "", e)
}

// spitzZeile is a contact's nicknames and gamer tags under its name, as chips (owner 2026-11-29); "" none.
func spitzZeile(r *http.Request, ct caldav.Contact) string {
	var b strings.Builder
	for _, n := range ct.Nicknames {
		b.WriteString(`<li class=chip>` + html.EscapeString(trimRunes(oneLine(n), 60)) + `</li>`)
	}
	for _, p := range ct.Profile {
		b.WriteString(`<li class=chip>` + html.EscapeString(trimRunes(oneLine(kontaktantwort.Profil(p).Text()), 100)) + `</li>`)
	}
	if b.Len() == 0 {
		return ""
	}
	return `<ul class=spitz aria-label="` + html.EscapeString(texte.Von(r).T(texte.KontaktSpitznamen)) + `">` + b.String() + `</ul>`
}

// kontaktTitel is a contact's name as its page's heading says it (Namen-Entwurf 2026-11-30): as the
// phone shows it, never split, the owner's Zusatz apart (namen.Name.Text); else its company.
func kontaktTitel(ct caldav.Contact) string {
	return cmp.Or(trimRunes(oneLine(kontaktantwort.TeileVon(ct).Text()), 120), trimRunes(oneLine(ct.Name), 120), trimRunes(oneLine(ct.Org), 120), "(ohne Namen)")
}

// kontaktName is a contact's name as a list reads it: its heading, the Zusatz after it (owner
// 2026-11-29): „Thomas Müller (Kita)“.
func kontaktName(ct caldav.Contact) string {
	n := kontaktTitel(ct)
	if z := trimRunes(oneLine(ct.Suffix), 40); z != "" && !strings.Contains(n, z) {
		n += " (" + z + ")"
	}
	return n
}

// kontaktPfad is the page of the contact uid of buch.
func kontaktPfad(buch, uid string) string {
	if buch == kontaktantwort.Privat {
		return MeineKontaktePath + "/" + url.PathEscape(uid)
	}
	return cards.ContactPage(uid)
}

// kontaktSeite is a contact of buch: its links and „Daten prüfen lassen“ at the
// top, what waits about it (kontaktOffen), its fields and gruppenTeil (kontaktGruppen); seg its list
// ("" a contact no longer in its book). What it lacks comes first (fehltKarte), its button instead.
func kontaktSeite(w http.ResponseWriter, r *http.Request, cfg StartConfig, ct caldav.Contact, buch, seg, spruenge, gruppenTeil string, e entschieden) {
	name := kontaktTitel(ct)
	weg := []string{name}
	if buch == kontaktantwort.Privat {
		weg = []string{texte.Von(r).T(texte.KontakteMeine), MeineKontaktePath, name}
	}
	b := kontakteHead(r, cfg, name, seg, weg...)
	knopf, karte := pruefenKnopf(r, cfg, buch, ct.UID, name, false), ""
	if seg != "" { // a contact still in its book: what it lacks at the top, the one way to ask (owner 2026-11-28)
		if karte = fehltKarte(r, cfg, buch, ct); karte != "" {
			knopf = ""
		}
	}
	stand := ""
	if buch == kontaktantwort.Privat && seg != "" { // how fresh the phone's card is, asked for while its app is online (owner 2026-12-01)
		stand = kartenZeile(r, cfg, ct.UID)
	}
	b.WriteString(kontakteStyle + fehltStyle + "<h1>" + html.EscapeString(name) + "</h1>" + stand + spitzZeile(r, ct) + karte + "<div class=oben>" + spruenge + knopf + "</div>")
	c := cards.Card{Title: "Kontakt"}
	if org := trimRunes(oneLine(ct.Org), 120); org != "" && org != name {
		c.Add(org, "")
	}
	for _, p := range ct.Phones {
		if p = oneLine(p); p != "" {
			c.AddLink(p, "Telefon", telHref(p))
		}
	}
	for _, m := range ct.Emails {
		if m = oneLine(m); m != "" {
			c.AddLink(m, "E-Mail", mailHref(m))
		}
	}
	if ct.Birthday != "" {
		c.Add(haushalt.BirthdayText(ct.Birthday), "Geburtstag")
	}
	for _, a := range ct.Addresses {
		if a = trimRunes(oneLine(a), 200); a != "" {
			c.Add(a, "Adresse")
		}
	}
	if r.URL.Query().Has("weiter") { // from the task „Personen in Immich prüfen“: on to the next contact
		b.WriteString(`<p class=weiter><a href="` + DieselbePath + `">` + wort(texte.DieselbeWeiter) + `</a></p>`)
	}
	if buch == kontaktantwort.Privat && seg != "" { // a name the phone did not write: both, one tap (Namen-Entwurf 2026-11-30)
		b.WriteString(namensKonflikte(r, cfg, ct, r.URL.RequestURI()))
	}
	kontaktOffen(b, r, cfg, buch, ct.UID, name, r.URL.RequestURI(), e) // what waits first, the card after
	b.WriteString(c.HTML() + gruppenTeil + netzImArchiv(r, cfg) + netzBeziehungen(r, cfg, buch, ct.UID) + familieLink(r, cfg, buch, ct.UID))
	writePage(w, http.StatusOK, b)
}
