package mix

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
)

const (
	namenDat   = "musik-namen.json" // the names behind the ids asked for
	richtWait  = 6 * time.Second
	jeRichtung = 100 // ids in one question
)

// Richten asks once who is behind the ids the collection gave the person's bands. Jellyfin
// knows a band by its name alone and may take it for a namesake (owner
// 2026-12-26: an Austrian band was a singer of the fifties, and her
// neighbours were offered): such an id goes, the band is then looked up by
// its name, and what came along with the namesake goes unless tapped.
// MusicBrainz silent: as before, asked again next time.
func (s *Service) Richten(ctx context.Context, person string) {
	st, err := s.Von(person)
	if err != nil {
		return // the caller reads it too, and says so
	}
	alle, _, err := s.sammlung(ctx)
	if err != nil {
		return
	}
	heissen := s.heissen()
	var fehlt []string
	for _, b := range st.Bands {
		if _, ok := heissen[b.MBID]; !ok && b.MBID != "" && alle[namen.Plain(b.Name)].MBID == b.MBID && len(fehlt) < jeRichtung {
			fehlt = append(fehlt, b.MBID)
		}
	}
	if len(fehlt) > 0 {
		ctx, cancel := context.WithTimeout(ctx, richtWait)
		defer cancel()
		neu, err := s.Suche.Namen(ctx, fehlt)
		if err == nil {
			heissen, err = s.heissenMerken(fehlt, neu)
		}
		if err != nil {
			protokoll.Printf("homes: mix: who is behind the bands' ids: %v", err)
			return
		}
	}
	ist := func(b Band) bool { return fremd(heissen, b.Name, b.MBID) }
	if !slices.ContainsFunc(st.Bands, ist) {
		return
	}
	neben := s.gemerkt()
	if err := s.aendern(person, func(st *Stand) {
		dazu := map[string]bool{}
		for i, b := range st.Bands {
			if ist(b) {
				for _, n := range neben[b.MBID].Bands {
					dazu[namen.Plain(n.Name)] = true
				}
				st.Bands[i].MBID = ""
			}
		}
		st.Bands = slices.DeleteFunc(st.Bands, func(b Band) bool { return !b.Mag && dazu[namen.Plain(b.Name)] })
	}); err != nil {
		protokoll.Printf("homes: mix: %v", err)
	}
}

// fremd: the id is known, and nobody behind it goes by that name.
func fremd(heissen map[string][]string, name, mbid string) bool {
	return len(heissen[mbid]) > 0 && !slices.ContainsFunc(heissen[mbid], func(n string) bool { return namen.Plain(n) == namen.Plain(name) })
}

func (s *Service) namenPfad() string { return filepath.Join(filepath.Dir(s.path), namenDat) }

func (s *Service) heissen() map[string][]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.heissenLesen()
}

func (s *Service) heissenLesen() map[string][]string {
	m := map[string][]string{}
	if b, err := os.ReadFile(s.namenPfad()); err == nil {
		json.Unmarshal(b, &m) // broken: asked again
	}
	return m
}

func (s *Service) heissenMerken(ids []string, neu map[string][]string) (map[string][]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.heissenLesen()
	for _, id := range ids {
		m[id] = append([]string{}, neu[id]...) // none: MusicBrainz does not know it, not asked again
	}
	return m, jsonfile.Save(s.namenPfad(), m)
}
