// Package sammlung is the household's music for the app's player (owner
// 2026-12-25): all of it at once as one person has it, so that the phone
// searches and leafs by itself, also without a net; and the few things a
// person changes in it. Jellyfin keeps everything; here is only which songs
// are the music's, so that Homes' key passes on nothing else.
package sammlung

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/protokoll"
)

// frisch is how long the list of what is music holds.
const frisch = 10 * time.Minute

// A play older than this, or from the future, is no play (a phone's wrong clock).
const altesHoeren = 90 * 24 * time.Hour

var (
	// ErrUnbekannt is a song or an album that is not in the household's music.
	ErrUnbekannt = protokoll.Errorf("Das Lied ist nicht mehr in eurer Sammlung.")
	// ErrName is a playlist without a name, or with one of Homes' own.
	ErrName = protokoll.Errorf("Gib der Playlist einen anderen Namen.")
)

// Service is the music. Mix may be nil: no „Dein Mix“.
type Service struct {
	Musik  *jellyfin.Client // with the key
	Ordner func(context.Context) ([]string, error)
	Mix    *mix.Service
	Now    func() time.Time

	mu    sync.Mutex
	da    map[string]bool // songs, albums and bands of the music
	daAm  time.Time
	daVon string // whose list it was read from; everybody's folders are alike
}

// Alles is what the phone keeps: MixID names „Dein Mix“ among the playlists.
type Alles struct {
	Lieder    []jellyfin.Stueck   `json:"lieder"`
	Alben     []string            `json:"herz_alben"`
	Playlists []jellyfin.Playlist `json:"playlists"`
	MixID     string              `json:"mix,omitempty"`
}

// Lesen is everything as the person has it now.
func (s *Service) Lesen(ctx context.Context, person string) (Alles, error) {
	a := Alles{Lieder: []jellyfin.Stueck{}, Alben: []string{}, Playlists: []jellyfin.Playlist{}}
	ordner, err := s.Ordner(ctx)
	if err != nil {
		return a, err
	}
	for _, o := range ordner {
		ls, err := s.Musik.Alles(ctx, person, o)
		if err != nil {
			return a, err
		}
		hs, err := s.Musik.Herzen(ctx, person, o)
		if err != nil {
			return a, err
		}
		a.Lieder, a.Alben = append(a.Lieder, ls...), append(a.Alben, hs...)
	}
	da := s.behalten(person, a.Lieder)
	ps, err := s.Musik.Playlists(ctx, person)
	if err != nil {
		return a, err
	}
	for _, p := range ps {
		lieder := []string{}
		for _, l := range p.Lieder {
			if da[l] {
				lieder = append(lieder, l)
			}
		}
		if p.Lieder = lieder; len(lieder) > 0 || p.Eigen { // one of films only is none here
			a.Playlists = append(a.Playlists, p)
		}
	}
	if s.Mix != nil {
		if st, err := s.Mix.Von(person); err == nil {
			a.MixID = st.Mix.ID
		}
	}
	return a, nil
}

func (s *Service) behalten(person string, ls []jellyfin.Stueck) map[string]bool {
	da := make(map[string]bool, len(ls))
	for _, l := range ls {
		da[l.ID] = true
		if l.AlbumID != "" {
			da[l.AlbumID] = true
		}
		if l.BandID != "" {
			da[l.BandID] = true
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.da, s.daAm, s.daVon = da, s.Now(), person
	return da
}

// Pruefen refuses what is not in the music, looking afresh once when an id is new.
func (s *Service) Pruefen(ctx context.Context, person string, ids ...string) error {
	s.mu.Lock()
	da, am, von := s.da, s.daAm, s.daVon
	s.mu.Unlock()
	if fehlt(da, ids) && (von != person || s.Now().Sub(am) > time.Minute) || s.Now().Sub(am) > frisch {
		ordner, err := s.Ordner(ctx)
		if err != nil {
			return err
		}
		var alle []jellyfin.Stueck
		for _, o := range ordner {
			ls, err := s.Musik.Alles(ctx, person, o)
			if err != nil {
				return err
			}
			alle = append(alle, ls...)
		}
		da = s.behalten(person, alle)
	}
	if len(ids) == 0 || fehlt(da, ids) {
		return ErrUnbekannt
	}
	return nil
}

func fehlt(da map[string]bool, ids []string) bool {
	for _, id := range ids {
		if !da[id] {
			return true
		}
	}
	return false
}

// Ton is a song's sound.
func (s *Service) Ton(ctx context.Context, person, id string, klein bool, bereich string) (*http.Response, error) {
	if err := s.Pruefen(ctx, person, id); err != nil {
		return nil, err
	}
	return s.Musik.Ton(ctx, id, klein, bereich)
}

// Bild is an album's cover, or a song's.
func (s *Service) Bild(ctx context.Context, person, id string) ([]byte, error) {
	if err := s.Pruefen(ctx, person, id); err != nil {
		return nil, err
	}
	return s.Musik.Bild(ctx, id)
}

// Herz gives or takes the person's heart.
func (s *Service) Herz(ctx context.Context, person, id string, an bool) error {
	if err := s.Pruefen(ctx, person, id); err != nil {
		return err
	}
	return s.Musik.HerzSetzen(ctx, person, id, an)
}

// Gehoert is one song heard, at AmMs.
type Gehoert struct {
	ID   string `json:"id"`
	AmMs int64  `json:"am_ms"`
}

// Melden counts what the phone played, also what it played without a net, and
// says how many it took from the front: the rest the phone sends again.
func (s *Service) Melden(ctx context.Context, person string, gs []Gehoert) (int, error) {
	for i, g := range gs {
		am, now := time.UnixMilli(g.AmMs), s.Now()
		if am.After(now.Add(time.Hour)) || am.Before(now.Add(-altesHoeren)) {
			continue
		}
		switch err := s.Pruefen(ctx, person, g.ID); {
		case err == ErrUnbekannt:
			continue // gone from the box meanwhile
		case err != nil:
			return i, err
		}
		if err := s.Musik.GehoertMelden(ctx, person, g.ID, am); err != nil {
			return i, err
		}
	}
	return len(gs), nil
}

// NichtImMix keeps a song out of the person's mix from now on.
func (s *Service) NichtImMix(ctx context.Context, person, id string) error {
	if s.Mix == nil {
		return ErrUnbekannt
	}
	if err := s.Pruefen(ctx, person, id); err != nil {
		return err
	}
	return s.Mix.NichtMehr(person, id)
}

// Aenderung is one change of a playlist: Was is neu (Name, Lieder), dazu
// (Lieder), raus (Lied), schieben (Lied, Nach), nennen (Name) or weg.
type Aenderung struct {
	Was    string   `json:"was"`
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Lied   string   `json:"lied"`
	Lieder []string `json:"lieder"`
	Nach   int      `json:"nach"`
}

// ErrWas is a change there is none of.
var ErrWas = protokoll.Errorf("Das hat Homes nicht verstanden.")

const laengsterName = 100

// Aendern does it, and says the playlist's id then ("" once it is gone).
func (s *Service) Aendern(ctx context.Context, person string, a Aenderung) (string, error) {
	name := strings.TrimSpace(a.Name)
	if a.Was == "neu" || a.Was == "nennen" {
		if name == "" || len([]rune(name)) > laengsterName || strings.HasPrefix(name, "Homes:") {
			return "", ErrName
		}
	}
	if len(a.Lieder) > 0 {
		if err := s.Pruefen(ctx, person, a.Lieder...); err != nil {
			return "", err
		}
	}
	switch a.Was {
	case "neu":
		return s.Musik.PlaylistNeu(ctx, person, name, a.Lieder)
	case "dazu":
		return a.ID, s.Musik.PlaylistDazu(ctx, person, a.ID, a.Lieder, -1)
	case "raus":
		return a.ID, s.Musik.PlaylistRaus(ctx, person, a.ID, a.Lied)
	case "schieben":
		return a.ID, s.Musik.PlaylistSchieben(ctx, person, a.ID, a.Lied, max(a.Nach, 0))
	case "nennen":
		return s.Musik.PlaylistNennen(ctx, person, a.ID, name)
	case "weg":
		return "", s.Musik.PlaylistWeg(ctx, person, a.ID)
	}
	return "", ErrWas
}
