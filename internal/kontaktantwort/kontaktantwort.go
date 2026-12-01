// Package kontaktantwort is „Kontakt prüfen lassen“ (owner 2026-11-07):
// a person starts it from one of their contacts, Homes makes a long random
// link, the person sends it themselves, and the contact confirms, corrects
// or adds their own name, numbers, e-mail addresses, postal addresses and
// birthday on a page without a login. The link works once and for 14 days;
// only a hash of it is kept. The answer is stored here, apart from every
// address book, and never written anywhere by itself: the person who
// started it sees each field before → after, with the checks, and takes
// what is right. A Haushalts-Kontakt is then written into Radicale; one of
// the person's own Handy-Kontakte waits here until their phone writes it
// into the phone's contact and says so (/napi/kontakte/korrekturen).
//
// The store is one JSON file in Homes' data folder, 0600, read and written
// whole under one lock. Nothing here logs a contact's data.
package kontaktantwort

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/namen"
)

const (
	// Frist is how long a link works.
	Frist = 14 * 24 * time.Hour
	// Aufbewahren is how long a decided answer is kept, then it goes.
	Aufbewahren = 30 * 24 * time.Hour
	// Datei is the store's file in Homes' data folder.
	Datei = "kontakt-antworten.json"
	// tokenBytes is the link's randomness: 256 bits.
	tokenBytes = 32
)

// The two books a contact comes from.
const (
	Haushalt = "haushalt" // the household's shared address books (Radicale)
	Privat   = "privat"   // the person's own Handy-Kontakte, written on their phone
)

// What became of one change.
const (
	Offen         = ""              // not decided yet
	Angenommen    = "angenommen"    // taken; a Handy-Kontakt's waits for the phone
	Uebernommen   = "uebernommen"   // written
	Abgelehnt     = "abgelehnt"     // not taken
	Uebersprungen = "uebersprungen" // taken, but the field had changed meanwhile, or the contact is gone
)

// Frage is one link and, once answered, its answer.
type Frage struct {
	ID          string      `json:"id"`            // the review's address, not the link's
	Hash        string      `json:"hash"`          // SHA-256 of the link's token, hex
	Wer         string      `json:"wer"`           // who started it, and reviews it
	Von         string      `json:"von,omitempty"` // their first name, as the page says it („Nachricht an …“)
	Buch        string      `json:"buch"`          // Haushalt | Privat
	UID         string      `json:"uid"`
	Vorher      Felder      `json:"vorher"` // the fields as the link shows them
	Am          time.Time   `json:"am"`
	Bis         time.Time   `json:"bis"`
	Beantwortet *time.Time  `json:"beantwortet,omitempty"`
	Bestaetigt  bool        `json:"bestaetigt,omitempty"` // „Alles stimmt so“
	Aenderungen []Aenderung `json:"aenderungen,omitempty"`
	Hinweise    []string    `json:"hinweise,omitempty"` // about the whole answer
	Entschieden *time.Time  `json:"entschieden,omitempty"`
	Handy       *time.Time  `json:"handy,omitempty"`     // when the phone said what it wrote
	Neu         bool        `json:"neu,omitempty"`       // a new person's link (Einladen): no card yet, UID "" until the review writes one
	Auftrag     string      `json:"auftrag,omitempty"`   // the group change it is one card of (Store.Auftrag)
	Reparatur   bool        `json:"reparatur,omitempty"` // a whole name the owner set on the contact's page (NameFuersTelefon)
}

// Name is the contact's name as the link showed it; a new person's as the answer gives it, over
// the card it went into.
func (f Frage) Name() string {
	n := f.Vorher
	for _, a := range f.Aenderungen {
		switch {
		case !f.Neu || a.Nachher == "":
		case a.Art == "vorname":
			n.Vorname = a.Nachher
		case a.Art == "nachname":
			n.Nachname = a.Nachher
		}
	}
	return n.Name()
}

// ZuPruefen says whether the answer waits for its review.
func (f Frage) ZuPruefen() bool { return f.Beantwortet != nil && f.Entschieden == nil }

// WartetAufsHandy says whether accepted changes wait for the phone (a name held, Gehalten, does not).
func (f Frage) WartetAufsHandy() bool {
	for i, a := range f.Aenderungen {
		if f.Buch == Privat && f.Entschieden != nil && f.Handy == nil && a.Stand == Angenommen && !f.Gehalten(i) {
			return true
		}
	}
	return false
}

// Store is the file.
type Store struct {
	Path string
	Now  func() time.Time // the tests'; default time.Now
	Rand io.Reader        // the tests'; default crypto/rand
	mu   sync.Mutex
	obs  []func(Frage) // Beobachten's
}

// Beobachten has fn told each answer whose way to the phone changed (field
// bug 2026-11-29: a correction taken on the page waited for the nightly
// backup): decided, a change of Homes' own for the phone, or the phone's
// report. fn runs after the store is saved, outside its lock.
func (s *Store) Beobachten(fn func(Frage)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.obs = append(s.obs, fn)
}

// melden tells the observers about f once err is nil.
func (s *Store) melden(f Frage, err error) {
	if err != nil {
		return
	}
	s.mu.Lock()
	obs := slices.Clone(s.obs)
	s.mu.Unlock()
	for _, fn := range obs {
		fn(f)
	}
}

// ErrWeg is a link or review that is not (or no longer) there; the page
// says it in one sentence that tells nothing more.
var ErrWeg = errors.New("Link ungültig oder abgelaufen")

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// load reads the store and drops what is over: a link not answered after
// its time, an answer decided (and, for the phone, written) Aufbewahren ago.
func (s *Store) load() ([]Frage, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var all []Frage
	if err := json.Unmarshal(b, &all); err != nil {
		return nil, err
	}
	now := s.now()
	return slices.DeleteFunc(all, func(f Frage) bool {
		switch {
		case f.Beantwortet == nil:
			return !now.Before(f.Bis)
		case f.Entschieden != nil:
			return now.Sub(*f.Entschieden) > Aufbewahren
		}
		return now.Sub(*f.Beantwortet) > Aufbewahren // never reviewed: it goes too
	}), nil
}

func (s *Store) save(all []Frage) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	if all == nil {
		all = []Frage{}
	}
	return jsonfile.Save(s.Path, all)
}

// change runs fn on the store under the lock and saves what it leaves.
func (s *Store) change(fn func([]Frage) ([]Frage, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	all, err := s.load()
	if err != nil {
		return err
	}
	if all, err = fn(all); err != nil {
		return err
	}
	return s.save(all)
}

func (s *Store) read() []Frage {
	s.mu.Lock()
	defer s.mu.Unlock()
	all, _ := s.load()
	return all
}

func (s *Store) random(n int) ([]byte, error) {
	b := make([]byte, n)
	r := s.Rand
	if r == nil {
		r = rand.Reader
	}
	_, err := io.ReadFull(r, b)
	return b, err
}

// hash is the token as it is kept.
func hash(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// Neu makes the link for one contact: the token, shown once and never
// kept, and its Frage; von is the first name of wer. A link of the same
// person for the same contact that is not answered yet stops working: the
// new one replaces it.
func (s *Store) Neu(wer, von, buch, uid string, vorher Felder) (string, Frage, error) {
	return s.neu(Frage{Wer: wer, Von: von, Buch: buch, UID: uid, Vorher: vorher}, Frist)
}

// neu keeps f as a link that works for frist; one for a card replaces the open one of wer for it.
func (s *Store) neu(f Frage, frist time.Duration) (string, Frage, error) {
	tok, err := s.random(tokenBytes)
	if err != nil {
		return "", Frage{}, err
	}
	id, err := s.random(8)
	if err != nil {
		return "", Frage{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(tok)
	now := s.now()
	f.ID, f.Hash, f.Am, f.Bis = hex.EncodeToString(id), hex.EncodeToString(hash(token)), now, now.Add(frist)
	err = s.change(func(all []Frage) ([]Frage, error) {
		all = slices.DeleteFunc(all, func(o Frage) bool {
			return !f.Neu && o.Beantwortet == nil && o.Wer == f.Wer && o.Buch == f.Buch && o.UID == f.UID
		})
		return append(all, f), nil
	})
	return token, f, err
}

// TokenForm is what a link's token looks like; anything else is no link.
func TokenForm(token string) bool {
	if len(token) != base64.RawURLEncoding.EncodedLen(tokenBytes) {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(token)
	return err == nil
}

// zum is the index of the open link token in all, else -1. Every kept
// hash is compared in constant time and none is skipped, so how long it
// takes says nothing about which link exists.
func zum(all []Frage, token string, now time.Time) int {
	want := hash(token)
	found := -1
	for i, f := range all {
		h, err := hex.DecodeString(f.Hash)
		if err != nil || len(h) != len(want) {
			h = make([]byte, len(want))
		}
		if subtle.ConstantTimeCompare(h, want) == 1 && err == nil {
			found = i
		}
	}
	if found < 0 || all[found].Beantwortet != nil || !now.Before(all[found].Bis) {
		return -1
	}
	return found
}

// Zum is the open link token's Frage; ErrWeg when it is none, answered or over.
func (s *Store) Zum(token string) (Frage, error) {
	if !TokenForm(token) {
		return Frage{}, ErrWeg
	}
	all := s.read()
	if i := zum(all, token, s.now()); i >= 0 {
		return all[i], nil
	}
	return Frage{}, ErrWeg
}

// Antwort is what the contact sent, as Beantworten keeps it.
type Antwort struct {
	Bestaetigt  bool
	Aenderungen []Aenderung
	Hinweise    []string
}

// Beantworten keeps the answer to token; the link is dead from then on.
// ErrWeg when it was answered meanwhile or is over.
func (s *Store) Beantworten(token string, a Antwort) (Frage, error) {
	if !TokenForm(token) {
		return Frage{}, ErrWeg
	}
	var f Frage
	err := s.change(func(all []Frage) ([]Frage, error) {
		now := s.now()
		i := zum(all, token, now)
		if i < 0 {
			return nil, ErrWeg
		}
		all[i].Beantwortet, all[i].Bestaetigt, all[i].Aenderungen, all[i].Hinweise = &now, a.Bestaetigt, a.Aenderungen, a.Hinweise
		f = all[i]
		return all, nil
	})
	return f, err
}

// ZuPruefen are wer's answers waiting for the review, the oldest first.
func (s *Store) ZuPruefen(wer string) []Frage {
	var out []Frage
	for _, f := range s.read() {
		if f.Wer == wer && f.ZuPruefen() {
			out = append(out, f)
		}
	}
	slices.SortFunc(out, func(a, b Frage) int { return a.Beantwortet.Compare(*b.Beantwortet) })
	return out
}

// Eine is wer's Frage id.
func (s *Store) Eine(id, wer string) (Frage, error) {
	for _, f := range s.read() {
		if f.ID == id && f.Wer == wer {
			return f, nil
		}
	}
	return Frage{}, ErrWeg
}

// Entscheiden keeps the review of wer's answer id: stand per change
// (Angenommen or Abgelehnt, or after a write Uebernommen or
// Uebersprungen). ErrWeg when it is not there or decided already.
func (s *Store) Entscheiden(id, wer string, stand []string) (Frage, error) {
	return s.entscheiden(id, wer, "", Felder{}, nil, stand)
}

// EntscheidenNeu keeps the review of a new person's answer id as it was
// written (Ergaenzen, NeuAnlegen): into the card uid whose fields were
// vorher, as the changes as against it, stand per change. ErrWeg as
// Entscheiden.
func (s *Store) EntscheidenNeu(id, wer, uid string, vorher Felder, as []Aenderung, stand []string) (Frage, error) {
	return s.entscheiden(id, wer, uid, vorher, slices.Clone(as), stand)
}

func (s *Store) entscheiden(id, wer, uid string, vorher Felder, as []Aenderung, stand []string) (Frage, error) {
	var f Frage
	err := s.change(func(all []Frage) ([]Frage, error) {
		i := slices.IndexFunc(all, func(f Frage) bool { return f.ID == id && f.Wer == wer && f.ZuPruefen() && (as == nil || f.Neu) })
		if i >= 0 && as != nil {
			all[i].UID, all[i].Vorher, all[i].Aenderungen = uid, vorher, as
		}
		if i < 0 || len(stand) != len(all[i].Aenderungen) {
			return nil, ErrWeg
		}
		now := s.now()
		for j := range stand {
			all[i].Aenderungen[j].Stand = stand[j]
			if all[i].Buch == Privat && all[i].UID != "" && stand[j] == Angenommen && !NamenAnsTelefon && namensAenderung(all[i].Aenderungen[j]) {
				all[i].Aenderungen[j].Stand = Angehalten // Schutz 2026-11-30 (sperre.go)
			}
		}
		all[i].Entschieden = &now
		f = all[i]
		return all, nil
	})
	s.melden(f, err)
	return f, err
}

// Handy keeps, decided already, a change Homes itself makes in wer's own
// Handy-Kontakte for the phone to write (owner 2026-11-09, „App
// erweitern“, gesichter.HandyAenderung): the name a contact's Immich person
// got, or with UID "" a new contact (its name the answer's name, and the
// face as its photo); with Mit a relation (owner 2026-11-09). One of the
// same contact still waiting is replaced, a relation only by one to the same other.
// No review page shows it: it was never a link.
func (s *Store) Handy(wer string, a gesichter.HandyAenderung) error {
	id, err := s.random(8)
	if err != nil {
		return err
	}
	now := s.now()
	vorher := Felder{Vorname: a.AltVorname, Nachname: a.AltNachname}
	if a.UID == "" {
		vorher = Felder{Vorname: a.Vorname, Nachname: a.Nachname}
	}
	alt, neu := immichName(a)
	as := []Aenderung{{Art: ArtName, Vorher: alt.Text(), Nachher: neu.Text(), VorherTeile: &alt, NachherTeile: &neu, Stand: Angenommen}} // one name 1:1 (Namen-Entwurf 2026-11-30)
	if len(a.Bild) > 0 {
		as = append(as, Aenderung{Art: "foto", Bild: a.Bild, Stand: Angenommen})
	}
	if a.Mit != "" { // a relation (owner 2026-11-09): the app finds it by the other's name
		vorher, as = Felder{Vorname: a.AltVorname}, []Aenderung{{Art: "beziehung", Vorher: a.Mit, Nachher: map[bool]string{true: a.Mit}[a.Art != ""], NachherArt: a.Art, NachherLabel: a.Label, Stand: Angenommen}}
	}
	mit := func(f Frage) string {
		return map[bool]string{true: f.Aenderungen[0].Vorher}[f.Aenderungen[0].Art == "beziehung"]
	}
	if a.UID != "" && a.Mit == "" {
		if as, err = ohneNamen(as); err != nil { // Schutz 2026-11-30 (sperre.go): a name only, nothing to keep
			return nil
		}
	}
	f := Frage{ID: hex.EncodeToString(id), Wer: wer, Buch: Privat, UID: a.UID, Vorher: vorher, Am: now, Bis: now, Beantwortet: &now, Entschieden: &now, Aenderungen: as}
	err = s.change(func(all []Frage) ([]Frage, error) {
		all = slices.DeleteFunc(all, func(o Frage) bool {
			return a.UID != "" && o.Wer == wer && o.UID == a.UID && o.Hash == "" && o.WartetAufsHandy() && mit(o) == a.Mit
		})
		return append(all, f), nil
	})
	s.melden(f, err)
	return err
}

// immichName is a's name 1:1 before and after (Namen-Entwurf 2026-11-30): the card's as it is (Alt;
// else its first and last name), and Immich's first and last name over its other parts — the
// Zusatz and the phonetic parts stay, the further given names and the title are in Immich's;
// a new contact's from nothing.
func immichName(a gesichter.HandyAenderung) (namen.Name, namen.Name) {
	alt := namen.Name{Vorname: a.AltVorname, Nachname: a.AltNachname}
	if a.Alt != nil {
		alt = *a.Alt
	}
	if a.UID == "" {
		alt = namen.Name{}
	}
	neu := alt
	neu.Vorname, neu.Nachname, neu.Weitere, neu.Praefix, neu.Anzeige, neu.Zeile, neu.Version = a.Vorname, a.Nachname, "", "", "", 0, ""
	return alt, neu
}

// FuersHandy are wer's accepted changes of their Handy-Kontakte that the
// phone has not written yet.
func (s *Store) FuersHandy(wer string) []Frage {
	var out []Frage
	for _, f := range s.read() {
		if f.Wer == wer && f.WartetAufsHandy() {
			out = append(out, f)
		}
	}
	return out
}

// VomHandy keeps what wer's phone wrote of answer id: the numbers of the
// changes it wrote; every other accepted one it could not (the field had
// changed, or the contact is not on the phone). A whole name is the number
// of its first part (Namensaenderung) and counts for all of them; abweichend
// is, by that number, the name the phone had instead. A name held (Gehalten)
// stays as it was. ErrWeg when nothing waits.
func (s *Store) VomHandy(id, wer string, geschrieben []int, abweichend map[int]GanzerName) (Frage, error) {
	return s.VomHandyMit(id, wer, geschrieben, abweichend, nil)
}

// VomHandyMit is VomHandy with, by the number of a whole name the phone did not write, its name row
// as it is now, 1:1 (Namen-Entwurf 2026-11-30: the page shows both names, the owner taps once).
func (s *Store) VomHandyMit(id, wer string, geschrieben []int, abweichend map[int]GanzerName, zeilen map[int]namen.Name) (Frage, error) {
	var f Frage
	err := s.change(func(all []Frage) ([]Frage, error) {
		i := slices.IndexFunc(all, func(f Frage) bool { return f.ID == id && f.Wer == wer && f.WartetAufsHandy() })
		if i < 0 {
			return nil, ErrWeg
		}
		now := s.now()
		_, teile, _ := all[i].Namensaenderung(Angenommen)
		var gehalten []int
		for j := range all[i].Aenderungen {
			if all[i].Gehalten(j) {
				gehalten = append(gehalten, j)
			}
		}
		for j, a := range all[i].Aenderungen {
			if a.Stand != Angenommen || slices.Contains(gehalten, j) { // a held name stays as it is (sperre.go)
				continue
			}
			nr := j
			if slices.Contains(teile, j) {
				nr = teile[0]
			}
			all[i].Aenderungen[j].Stand = Uebersprungen
			if slices.Contains(geschrieben, nr) {
				all[i].Aenderungen[j].Stand = Uebernommen
			} else if z, ok := zeilen[nr]; ok && slices.Contains(teile, j) {
				all[i].Aenderungen[j].AmHandyTeile = &z
			} else if n, ok := abweichend[nr]; ok && slices.Contains(teile, j) {
				n = n.mitAnzeige()
				all[i].Aenderungen[j].AmHandy = &n
			}
		}
		all[i].Handy = &now
		f = all[i]
		return all, nil
	})
	s.melden(f, err)
	return f, err
}

// AmHandy is wer's newest decided answer about their Handy-Kontakt uid
// that went to the phone: waiting for it, or reported by it within a day;
// its contact's page says where it stands (field bug 2026-11-29).
func (s *Store) AmHandy(wer, uid string) (Frage, bool) {
	var out Frage
	da := false
	for _, f := range s.read() {
		zumHandy := f.WartetAufsHandy() || f.Handy != nil && s.now().Sub(*f.Handy) < 24*time.Hour
		if f.Wer == wer && f.Buch == Privat && f.UID == uid && uid != "" && (f.Hash != "" || f.Reparatur) && zumHandy && (!da || f.Entschieden.After(*out.Entschieden)) {
			out, da = f, true
		}
	}
	return out, da
}
