// Package gast is a guest's invitation (owner 2026-12-18: „Zugriff auf
// grundlegende Funktionen des Hauses für Gäste über einen Einladungslink.
// Nichts ändern lassen. Aber Licht schalten, und solche Dinge.“; homes ADR
// 0007): an admin picks the rooms and things a guest may switch, until a
// day or until ended, and a name for it („Oma“); the guest opens a link
// in the house's Wi-Fi and switches exactly those, nothing else.
//
// Homes keeps each invitation in HOMES_DATA/gaeste.json: its id, the
// SHA-256 of the link's token (never the token: the link is shown once),
// the name, the rooms and things, who made it, until when, when it was
// ended, and how often and when it was last used. An ended or expired one
// is dropped Aufheben after its end. What a guest may do is Darf, and
// every call still passes package schalter's rule (Geeignet says which
// things qualify at all).
package gast

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/schalter"
)

// Datei is the invitations' file in HOMES_DATA.
const Datei = "gaeste.json"

const (
	// Offen is how many invitations may be open at once.
	Offen = 30
	// Aufheben is how long an ended or expired invitation stays in the list.
	Aufheben = 30 * 24 * time.Hour
	// NameLaenge is the most a name may have, in characters.
	NameLaenge = 40
	// Dinge is the most rooms and things one invitation may name together.
	Dinge      = 200
	tokenBytes = 32 // the link's randomness: 256 bits
)

var (
	ErrWeg     = protokoll.Errorf("gast: no such invitation") // unknown, or dropped
	ErrVorbei  = protokoll.Errorf("gast: invitation over")    // ended or expired
	ErrZuViele = protokoll.Errorf("gast: too many open")      // Offen
	ErrLeer    = protokoll.Errorf("gast: nothing to switch")  // no room and no thing
	ErrForm    = protokoll.Errorf("gast: a field has no shape")
)

// Darf is what a guest may ask of a thing: a lamp or a switch on and off,
// a blind up, down and stopped, a player paused, going on, a step louder
// or quieter. Nothing that sets anything up, no colour, no automation, no
// lock, no alarm, no camera, no robot.
var Darf = map[string]bool{"light.turn_on": true, "light.turn_off": true, "switch.turn_on": true, "switch.turn_off": true,
	"cover.open_cover": true, "cover.close_cover": true, "cover.stop_cover": true,
	"media_player.media_play": true, "media_player.media_pause": true, "media_player.volume_up": true, "media_player.volume_down": true}

// Geeignet says whether a thing may be on a guest's page at all: a lamp,
// a switch, a player, or a cover that is a blind or shutter (its class
// named and not a garage, a door or a gate: those want a confirmation the
// guest never gives).
func Geeignet(s ha.State) bool {
	switch domain, _, _ := strings.Cut(s.EntityID, "."); domain {
	case "light", "switch", "media_player":
		return true
	case "cover":
		return schalter.CoverFree(s)
	}
	return false
}

// Einladung is one invitation as Homes keeps it.
type Einladung struct {
	ID      string    `json:"id"`   // 16 hex digits: the list's, the log's
	Hash    string    `json:"hash"` // SHA-256 of the token, hex
	Name    string    `json:"name,omitempty"`
	Raeume  []string  `json:"raeume,omitempty"`  // Home Assistant's room names: everything Geeignet in them, as they are when the guest switches
	Geraete []string  `json:"geraete,omitempty"` // entity ids
	Von     string    `json:"von"`               // the admin's login
	Am      time.Time `json:"am"`
	Bis     time.Time `json:"bis,omitzero"`     // zero: until ended
	Beendet time.Time `json:"beendet,omitzero"` // when an admin ended it
	Mal     int       `json:"mal,omitempty"`    // how often the guest switched
	Zuletzt time.Time `json:"zuletzt,omitzero"` // and when last
}

// Gilt says whether e still opens at now.
func (e Einladung) Gilt(now time.Time) bool {
	return e.Beendet.IsZero() && (e.Bis.IsZero() || now.Before(e.Bis))
}

// Ende is when e stopped or stops, zero for an open one without end.
func (e Einladung) Ende() time.Time {
	if !e.Beendet.IsZero() {
		return e.Beendet
	}
	return e.Bis
}

// Erlaubt says whether e names the thing id, itself or by its room.
func (e Einladung) Erlaubt(id, raum string) bool {
	return slices.Contains(e.Geraete, id) || raum != "" && slices.Contains(e.Raeume, raum)
}

// Buch is the invitations in their file.
type Buch struct {
	Pfad string
	Now  func() time.Time // nil: time.Now

	mu sync.Mutex
}

// Oeffnen is the book in dir.
func Oeffnen(dir string) *Buch { return &Buch{Pfad: dir + "/" + Datei} }

func (b *Buch) now() time.Time {
	if b.Now != nil {
		return b.Now()
	}
	return time.Now()
}

func (b *Buch) lesen() ([]Einladung, error) {
	data, err := os.ReadFile(b.Pfad)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Einladung
	return out, json.Unmarshal(data, &out)
}

// Alle is every invitation, the newest first; those over longer than
// Aufheben are left out (and dropped at the next change).
func (b *Buch) Alle() ([]Einladung, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	all, err := b.lesen()
	return b.frisch(all), err
}

func (b *Buch) frisch(all []Einladung) []Einladung {
	now := b.now()
	all = slices.DeleteFunc(all, func(e Einladung) bool { return !e.Gilt(now) && now.Sub(e.Ende()) > Aufheben })
	slices.SortStableFunc(all, func(x, y Einladung) int { return y.Am.Compare(x.Am) })
	return all
}

// aendern reads the book, lets f change it and writes it back.
func (b *Buch) aendern(f func([]Einladung) ([]Einladung, error)) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	all, err := b.lesen()
	if err != nil {
		return err
	}
	if all, err = f(b.frisch(all)); err != nil {
		return err
	}
	return jsonfile.Save(b.Pfad, all)
}

// Neu makes an invitation by von for name, its rooms and things, until bis
// (zero: until ended), and says the link's token: the only time it exists.
func (b *Buch) Neu(von, name string, raeume, geraete []string, bis time.Time) (string, Einladung, error) {
	name, raeume, geraete = strings.Join(strings.Fields(name), " "), sauber(raeume), sauber(geraete)
	switch {
	case len(raeume)+len(geraete) == 0:
		return "", Einladung{}, ErrLeer
	case utf8.RuneCountInString(name) > NameLaenge || len(raeume)+len(geraete) > Dinge || !bis.IsZero() && !bis.After(b.now()):
		return "", Einladung{}, ErrForm
	}
	for _, id := range geraete {
		if !ha.EntityRE.MatchString(id) {
			return "", Einladung{}, ErrForm
		}
	}
	raw := make([]byte, tokenBytes+8)
	rand.Read(raw) // never fails (crypto/rand, Go 1.24)
	token := base64.RawURLEncoding.EncodeToString(raw[:tokenBytes])
	e := Einladung{ID: hex.EncodeToString(raw[tokenBytes:]), Hash: hash(token), Name: name, Raeume: raeume, Geraete: geraete, Von: von, Am: b.now(), Bis: bis}
	err := b.aendern(func(all []Einladung) ([]Einladung, error) {
		now := b.now()
		if len(slices.DeleteFunc(slices.Clone(all), func(x Einladung) bool { return !x.Gilt(now) })) >= Offen {
			return nil, ErrZuViele
		}
		return append([]Einladung{e}, all...), nil
	})
	if err != nil {
		return "", Einladung{}, err
	}
	return token, e, nil
}

// sauber is xs without blanks and twice-named ones, in their order.
func sauber(xs []string) []string {
	var out []string
	for _, x := range xs {
		if x = strings.TrimSpace(x); x != "" && !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}

func hash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// Beenden ends the invitation id at once; ended twice, it stays as it was.
func (b *Buch) Beenden(id string) (Einladung, error) {
	var out Einladung
	err := b.aendern(func(all []Einladung) ([]Einladung, error) {
		for i := range all {
			if all[i].ID == id {
				if all[i].Beendet.IsZero() {
					all[i].Beendet = b.now()
				}
				out = all[i]
				return all, nil
			}
		}
		return nil, ErrWeg
	})
	return out, err
}

// Zum is the invitation of token: ErrWeg for none, ErrVorbei (with it) for one ended or expired.
func (b *Buch) Zum(token string) (Einladung, error) {
	if len(token) != 43 {
		return Einladung{}, ErrWeg
	}
	all, err := b.Alle()
	if err != nil {
		return Einladung{}, err
	}
	want := []byte(hash(token))
	for _, e := range all {
		if subtle.ConstantTimeCompare([]byte(e.Hash), want) == 1 {
			if !e.Gilt(b.now()) {
				return e, ErrVorbei
			}
			return e, nil
		}
	}
	return Einladung{}, ErrWeg
}

// Benutzt counts one switch of the invitation id.
func (b *Buch) Benutzt(id string) error {
	return b.aendern(func(all []Einladung) ([]Einladung, error) {
		for i := range all {
			if all[i].ID == id {
				all[i].Mal++
				all[i].Zuletzt = b.now()
			}
		}
		return all, nil
	})
}
