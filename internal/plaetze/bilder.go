package plaetze

import (
	"errors"
	"fmt"
	"math/cmplx"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The pictures the Hauskarte took before the house's setup moved to the
// Rundgang (owner 2026-12-21, Homes ADR 0008): a floor's plan is
// grundrisse/<floor>.jpg, its size and its alignment on a robot's map in
// grundrisse.json; a room's photos are raumfotos/<area>/<id>.jpg, each
// with a small <id>.klein.jpg beside it. Homes takes no new ones: it
// serves them to the Rundgang until the Rundgang has them all, then
// deletes them (BilderWeg).

// GrundrisseFile is the floors' plans: {"<floor>": Grundriss}.
const GrundrisseFile = "grundrisse.json"

// BildBytes is the most one picture Homes serves made smaller may have.
const BildBytes = 20 << 20

// ErrName is a floor, room or photo that is no name Homes keeps a file under.
var ErrName = errors.New("not a floor, room or photo name")

var (
	nameRE = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)               // HA's floor and area ids
	fotoRE = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}-[0-9a-f]{6}$`) // a photo's id: when, and a random tail
)

// Grundriss is a floor's plan: its size in pixels as kept, when it came,
// its alignment on a robot's map (nil: not aligned).
type Grundriss struct {
	Breite      int          `json:"breite"`
	Hoehe       int          `json:"hoehe"`
	Stand       time.Time    `json:"stand"`
	Ausrichtung *Ausrichtung `json:"ausrichtung,omitempty"`
}

// Ausrichtung lays a plan on a robot's map, a similarity: a point p of
// the plan, in units of the plan's width (y down), is S·rot(W)·p + (X, Y)
// on the map picture, in units of its width (y down; its height is Seite
// widths); with Spiegel the plan is turned over first, p's y taken as -y
// (S·rot(W)·conj(p) + (X, Y); robot maps can be mirror images of a plan,
// owner 2026-12-20). Sauger and Karte are the robot and its map, as its
// „Aktive Karte“ names it, the plan was aligned on. An alignment kept
// before Spiegel existed has none: it was not turned over.
type Ausrichtung struct {
	Sauger  string  `json:"sauger"`
	Karte   string  `json:"karte"`
	S       float64 `json:"s"`
	W       float64 `json:"w"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Seite   float64 `json:"seite"`
	Spiegel bool    `json:"spiegel,omitempty"`
}

// AufPlan is the map picture's point (x, y as fractions of its width and
// height, as a place keeps them) on the plan, in units of the plan's width
// (y down): the alignment taken back.
func (a Ausrichtung) AufPlan(x, y float64) complex128 {
	p := (complex(x, y*a.Seite) - complex(a.X, a.Y)) / cmplx.Rect(a.S, a.W)
	if a.Spiegel {
		return cmplx.Conj(p)
	}
	return p
}

// Grundrisse are the floors' plans. No file is none.
func (s *Store) Grundrisse() (map[string]Grundriss, error) {
	var all map[string]Grundriss
	if err := lies(filepath.Join(s.dir, GrundrisseFile), &all); err != nil {
		return nil, err
	}
	if all == nil {
		all = map[string]Grundriss{}
	}
	return all, nil
}

// GrundrissPfad is where etage's plan is kept (a name checked before).
func (s *Store) GrundrissPfad(etage string) string {
	return filepath.Join(s.dir, "grundrisse", etage+".jpg")
}

// Fotos are the room's photos' ids, oldest first. No folder is none.
func (s *Store) Fotos(raum string) ([]string, error) {
	if !nameRE.MatchString(raum) {
		return nil, ErrName
	}
	es, err := os.ReadDir(filepath.Join(s.dir, "raumfotos", raum))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	var out []string
	for _, e := range es {
		if id, ok := strings.CutSuffix(e.Name(), ".jpg"); ok && fotoRE.MatchString(id) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out, err
}

// FotoPfad is where a photo (or its thumbnail) is kept; "" for a room or
// id that is no name Homes keeps a file under.
func (s *Store) FotoPfad(raum, id string, klein bool) string {
	if !nameRE.MatchString(raum) || !fotoRE.MatchString(id) {
		return ""
	}
	return filepath.Join(s.dir, "raumfotos", raum, id+map[bool]string{true: ".klein"}[klein]+".jpg")
}

// BilderAlt is what Homes still keeps of the house's pictures, for the
// Rundgang to take once: each floor whose plan has its picture and its
// line in grundrisse.json, and each room with photos, their ids.
func (s *Store) BilderAlt() (map[string]Grundriss, map[string][]string, error) {
	gs, err := s.Grundrisse()
	if err != nil {
		return nil, nil, err
	}
	for etage := range gs {
		if _, err := os.Stat(s.GrundrissPfad(etage)); !nameRE.MatchString(etage) || err != nil {
			delete(gs, etage)
		}
	}
	fotos := map[string][]string{}
	es, err := os.ReadDir(filepath.Join(s.dir, "raumfotos"))
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	for _, e := range es {
		if ids, ferr := s.Fotos(e.Name()); e.IsDir() && ferr == nil && len(ids) > 0 {
			fotos[e.Name()] = ids
		}
	}
	return gs, fotos, err
}

// BilderWeg deletes the plans (their alignment with them) and the rooms'
// photos, all of them; how many plans and photos there were.
func (s *Store) BilderWeg() (plaene, fotos int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	gs, fs, err := s.BilderAlt()
	if err != nil {
		return 0, 0, err
	}
	for _, ids := range fs {
		fotos += len(ids)
	}
	for _, p := range []string{GrundrisseFile, "grundrisse", "raumfotos"} {
		err = errors.Join(err, os.RemoveAll(filepath.Join(s.dir, p)))
	}
	return len(gs), fotos, err
}

// Name says n is a floor or room Homes keeps pictures under.
func Name(n string) bool { return nameRE.MatchString(n) }

// schreiben puts b at path whole or not at all (written beside it, then
// renamed over it), its folder made, readable by Homes' user only.
func schreiben(path string, b []byte) error {
	if path == "" {
		return ErrName
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return os.Rename(tmp.Name(), path)
}
