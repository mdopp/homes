package podcasts

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// folgenFrisch is how long a feed's episodes are not read again for one that
// is not among them.
const folgenFrisch = time.Minute

func (k kanal) hat(klang string) bool {
	return slices.ContainsFunc(k.folgen, func(f Folge) bool { return f.Klang == klang })
}

// HatFolge says whether adresse is the sound of an episode of a podcast
// person subscribed to: what a guest may send to a speaker (homes ADR 0007
// §13). An error when it was not found and a feed did not answer.
func (s *Service) HatFolge(ctx context.Context, person, adresse string) (bool, error) {
	abos, err := s.Meine(person)
	if err != nil || adresse == "" {
		return false, err
	}
	s.feedsMu.Lock()
	for _, a := range abos {
		if s.feeds[a.Feed].k.hat(adresse) {
			s.feedsMu.Unlock()
			return true, nil
		}
	}
	s.feedsMu.Unlock()
	ks, err := s.alle(ctx, abos, folgenFrisch)
	return slices.ContainsFunc(ks, func(k kanal) bool { return k.hat(adresse) }), err
}

// Welche is the episode of person's podcasts whose sound adresse is, and its
// podcast's feed; of feeds read before only, for nobody waits for it.
func (s *Service) Welche(person, adresse string) (f Folge, feed string, da bool) {
	abos, _ := s.Meine(person)
	s.feedsMu.Lock()
	defer s.feedsMu.Unlock()
	for _, a := range abos {
		fs := s.feeds[a.Feed].k.folgen
		if i := slices.IndexFunc(fs, func(f Folge) bool { return f.Klang == adresse }); i >= 0 {
			return fs[i], a.Feed, true
		}
	}
	return Folge{}, "", false
}

// alle are the podcasts of abos in their order, read side by side, four at a
// time; one that did not answer is empty, and an error says so.
func (s *Service) alle(ctx context.Context, abos []Abo, frisch time.Duration) (ks []kanal, err error) {
	ks = make([]kanal, len(abos))
	fehler := make([]error, len(abos))
	platz := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, a := range abos {
		wg.Go(func() {
			platz <- struct{}{}
			defer func() { <-platz }()
			ks[i], fehler[i] = s.kanal(ctx, a.Feed, frisch)
		})
	}
	wg.Wait()
	for _, e := range fehler {
		if e != nil {
			protokoll.Printf("homes: podcasts: a feed did not answer: %v", e)
			err = e
		}
	}
	return ks, err
}

// Neueste are the newest n episodes of person's podcasts.
func (s *Service) Neueste(ctx context.Context, person string, n int) ([]Folge, error) {
	abos, err := s.Meine(person)
	if err != nil {
		return nil, err
	}
	ks, err := s.alle(ctx, abos, 2*Takt)
	var fs []Folge
	for _, k := range ks {
		fs = append(fs, k.folgen[:min(n, len(k.folgen))]...)
	}
	slices.SortStableFunc(fs, func(a, b Folge) int { return b.Am.Compare(a.Am) })
	return fs[:min(n, len(fs))], err
}

// Podcast is one podcast by its feed, whoever subscribed: its episodes, the
// newest first, and its cover's address.
func (s *Service) Podcast(ctx context.Context, feed string) (folgen []Folge, bild string, err error) {
	k, err := s.kanal(ctx, feed, 2*Takt)
	return k.folgen, k.bild, err
}
