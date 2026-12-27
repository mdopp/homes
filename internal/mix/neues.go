package mix

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/charts"
	"github.com/mdopp/homes/internal/listenbrainz"
	"github.com/mdopp/homes/internal/namen"
)

// What everybody hears and what came out these days (owner 2026-12-27:
// „Auch neue Bands und Charts.“), each asked for at most twice a day and
// only while somebody looks.

const (
	neuesHaelt = 12 * time.Hour
	neuesPause = 10 * time.Minute // after no answer
	neuesViele = 12
)

// Chartliste is charts.Client.
type Chartliste interface {
	Deutschland(ctx context.Context) ([]charts.Lied, error)
}

// Neuheit is a new record of a band the person likes, or of one that goes with those.
type Neuheit struct {
	listenbrainz.Neu
	Mag bool
}

// gemerkte is an answer kept in memory; the last one stays when the next does not come.
type gemerkte[T any] struct {
	mu  sync.Mutex
	was []T
	bis time.Time
}

func (g *gemerkte[T]) holen(ctx context.Context, now time.Time, frag func(context.Context) ([]T, error)) ([]T, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if now.Before(g.bis) {
		return g.was, nil
	}
	neu, err := frag(ctx)
	if err != nil {
		g.bis = now.Add(neuesPause)
		return g.was, err
	}
	g.was, g.bis = neu, now.Add(neuesHaelt)
	return neu, nil
}

// Charts are the songs heard most in Germany; none without a list.
func (s *Service) Charts(ctx context.Context) ([]charts.Lied, error) {
	if s.Liste == nil {
		return nil, nil
	}
	return s.charts.holen(ctx, s.Now(), s.Liste.Deutschland)
}

// Neuheiten are the last two weeks' records of the person's bands, then of
// those that go with them, the newest first; no band they said no to.
func (s *Service) Neuheiten(ctx context.Context, st Stand) ([]Neuheit, error) {
	alle, err := s.frisch.holen(ctx, s.Now(), s.Neben.Frisch)
	wer := map[string]bool{}
	for _, v := range s.verwandte(st) {
		if !v.Nein {
			wer[v.MBID] = false
		}
	}
	for _, b := range st.Bands {
		if b.Mag && b.MBID != "" {
			wer[b.MBID] = true
		}
	}
	var out []Neuheit
	drin := map[string]bool{}
	for _, n := range alle {
		p := namen.Plain(n.Band + " " + n.Titel)
		for _, id := range n.MBIDs {
			if mag, ok := wer[id]; ok && !drin[p] && n.Titel != "" {
				drin[p] = true
				out = append(out, Neuheit{n, mag})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Neuheit) int {
		if a.Mag != b.Mag {
			if a.Mag {
				return -1
			}
			return 1
		}
		return cmp.Compare(b.Am, a.Am)
	})
	return out[:min(len(out), neuesViele)], err
}
