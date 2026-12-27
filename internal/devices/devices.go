// Package devices is Homes' own pairing: a phone gets a bearer with the prefix
// the app expects (app.TokenPrefix), stored hashed in one JSON file. Pairing is a
// page behind Authelia; the person who pairs is the device's uid.
package devices

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// Device is one paired phone.
type Device struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	UID      string    `json:"uid"` // Remote-User who paired it
	Hash     string    `json:"hash"`
	Created  time.Time `json:"created"`
	LastSeen time.Time `json:"lastSeen,omitempty"`
	Neu      bool      `json:"neu,omitempty"` // paired with an invitation's code (istFort)
	// Unterwegs are the phone's public keys for acting from outside; nil: it may not
	Unterwegs *Unterwegs `json:"unterwegs,omitempty"`
}

// NeuGilt is how long a just invited person's phone is served before the
// household's list, read every five minutes, must know the person.
const NeuGilt = 15 * time.Minute

// Store is the file-backed set.
type Store struct {
	path  string
	mu    sync.Mutex
	list  []Device
	offen map[string]*kopplung // confirmed pairings by their code's hash (koppeln.go)
	// Weg is told of a device revoked, after the file is written: its
	// registration in Home Assistant goes too (homes ADR 0004 §7); nil: nobody
	Weg func(Device)
	// Fort says a person is no longer in the household: their phones are
	// refused at once and forgotten (Aufraeumen); nil: nobody is
	Fort func(uid string) bool
	Now  func() time.Time // the tests'; nil: time.Now
	fort map[string]bool  // the devices Aufraeumen saw Fort the last time
}

// Verfall is how long a phone may stay away before its token lapses and it
// pairs again: a phone in use asks many times a day.
const Verfall = 90 * 24 * time.Hour

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// verfallen says whether d was away for Verfall.
func (s *Store) verfallen(d Device) bool {
	last := d.Created
	if d.LastSeen.After(last) {
		last = d.LastSeen
	}
	return s.now().Sub(last) > Verfall
}

// istFort says whether d's person is gone.
func (s *Store) istFort(d Device) bool {
	return s.Fort != nil && s.Fort(d.UID) && !(d.Neu && s.now().Sub(d.Created) < NeuGilt)
}

// Aufraeumen forgets the phones that lapsed, and those whose person was gone
// at this look and the one before (one wrong list forgets nobody).
func (s *Store) Aufraeumen() {
	fort := map[string]bool{}
	for _, d := range s.List() {
		weg := s.istFort(d)
		if s.verfallen(d) || weg && s.fort[d.ID] {
			protokoll.Printf("homes: devices: %s of %s forgotten (its person gone: %v)", protokoll.Wort(d.ID), d.UID, weg)
			s.Revoke(d.ID)
		} else if weg {
			fort[d.ID] = true
		}
	}
	s.fort = fort
}

// Pflegen runs Aufraeumen every so often until ctx ends.
func (s *Store) Pflegen(ctx context.Context, every time.Duration) {
	for ctx.Err() == nil {
		s.Aufraeumen()
		select {
		case <-ctx.Done():
		case <-time.After(every):
		}
	}
}

// Open loads (or starts) the store at dir/devices.json.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "devices.json")}
	b, err := os.ReadFile(s.path)
	if err == nil {
		if err := json.Unmarshal(b, &s.list); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return s, nil
}

func (s *Store) save() error {
	return jsonfile.Save(s.path, s.list)
}

func hash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// Mint creates a device and returns the one-time plaintext token.
func (s *Store) Mint(name, uid string) (Device, string, error) { return s.mint(name, uid, false) }

func (s *Store) mint(name, uid string, neu bool) (Device, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Device{}, "", err
	}
	token := app.TokenPrefix + base64.RawURLEncoding.EncodeToString(raw)
	id := make([]byte, 6)
	rand.Read(id)
	d := Device{ID: hex.EncodeToString(id), Name: strings.TrimSpace(name), UID: uid, Hash: hash(token), Created: s.now().UTC(), Neu: neu}
	if d.Name == "" {
		d.Name = "Telefon"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.list = append(s.list, d)
	return d, token, s.save()
}

// Gibt says whether the device id is still paired.
func (s *Store) Gibt(id string) bool {
	return slices.ContainsFunc(s.List(), func(d Device) bool { return d.ID == id })
}

// Lookup returns the device behind a bearer and notes the sighting; a lapsed
// one (Verfall) or one of a person who is gone is none.
// A bearer without app.TokenPrefix is no device, whatever devices.json holds
// (laib ADR 0022 §4).
func (s *Store) Lookup(bearer string) (Device, bool) {
	if !strings.HasPrefix(bearer, app.TokenPrefix) {
		return Device{}, false
	}
	h := hash(bearer)
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.list {
		if subtle.ConstantTimeCompare([]byte(s.list[i].Hash), []byte(h)) == 1 {
			if s.verfallen(s.list[i]) || s.istFort(s.list[i]) {
				return Device{}, false
			}
			if s.now().Sub(s.list[i].LastSeen) > time.Hour {
				s.list[i].LastSeen = s.now().UTC()
				s.save()
			}
			return s.list[i], true
		}
	}
	return Device{}, false
}

// Revoke forgets a device.
func (s *Store) Revoke(id string) error {
	s.mu.Lock()
	i := slices.IndexFunc(s.list, func(x Device) bool { return x.ID == id })
	if i < 0 {
		s.mu.Unlock()
		return protokoll.Errorf("no such device")
	}
	d := s.list[i]
	s.list = slices.Delete(s.list, i, i+1)
	err := s.save()
	s.mu.Unlock()
	if err == nil && s.Weg != nil {
		s.Weg(d)
	}
	return err
}

// List is every device, newest first.
func (s *Store) List() []Device {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append([]Device(nil), s.list...)
	sort.Slice(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out
}

// Gekoppelt is whether a person paired a phone (owner 2026-11-04: the
// Homes app's setup task is done then).
func Gekoppelt(s *Store) func(person string) bool {
	return func(person string) bool {
		return slices.ContainsFunc(s.List(), func(d Device) bool { return d.UID == person })
	}
}
