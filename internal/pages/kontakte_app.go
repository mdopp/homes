package pages

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Kontakte as the app's own screen (owner 2026-12-26: the people in the
// middle): the household's, one's own Handy-Kontakte, an admin's guests,
// each with everything its page there shows, so that it opens at once.
type (
	koAntwort struct {
		Teile []koTeil `json:"teile"`
	}
	koTeil struct {
		Titel    string      `json:"titel"`
		Kontakte []koKontakt `json:"kontakte"`
		Hinweis  string      `json:"hinweis,omitempty"` // why there is nobody
		Fragen   bool        `json:"fragen,omitempty"`  // this person may have them checked („Daten prüfen lassen“)
		Gaeste   bool        `json:"gaeste,omitempty"`  // who visits: their buttons are on „Einladen“
	}
	koKontakt struct {
		UID    string    `json:"uid,omitempty"`
		Name   string    `json:"name"`
		Text   string    `json:"text,omitempty"` // the quieter second line
		Seite  string    `json:"seite,omitempty"`
		Zeilen []koZeile `json:"zeilen,omitempty"`
	}
	// koZeile is one thing known: art telefon, mail and adresse are tapped.
	koZeile struct {
		Art  string `json:"art,omitempty"`
		Wert string `json:"wert"`
		Text string `json:"text"`
	}
)

// KontakteApp answers GET /napi/kontakte for the device's person: their own
// Handy-Kontakte only, the guests only an admin.
func KontakteApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		r = alsPerson(r, cfg, person)
		sp := texte.Von(r)
		var haus, eigen []caldav.Contact
		var hErr, eErr error
		meine := meineDa(r, cfg)
		fetch(r, func(ctx context.Context) { haus, _, hErr = cfg.Contacts.Contacts(ctx) }, func(ctx context.Context) {
			if meine {
				eigen, eErr = meineKontakte(ctx, cfg, person)
			}
		})
		if err := cmp.Or(hErr, eErr); err != nil {
			protokoll.Printf("homes: kontakte app: %v", err)
			fdSagen(w, http.StatusServiceUnavailable, map[string]string{"fehler": saysNoContacts})
			return
		}
		out := koAntwort{Teile: []koTeil{koBuch(r, cfg, sp.T(texte.KontakteHaushalt), sp.T(texte.KontakteLeer), kontaktantwort.Haushalt, haus)}}
		if meine {
			out.Teile = append(out.Teile, koBuch(r, cfg, sp.T(texte.KontakteMeine), sp.T(texte.MeineKontakteLeer), kontaktantwort.Privat, eigen))
		}
		if cfg.Gaeste != nil && isAdmin(r) {
			out.Teile = append(out.Teile, koGaeste(sp, cfg))
		}
		fdSagen(w, http.StatusOK, out)
	}
}

// koBuch is one book's people, by name as the family reads it.
func koBuch(r *http.Request, cfg StartConfig, titel, leer, buch string, all []caldav.Contact) koTeil {
	t := koTeil{Titel: titel, Kontakte: []koKontakt{}, Fragen: pruefenDarf(r, cfg, buch, "-")}
	for _, ct := range all {
		t.Kontakte = append(t.Kontakte, koKarte(ct, buch))
	}
	slices.SortStableFunc(t.Kontakte, func(a, b koKontakt) int { return cmp.Compare(namen.Plain(a.Name), namen.Plain(b.Name)) })
	if len(all) == 0 {
		t.Hinweis = leer
	}
	return t
}

var koArten = map[string]string{"mobil": "Mobil", "privat": "Privat", "geschaeftlich": "Geschäftlich"}

// koKarte is one contact with all its page says of them.
func koKarte(ct caldav.Contact, buch string) koKontakt {
	k := koKontakt{UID: strings.TrimSpace(ct.UID), Name: kontaktName(ct)}
	if k.UID != "" {
		k.Seite = kontaktPfad(buch, k.UID)
	}
	dazu := func(art, wert, text string) {
		if wert = trimRunes(oneLine(wert), 200); wert != "" {
			k.Zeilen = append(k.Zeilen, koZeile{art, wert, text})
		}
	}
	art := func(arten []string, i int, sonst string) string {
		if i < len(arten) {
			return cmp.Or(koArten[arten[i]], sonst)
		}
		return sonst
	}
	for i, p := range ct.Phones {
		dazu("telefon", p, art(ct.PhoneKinds, i, "Telefon"))
	}
	for i, m := range ct.Emails {
		dazu("mail", m, art(ct.EmailKinds, i, "E-Mail"))
	}
	for _, a := range ct.Addresses {
		dazu("adresse", a, "Adresse")
	}
	if ct.Birthday != "" {
		dazu("", haushalt.BirthdayText(ct.Birthday), "Geburtstag")
	}
	for _, n := range ct.Nicknames {
		dazu("", n, "Spitzname")
	}
	for _, p := range ct.Profile {
		dazu("", kontaktantwort.Profil(p).Text(), "Profil")
	}
	if org := trimRunes(oneLine(ct.Org), 120); org != "" && org != k.Name {
		k.Text = org
		dazu("", org, "Firma")
	}
	return k
}

// koGaeste are the people of the open invitations; one nobody opened yet by its name.
func koGaeste(sp texte.Sprache, cfg StartConfig) koTeil {
	t := koTeil{Titel: sp.T("gaeste.titel"), Kontakte: []koKontakt{}, Gaeste: true}
	alle, err := cfg.Gaeste.Alle()
	if err != nil {
		protokoll.Printf("homes: kontakte app: guests: %v", err)
		t.Hinweis = sp.T("gaeste.liste-weg")
		return t
	}
	now, loc := cfg.clock()
	dazu := func(row cards.Row) { t.Kontakte = append(t.Kontakte, koKontakt{Name: row.Text, Text: row.Detail}) }
	for _, e := range alle {
		if !e.Gilt(now) {
			continue
		}
		if len(e.Leute) == 0 {
			dazu(gaesteEinladung(sp, e, now, loc))
		}
		for _, p := range e.Leute {
			if p.Raus.IsZero() {
				dazu(gaestePerson(sp, e, p, true, loc))
			}
		}
	}
	return t
}
