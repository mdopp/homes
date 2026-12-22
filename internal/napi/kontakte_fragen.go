package napi

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Kontakte fragen (owner 2026-11-28): a contact shared to the app from
// the phone's contacts (Android's share sheet, a vCard, or the app's own
// contact picker) is asked for its own data like „Anna selbst fragen“ on
// its page: the app sends what the vCard says, Homes finds the card (a
// number first, then an e-mail, then the name) — in the device person's
// own Handy-Kontakte first (owner field test 2026-11-29: a person's
// contacts are their own, homes#402), then, for an admin (as on the
// page), in the household's book — makes the link and answers the message
// to send with it, what the card lacks, and the mobile number and e-mail
// to send it to. A contact no book has is asked all the same, with what
// the phone knows shown on the form (kontaktantwort.Vorgefuellt): its
// answer arrives as a new person's, for the person's own Handy-Kontakte.
// Admins as einrichten.Admins last saw them.
//
//	POST /napi/kontakte/fragen {"name","telefon":[…],"mail":[…],"uid"?}
//	  → {"ok":true,"wo":"eigen"|"haushalt"|"neu","kontakt","vorname","link","text","fehlt":[…],"telefon","mail","gueltig_bis"}
//	  409 {"ok":false,"error","kandidaten":[{"kontakt","uid"}]} · 404 {"ok":false,"error"} (a uid gone)
//
// Kontaktdaten eintragen lassen (owner 2026-11-28): a link for a person
// one has no card of, the same public form empty, 7 days, once; the answer
// is the person's who made the link, for their own Handy-Kontakte, and is
// reviewed on the page (kontaktantwort.Einladen): any paired person's.
//
//	POST /napi/kontakte/einladen (no body) → {"ok":true,"link","text","gueltig_bis"}

type fragen struct {
	dav    *caldav.Client // the household's address book (Haushalt.Contacts); nil: no route
	store  *kontaktantwort.Store
	basis  string // the public page's address (HOMES_KONTAKT_URL); "": 503
	land   string // the house's calling code
	whoami func(string) (string, bool)
	admin  func(person string) bool
}

func (f *fragen) routes(gs gruppen) {
	if f.dav == nil { // kontakte off: no released app reads it
		return
	}
	gs.add("kontakte", "POST /napi/kontakte/fragen", f.post)
	gs.add("kontakte", "POST /napi/kontakte/einladen", f.einladen)
}

// fragenAn is what the app sends: the shared vCard's name, numbers and e-mail addresses; uid the
// card picked after a 409.
type fragenAn struct {
	Name    string   `json:"name"`
	Telefon []string `json:"telefon"`
	Mail    []string `json:"mail"`
	UID     string   `json:"uid"`
}

// Where /napi/kontakte/fragen found the contact (its "wo").
const (
	woEigen    = "eigen"    // the device person's own Handy-Kontakte
	woHaushalt = "haushalt" // the household's book
	woNeu      = "neu"      // no book: what the phone knew, on a new person's form
)

// darf is the device's person when they may ask (the public page there); false: the refusal is written.
func (f *fragen) darf(w http.ResponseWriter, r *http.Request, sp texte.Sprache) (string, bool) {
	w.Header().Set("Cache-Control", "no-store")
	person := personOf(r, f.whoami)
	switch {
	case !validPerson(person):
		refuse(w, http.StatusForbidden, saysNoPerson)
	case f.store == nil || f.basis == "":
		refuse(w, http.StatusServiceUnavailable, sp.T(texte.FehltAus))
	default:
		return person, true
	}
	return "", false
}

// einladen makes a new person's link and answers it with the message the share sheet gets.
func (f *fragen) einladen(w http.ResponseWriter, r *http.Request) {
	sp := texte.Von(r)
	person, ok := f.darf(w, r, sp)
	if !ok {
		return
	}
	link, frage, err := f.store.Einladen(person, "", f.basis)
	if err != nil {
		protokoll.Printf("homes: kontakt einladen: the link not made: %v", err)
		refuse(w, http.StatusServiceUnavailable, sp.T(texte.PruefenNicht))
		return
	}
	protokoll.Printf("homes: kontakt einladen: link %s made from the app", protokoll.Wort(frage.ID))
	answer(w, http.StatusOK, map[string]any{"ok": true, "link": link, "text": fmt.Sprintf(sp.T(texte.EinladenText), link), "gueltig_bis": frage.Bis.UTC().Format(time.RFC3339)})
}

func (f *fragen) post(w http.ResponseWriter, r *http.Request) {
	sp := texte.Von(r)
	person, ok := f.darf(w, r, sp)
	if !ok {
		return
	}
	var in fragenAn
	switch {
	case json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in) != nil:
		refuse(w, http.StatusBadRequest, saysUnreadable)
	case in.Name == "" && len(in.Telefon) == 0 && len(in.Mail) == 0 && in.UID == "":
		refuse(w, http.StatusBadRequest, sp.T(texte.FehltOhneAngaben))
	default:
		in.Telefon, in.Mail = in.Telefon[:min(len(in.Telefon), kontaktantwort.GrenzeJeArt)], in.Mail[:min(len(in.Mail), kontaktantwort.GrenzeJeArt)]
		if ct, wo, ok := f.kontakt(w, r, sp, person, in); ok {
			f.link(w, sp, person, ct, wo, cmp.Or(in.Name, at(in.Telefon), at(in.Mail)))
		}
	}
}

// kontakt is the card the app means (in.UID, else kontaktantwort.Finden) and where it is: of the
// person's own Handy-Kontakte first, then, for an admin, of the household's book; in none, the card
// made of what the app sent (woNeu). false: the refusal is written.
func (f *fragen) kontakt(w http.ResponseWriter, r *http.Request, sp texte.Sprache, person string, in fragenAn) (caldav.Contact, string, bool) {
	name := cmp.Or(in.Name, at(in.Telefon), at(in.Mail))
	wos := []string{woEigen}
	if f.admin != nil && f.admin(person) {
		wos = append(wos, woHaushalt)
	}
	for _, wo := range wos {
		all, err := f.karten(r, person, wo)
		if err != nil {
			protokoll.Printf("homes: kontakte fragen: the %s book not read: %v", protokoll.Wort(wo), err)
			refuse(w, http.StatusBadGateway, sp.T(texte.FehltNichtLesbar))
			return caldav.Contact{}, "", false
		}
		hits := kontaktantwort.Finden(all, in.Name, in.Telefon, in.Mail, f.land)
		if in.UID != "" {
			hits = nil
			if i := slices.IndexFunc(all, func(ct caldav.Contact) bool { return ct.UID == in.UID }); i >= 0 {
				hits = all[i : i+1]
			}
		}
		switch {
		case len(hits) == 1:
			return hits[0], wo, true
		case len(hits) > 1:
			ks := []map[string]string{}
			for _, ct := range hits {
				ks = append(ks, map[string]string{"kontakt": cmp.Or(ct.Name, ct.Org), "uid": ct.UID})
			}
			satz := map[string]texte.ID{woEigen: texte.FehltMehrdeutigEigen, woHaushalt: texte.FehltMehrdeutig}[wo]
			answer(w, http.StatusConflict, map[string]any{"ok": false, "error": fmt.Sprintf(sp.T(satz), name), "kandidaten": ks})
			return caldav.Contact{}, "", false
		}
	}
	if in.UID != "" {
		refuse(w, http.StatusNotFound, sp.T(texte.FehltUIDWeg))
		return caldav.Contact{}, "", false
	}
	return kontaktantwort.Karte(r.Context(), in.Name, in.Telefon, in.Mail, f.land), woNeu, true
}

// karten are the cards of wo: the person's own (kontaktantwort.Eigene, none without that book), or
// the household's.
func (f *fragen) karten(r *http.Request, person, wo string) ([]caldav.Contact, error) {
	if wo == woEigen {
		return kontaktantwort.Eigene(r.Context(), f.dav, person)
	}
	all, _, err := f.dav.Contacts(r.Context())
	return all, err
}

// link makes the link for ct of wo (name what the app called it) and answers it with the message
// the share sheet gets: a card's as on its page, one no book has as a new person's with ct shown.
func (f *fragen) link(w http.ResponseWriter, sp texte.Sprache, person string, ct caldav.Contact, wo, name string) {
	var (
		link  string
		frage kontaktantwort.Frage
		err   error
	)
	switch wo {
	case woNeu:
		link, frage, err = f.store.Vorgefuellt(person, "", f.basis, kontaktantwort.FelderVon(ct))
	default:
		link, frage, err = f.store.Link(person, "", map[string]string{woEigen: kontaktantwort.Privat, woHaushalt: kontaktantwort.Haushalt}[wo], ct, f.basis)
	}
	if err != nil {
		protokoll.Printf("homes: kontakte fragen: the link not made: %v", err)
		refuse(w, http.StatusServiceUnavailable, sp.T(texte.PruefenNicht))
		return
	}
	protokoll.Printf("homes: kontakte fragen: link %s made from the app (%s)", protokoll.Wort(frage.ID), protokoll.Wort(wo))
	vorname := cmp.Or(frage.Vorher.Vorname, frage.Name(), ct.Name)
	text := fmt.Sprintf(sp.T(texte.PruefenText), vorname, link)
	switch {
	case wo == woNeu && frage.Vorher.Vorname != "":
		vorname, text = frage.Vorher.Vorname, fmt.Sprintf(sp.T(texte.FehltVorText), frage.Vorher.Vorname, link)
	case wo == woNeu: // no first name to greet: a new person's message
		vorname, text = cmp.Or(frage.Name(), name), fmt.Sprintf(sp.T(texte.EinladenText), link)
	}
	probe := ct // a card without a name is no firm here: what it lacks is still said
	probe.Name = cmp.Or(ct.Name, ct.Org, name)
	answer(w, http.StatusOK, map[string]any{"ok": true, "wo": wo, "kontakt": cmp.Or(ct.Name, ct.Org, name), "vorname": vorname, "link": link, "text": text,
		"fehlt": kontaktantwort.FehltWorte(sp, kontaktantwort.Fehlt(probe, f.land)), "telefon": kontaktantwort.Mobil(ct, f.land), "mail": kontaktantwort.ErsteMail(ct),
		"gueltig_bis": frage.Bis.UTC().Format(time.RFC3339)})
}

// at is vs' first, "" none.
func at(vs []string) string {
	if len(vs) == 0 {
		return ""
	}
	return vs[0]
}
