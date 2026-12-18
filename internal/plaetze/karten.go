package plaetze

import (
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

// The robots' maps kept (owner 2026-12-18: „Die Karte von Robert sieht
// aus wie von der Fahrt im Büro“): HA's image shows only the map a robot
// has loaded, so Homes keeps the last picture of each of its maps, for
// the floor whose map is not loaded now: karten/<vacuum>/<map, its name
// in hex>.svg or .png, the file's time the picture's. A map deleted, or
// gone from the robot's „Aktive Karte“, takes its picture with it.

// KarteBild is a kept map picture: where it is, its type, when HA drew it.
type KarteBild struct {
	Pfad, Typ string
	Stand     time.Time
}

// kartenTypen are the pictures kept: HA's types and their files' endings.
var kartenTypen = map[string]string{"image/svg+xml": ".svg", "image/png": ".png"}

// kartePfad is where vacuum's map karte is kept with the ending ext; ""
// for a name Homes keeps no file under.
func (s *Store) kartePfad(vacuum, karte, ext string) string {
	if !ha.EntityRE.MatchString(vacuum) || karte == "" || len(karte) > 100 {
		return ""
	}
	return filepath.Join(s.dir, "karten", vacuum, hex.EncodeToString([]byte(karte))+ext)
}

// KarteBewahren keeps bild (typ, drawn at stand) as vacuum's map karte,
// in place of the one kept; the same picture again writes nothing.
func (s *Store) KarteBewahren(vacuum, karte string, bild []byte, typ string, stand time.Time) error {
	ext, ok := kartenTypen[typ]
	pfad := s.kartePfad(vacuum, karte, ext)
	if !ok || pfad == "" {
		return ErrName
	}
	if alt, ok := s.KarteBewahrt(vacuum, karte); ok && alt.Typ == typ && alt.Stand.Equal(stand) {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := schreiben(pfad, bild); err != nil {
		return err
	}
	if err := os.Chtimes(pfad, stand, stand); err != nil {
		return err
	}
	for t, e := range kartenTypen {
		if t != typ {
			_ = os.Remove(s.kartePfad(vacuum, karte, e))
		}
	}
	return nil
}

// KarteBewahrt is the picture kept of vacuum's map karte; false for none.
func (s *Store) KarteBewahrt(vacuum, karte string) (KarteBild, bool) {
	for typ, ext := range kartenTypen {
		pfad := s.kartePfad(vacuum, karte, ext)
		if fi, err := os.Stat(pfad); pfad != "" && err == nil {
			return KarteBild{Pfad: pfad, Typ: typ, Stand: fi.ModTime()}, true
		}
	}
	return KarteBild{}, false
}

// KarteWeg removes the picture kept of vacuum's map karte (its robot
// deleted it); none changes nothing.
func (s *Store) KarteWeg(vacuum, karte string) error {
	for _, ext := range kartenTypen {
		if pfad := s.kartePfad(vacuum, karte, ext); pfad != "" {
			if err := os.Remove(pfad); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}
	return nil
}

// KartenBehalten removes every picture kept of vacuum's maps that is not
// one of karten (the robot's maps now).
func (s *Store) KartenBehalten(vacuum string, karten []string) error {
	if !ha.EntityRE.MatchString(vacuum) {
		return ErrName
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	es, err := os.ReadDir(filepath.Join(s.dir, "karten", vacuum))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	for _, e := range es {
		name, _ := hex.DecodeString(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
		if !strings.HasPrefix(e.Name(), ".") && !slices.Contains(karten, string(name)) { // a picture being written starts with a dot
			if rerr := os.Remove(filepath.Join(s.dir, "karten", vacuum, e.Name())); rerr != nil {
				err = errors.Join(err, rerr)
			}
		}
	}
	return err
}
