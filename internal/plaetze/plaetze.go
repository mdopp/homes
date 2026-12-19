// Package plaetze is where each device sits on the Hauskarte (owner
// 2026-12-16): placed once by dragging it onto the robot's map, the
// house's, not a person's. The store is one file in Homes' data folder,
// plaetze.json: {"<entity id>": {"x": 0.42, "y": 0.31, "karte": "<the
// map's image entity>", "etage": "<HA's floor id>"}} — x and y as
// fractions of the map's width and height; the map and the floor named,
// as one robot's image shows the map of whichever floor it is on. A place
// without a floor is on the robot's own floor (placed before floors, or
// in a house without any). Which floor each of a robot's maps is on is a
// second file, etagen.json (Etagen); what Homes decided itself about the
// maps a third, kartenstand.json (Abgleichen). Homes reads them on each ask.
package plaetze

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"sync"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/jsonfile"
)

// File is the store's name in Homes' data folder.
const File = "plaetze.json"

// maxBytes is the most of the file Homes reads; a house's devices are a few kilobytes.
const maxBytes = 1 << 20

// Max is the most devices one house places.
const Max = 300

// ErrFull is a new place past Max; ErrNotOnMap a place off its map or a
// name that is no entity id.
var (
	ErrFull     = errors.New("too many places")
	ErrNotOnMap = errors.New("not a place on a map")
)

// Platz is one device's place: X and Y in 0..1 of the map, Karte the
// map's image entity, Etage its floor ("" the robot's own).
type Platz struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Karte string  `json:"karte"`
	Etage string  `json:"etage,omitempty"`
}

// Store is the places file in Homes' data folder.
type Store struct {
	path, etagen, stand, dir string
	mu                       sync.Mutex // one write at a time; a read needs none (a write replaces the file whole)
}

// Open names the store in dir; the files need not be there.
func Open(dir string) *Store {
	return &Store{path: filepath.Join(dir, File), etagen: filepath.Join(dir, EtagenFile), stand: filepath.Join(dir, StandFile), dir: dir}
}

// auf says p is on the map karte, on the floor etage; eigene: etage is
// the robot's own floor, where a place without a floor is.
func auf(p Platz, karte, etage string, eigene bool) bool {
	return p.Karte == karte && (p.Etage == etage || eigene && p.Etage == "")
}

// Auf are the places on the map karte on the floor etage (eigene: the
// robot's own floor, with the places that name none): entity → its
// place. Entries that are not an entity id or not inside the map are
// left out. No file is none; a file that does not read is an error, never "none".
func (s *Store) Auf(karte, etage string, eigene bool) (map[string]Platz, error) {
	all, err := s.read()
	if err != nil {
		return nil, err
	}
	out := map[string]Platz{}
	for id, p := range all {
		if auf(p, karte, etage, eigene) && ha.EntityRE.MatchString(id) && gueltig(p) {
			out[id] = p
		}
	}
	return out, nil
}

// Alle are every device's place, on whichever map and floor (the
// Rundgang's); entries that are not an entity id or not on a map left out.
func (s *Store) Alle() (map[string]Platz, error) {
	all, err := s.read()
	maps.DeleteFunc(all, func(id string, p Platz) bool { return !ha.EntityRE.MatchString(id) || !gueltig(p) })
	return all, err
}

// gueltig says p lies on its map.
func gueltig(p Platz) bool {
	return p.X >= 0 && p.X <= 1 && p.Y >= 0 && p.Y <= 1 && !math.IsNaN(p.X) && !math.IsNaN(p.Y) && ha.EntityRE.MatchString(p.Karte)
}

// Setze puts entity at p (moving it if it had a place). A place off the
// map or a name that is no entity id (ErrNotOnMap), one past Max
// (ErrFull) or a file that does not read is an error, and the file stays
// as it was.
func (s *Store) Setze(entity string, p Platz) error {
	if !ha.EntityRE.MatchString(entity) || !gueltig(p) {
		return fmt.Errorf("%q at %v: %w", entity, p, ErrNotOnMap)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	all, err := s.read()
	if err != nil {
		return err
	}
	if _, had := all[entity]; !had && len(all) >= Max {
		return ErrFull
	}
	all[entity] = Platz{X: math.Round(p.X*10000) / 10000, Y: math.Round(p.Y*10000) / 10000, Karte: p.Karte, Etage: p.Etage}
	return jsonfile.Save(s.path, all)
}

// Weg takes entity off the map; one without a place changes nothing.
func (s *Store) Weg(entity string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	all, err := s.read()
	if err != nil {
		return err
	}
	if _, ok := all[entity]; !ok {
		return nil
	}
	delete(all, entity)
	return jsonfile.Save(s.path, all)
}

// Leeren takes every device off the map karte on the floor etage (its
// robot drew it anew, owner 2026-12-16; eigene as for Auf): the others'
// places stay. None there changes nothing.
func (s *Store) Leeren(karte, etage string, eigene bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	all, err := s.read()
	if err != nil {
		return err
	}
	n := len(all)
	maps.DeleteFunc(all, func(_ string, p Platz) bool { return auf(p, karte, etage, eigene) })
	if len(all) == n {
		return nil
	}
	return jsonfile.Save(s.path, all)
}

// read is the whole file; no file is an empty map.
func (s *Store) read() (map[string]Platz, error) {
	var all map[string]Platz
	if err := lies(s.path, &all); err != nil {
		return nil, err
	}
	if all == nil {
		all = map[string]Platz{}
	}
	return all, nil
}

// lies reads the JSON file path into out; no file leaves out as it is.
func lies(path string, out any) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return err
	}
	if len(b) > maxBytes {
		return fmt.Errorf("%s is larger than %d bytes", path, maxBytes)
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
