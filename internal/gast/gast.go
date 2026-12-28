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
	"math"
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
	Dinge = 200
	// Gaeste is how many people may be in on one invitation.
	Gaeste = 50
	// Fragen is how many may wait for an admin's yes on one invitation, each
	// for FragenBis: after it the question is gone, and may be asked again.
	Fragen     = 10
	FragenBis  = 24 * time.Hour
	tokenBytes = 32 // the link's randomness: 256 bits
)

var (
	ErrWeg     = protokoll.Errorf("gast: no such invitation") // unknown, or dropped
	ErrVorbei  = protokoll.Errorf("gast: invitation over")    // ended or expired
	ErrZuViele = protokoll.Errorf("gast: too many open")      // Offen
	ErrLeer    = protokoll.Errorf("gast: nothing to switch")  // no room and no thing
	ErrWartet  = protokoll.Errorf("gast: waits for an admin's yes")
	ErrRaus    = protokoll.Errorf("gast: sent out by an admin")
	ErrVoll    = protokoll.Errorf("gast: too many people on one invitation") // Gaeste
	ErrForm    = protokoll.Errorf("gast: a field has no shape")
)

// Darf is what a guest may ask of a thing: a lamp or a switch on and off,
// a blind up, down, stopped or at a height, a player paused, going on, a step
// louder or quieter. Nothing that sets anything up, no automation, no
// lock, no alarm, no camera, no robot. What may come with it: Daten.
var Darf = map[string]bool{"light.turn_on": true, "light.turn_off": true, "switch.turn_on": true, "switch.turn_off": true,
	"cover.open_cover": true, "cover.close_cover": true, "cover.stop_cover": true, "cover.set_cover_position": true,
	"media_player.media_play": true, "media_player.media_pause": true, "media_player.volume_up": true, "media_player.volume_down": true}

// Daten says whether data may go with do: a lamp turned on with one of a
// brightness, a white or a colour (owner 2026-12-27: „Warum hat Bambi keine %
// Helligkeit und keine Farben?“), a blind's height; any other key, more than
// one, or a value out of its range is refused, and everything else goes without.
func Daten(do string, data map[string]any) bool {
	if do == "cover.set_cover_position" {
		return len(data) == 1 && ganz(data["position"], 0, 100)
	}
	if len(data) == 0 {
		return true
	}
	if do != "light.turn_on" || len(data) != 1 {
		return false
	}
	rgb, _ := data["rgb_color"].([]any)
	return ganz(data["brightness_pct"], 1, 100) || ganz(data["color_temp_kelvin"], 1500, 9000) ||
		len(rgb) == 3 && !slices.ContainsFunc(rgb, func(v any) bool { return !ganz(v, 0, 255) })
}

// ganz: v is JSON's whole number from lo to hi.
func ganz(v any, lo, hi float64) bool {
	f, ok := v.(float64)
	return ok && f >= lo && f <= hi && f == math.Trunc(f)
}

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

// Musik is the music a guest may choose (owner 2026-12-26: „Auch die Musik
// sollte gehen“): the house's stations, and the inviting admin's playlists
// that they picked, by the name they had then; with Alles every song of the
// collection the inviter has. An older invitation has none.
type Musik struct {
	Radio    bool    `json:"radio,omitempty"`
	Alles    bool    `json:"alles,omitempty"`
	Podcasts bool    `json:"podcasts,omitempty"` // the inviter's
	Listen   []Liste `json:"listen,omitempty"`
}

// Liste is one playlist, by Jellyfin's id.
type Liste struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Leer: the guest chooses no music.
func (m Musik) Leer() bool { return !m.Radio && !m.Podcasts && !m.Lieder() }

// Lieder says whether the guest may hear songs, not only stations.
func (m Musik) Lieder() bool { return m.Alles || len(m.Listen) > 0 }

// Einladung is one invitation as Homes keeps it.
type Einladung struct {
	ID      string    `json:"id"`   // 16 hex digits: the list's, the log's
	Hash    string    `json:"hash"` // SHA-256 of the token, hex
	Name    string    `json:"name,omitempty"`
	Raeume  []string  `json:"raeume,omitempty"`  // Home Assistant's room names: everything Geeignet in them, as they are when the guest switches
	Geraete []string  `json:"geraete,omitempty"` // entity ids
	Fern    *Fern     `json:"fern,omitempty"`    // a friend's: opens from anywhere (fern.go)
	Musik   Musik     `json:"musik,omitzero"`    // what the guest may choose to play, on the invited speakers
	Von     string    `json:"von"`               // the admin's login
	Am      time.Time `json:"am"`
	Bis     time.Time `json:"bis,omitzero"`     // zero: until ended
	Beendet time.Time `json:"beendet,omitzero"` // when an admin ended it
	Mal     int       `json:"mal,omitempty"`    // how often the guest switched
	Zuletzt time.Time `json:"zuletzt,omitzero"` // and when last
	Leute   []Person  `json:"leute,omitempty"`  // who signed in with the link, in their order
}

// Person is one guest who said a name at the link (owner 2026-12-26: „nach
// einem Namen fragen und die Anmeldezeit merken … einzelne Gäste raus
// schmeißen“): one browser, known by its own token, kept as a hash. It is in
// only after an admin's yes (owner: „von mir/einem Admin freigegeben“).
type Person struct {
	ID      string    `json:"id"`
	Hash    string    `json:"hash"`
	Name    string    `json:"name"`
	Seit    time.Time `json:"seit"`
	Mal     int       `json:"mal,omitempty"`
	Zuletzt time.Time `json:"zuletzt,omitzero"`
	Ja      time.Time `json:"ja,omitzero"`   // let in by an admin; zero: waits
	Raus    time.Time `json:"raus,omitzero"` // refused or sent out by an admin
}

// Wartet says whether p waits for an admin's yes.
func (p Person) Wartet() bool { return p.Ja.IsZero() && p.Raus.IsZero() }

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
	for i := range all {
		all[i].Leute = slices.DeleteFunc(all[i].Leute, func(p Person) bool { return p.Wartet() && now.Sub(p.Seit) > FragenBis })
	}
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
	if err := jsonfile.Save(b.Pfad, all); err != nil {
		return err
	}
	return b.listenRaeumen(all)
}

// Neu makes an invitation by von for name, its rooms, things and music, until bis
// (zero: until ended), and says the link's token: the only time it exists.
func (b *Buch) Neu(von, name string, raeume, geraete []string, musik Musik, bis time.Time) (string, Einladung, error) {
	return b.neu(Einladung{Von: von, Name: name, Raeume: raeume, Geraete: geraete, Musik: musik, Bis: bis})
}

func (b *Buch) neu(e Einladung) (string, Einladung, error) {
	e.Name, e.Raeume, e.Geraete = strings.Join(strings.Fields(e.Name), " "), sauber(e.Raeume), sauber(e.Geraete)
	switch {
	case len(e.Raeume)+len(e.Geraete) == 0 && e.Fern == nil:
		return "", Einladung{}, ErrLeer
	case utf8.RuneCountInString(e.Name) > NameLaenge || len(e.Raeume)+len(e.Geraete) > Dinge || len(e.Musik.Listen) > Dinge || !e.Bis.IsZero() && !e.Bis.After(b.now()):
		return "", Einladung{}, ErrForm
	}
	for _, id := range e.Geraete {
		if !ha.EntityRE.MatchString(id) {
			return "", Einladung{}, ErrForm
		}
	}
	token, id := neuesToken()
	e.ID, e.Hash, e.Am = id, hash(token), b.now()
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

// neuesToken is a fresh capability and a fresh id.
func neuesToken() (token, id string) {
	raw := make([]byte, tokenBytes+8)
	rand.Read(raw) // never fails (crypto/rand, Go 1.24)
	return base64.RawURLEncoding.EncodeToString(raw[:tokenBytes]), hex.EncodeToString(raw[tokenBytes:])
}

// eine changes the invitation id, which must still open.
func (b *Buch) eine(id string, f func(*Einladung) error) error {
	return b.aendern(func(all []Einladung) ([]Einladung, error) {
		i := slices.IndexFunc(all, func(e Einladung) bool { return e.ID == id })
		switch {
		case i < 0:
			return nil, ErrWeg
		case !all[i].Gilt(b.now()):
			return nil, ErrVorbei
		}
		return all, f(&all[i])
	})
}

// Anmelden takes a person's name on the invitation id and says their own
// token; they wait until Herein. The oldest refused ones make room.
func (b *Buch) Anmelden(id, name string) (token string, p Person, err error) {
	name = strings.Join(strings.Fields(name), " ")
	if n := utf8.RuneCountInString(name); n == 0 || n > NameLaenge {
		return "", Person{}, ErrForm
	}
	token, pid := neuesToken()
	p = Person{ID: pid, Hash: hash(token), Name: name, Seit: b.now()}
	err = b.eine(id, func(e *Einladung) error {
		drin, wartet := 0, 0
		for _, x := range e.Leute {
			if x.Wartet() {
				wartet++
			} else if x.Raus.IsZero() {
				drin++
			}
		}
		if drin >= Gaeste || wartet >= Fragen {
			return ErrVoll
		}
		if i := slices.IndexFunc(e.Leute, func(x Person) bool { return !x.Raus.IsZero() }); i >= 0 && len(e.Leute) >= 2*Gaeste {
			e.Leute = slices.Delete(e.Leute, i, i+1)
		}
		e.Leute = append(e.Leute, p)
		return nil
	})
	return token, p, err
}

// Gast is the person token belongs to, with their invitation: ErrRaus for one
// sent out, ErrWartet for one no admin let in yet, ErrVorbei for an invitation over, ErrWeg for none. It does not ask
// for the link's own token, so a new link (Neuer) leaves who is in, in.
func (b *Buch) Gast(token string) (Einladung, Person, error) {
	if len(token) != 43 {
		return Einladung{}, Person{}, ErrWeg
	}
	all, err := b.Alle()
	if err != nil {
		return Einladung{}, Person{}, err
	}
	h := hash(token)
	for _, e := range all {
		for _, p := range e.Leute {
			if subtle.ConstantTimeCompare([]byte(p.Hash), []byte(h)) != 1 {
				continue
			}
			switch {
			case !p.Raus.IsZero():
				return e, p, ErrRaus
			case !e.Gilt(b.now()):
				return e, p, ErrVorbei
			case p.Wartet():
				return e, p, ErrWartet
			}
			return e, p, nil
		}
	}
	return Einladung{}, Person{}, ErrWeg
}

// Herein lets one person in who waits.
func (b *Buch) Herein(id, person string) (Person, error) {
	return b.leute(id, person, func(p *Person) {
		if p.Wartet() {
			p.Ja = b.now()
		}
	})
}

// Hinaus refuses one person who waits, or sends them out, at once. With the
// link they can only ask again.
func (b *Buch) Hinaus(id, person string) (Person, error) {
	return b.leute(id, person, func(p *Person) {
		if p.Raus.IsZero() {
			p.Raus = b.now()
		}
	})
}

// leute changes one person on the invitation id.
func (b *Buch) leute(id, person string, f func(*Person)) (p Person, err error) {
	err = b.eine(id, func(e *Einladung) error {
		i := slices.IndexFunc(e.Leute, func(p Person) bool { return p.ID == person })
		if i < 0 {
			return ErrWeg
		}
		f(&e.Leute[i])
		p = e.Leute[i]
		return nil
	})
	return p, err
}

// Neuer gives the invitation id a new link; the old one takes nobody any more.
// Who was sent out may ask again with the new one (field report 2026-12-26: the
// tablet stayed out for good); they stay in the list, an admin's yes decides.
func (b *Buch) Neuer(id string) (token string, e Einladung, err error) {
	token, _ = neuesToken()
	err = b.eine(id, func(x *Einladung) error {
		x.Hash = hash(token)
		for i := range x.Leute {
			if !x.Leute[i].Raus.IsZero() {
				x.Leute[i].Hash = ""
			}
		}
		e = *x
		return nil
	})
	return token, e, err
}

// Benutzt counts one switch of person on the invitation id.
func (b *Buch) Benutzt(id, person string) error {
	return b.eine(id, func(e *Einladung) error {
		e.Mal++
		e.Zuletzt = b.now()
		for i := range e.Leute {
			if e.Leute[i].ID == person {
				e.Leute[i].Mal++
				e.Leute[i].Zuletzt = e.Zuletzt
			}
		}
		return nil
	})
}
