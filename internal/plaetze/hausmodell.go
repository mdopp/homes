package plaetze

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

// Alt is what Homes kept of the house model, for the Rundgang to take once
// (owner 2026-12-21, ADR 0008): etagen.json, kartenstand.json and
// plaetze.json as they are ({} for a file that is not there), and each map
// picture kept: its robot, its map's name, its type, when it was drawn.
type Alt struct {
	Etagen      json.RawMessage `json:"etagen"`
	Kartenstand json.RawMessage `json:"kartenstand"`
	Plaetze     json.RawMessage `json:"plaetze"`
	Karten      []AltKarte      `json:"karten"`
}

// AltKarte is one map picture kept.
type AltKarte struct {
	Sauger string    `json:"sauger"`
	Karte  string    `json:"karte"`
	Typ    string    `json:"typ"`
	Stand  time.Time `json:"stand"`
}

// HausmodellAlt is what there still is; false when none of it is there
// (taken over, or never made). A file that does not read is an error.
func (s *Store) HausmodellAlt() (Alt, bool, error) {
	a := Alt{Karten: []AltKarte{}}
	da := false
	for _, f := range []struct {
		pfad string
		in   *json.RawMessage
	}{{s.etagen, &a.Etagen}, {s.stand, &a.Kartenstand}, {s.path, &a.Plaetze}} {
		if err := lies(f.pfad, f.in); err != nil {
			return Alt{}, false, err
		}
		da = da || *f.in != nil
		if *f.in == nil {
			*f.in = json.RawMessage(`{}`)
		}
	}
	vs, err := os.ReadDir(filepath.Join(s.dir, "karten"))
	if errors.Is(err, os.ErrNotExist) {
		return a, da, nil
	}
	for _, v := range vs {
		es, _ := os.ReadDir(filepath.Join(s.dir, "karten", v.Name()))
		for _, e := range es {
			if k, ok := s.altKarte(v.Name(), e.Name()); ok {
				a.Karten = append(a.Karten, k)
			}
		}
	}
	slices.SortFunc(a.Karten, func(x, y AltKarte) int { return strings.Compare(x.Sauger+"\x00"+x.Karte, y.Sauger+"\x00"+y.Karte) })
	return a, da || len(a.Karten) > 0, err
}

// altKarte is the picture file datei of vacuum's map; false for a file that is none (a name Homes keeps none
// under, one being written, another type).
func (s *Store) altKarte(vacuum, datei string) (AltKarte, bool) {
	name, err := hex.DecodeString(strings.TrimSuffix(datei, filepath.Ext(datei)))
	if err != nil || !ha.EntityRE.MatchString(vacuum) || strings.HasPrefix(datei, ".") {
		return AltKarte{}, false
	}
	kb, ok := s.KarteBewahrt(vacuum, string(name))
	if !ok || filepath.Base(kb.Pfad) != datei {
		return AltKarte{}, false
	}
	return AltKarte{Sauger: vacuum, Karte: string(name), Typ: kb.Typ, Stand: kb.Stand.UTC()}, true
}

// KarteAlt is the picture kept of vacuum's map whose name is id in hex; false for none.
func (s *Store) KarteAlt(vacuum, id string) (KarteBild, bool) {
	name, err := hex.DecodeString(id)
	if err != nil || id != strings.ToLower(id) {
		return KarteBild{}, false
	}
	return s.KarteBewahrt(vacuum, string(name))
}

// HausmodellWeg deletes etagen.json, kartenstand.json, plaetze.json and the map pictures; how many places and
// pictures there were.
func (s *Store) HausmodellWeg() (plaetze, karten int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, _, err := s.HausmodellAlt()
	if err != nil {
		return 0, 0, err
	}
	var ps map[string]json.RawMessage
	_ = json.Unmarshal(a.Plaetze, &ps)
	for _, p := range []string{s.etagen, s.stand, s.path, filepath.Join(s.dir, "karten")} {
		err = errors.Join(err, os.RemoveAll(p))
	}
	return len(ps), len(a.Karten), err
}
