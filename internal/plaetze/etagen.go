package plaetze

import (
	"fmt"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/jsonfile"
)

// EtagenFile is where each robot's maps are put on the house's floors
// (owner 2026-12-16: „zu den Hauskarten gehört natürlich auch die
// Etage“): {"<vacuum>": {"<map, as its „Aktive Karte“ names it>": "<HA's
// floor id>"}}. An admin sets it once; a map not in it is on the floor of
// the robot's own room.
const EtagenFile = "etagen.json"

// maxKarten is the most maps one robot keeps here.
const maxKarten = 20

// Etagen are vacuum's maps → their floors, as an admin set them. No file
// is none; a file that does not read is an error.
func (s *Store) Etagen(vacuum string) (map[string]string, error) {
	all, err := s.etagenAlle()
	if err != nil {
		return nil, err
	}
	out := all[vacuum]
	if out == nil {
		out = map[string]string{}
	}
	return out, nil
}

// SetzeEtage puts vacuum's map karte on the floor etage ("": back on the
// robot's own floor). A name that is no vacuum, an empty map, or a file
// that does not read is an error, and the file stays as it was.
func (s *Store) SetzeEtage(vacuum, karte, etage string) error {
	if !ha.EntityRE.MatchString(vacuum) || karte == "" || len(karte) > 100 || len(etage) > 100 {
		return fmt.Errorf("%q's map %q on %q: %w", vacuum, karte, etage, ErrNotOnMap)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	all, err := s.etagenAlle()
	if err != nil {
		return err
	}
	m := all[vacuum]
	if m == nil {
		m = map[string]string{}
		all[vacuum] = m
	}
	if _, had := m[karte]; !had && len(m) >= maxKarten {
		return ErrFull
	}
	if etage == "" {
		delete(m, karte)
	} else {
		m[karte] = etage
	}
	return jsonfile.Save(s.etagen, all)
}

// etagenAlle is the whole file; no file is an empty map.
func (s *Store) etagenAlle() (map[string]map[string]string, error) {
	var all map[string]map[string]string
	if err := lies(s.etagen, &all); err != nil {
		return nil, err
	}
	if all == nil {
		all = map[string]map[string]string{}
	}
	return all, nil
}
