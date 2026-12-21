// Package plaetze is what Homes kept of the house model before it moved to
// the Rundgang (owner 2026-12-21, Homes ADR 0008: Homes holds none): where
// each device sat on the Hauskarte, plaetze.json {"<entity id>": {"x":
// 0.42, "y": 0.31, "karte": "<the map's image entity>", "etage": "<HA's
// floor id>"}} (x and y fractions of the map's width and height); which
// floor each robot map lay on, etagen.json; what Homes decided itself about
// the maps, kartenstand.json; the pictures it kept of the maps, karten/;
// the plans and room photos (bilder.go). Homes writes none of them any
// more: it serves them to the Rundgang once (/intern/rundgang/hausmodell-alt,
// /intern/rundgang/bilder-alt), which takes them over, and then deletes them
// (HausmodellWeg, BilderWeg).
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
)

// File is the store's name in Homes' data folder.
const File = "plaetze.json"

// maxBytes is the most of the file Homes reads; a house's devices are a few kilobytes.
const maxBytes = 1 << 20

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
	mu                       sync.Mutex // one deletion at a time
}

// Open names the store in dir; the files need not be there.
func Open(dir string) *Store {
	return &Store{path: filepath.Join(dir, File), etagen: filepath.Join(dir, EtagenFile), stand: filepath.Join(dir, StandFile), dir: dir}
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
