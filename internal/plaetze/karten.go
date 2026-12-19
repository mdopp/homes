package plaetze

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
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

// KartenID is how map karte is named to the Rundgang (laib-apps
// apps/rundgang, its haus.json's `roboterkarte`): its name in hex, as its
// kept file is called.
func KartenID(karte string) string { return hex.EncodeToString([]byte(karte)) }

// KarteAuf is a robot's map put on a floor whose picture Homes keeps.
type KarteAuf struct {
	Sauger, Karte string
	Bild          KarteBild
}

// KartenAuf are the maps put on floor etage (etagen.json, an admin's or
// Homes' own decision) that Homes keeps a picture of, by robot and map;
// none for none or a file that does not read.
func (s *Store) KartenAuf(etage string) []KarteAuf {
	all, err := s.etagenAlle()
	if err != nil || etage == "" {
		return nil
	}
	var out []KarteAuf
	for v, m := range all {
		for k, f := range m {
			if kb, ok := s.KarteBewahrt(v, k); ok && f == etage {
				out = append(out, KarteAuf{Sauger: v, Karte: k, Bild: kb})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Sauger+"\x00"+out[i].Karte < out[j].Sauger+"\x00"+out[j].Karte })
	return out
}

// svgPNG is the PNG a robot's SVG carries (deebot-client draws one).
var svgPNG = regexp.MustCompile(`href="data:image/png;base64,([A-Za-z0-9+/=\s]+)"`)

// Groesse is the size of the kept picture in its pixels: a PNG's, an SVG's
// embedded PNG's; false when it has none that reads. Only its header is
// read: what its pixels mean is the Rundgang's (ADR 0008).
func (kb KarteBild) Groesse() ([2]int, bool) {
	b, err := os.ReadFile(kb.Pfad)
	if err != nil {
		return [2]int{}, false
	}
	if kb.Typ == "image/svg+xml" {
		m := svgPNG.FindSubmatch(b)
		if m == nil {
			return [2]int{}, false
		}
		if b, err = base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(m[1])), "")); err != nil {
			return [2]int{}, false
		}
	}
	c, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width <= 0 || c.Height <= 0 {
		return [2]int{}, false
	}
	return [2]int{c.Width, c.Height}, true
}
