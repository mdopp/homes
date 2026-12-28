package pages

import (
	"context"
	"errors"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/protokoll"
)

// mixMehr offers more bands; what to say when it cannot.
func mixMehr(ctx context.Context, cfg StartConfig, person string) string {
	ctx, cancel := context.WithTimeout(ctx, mixWait)
	defer cancel()
	err := cfg.Mix.Anbieten(ctx, person)
	switch {
	case errors.Is(err, jellyfin.ErrNoUser):
		return saysMixKonto
	case err != nil:
		protokoll.Printf("homes: mix: offering bands to %s: %v", person, err)
		return saysMixLeer
	}
	return ""
}
