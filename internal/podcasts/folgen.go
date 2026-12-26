package podcasts

import (
	"context"
	"encoding/json"
	"math"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// folgenFrisch is how long a feed's episodes are not read again for one that
// is not among them.
const folgenFrisch = time.Minute

type folgen struct {
	am  time.Time
	hat map[string]bool // by the sound's address
}

// HatFolge says whether adresse is the sound of an episode of a podcast
// person subscribed to: what a guest may send to a speaker (homes ADR 0007
// §13). An error when it was not found and a feed did not answer.
func (s *Service) HatFolge(ctx context.Context, person, adresse string) (bool, error) {
	abos, err := s.Meine(person)
	if err != nil || adresse == "" {
		return false, err
	}
	var alt []string
	s.folgenMu.Lock()
	for _, a := range abos {
		f := s.folgen[a.Feed]
		if f.hat[adresse] {
			s.folgenMu.Unlock()
			return true, nil
		}
		if time.Since(f.am) > folgenFrisch {
			alt = append(alt, a.Feed)
		}
	}
	s.folgenMu.Unlock()
	var wg sync.WaitGroup
	da, fehler := make([]bool, len(alt)), make([]error, len(alt))
	platz := make(chan struct{}, 4)
	for i, feed := range alt {
		wg.Go(func() {
			platz <- struct{}{}
			defer func() { <-platz }()
			da[i], fehler[i] = s.lesen(ctx, feed, adresse)
		})
	}
	wg.Wait()
	for i := range alt {
		if da[i] {
			return true, nil
		}
		if fehler[i] != nil {
			protokoll.Printf("homes: podcasts: a feed's episodes: %v", fehler[i])
			err = fehler[i]
		}
	}
	return false, err
}

// lesen reads feed's episodes afresh and says whether adresse is one.
func (s *Service) lesen(ctx context.Context, feed, adresse string) (bool, error) {
	eps, err := s.ABS.Neueste(ctx, feed, math.MaxInt)
	if err != nil {
		return false, err
	}
	hat := map[string]bool{}
	for _, raw := range eps {
		var e struct {
			Enclosure struct {
				URL string `json:"url"`
			} `json:"enclosure"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Enclosure.URL != "" {
			hat[e.Enclosure.URL] = true
		}
	}
	s.folgenMu.Lock()
	defer s.folgenMu.Unlock()
	if s.folgen == nil {
		s.folgen = map[string]folgen{}
	}
	s.folgen[feed] = folgen{time.Now(), hat}
	return hat[adresse], nil
}
