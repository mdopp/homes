package mix

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/listenbrainz"
	"github.com/mdopp/homes/internal/musicbrainz"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
)

// „Was magst du?“ (owner 2026-12-25: „Es sollte auch vorher fragen was
// mich interessiert“): the person taps bands, from what they hear and from
// the collection; after each tap come bands other people hear along with
// it (ListenBrainz). What is tapped leads the mix.

const (
	jeSeite     = 12 // bands offered at a time
	jeTipp      = 4  // more after each tap
	aehnlichAlt = 60 * 24 * time.Hour
	aehnlichDat = "musik-aehnlich.json"
	tippWait    = 10 * time.Second // a tap waits no longer for the bands near it
)

// ErrUnbekannt: no band of that name, neither here nor in MusicBrainz.
var ErrUnbekannt = protokoll.Errorf("keine Band mit diesem Namen")

// Aehnlich says which bands are heard along with one (listenbrainz.Client).
type Aehnlich interface {
	Aehnlich(ctx context.Context, mbid string) ([]listenbrainz.Band, error)
	MeistGehoert(ctx context.Context, mbid string) ([]string, error)
	Frisch(ctx context.Context) ([]listenbrainz.Neu, error)
}

// Bandsuche finds a band by its name (musicbrainz.Client).
type Bandsuche interface {
	Band(ctx context.Context, name string) (anzeige, mbid string, err error)
	Titel(ctx context.Context, ids []string) (map[string]string, error)
	Namen(ctx context.Context, ids []string) (map[string][]string, error)
}

// Band is one offered, and whether the person tapped it.
type Band struct {
	Name string `json:"name"`
	MBID string `json:"mbid,omitempty"`
	Mag  bool   `json:"mag,omitempty"`
}

// Mag are the names of the bands the person tapped.
func (st Stand) Mag() (out []string) {
	for _, b := range st.Bands {
		if b.Mag {
			out = append(out, b.Name)
		}
	}
	return out
}

// mag is 1 for a band the person tapped, -1 for one that is not theirs.
func (st Stand) mag(name string) int {
	if slices.ContainsFunc(st.Nein, func(n string) bool { return namen.Plain(n) == namen.Plain(name) }) {
		return -1
	}
	if i := slices.IndexFunc(st.Bands, gleich(name)); i >= 0 && st.Bands[i].Mag {
		return 1
	}
	return 0
}

// vorn puts b first among the offered, and no longer among the unwanted.
func (st *Stand) vorn(b Band) {
	st.Bands = slices.Insert(slices.DeleteFunc(st.Bands, gleich(b.Name)), 0, b)
	st.Nein = slices.DeleteFunc(st.Nein, func(n string) bool { return namen.Plain(n) == namen.Plain(b.Name) })
}

func gleich(name string) func(Band) bool {
	return func(b Band) bool { return namen.Plain(b.Name) == namen.Plain(name) }
}

// sammler are names that stand for no band.
func sammler(name string) bool {
	p := namen.Plain(name)
	return p == "" || strings.HasPrefix(p, "various") || strings.HasPrefix(p, "verschiedene") || strings.HasPrefix(p, "unknown") || strings.HasPrefix(p, "unbekannt") || p == "va"
}

// sammlung are the household's artists by their plain names and the music's
// folders, read again every ten minutes.
func (s *Service) sammlung(ctx context.Context) (map[string]jellyfin.Kuenstler, []string, error) {
	s.hausMu.Lock()
	defer s.hausMu.Unlock()
	if s.haus != nil && s.Now().Sub(s.hausAm) < 10*time.Minute {
		return s.haus, s.ordner, nil
	}
	ordner, err := s.Ordner(ctx)
	if err != nil {
		return nil, nil, err
	}
	m := map[string]jellyfin.Kuenstler{}
	for _, o := range ordner {
		ks, err := s.Musik.AlleKuenstler(ctx, o)
		if err != nil {
			return nil, nil, err
		}
		for _, k := range ks {
			if !sammler(k.Name) {
				m[namen.Plain(k.Name)] = k
			}
		}
	}
	s.haus, s.ordner, s.hausAm = m, ordner, s.Now()
	return m, ordner, nil
}

// Kennung is a band's MusicBrainz id as the household's music has it, "" for none.
func (s *Service) Kennung(ctx context.Context, name string) string {
	alle, _, err := s.sammlung(ctx)
	if err != nil {
		return ""
	}
	return alle[namen.Plain(name)].MBID
}

// Anbieten offers a dozen more bands: what the person hears most, then any
// of the collection.
func (s *Service) Anbieten(ctx context.Context, person string) error {
	alle, ordner, err := s.sammlung(ctx)
	if err != nil {
		return err
	}
	gehoert, err := s.gehoert(ctx, person, ordner)
	if err != nil {
		return err
	}
	verlauf, err := s.Verlauf(person)
	if err != nil {
		return err
	}
	bands, summe := bandsAus(verlauf, s.Now())
	alle = maps.Clone(alle)
	for _, n := range bands { // not in the collection: they lead to what is
		if p := namen.Plain(n); alle[p].Name == "" {
			alle[p] = jellyfin.Kuenstler{Name: n}
		}
	}
	for _, l := range gehoert {
		summe[namen.Plain(l.Kuenstler)] += gewicht(l, s.Now())
	}
	st, err := s.Von(person)
	if err != nil {
		return err
	}
	var oft, rest []jellyfin.Lied // drawn as songs are, by the band's weight
	for p, k := range alle {
		if slices.ContainsFunc(st.Bands, gleich(k.Name)) || st.mag(k.Name) < 0 || keineBand(k.Name) {
			continue
		}
		if l := (jellyfin.Lied{ID: p, Kuenstler: k.Name}); summe[p] > 0 {
			oft = append(oft, l)
		} else {
			rest = append(rest, l)
		}
	}
	slices.SortFunc(oft, func(a, b jellyfin.Lied) int {
		return cmp.Or(cmp.Compare(summe[b.ID], summe[a.ID]), cmp.Compare(a.ID, b.ID))
	})
	wahl := oft[:min(len(oft), jeSeite*2/3)]
	wahl = append(slices.Clone(wahl), gezogen(rest, func(jellyfin.Lied) float64 { return 1 })...)
	wahl = append(wahl, oft[min(len(oft), jeSeite*2/3):]...)
	return s.aendern(person, func(st *Stand) {
		st.Bands = slices.DeleteFunc(st.Bands, func(b Band) bool { return !b.Mag && keineBand(b.Name) })
		for _, l := range wahl[:min(len(wahl), jeSeite)] {
			if !slices.ContainsFunc(st.Bands, gleich(l.Kuenstler)) {
				st.Bands = append(st.Bands, Band{Name: l.Kuenstler, MBID: alle[l.ID].MBID})
			}
		}
	})
}

// keineBand is a badly named file's „Band - Song“ where the band should stand.
func keineBand(name string) bool { return strings.Contains(name, " - ") }

// Tippen turns an offered band on or off; on, bands heard along with it
// come right after it. That they could not be asked for is no error.
func (s *Service) Tippen(ctx context.Context, person, name string) error {
	s.Richten(ctx, person)
	an, mbid := false, ""
	if err := s.aendern(person, func(st *Stand) {
		if i := slices.IndexFunc(st.Bands, gleich(name)); i >= 0 {
			st.Bands[i].Mag = !st.Bands[i].Mag
			an, mbid = st.Bands[i].Mag, st.Bands[i].MBID
		}
	}); err != nil || !an {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, tippWait)
	defer cancel()
	bs, mbid, err := s.neben(ctx, name, mbid)
	if err != nil {
		protokoll.Printf("homes: mix: bands heard along with one: %v", err)
		return nil
	}
	return s.aendern(person, func(st *Stand) {
		i := slices.IndexFunc(st.Bands, gleich(name))
		if i < 0 {
			return
		}
		st.Bands[i].MBID = mbid
		var neu []Band
		for _, b := range bs {
			if len(neu) < jeTipp && !sammler(b.Name) && st.mag(b.Name) == 0 && !slices.ContainsFunc(st.Bands, gleich(b.Name)) {
				neu = append(neu, Band{Name: b.Name, MBID: b.MBID})
			}
		}
		st.Bands = slices.Insert(st.Bands, i+1, neu...)
	})
}

// Suchen puts the band of that name first, tapped: from the collection,
// else as MusicBrainz knows it. It says the band's name.
func (s *Service) Suchen(ctx context.Context, person, name string) (string, error) {
	b := Band{Name: strings.TrimSpace(name)}
	if sammler(b.Name) {
		return "", ErrUnbekannt
	}
	alle, _, err := s.sammlung(ctx)
	if err != nil {
		return "", err
	}
	if k, ok := alle[namen.Plain(b.Name)]; ok {
		b.Name, b.MBID = k.Name, k.MBID
	} else if b.Name, b.MBID, err = s.Suche.Band(ctx, b.Name); errors.Is(err, musicbrainz.ErrNichts) {
		return "", ErrUnbekannt
	} else if err != nil {
		return "", err
	}
	if err := s.aendern(person, func(st *Stand) {
		st.vorn(b)
	}); err != nil {
		return "", err
	}
	return b.Name, s.Tippen(ctx, person, b.Name)
}

// kept is one band's neighbours, for everyone.
type kept struct {
	Am     time.Time           `json:"am"`
	Bands  []listenbrainz.Band `json:"bands"`
	Lieder []string            `json:"lieder,omitempty"` // the titles heard most
}

// neben are the bands heard along with one, kept for two months, and its
// MusicBrainz id, looked up by the name when the files carry none.
func (s *Service) neben(ctx context.Context, name, mbid string) ([]listenbrainz.Band, string, error) {
	if mbid == "" {
		var err error
		if _, mbid, err = s.Suche.Band(ctx, name); err != nil {
			return nil, "", err
		}
	}
	if k, ok := s.gemerkt()[mbid]; ok && s.Now().Sub(k.Am) < aehnlichAlt {
		return k.Bands, mbid, nil
	}
	bs, err := s.Neben.Aehnlich(ctx, mbid)
	if err != nil {
		return nil, mbid, err
	}
	return bs, mbid, s.merken(mbid, func(k *kept) { k.Am, k.Bands = s.Now(), bs })
}

func (s *Service) pfad() string { return filepath.Join(filepath.Dir(s.path), aehnlichDat) }

func (s *Service) gemerktes() map[string]kept {
	m := map[string]kept{}
	if b, err := os.ReadFile(s.pfad()); err == nil {
		json.Unmarshal(b, &m) // broken: asked again
	}
	return m
}

func (s *Service) gemerkt() map[string]kept {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gemerktes()
}

func (s *Service) merken(mbid string, f func(*kept)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.gemerktes()
	k := m[mbid]
	f(&k)
	m[mbid] = k
	return jsonfile.Save(s.pfad(), m)
}

// vorlieben are how much each band of the collection is the person's by
// what they tapped, by its plain name: 1 for a tapped one, less for one
// heard along with several of them.
func (s *Service) vorlieben(ctx context.Context, person string, st Stand) map[string]float64 {
	mag, ids := map[string]float64{}, map[string]string{}
	for _, b := range st.Bands {
		if !b.Mag {
			continue
		}
		bs, id, err := s.neben(ctx, b.Name, b.MBID)
		if b.MBID == "" && id != "" {
			ids[b.Name] = id
		}
		if err != nil {
			protokoll.Printf("homes: mix: bands heard along with one: %v", err)
		}
		for _, n := range bs {
			p := namen.Plain(n.Name)
			mag[p] = min(0.7, mag[p]+0.3*n.Naehe)
		}
	}
	if len(ids) > 0 {
		if err := s.aendern(person, func(st *Stand) {
			for i := range st.Bands {
				st.Bands[i].MBID = cmp.Or(st.Bands[i].MBID, ids[st.Bands[i].Name])
			}
		}); err != nil {
			protokoll.Printf("homes: mix: %v", err)
		}
	}
	for _, n := range st.Mag() {
		mag[namen.Plain(n)] = 1
	}
	return mag
}
