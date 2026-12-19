package plaetze

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"math/cmplx"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/kontaktantwort"
)

// The Hauskarte's pictures (owner 2026-12-18: „Grundriss hinzufügen“ per
// floor, „Foto machen“ per room), for the house's 3D world later: they
// stay in Homes' data folder, on the box. A floor's plan is
// grundrisse/<floor>.jpg, its size and its alignment on a robot's map in
// grundrisse.json; a room's photos are raumfotos/<area>/<id>.jpg, each
// with a small <id>.klein.jpg beside it. Every picture is kept as a new
// JPEG made from its pixels alone (kontaktantwort.Bild): nothing of the
// file (EXIF, where it was taken) stays.

// GrundrisseFile is the floors' plans: {"<floor>": Grundriss}.
const GrundrisseFile = "grundrisse.json"

// BildBytes is the most one uploaded picture may have; BildKante the
// longer side it is kept at, KleinKante its thumbnail's; MaxFotos the
// most photos of one room.
const (
	BildBytes  = 20 << 20
	BildKante  = 2048
	KleinKante = 320
	MaxFotos   = 30
)

// ErrKeinGrundriss is an alignment of a floor without a plan; ErrName a
// floor, room or photo that is no name Homes keeps a file under.
var (
	ErrKeinGrundriss = errors.New("no floor plan")
	ErrName          = errors.New("not a floor, room or photo name")
)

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
// widths). Sauger and Karte are the robot and its map, as its „Aktive
// Karte“ names it, the plan was aligned on.
type Ausrichtung struct {
	Sauger string  `json:"sauger"`
	Karte  string  `json:"karte"`
	S      float64 `json:"s"`
	W      float64 `json:"w"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Seite  float64 `json:"seite"`
}

// NeueAusrichtung is the similarity that takes the plan's points g1, g2
// to the map's k1, k2; false when either pair lies too close together.
func NeueAusrichtung(g1, g2, k1, k2 complex128) (Ausrichtung, bool) {
	if cmplx.Abs(g2-g1) < 0.02 || cmplx.Abs(k2-k1) < 0.02 {
		return Ausrichtung{}, false
	}
	a := (k2 - k1) / (g2 - g1)
	t := k1 - a*g1
	return Ausrichtung{S: cmplx.Abs(a), W: cmplx.Phase(a), X: real(t), Y: imag(t)}, true
}

// AufPlan is the map picture's point (x, y as fractions of its width and
// height, as a place keeps them) on the plan, in units of the plan's width
// (y down): the alignment taken back.
func (a Ausrichtung) AufPlan(x, y float64) complex128 {
	return (complex(x, y*a.Seite) - complex(a.X, a.Y)) / cmplx.Rect(a.S, a.W)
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

// GrundrissSetzen keeps b as etage's plan, in place of one there was
// (its alignment goes with it). A picture Homes cannot read is
// kontaktantwort.ErrFoto.
func (s *Store) GrundrissSetzen(etage string, b []byte, jetzt time.Time) error {
	if !nameRE.MatchString(etage) {
		return ErrName
	}
	jpg, err := kontaktantwort.Bild(b, BildBytes, BildKante)
	if err != nil {
		return err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(jpg))
	if err != nil {
		return err
	}
	return s.grundrissAendern(etage, func(all map[string]Grundriss) error {
		all[etage] = Grundriss{Breite: cfg.Width, Hoehe: cfg.Height, Stand: jetzt.UTC()}
		return schreiben(s.GrundrissPfad(etage), jpg)
	})
}

// Ausrichten keeps a as etage's alignment.
func (s *Store) Ausrichten(etage string, a Ausrichtung) error {
	return s.grundrissAendern(etage, func(all map[string]Grundriss) error {
		g, ok := all[etage]
		if !ok {
			return ErrKeinGrundriss
		}
		g.Ausrichtung = &a
		all[etage] = g
		return nil
	})
}

// GrundrissWeg removes etage's plan; none changes nothing.
func (s *Store) GrundrissWeg(etage string) error {
	return s.grundrissAendern(etage, func(all map[string]Grundriss) error {
		delete(all, etage)
		if err := os.Remove(s.GrundrissPfad(etage)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	})
}

// grundrissAendern changes the plans' file by f, one change at a time.
func (s *Store) grundrissAendern(etage string, f func(map[string]Grundriss) error) error {
	if !nameRE.MatchString(etage) {
		return ErrName
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	all, err := s.Grundrisse()
	if err == nil {
		err = f(all)
	}
	if err != nil {
		return err
	}
	return jsonfile.Save(filepath.Join(s.dir, GrundrisseFile), all)
}

// GrundrissPfad is where etage's plan is kept (a name checked before).
func (s *Store) GrundrissPfad(etage string) string {
	return filepath.Join(s.dir, "grundrisse", etage+".jpg")
}

// FotoSetzen keeps b as a new photo of the room raum, its id returned.
// One past MaxFotos is ErrFull, a picture Homes cannot read
// kontaktantwort.ErrFoto.
func (s *Store) FotoSetzen(raum string, b []byte, jetzt time.Time) (string, error) {
	have, err := s.Fotos(raum)
	if err != nil {
		return "", err
	}
	if len(have) >= MaxFotos {
		return "", ErrFull
	}
	jpg, err := kontaktantwort.Bild(b, BildBytes, BildKante)
	if err != nil {
		return "", err
	}
	klein, err := kontaktantwort.Bild(jpg, BildBytes, KleinKante)
	if err != nil {
		return "", err
	}
	tail := make([]byte, 3)
	_, _ = rand.Read(tail)
	id := jetzt.UTC().Format("20060102-150405") + "-" + hex.EncodeToString(tail)
	if err := schreiben(s.FotoPfad(raum, id, true), klein); err != nil {
		return "", err
	}
	return id, schreiben(s.FotoPfad(raum, id, false), jpg)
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

// FotoWeg removes one photo of the room; one not there changes nothing.
func (s *Store) FotoWeg(raum, id string) error {
	if !nameRE.MatchString(raum) || !fotoRE.MatchString(id) {
		return ErrName
	}
	for _, klein := range []bool{false, true} {
		if err := os.Remove(s.FotoPfad(raum, id, klein)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// FotoPfad is where a photo (or its thumbnail) is kept; "" for a room or
// id that is no name Homes keeps a file under.
func (s *Store) FotoPfad(raum, id string, klein bool) string {
	if !nameRE.MatchString(raum) || !fotoRE.MatchString(id) {
		return ""
	}
	return filepath.Join(s.dir, "raumfotos", raum, id+map[bool]string{true: ".klein"}[klein]+".jpg")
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
