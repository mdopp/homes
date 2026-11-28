package napi

import (
	"cmp"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/teilen"
	"github.com/mdopp/homes/internal/texte"
)

// Kontakt austauschen (owner 2026-11-28): two phones touch or one shows a
// QR code; the app starts a session, hands its link to the other phone,
// asks „Was teilen?“ and sets what the public page (pages.Teilen) shows,
// which follows live. Any paired person; a session is its person's alone
// (another's answers 404, as one that never was). Held in memory
// (internal/teilen): a restart ends every session.
//
// What the guest sends back („Und du?“, eintragen) belongs to the sharer
// (owner 2026-11-28: „Warum ins Haushalt-Telefonbuch und nicht meins?“):
// it waits as an answer of their own Handy-Kontakte (kontaktantwort.Einladen),
// the app shows it the moment it arrives (eingang, with the sharer's own
// card it may be), and „In meine Kontakte“ decides it in one tap
// (uebernehmen): the app then writes it into the phone's contact itself and
// says so (/napi/kontakte/korrekturen/{id}). Nothing reaches an address
// book without that tap; „Später“ leaves it on Deine Aufgaben.
//
//	POST   /napi/teilen {"vorname"?} → 201 {"ok":true,"id","link","gueltig_bis"}
//	PUT    /napi/teilen/{id} {"vorname","karte":{…}|null,"wlan":{…}|null,"eintragen"} → {"ok":true}
//	GET    /napi/teilen/{id} → {"ok":true,"geoeffnet","eingetragen","gueltig_bis","eingang"?:{"id","name","initialen",
//	         "felder":[{"art","wert"}],"kandidat"?:{"uid","name","gruende"},"stand":"offen"|"wartet"|"fertig"|"verworfen"}}
//	POST   /napi/teilen/{id}/uebernehmen {"ziel":"<kandidat uid>"|""} → {"ok":true,"name","korrektur"?:{as /napi/kontakte/korrekturen}}
//	DELETE /napi/teilen/{id} → {"ok":true}
//
// docs/REFERENCE.md has the fields and every refusal.

type teilenAPI struct {
	store     *teilen.Store
	antworten *kontaktantwort.Store // the form of Kontaktdaten eintragen lassen; nil: eintragen 503
	dav       *caldav.Client        // the sharer's own cards (Haushalt.Contacts, as homes); nil: no kandidat, a ziel 503
	basis     string                // the public page's address (HOMES_KONTAKT_URL); "": 503
	land      string                // the house's calling code
	whoami    func(string) (string, bool)
}

func (t *teilenAPI) routes(gs gruppen) {
	if t.store == nil {
		return
	}
	gs.add("kontakte", "POST /napi/teilen", t.neu)
	gs.add("kontakte", "PUT /napi/teilen/{id}", t.setzen)
	gs.add("kontakte", "GET /napi/teilen/{id}", t.stand)
	gs.add("kontakte", "POST /napi/teilen/{id}/uebernehmen", t.uebernehmen)
	gs.add("kontakte", "DELETE /napi/teilen/{id}", t.beenden)
}

// person is the device's person; false: the refusal is written.
func (t *teilenAPI) person(w http.ResponseWriter, r *http.Request) (string, bool) {
	w.Header().Set("Cache-Control", "no-store")
	person := personOf(r, t.whoami)
	switch {
	case !validPerson(person):
		refuse(w, http.StatusForbidden, saysNoPerson)
	case t.basis == "":
		refuse(w, http.StatusServiceUnavailable, texte.Von(r).T(texte.TeilenAus))
	default:
		return person, true
	}
	return "", false
}

// teilenNein answers a store's refusal in words.
func teilenNein(w http.ResponseWriter, r *http.Request, err error) {
	sp := texte.Von(r)
	switch {
	case errors.Is(err, teilen.ErrWeg):
		refuse(w, http.StatusNotFound, sp.T(texte.TeilenWeg))
	case errors.Is(err, teilen.ErrVorbei):
		refuse(w, http.StatusGone, sp.T(texte.TeilenVorbei))
	case errors.Is(err, teilen.ErrFeld):
		refuse(w, http.StatusBadRequest, sp.T(texte.TeilenFeld))
	case errors.Is(err, teilen.ErrZuViele):
		refuse(w, http.StatusTooManyRequests, sp.T(texte.TeilenZuViele))
	case errors.Is(err, teilen.ErrZuOft):
		w.Header().Set("Retry-After", "600")
		refuse(w, http.StatusTooManyRequests, sp.T(texte.TeilenZuOft))
	default:
		log.Printf("homes: teilen: %v", err)
		refuse(w, http.StatusServiceUnavailable, sp.T(texte.TeilenAus))
	}
}

// vornameVon is the first name a session starts with: the app's, else the login's first part, capitalized.
func vornameVon(an, person string) string {
	if v := strings.TrimSpace(an); v != "" && utf8.RuneCountInString(v) <= 60 {
		return v
	}
	p, _, _ := strings.Cut(person, "@")
	p, _, _ = strings.Cut(p, ".")
	r, n := utf8.DecodeRuneInString(p)
	return string(unicode.ToUpper(r)) + p[n:]
}

func (t *teilenAPI) neu(w http.ResponseWriter, r *http.Request) {
	person, ok := t.person(w, r)
	if !ok {
		return
	}
	var in struct {
		Vorname string `json:"vorname"`
	}
	json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in) // no body: the login's name
	id, token, bis, err := t.store.Neu(person, vornameVon(in.Vorname, person))
	if err != nil {
		teilenNein(w, r, err)
		return
	}
	log.Printf("homes: teilen %s: started", id)
	answer(w, http.StatusCreated, map[string]any{"ok": true, "id": id, "link": strings.TrimRight(t.basis, "/") + "/t/" + token, "gueltig_bis": bis.UTC().Format(time.RFC3339)})
}

// teilenAn is what the app sends: exactly the released fields.
type teilenAn struct {
	Vorname   string        `json:"vorname"`
	Karte     *teilen.Karte `json:"karte"`
	WLAN      *teilen.WLAN  `json:"wlan"`
	Eintragen bool          `json:"eintragen"`
}

func (t *teilenAPI) setzen(w http.ResponseWriter, r *http.Request) {
	person, ok := t.person(w, r)
	if !ok {
		return
	}
	sp, id := texte.Von(r), r.PathValue("id")
	var in teilenAn
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&in) != nil { // never logged: it holds the password
		refuse(w, http.StatusBadRequest, saysUnreadable)
		return
	}
	if in.Karte != nil && *in.Karte == (teilen.Karte{}) {
		in.Karte = nil
	}
	st, err := t.store.Stand(id, person)
	if err != nil {
		teilenNein(w, r, err)
		return
	}
	var e teilen.Einladung
	if in.Eintragen && st.Einladung.Token == "" { // the guest's answer, for the sharer's own book: any person's
		if t.antworten == nil {
			refuse(w, http.StatusServiceUnavailable, sp.T(texte.FehltAus))
			return
		}
		link, f, err := t.antworten.Einladen(person, cmp.Or(strings.TrimSpace(in.Vorname), st.Vorname), t.basis)
		if err != nil {
			log.Printf("homes: teilen %s: the form's link not made: %v", id, err)
			refuse(w, http.StatusServiceUnavailable, sp.T(texte.PruefenNicht))
			return
		}
		e = teilen.Einladung{Token: link[strings.LastIndex(link, "/")+1:], ID: f.ID}
	}
	if utf8.RuneCountInString(in.Vorname) > 60 { // the name kept
		in.Vorname = ""
	}
	if err := t.store.Setzen(id, person, strings.TrimSpace(in.Vorname), teilen.Freigabe{Karte: in.Karte, WLAN: in.WLAN, Eintragen: in.Eintragen}, e); err != nil {
		teilenNein(w, r, err)
		return
	}
	log.Printf("homes: teilen %s: released karte=%v wlan=%v eintragen=%v", id, in.Karte != nil, in.WLAN != nil, in.Eintragen)
	answer(w, http.StatusOK, map[string]any{"ok": true})
}

func (t *teilenAPI) stand(w http.ResponseWriter, r *http.Request) {
	person, ok := t.person(w, r)
	if !ok {
		return
	}
	st, err := t.store.Stand(r.PathValue("id"), person)
	if err != nil {
		teilenNein(w, r, err)
		return
	}
	out := map[string]any{"ok": true, "geoeffnet": st.Geoeffnet, "eingetragen": false, "gueltig_bis": st.Bis.UTC().Format(time.RFC3339)}
	if f, da := t.antwort(st, person); da {
		out["eingetragen"], out["eingang"] = true, t.eingang(r, person, f)
	}
	answer(w, http.StatusOK, out)
}

// antwort is the guest's answer to the session st, once it was sent.
func (t *teilenAPI) antwort(st teilen.Ansicht, person string) (kontaktantwort.Frage, bool) {
	if st.Einladung.ID == "" || t.antworten == nil {
		return kontaktantwort.Frage{}, false
	}
	f, err := t.antworten.Eine(st.Einladung.ID, person)
	return f, err == nil && f.Beantwortet != nil
}

// teilenFeld is one value of the guest's answer as the arrival card shows it: its kind and one line.
type teilenFeld struct {
	Art  string `json:"art"`
	Wert string `json:"wert"`
}

// teilenKandidat is the sharer's own card the answer may be: „Gehört zu <name>?“.
type teilenKandidat struct {
	UID     string   `json:"uid"`
	Name    string   `json:"name"`
	Gruende []string `json:"gruende"`
}

// teilenEingang is the guest's answer as the app's arrival card shows it.
type teilenEingang struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Initialen string          `json:"initialen"`
	Felder    []teilenFeld    `json:"felder"`
	Kandidat  *teilenKandidat `json:"kandidat,omitempty"`
	Stand     string          `json:"stand"`
}

// eingang is f for the arrival card: its values, the best of the sharer's own cards it may be
// while it is open (none when they cannot be read), and what became of it.
func (t *teilenAPI) eingang(r *http.Request, person string, f kontaktantwort.Frage) teilenEingang {
	n := f.Eingetragen()
	e := teilenEingang{ID: f.ID, Name: f.Name(), Initialen: initialen(n.Vorname, n.Nachname), Felder: []teilenFeld{}, Stand: eingangStand(f)}
	add := func(art, wert string) {
		if wert = strings.TrimSpace(wert); wert != "" {
			e.Felder = append(e.Felder, teilenFeld{art, wert})
		}
	}
	for _, x := range n.Telefone {
		add("telefon", x.Nummer)
	}
	for _, x := range n.Mails {
		add("mail", x.Adresse)
	}
	for _, x := range n.Adressen {
		add("adresse", x.Zeile())
	}
	add("geburtstag", map[bool]string{true: haushalt.BirthdayText(n.Geburtstag)}[n.Geburtstag != ""])
	add("firma", n.Firma)
	add("position", n.Position)
	if f.ZuPruefen() && t.dav != nil {
		all, err := kontaktantwort.Eigene(r.Context(), t.dav, person)
		if err != nil {
			log.Printf("homes: teilen: the own cards to match not read: %v", err)
		}
		if ks := kontaktantwort.Kandidaten(all, f, t.land); len(ks) > 0 {
			e.Kandidat = &teilenKandidat{UID: ks[0].UID, Name: cmp.Or(ks[0].Name, ks[0].Org), Gruende: ks[0].Gruende}
		}
	}
	return e
}

// eingangStand is what became of the answer: offen (not decided), wartet (taken, for the phone),
// fertig (the phone wrote it, or nothing was new) or verworfen.
func eingangStand(f kontaktantwort.Frage) string {
	switch {
	case f.ZuPruefen():
		return "offen"
	case f.WartetAufsHandy():
		return "wartet"
	case f.Handy != nil || !slices.ContainsFunc(f.Aenderungen, func(a kontaktantwort.Aenderung) bool { return a.Stand == kontaktantwort.Abgelehnt }):
		return "fertig"
	}
	return "verworfen"
}

// initialen are the avatar's letters: the first of the first and of the last name, upper case.
func initialen(vor, nach string) string {
	var out []rune
	for _, w := range []string{vor, nach} {
		for _, c := range strings.TrimSpace(w) {
			if unicode.IsLetter(c) || unicode.IsDigit(c) {
				out = append(out, unicode.ToUpper(c))
				break
			}
		}
	}
	return string(out)
}

// uebernehmen is „In meine Kontakte“ on the arrival card: the guest's answer decided for the
// sharer's phone in one tap — into their own card ziel, or "" as a new contact — and what the
// phone is to write now (korrektur; none when nothing is new). Taken already and still waiting for
// the phone: the same again. Allowed after the session's end: the answer outlives it.
func (t *teilenAPI) uebernehmen(w http.ResponseWriter, r *http.Request) {
	person, ok := t.person(w, r)
	if !ok {
		return
	}
	sp, id := texte.Von(r), r.PathValue("id")
	var in struct {
		Ziel string `json:"ziel"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in) != nil {
		refuse(w, http.StatusBadRequest, saysUnreadable)
		return
	}
	st, err := t.store.Stand(id, person)
	if err != nil && !errors.Is(err, teilen.ErrVorbei) {
		teilenNein(w, r, err)
		return
	}
	f, da := t.antwort(st, person)
	switch {
	case !da:
		refuse(w, http.StatusBadRequest, sp.T(texte.TeilenNichtsDa))
		return
	case f.WartetAufsHandy():
		answer(w, http.StatusOK, map[string]any{"ok": true, "name": f.Name(), "korrektur": korrekturVon(f)})
		return
	case !f.ZuPruefen():
		refuse(w, http.StatusConflict, sp.T(texte.TeilenSchon))
		return
	}
	ct, ok := t.ziel(w, r, person, in.Ziel)
	if !ok {
		return
	}
	done, err := t.antworten.InsHandy(f, ct, true, nil)
	switch {
	case errors.Is(err, kontaktantwort.ErrWeg):
		refuse(w, http.StatusConflict, sp.T(texte.TeilenSchon))
		return
	case err != nil:
		log.Printf("homes: teilen %s: the answer not decided: %v", id, err)
		refuse(w, http.StatusServiceUnavailable, sp.T(texte.AntwortNicht))
		return
	}
	log.Printf("homes: teilen %s: the answer %s taken for the phone (into a card %v)", id, done.ID, ct != nil)
	out := map[string]any{"ok": true, "name": done.Name()}
	if done.WartetAufsHandy() {
		out["korrektur"] = korrekturVon(done)
	}
	answer(w, http.StatusOK, out)
}

// ziel is the sharer's own card uid ("" none: a new contact); false: the refusal is written.
func (t *teilenAPI) ziel(w http.ResponseWriter, r *http.Request, person, uid string) (*caldav.Contact, bool) {
	sp := texte.Von(r)
	switch {
	case uid == "":
		return nil, true
	case t.dav == nil:
		refuse(w, http.StatusServiceUnavailable, sp.T(texte.TeilenBuchNicht))
		return nil, false
	}
	all, err := kontaktantwort.Eigene(r.Context(), t.dav, person)
	if err != nil {
		log.Printf("homes: teilen: the own cards not read: %v", err)
		refuse(w, http.StatusBadGateway, sp.T(texte.TeilenBuchNicht))
		return nil, false
	}
	if i := slices.IndexFunc(all, func(ct caldav.Contact) bool { return ct.UID == uid }); i >= 0 {
		return &all[i], true
	}
	refuse(w, http.StatusConflict, sp.T(texte.TeilenZielWeg))
	return nil, false
}

func (t *teilenAPI) beenden(w http.ResponseWriter, r *http.Request) {
	person, ok := t.person(w, r)
	if !ok {
		return
	}
	if err := t.store.Beenden(r.PathValue("id"), person); err != nil {
		teilenNein(w, r, err)
		return
	}
	log.Printf("homes: teilen %s: ended", r.PathValue("id"))
	answer(w, http.StatusOK, map[string]any{"ok": true})
}
