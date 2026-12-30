// Package anzeige is the household's displays (owner 2026-12-28, homes#637): a
// tablet in the kitchen, later an e-reader in the hallway. A display is nobody:
// it has no account and none of a person's rights, only a key of its own that
// opens its own page and nothing else of /napi. It stands in a room, which the
// voice there shares, and it can be sent away.
//
// Kept in HOMES_DATA/anzeigen.json: the displays with the SHA-256 of their key,
// and the timers, which are the room's and survive a restart. The code a display
// is paired with is in memory only.
package anzeige

import (
	"cmp"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

const (
	// Datei is the file in HOMES_DATA.
	Datei = "anzeigen.json"
	// Vorsatz marks a display's key: never a phone's (app.TokenPrefix), so /napi refuses it everywhere else.
	Vorsatz = "homes_display_"
	// CodeGilt is how long a pairing code is good, for one display.
	CodeGilt = 10 * time.Minute

	meisteAnzeigen = 20
	meisteCodes    = 5
	zahlLang       = 6
	falscheZahlen  = 10
	meisteTimer    = 12 // a room's
	laengsterTimer = 24 * time.Hour
	// Klingelt is how long a timer that ran out stays to be seen.
	Klingelt = 30 * time.Minute
	nameLang = 40
)

var (
	ErrCode  = protokoll.Errorf("anzeige: the pairing code is not valid")
	ErrVoll  = protokoll.Errorf("anzeige: there are as many as there may be")
	ErrWeg   = protokoll.Errorf("anzeige: it is no longer there")
	ErrName  = protokoll.Errorf("anzeige: that is no name")
	ErrDauer = protokoll.Errorf("anzeige: a timer runs between a second and a day")
)

// Anzeige is one display.
type Anzeige struct {
	ID      string    `json:"id"`
	Raum    string    `json:"raum,omitempty"` // the room's name in Home Assistant; "": not chosen yet
	Hash    string    `json:"hash"`
	Dose    string    `json:"dose,omitempty"`    // the switch its charger hangs on; Homes keeps the battery between LadenAb and LadenBis
	Gefragt bool      `json:"gefragt,omitempty"` // an admin said which plug, or none, for this room
	Von     string    `json:"von"`               // the admin who let it in
	Seit    time.Time `json:"seit"`
	Gesehen time.Time `json:"gesehen,omitzero"`
	Kinder  *Kinder   `json:"kinder,omitempty"`  // it is a child's player instead of a room's page
	Wecker  *Wecker   `json:"wecker,omitempty"`  // its alarm; nil: never set
	Gehoert string    `json:"gehoert,omitempty"` // whose it is (owner 2026-12-29): a login, or OhneZugang and a name; "": everybody's
}

// OhneZugang begins a person who has no account, only a name: a child. No login
// can hold the colon, so nobody signs in as one. The same name is the same
// person on every display.
const OhneZugang = "ohne:"

// Person is whom the display keeps places for: its owner, else itself.
func (a Anzeige) Person() string { return cmp.Or(a.Gehoert, "display:"+a.ID) }

// Konto is its owner's login; "" for everybody's display and for a name without an account.
func (a Anzeige) Konto() string {
	if strings.HasPrefix(a.Gehoert, OhneZugang) {
		return ""
	}
	return a.Gehoert
}

// Kinder is what a child hears with this display (homes#647): only what Von
// chose, on one speaker, never louder than Laut.
type Kinder struct {
	Von   string `json:"von"` // whose podcasts and audiobooks they are
	Box   string `json:"box"`
	Laut  int    `json:"laut"` // % of the speaker
	Dinge []Ding `json:"dinge"`
}

// Ding is a podcast (ID its feed), an audiobook (ID its number on the shelf)
// or a series of them (ID its own), whatever volumes it has by now.
type Ding struct {
	Art   string `json:"art"` // Podcast or Buch
	ID    string `json:"id"`
	Titel string `json:"titel"`
}

// The kinds of a Ding.
const (
	Podcast = "podcast"
	Buch    = "buch"
	Reihe   = "reihe"
)

// Timer is one of a room's timers: it runs until Bis, or stands with Rest left.
type Timer struct {
	ID   string        `json:"id"`
	Raum string        `json:"raum"`
	Name string        `json:"name,omitempty"`
	Bis  time.Time     `json:"bis,omitzero"`
	Rest time.Duration `json:"rest,omitempty"` // paused with this much left; 0: it runs
}

// Bleibt is what is left at now, below zero once it rang.
func (t Timer) Bleibt(now time.Time) time.Duration {
	if t.Rest > 0 {
		return t.Rest
	}
	return t.Bis.Sub(now)
}

type inhalt struct {
	Anzeigen []Anzeige `json:"anzeigen"`
	Timer    []Timer   `json:"timer,omitempty"`
}

type angebot struct {
	von  string
	zahl string // the hash of the six digits that stand for the same, for a display without a camera
	bis  time.Time
}

// Store is the file and the open codes.
type Store struct {
	Winke
	path   string
	mu     sync.Mutex
	in     inhalt
	codes  map[string]angebot // by the code's hash
	falsch int                // wrong numbers since the last code
	akkus  map[string]akku    // what each display last said of its battery, by id; in memory
	seit   time.Time          // since when this Homes listens
	Now    func() time.Time   // the tests'; nil: time.Now
}

// Open reads the store in dir, or starts one.
func Open(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, Datei), codes: map[string]angebot{}, akkus: map[string]akku{}, seit: time.Now()}
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	return s, json.Unmarshal(b, &s.in)
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func hash(geheim string) string {
	h := sha256.Sum256([]byte(geheim))
	return hex.EncodeToString(h[:])
}

func kennung() string { return strings.ToLower(rand.Text()[:12]) }

// Anbieten is a new code for one display, on the word of von, an admin, and
// the number that does the same for a display that has fingers but no camera.
func (s *Store) Anbieten(von string) (code, zahl string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	maps.DeleteFunc(s.codes, func(_ string, a angebot) bool { return now.After(a.bis) })
	if len(s.in.Anzeigen) >= meisteAnzeigen || len(s.codes) >= meisteCodes {
		return "", "", ErrVoll
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", "", err
	}
	code, zahl, s.falsch = rand.Text(), fmt.Sprintf("%06d", n), 0
	s.codes[hash(code)] = angebot{von, hash(zahl), now.Add(CodeGilt)}
	return code, zahl, nil
}

// zuZahl is the offer six digits stand for. A number can be guessed, so after
// falscheZahlen wrong ones none counts until an admin asks for a new code.
func (s *Store) zuZahl(zahl string) string {
	h := hash(zahl)
	for k, a := range s.codes {
		if s.falsch < falscheZahlen && subtle.ConstantTimeCompare([]byte(a.zahl), []byte(h)) == 1 {
			return k
		}
	}
	s.falsch++
	return ""
}

// Einloesen makes the display a code or its number stands for, once, with its key in plain: only now.
func (s *Store) Einloesen(code string) (Anzeige, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, now := hash(code), s.now()
	if len(code) == zahlLang {
		h = s.zuZahl(code)
	}
	a, da := s.codes[h]
	delete(s.codes, h)
	if !da || now.After(a.bis) {
		return Anzeige{}, "", ErrCode
	}
	roh := make([]byte, 32)
	rand.Read(roh)
	key := Vorsatz + base64.RawURLEncoding.EncodeToString(roh)
	neu := Anzeige{ID: kennung(), Hash: hash(key), Von: a.von, Seit: now.UTC()}
	return neu, key, s.aendern(func(in *inhalt) error {
		in.Anzeigen = append(in.Anzeigen, neu)
		return nil
	})
}

// Wer is the display behind a key.
func (s *Store) Wer(key string) (Anzeige, bool) {
	if !strings.HasPrefix(key, Vorsatz) {
		return Anzeige{}, false
	}
	h := []byte(hash(key))
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.in.Anzeigen, func(a Anzeige) bool { return subtle.ConstantTimeCompare([]byte(a.Hash), h) == 1 })
	if i < 0 {
		return Anzeige{}, false
	}
	if now := s.now(); now.Sub(s.in.Anzeigen[i].Gesehen) > time.Hour {
		if err := s.aendern(func(in *inhalt) error { in.Anzeigen[i].Gesehen = now.UTC(); return nil }); err != nil {
			protokoll.Printf("homes: anzeige: last seen not kept: %v", err)
		}
	}
	return s.in.Anzeigen[i], true
}

// Alle are the displays, the oldest first.
func (s *Store) Alle() []Anzeige {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.in.Anzeigen)
}

// Stellen says which room the display id stands in.
func (s *Store) Stellen(id, raum string) error {
	return s.eine(id, func(a *Anzeige) {
		if a.Raum != raum { // it hangs on another plug now: the old one is left alone, the admin is asked anew
			a.Raum, a.Dose, a.Gefragt = raum, "", false
		}
	})
}

// Stecken names the switch the display id charges on; "": none.
func (s *Store) Stecken(id, dose string) error {
	return s.eine(id, func(a *Anzeige) { a.Dose, a.Gefragt = dose, true })
}

// Gehoeren says whose the display id is; "": everybody's.
func (s *Store) Gehoeren(id, person string) error {
	return s.eine(id, func(a *Anzeige) { a.Gehoert = person })
}

// FuerKinder makes the display id a child's player; nil: a room's page again.
func (s *Store) FuerKinder(id string, k *Kinder) error {
	return s.eine(id, func(a *Anzeige) { a.Kinder = k })
}

func (s *Store) eine(id string, f func(*Anzeige)) error {
	return s.mit(func(in *inhalt) error {
		i := slices.IndexFunc(in.Anzeigen, func(a Anzeige) bool { return a.ID == id })
		if i < 0 {
			return ErrWeg
		}
		f(&in.Anzeigen[i])
		return nil
	})
}

// Entfernen sends the display id away: its key opens nothing any more.
func (s *Store) Entfernen(id string) error {
	return s.mit(func(in *inhalt) error {
		n := len(in.Anzeigen)
		in.Anzeigen = slices.DeleteFunc(in.Anzeigen, func(a Anzeige) bool { return a.ID == id })
		if len(in.Anzeigen) == n {
			return ErrWeg
		}
		return nil
	})
}

// Timer are the room's, the next to ring first; what rang long ago is gone.
func (s *Store) Timer(raum string) []Timer {
	s.mu.Lock()
	defer s.mu.Unlock()
	now, out := s.now(), []Timer{}
	for _, t := range s.in.Timer {
		if t.Raum == raum && t.Bleibt(now) > -Klingelt {
			out = append(out, t)
		}
	}
	slices.SortStableFunc(out, func(a, b Timer) int { return int(a.Bleibt(now)/time.Millisecond - b.Bleibt(now)/time.Millisecond) })
	return out
}

// Starten sets a timer in raum.
func (s *Store) Starten(raum, name string, dauer time.Duration) error {
	if dauer < time.Second || dauer > laengsterTimer {
		return ErrDauer
	}
	if r := []rune(strings.Join(strings.Fields(name), " ")); len(r) > nameLang {
		name = string(r[:nameLang])
	} else {
		name = string(r)
	}
	return s.mit(func(in *inhalt) error {
		now := s.now()
		in.Timer = slices.DeleteFunc(in.Timer, func(t Timer) bool { return t.Bleibt(now) <= -Klingelt })
		n := 0
		for _, t := range in.Timer {
			if t.Raum == raum {
				n++
			}
		}
		if n >= meisteTimer {
			return ErrVoll
		}
		in.Timer = append(in.Timer, Timer{ID: kennung(), Raum: raum, Name: name, Bis: now.Add(dauer).UTC()})
		return nil
	})
}

// Stellt changes a timer of raum: „pause“ and „weiter“, „mehr“ by um (from now, once it rang), „weg“.
func (s *Store) Stellt(raum, id, was string, um time.Duration) error {
	return s.mit(func(in *inhalt) error {
		i := slices.IndexFunc(in.Timer, func(t Timer) bool { return t.ID == id && t.Raum == raum })
		if i < 0 {
			return ErrWeg
		}
		t, now := &in.Timer[i], s.now()
		bleibt := t.Bleibt(now)
		switch was {
		case "weg":
			in.Timer = slices.Delete(in.Timer, i, i+1)
		case "pause":
			if t.Rest == 0 && bleibt > 0 {
				t.Rest = bleibt
			}
		case "weiter":
			if t.Rest > 0 {
				t.Bis, t.Rest = now.Add(t.Rest).UTC(), 0
			}
		case "mehr":
			neu := max(bleibt, 0) + um
			if neu < time.Second || neu > laengsterTimer {
				return ErrDauer
			}
			if t.Rest > 0 {
				t.Rest = neu
			} else {
				t.Bis = now.Add(neu).UTC()
			}
		default:
			return ErrWeg
		}
		return nil
	})
}

func (s *Store) mit(f func(*inhalt) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.aendern(f)
}

// aendern writes what f makes of a copy, and keeps it only once it is written.
func (s *Store) aendern(f func(*inhalt) error) error {
	neu := inhalt{slices.Clone(s.in.Anzeigen), slices.Clone(s.in.Timer)}
	if err := f(&neu); err != nil {
		return err
	}
	if err := jsonfile.Save(s.path, neu); err != nil {
		return err
	}
	s.in = neu
	return nil
}
