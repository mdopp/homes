// Package player is where each person stopped listening, for the app's
// player (owner 2026-12-24): an episode by its podcast's feed and its own id
// there (the phone loads both from the publisher, the box holds neither), an
// audiobook by its id on the shelf (package buecher), its position over the
// whole book. The store is hoeren.json in HOMES_DATA, by person.
package player

import (
	"cmp"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// File is the store's name in HOMES_DATA.
const File = "hoeren.json"

const (
	hoechstens = 3000 // positions kept per person, the oldest go first
	langText   = 2000 // bytes of a feed's address, an episode's id or a title
)

// ErrStelle is a position that names nothing Homes can keep.
var ErrStelle = protokoll.Errorf("Diese Stelle kann Homes sich nicht merken.")

// Stelle is where a person stopped: in the episode Folge of Feed, or in the
// book Buch, Sekunden of Dauer, last heard Am (Unix milliseconds).
type Stelle struct {
	Feed     string  `json:"feed,omitempty"`
	Folge    string  `json:"folge,omitempty"`
	Buch     string  `json:"buch,omitempty"`
	Titel    string  `json:"titel,omitempty"`
	Sekunden float64 `json:"sekunden"`
	Dauer    float64 `json:"dauer"`
	Fertig   bool    `json:"fertig"`
	Am       int64   `json:"am_ms"`
}

func (s Stelle) gleiche(o Stelle) bool {
	return s.Feed == o.Feed && s.Folge == o.Folge && s.Buch == o.Buch
}

func (s Stelle) gueltig() bool {
	podcast, buch := s.Feed != "" && s.Folge != "" && s.Buch == "", s.Buch != "" && s.Feed == "" && s.Folge == ""
	for _, z := range []float64{s.Sekunden, s.Dauer} {
		if math.IsNaN(z) || z < 0 || z > 1e7 {
			return false
		}
	}
	return (podcast || buch) && max(len(s.Feed), len(s.Folge), len(s.Buch), len(s.Titel)) <= langText && s.Am > 0
}

// Service is the store and the shelf of audiobooks.
type Service struct {
	Regal *buecher.Regal   // nil: no audiobooks
	Now   func() time.Time // tests; nil: time.Now

	path string
	mu   sync.Mutex
}

// Open is the service with its store in dir.
func Open(r *buecher.Regal, dir string) *Service {
	return &Service{Regal: r, path: filepath.Join(dir, File)}
}

func (s *Service) load() (map[string][]Stelle, error) {
	st := map[string][]Stelle{}
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &st)
	}
	return st, err
}

// Folgen are the person's episodes with a position, last heard first.
func (s *Service) Folgen(person string) ([]Stelle, error) {
	alle, err := s.stellen(person)
	return slices.DeleteFunc(alle, func(x Stelle) bool { return x.Feed == "" }), err
}

func (s *Service) stellen(person string) ([]Stelle, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	alle := slices.Clone(st[person])
	slices.SortStableFunc(alle, func(a, b Stelle) int { return cmp.Compare(b.Am, a.Am) })
	return alle, nil
}

// Merken keeps where the person stopped and answers what stands: n, or the
// one heard later on another phone.
func (s *Service) Merken(person string, n Stelle) (Stelle, error) {
	jetzt := time.Now
	if s.Now != nil {
		jetzt = s.Now
	}
	n.Am = min(n.Am, jetzt().UnixMilli()) // a phone's clock ahead must not win for good
	if person == "" || !n.gueltig() {
		return Stelle{}, ErrStelle
	}
	if n.Buch != "" {
		if _, err := s.Eines(n.Buch); errors.Is(err, buecher.ErrKeinBuch) { // a shelf that cannot be read now takes nobody's place
			return Stelle{}, err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.load()
	if err != nil {
		return Stelle{}, err
	}
	alle := st[person]
	if i := slices.IndexFunc(alle, n.gleiche); i >= 0 {
		if alle[i].Am > n.Am {
			return alle[i], nil
		}
		alle = slices.Delete(alle, i, i+1)
	}
	alle = append(alle, n)
	if len(alle) > hoechstens {
		slices.SortStableFunc(alle, func(a, b Stelle) int { return cmp.Compare(a.Am, b.Am) })
		alle = alle[len(alle)-hoechstens:]
	}
	st[person] = alle
	return n, jsonfile.Save(s.path, st)
}

// Eines is one book of the shelf.
func (s *Service) Eines(id string) (buecher.Buch, error) {
	if s.Regal == nil {
		return buecher.Buch{}, buecher.ErrKeinBuch
	}
	return s.Regal.Eines(id)
}

// Buch is an audiobook and where the person stopped in it; Stelle nil: not begun.
type Buch struct {
	buecher.Buch
	Stelle *Stelle
}

// Buecher are the audiobooks by title, each with the person's place in it.
func (s *Service) Buecher(person string) ([]Buch, error) {
	if s.Regal == nil {
		return nil, nil
	}
	alle, err := s.stellen(person)
	if err != nil {
		return nil, err
	}
	bs, err := s.Regal.Alle()
	if err != nil {
		return nil, err
	}
	out := make([]Buch, 0, len(bs))
	for _, b := range bs {
		x := Buch{Buch: b}
		if i := slices.IndexFunc(alle, func(st Stelle) bool { return st.Buch == b.ID }); i >= 0 {
			x.Stelle = &alle[i]
		}
		out = append(out, x)
	}
	return out, nil
}

// Gehoerte are the n books the person listened to last, the last first.
func (s *Service) Gehoerte(person string, n int) ([]Buch, error) {
	bs, err := s.Buecher(person)
	bs = slices.DeleteFunc(bs, func(b Buch) bool { return b.Stelle == nil || b.Stelle.Sekunden <= 0 && !b.Stelle.Fertig })
	slices.SortStableFunc(bs, func(a, b Buch) int { return cmp.Compare(b.Stelle.Am, a.Stelle.Am) })
	return bs[:min(n, len(bs))], err
}

// HatBuch is the title of the shelf's book that is the one asked for.
func (s *Service) HatBuch(title string, plain func(string) string) (string, bool, error) {
	if s.Regal == nil {
		return "", false, nil
	}
	return s.Regal.HatBuch(title, plain)
}
