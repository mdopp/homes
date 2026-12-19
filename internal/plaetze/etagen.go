package plaetze

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/jsonfile"
)

// EtagenFile is where each robot's maps are put on the house's floors
// (owner 2026-12-16: „zu den Hauskarten gehört natürlich auch die
// Etage“): {"<vacuum>": {"<map, as its „Aktive Karte“ names it>": "<HA's
// floor id>"}}, set by Homes where it is clear (Abgleichen), else by an admin.
const EtagenFile = "etagen.json"

// StandFile is what Homes decided itself about each robot's maps (owner
// 2026-12-19: „Mit den ganzen Infos kann das System doch fast alles selbst
// machen“): {"<vacuum>": {"<map>": {"etage": "<the floor Homes put it on>",
// "am": "<when>", "fehlt": "<since when the robot no longer reports it>"}}}.
// A map in it is judged: Homes does not decide its floor again.
const StandFile = "kartenstand.json"

// Vergessen is how long a map stays on its floor once its robot no longer reports it.
const Vergessen = 14 * 24 * time.Hour

// Stand is what Homes decided about one map: the floor it put it on and
// when, since when the robot no longer reports it.
type Stand struct {
	Etage string    `json:"etage,omitempty"`
	Am    time.Time `json:"am,omitzero"`
	Fehlt time.Time `json:"fehlt,omitzero"`
}

// maxKarten is the most maps one robot keeps here.
const maxKarten = 20

// Etagen are vacuum's maps → their floors. No file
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

// Staende are vacuum's maps Homes judged; no file is none.
func (s *Store) Staende(vacuum string) (map[string]Stand, error) {
	var all map[string]map[string]Stand
	err := lies(s.stand, &all)
	return all[vacuum], err
}

// Abgleichen puts vacuum's maps on the floors Homes decided (neu: map →
// floor, each judged then), notes since when the robot no longer reports
// a map that is on a floor (karten: the maps it reports) and takes each
// off its floor that it has not reported for Vergessen, returning those.
// A judged map on no floor that the robot no longer reports is dropped.
func (s *Store) Abgleichen(vacuum string, karten []string, neu map[string]string, jetzt time.Time) ([]string, error) {
	if !ha.EntityRE.MatchString(vacuum) {
		return nil, ErrName
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	etagen, err := s.etagenAlle()
	all := map[string]map[string]Stand{}
	if err = errors.Join(err, lies(s.stand, &all)); err != nil {
		return nil, err
	}
	if etagen[vacuum] == nil {
		etagen[vacuum] = map[string]string{}
	}
	if all[vacuum] == nil {
		all[vacuum] = map[string]Stand{}
	}
	m, st := etagen[vacuum], all[vacuum]
	vorher := fmt.Sprint(m, st)
	for k, f := range neu {
		m[k], st[k] = f, Stand{Etage: f, Am: jetzt}
	}
	var weg []string
	for k := range m {
		x, hatte := st[k]
		switch {
		case slices.Contains(karten, k):
			x.Fehlt = time.Time{}
		case x.Fehlt.IsZero():
			x.Fehlt = jetzt
		case jetzt.Sub(x.Fehlt) >= Vergessen:
			delete(m, k)
			weg = append(weg, k)
		}
		if hatte || x != (Stand{}) {
			st[k] = x
		}
	}
	for k := range st {
		if _, da := m[k]; !da && !slices.Contains(karten, k) {
			delete(st, k)
		}
	}
	if fmt.Sprint(m, st) == vorher {
		return nil, nil
	}
	return weg, errors.Join(jsonfile.Save(s.etagen, etagen), jsonfile.Save(s.stand, all))
}
