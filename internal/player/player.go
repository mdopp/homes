// Package player is where each person stopped listening, for the app's
// player (owner 2026-12-24): an episode by its podcast's feed and its own id
// there (the phone loads both from the publisher, the box holds neither), an
// audiobook by Audiobookshelf's id, its position over the whole book. The
// store is hoeren.json in HOMES_DATA, by person. A book's position is the
// person's own in Audiobookshelf too (abs.Konten), so what they heard there
// goes on here and the other way round; without an account there, or while
// Audiobookshelf is silent, Homes' own stands.
package player

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/abs"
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

// Service is the store and the people's accounts in Audiobookshelf.
type Service struct {
	Konten *abs.Konten
	Now    func() time.Time // tests; nil: time.Now

	path string
	mu   sync.Mutex
}

// Open is the service with its store in dir.
func Open(c *abs.Client, dir string) *Service {
	return &Service{Konten: &abs.Konten{ABS: c}, path: filepath.Join(dir, File)}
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
// one heard later on another phone (or, a book, in Audiobookshelf).
func (s *Service) Merken(ctx context.Context, person string, n Stelle) (Stelle, error) {
	jetzt := time.Now
	if s.Now != nil {
		jetzt = s.Now
	}
	n.Am = min(n.Am, jetzt().UnixMilli()) // a phone's clock ahead must not win for good
	if person == "" || !n.gueltig() {
		return Stelle{}, ErrStelle
	}
	if n.Buch != "" {
		if dort, err := s.abgleichen(ctx, person, n); errors.Is(err, abs.ErrKeinBuch) {
			return Stelle{}, err
		} else if err != nil { // Homes keeps it; the next one after it carries it over
			protokoll.Printf("homes: hoeren: Audiobookshelf did not take a position: %v", err)
		} else {
			n = dort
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

// abgleichen brings a book's position to the person's Audiobookshelf account,
// or answers the later one that stands there.
func (s *Service) abgleichen(ctx context.Context, person string, n Stelle) (Stelle, error) {
	err := s.Konten.Als(ctx, person, func(c *abs.Client, eigen bool) error {
		if !eigen { // no account there: Homes keeps it, for a book there is
			_, _, err := c.Hoerbuch(ctx, n.Buch)
			return err
		}
		dort, da, err := c.Stand(ctx, n.Buch)
		if err != nil {
			return err
		}
		if da && dort.Am.UnixMilli() > n.Am {
			n = ausStand(n, dort)
			return nil
		}
		return c.SetzeStand(ctx, n.Buch, abs.Stand{Sekunden: n.Sekunden, Dauer: n.Dauer, Fertig: n.Fertig, Am: time.UnixMilli(n.Am)})
	})
	return n, err
}

func ausStand(n Stelle, d abs.Stand) Stelle {
	n.Sekunden, n.Dauer, n.Fertig, n.Am = d.Sekunden, cmp.Or(d.Dauer, n.Dauer), d.Fertig, d.Am.UnixMilli()
	return n
}

// Buch is an audiobook and where the person stopped in it; Stelle nil: not begun.
type Buch struct {
	abs.Buch
	Stelle *Stelle
}

// Buecher are the audiobooks the person may hear, by title, each with the
// later of the two positions.
func (s *Service) Buecher(ctx context.Context, person string) ([]Buch, error) {
	alle, err := s.stellen(person)
	if err != nil {
		return nil, err
	}
	var bs []abs.Buch
	dort := map[string]abs.Stand{}
	err = s.Konten.Als(ctx, person, func(c *abs.Client, eigen bool) (err error) {
		if bs, err = c.Hoerbuecher(ctx); err == nil && eigen {
			dort, err = c.Staende(ctx)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	out := make([]Buch, 0, len(bs))
	for _, b := range bs {
		x := Buch{Buch: b}
		if i := slices.IndexFunc(alle, func(st Stelle) bool { return st.Buch == b.ID }); i >= 0 {
			x.Stelle = &alle[i]
		}
		if d, da := dort[b.ID]; da && (d.Sekunden > 0 || d.Fertig) && (x.Stelle == nil || d.Am.UnixMilli() > x.Stelle.Am) {
			st := ausStand(Stelle{Buch: b.ID, Dauer: b.Dauer}, d)
			x.Stelle = &st
		}
		out = append(out, x)
	}
	return out, nil
}
