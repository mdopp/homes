package mix

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
)

// What the person heard in YouTube Music, from their Google export (owner
// 2026-12-25: „Und es soll auch meine Horngewohnheiten sehen“). The export
// is read on the person's own device; here arrive only the songs.

const (
	verlaufDat    = "musik-verlauf.json"
	verlaufMax    = 20000 // songs kept, the most heard
	verlaufBands  = 20    // bands of it looked up in the collection
	verlaufVorweg = 8     // of its bands, tapped for the person
)

// ErrKeinVerlauf: nothing heard in YouTube Music was in it.
var ErrKeinVerlauf = protokoll.Errorf("kein Lied aus YouTube Music")

// Gehoertes is a song of the history: how often, and when last.
type Gehoertes struct {
	Kuenstler string    `json:"k"`
	Titel     string    `json:"t"`
	Mal       int       `json:"n"`
	Zuletzt   time.Time `json:"z"`
}

// Eintrag is one as the export has it: the title and the channel.
type Eintrag struct {
	Titel, Kanal string
	Mal          int
	Zuletzt      time.Time
}

var (
	klammer   = regexp.MustCompile(`\s*[(\[][^)\]]*[)\]]`)
	videoWort = regexp.MustCompile(`(?i)\s*[(\[][^)\]]*(official|offiziell|lyric|audio|visuali[sz]er|video|\bmv\b|\bhd\b|4k|remaster)[^)\]]*[)\]]`)
	gelesen   = regexp.MustCompile(`(?i)\b(kapitel|folge|teil|episode)\s*\d+|hörspiel|hörbuch|podcast`)
)

// lied is the song e names. A channel „X - Topic“ is the artist X; any
// other is whoever uploaded it, and the title mostly „Artist - Song“.
// false for spoken word and for no artist.
func (e Eintrag) lied() (Gehoertes, bool) {
	t := strings.TrimSpace(e.Titel)
	if v, ok := strings.CutSuffix(t, " angesehen"); ok {
		t = v
	} else if len(t) > 8 && strings.EqualFold(t[:8], "watched ") {
		t = t[8:]
	}
	k, topic := strings.TrimSpace(e.Kanal), false
	for _, s := range []string{" - Topic", " - Thema"} {
		if v, ok := strings.CutSuffix(k, s); ok {
			k, topic = v, true
		}
	}
	if gelesen.MatchString(t) || strings.HasPrefix(t, "https://") {
		return Gehoertes{}, false
	}
	if !topic {
		if a, b, ok := strings.Cut(t, " - "); ok {
			k, t = a, b
		}
		t = videoWort.ReplaceAllString(t, "")
	}
	k, t = strings.TrimSpace(k), strings.TrimSpace(t)
	return Gehoertes{k, t, e.Mal, e.Zuletzt}, !sammler(k) && t != "" && e.Mal > 0 && len(k)+len(t) < 500
}

// schluessel is a song compared, whatever stands in brackets left out.
func schluessel(kuenstler, titel string) string {
	return namen.Plain(kuenstler) + "/" + cmp.Or(namen.Plain(klammer.ReplaceAllString(titel, "")), namen.Plain(titel))
}

func (s *Service) verlaufPfad() string { return filepath.Join(filepath.Dir(s.path), verlaufDat) }

func (s *Service) verlaeufe() (map[string][]Gehoertes, error) {
	m := map[string][]Gehoertes{}
	b, err := os.ReadFile(s.verlaufPfad())
	if os.IsNotExist(err) {
		return m, nil
	} else if err != nil {
		return nil, err
	}
	return m, json.Unmarshal(b, &m)
}

// Verlauf is the person's history, the most heard first.
func (s *Service) Verlauf(person string) ([]Gehoertes, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.verlaeufe()
	return m[person], err
}

// Verlaufen counts the songs and the bands of a history.
func Verlaufen(ls []Gehoertes) (lieder, bands int) {
	drin := map[string]bool{}
	for _, l := range ls {
		drin[namen.Plain(l.Kuenstler)] = true
	}
	return len(ls), len(drin)
}

// VerlaufSetzen keeps es as the person's history in place of the one
// before; none forgets it.
func (s *Service) VerlaufSetzen(person string, es []Eintrag) error {
	je := map[string]Gehoertes{}
	for _, e := range es {
		if l, ok := e.lied(); ok {
			k := schluessel(l.Kuenstler, l.Titel)
			if a, da := je[k]; da {
				l.Mal += a.Mal
				if a.Zuletzt.After(l.Zuletzt) {
					l.Zuletzt = a.Zuletzt
				}
			}
			je[k] = l
		}
	}
	if len(es) > 0 && len(je) == 0 {
		return ErrKeinVerlauf
	}
	ls := make([]Gehoertes, 0, len(je))
	for _, l := range je {
		ls = append(ls, l)
	}
	slices.SortFunc(ls, func(a, b Gehoertes) int {
		return cmp.Or(cmp.Compare(b.Mal, a.Mal), b.Zuletzt.Compare(a.Zuletzt), cmp.Compare(a.Titel, b.Titel))
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.verlaeufe()
	if err != nil {
		return err
	}
	if m[person] = ls[:min(len(ls), verlaufMax)]; len(ls) == 0 {
		delete(m, person)
	}
	return jsonfile.Save(s.verlaufPfad(), m)
}

// bandsAus are the history's bands with their weight now, the heaviest first.
func bandsAus(ls []Gehoertes, now time.Time) (bands []string, summe map[string]float64) {
	summe = map[string]float64{}
	for _, l := range ls {
		p := namen.Plain(l.Kuenstler)
		if _, ok := summe[p]; !ok {
			bands = append(bands, l.Kuenstler)
		}
		summe[p] += gewicht(jellyfin.Lied{Mal: l.Mal, Zuletzt: l.Zuletzt}, now)
	}
	slices.SortStableFunc(bands, func(a, b string) int { return cmp.Compare(summe[namen.Plain(b)], summe[namen.Plain(a)]) })
	return bands, summe
}

// Uebernehmen keeps the history and taps its most heard bands, first among
// the offered, for the person to look over; what they said themselves stays.
func (s *Service) Uebernehmen(ctx context.Context, person string, es []Eintrag) error {
	alle, _, err := s.sammlung(ctx)
	if err != nil {
		return err
	}
	if err := s.VerlaufSetzen(person, es); err != nil {
		return err
	}
	ls, err := s.Verlauf(person)
	if err != nil {
		return err
	}
	bands, _ := bandsAus(ls, s.Now())
	return s.aendern(person, func(st *Stand) {
		var neu []Band
		for _, n := range bands {
			if len(neu) < verlaufVorweg && st.mag(n) == 0 {
				k := alle[namen.Plain(n)]
				neu = append(neu, Band{Name: cmp.Or(k.Name, n), MBID: k.MBID, Mag: true})
			}
		}
		for _, b := range slices.Backward(neu) {
			st.vorn(b)
		}
	})
}

// mitVerlauf is gehoert with the history's plays: added to the songs
// Jellyfin counted, and the collection's songs only the history knows. mag
// gains how much each band leads in it.
func (s *Service) mitVerlauf(ctx context.Context, person string, ordner []string, gehoert []jellyfin.Lied, alle map[string]jellyfin.Kuenstler, mag map[string]float64, now time.Time) ([]jellyfin.Lied, error) {
	ls, err := s.Verlauf(person)
	if err != nil || len(ls) == 0 {
		return gehoert, err
	}
	je, drin := map[string]Gehoertes{}, map[string]bool{}
	for _, l := range ls {
		je[schluessel(l.Kuenstler, l.Titel)] = l
	}
	dazu := func(l jellyfin.Lied) (jellyfin.Lied, bool) {
		k := schluessel(l.Kuenstler, l.Titel)
		v, ok := je[k]
		if ok && !drin[k] { // one song on several albums counts once
			l.Mal += v.Mal
			if v.Zuletzt.After(l.Zuletzt) {
				l.Zuletzt = v.Zuletzt
			}
			drin[k] = true
			return l, true
		}
		return l, false
	}
	gehoert = slices.Clone(gehoert)
	for i := range gehoert {
		gehoert[i], _ = dazu(gehoert[i])
	}
	bands, summe := bandsAus(ls, now)
	bands = slices.DeleteFunc(bands, func(n string) bool { _, da := alle[namen.Plain(n)]; return !da })
	for i, n := range bands {
		p := namen.Plain(n)
		mag[p] = max(mag[p], 0.7*summe[p]/max(summe[namen.Plain(bands[0])], 1e-9))
		if i >= verlaufBands {
			continue
		}
		for _, o := range ordner {
			von, err := s.Musik.LiederVon(ctx, person, o, alle[p].ID, 500)
			if err != nil {
				return nil, err
			}
			for _, l := range von {
				if l, ok := dazu(l); ok {
					gehoert = append(gehoert, l)
				}
			}
		}
	}
	return gehoert, nil
}
