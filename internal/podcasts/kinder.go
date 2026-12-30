package podcasts

import (
	"context"
	_ "embed"
	"encoding/json"

	"github.com/mdopp/homes/internal/protokoll"
)

// Vorschlag is a free series for children a parent may put on a child's
// player (owner 2026-12-30: „bekannte lokale serien die frei verfügbar sind
// vorschlagen“): a new one is a line in kinder.json.
type Vorschlag struct {
	Feed, Titel, Von, Was string
}

//go:embed kinder.json
var kinderReihen []byte

// FuerKinder are the free series Homes knows.
func FuerKinder() (vs []Vorschlag) {
	if err := json.Unmarshal(kinderReihen, &vs); err != nil {
		panic(err) // built in, held by TestVorschlaegeFuerKinder
	}
	return vs
}

// Titel is what the podcast behind feed calls itself; ErrNoFeed without an
// episode to hear.
func (s *Service) Titel(ctx context.Context, feed string) (string, error) {
	k, err := s.kanal(ctx, feed, 2*Takt)
	if err == nil && len(k.folgen) == 0 {
		err = ErrNoFeed
	}
	return k.titel, err
}

// Derselbe says whether two addresses are one feed, over http or https.
func Derselbe(a, b string) bool { return ohneArt(a) == ohneArt(b) }

// vorschlaegePruefen says in the log which of them is gone.
func (s *Service) vorschlaegePruefen(ctx context.Context) {
	weg := 0
	vs := FuerKinder()
	for _, v := range vs {
		if _, err := s.Titel(ctx, v.Feed); err != nil {
			weg++
			protokoll.Printf("homes: podcasts: check: %s, for children, does not answer: %v", protokoll.Wort(v.Titel), err)
		}
	}
	protokoll.Printf("homes: podcasts: check: %d of %d series for children ok", len(vs)-weg, len(vs))
}
