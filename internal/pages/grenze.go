package pages

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha"
)

// gastGrenze is a guest's limit in the one guard of everything that acts on
// the house (daheim.Nur): the page and the app's paths name only what the
// invitation does, and should one ever name more, Home Assistant still does
// not hear it. What cannot be looked up is not the guest's.
func gastGrenze(ctx context.Context, cfg StartConfig, e gast.Einladung) daheim.Grenze {
	ctx = context.WithoutCancel(ctx) // a sleep timer asks again at its end
	var mu sync.Mutex
	var da map[string]ha.State
	var bis time.Time
	return func(id string) bool {
		if cfg.HA == nil {
			return false
		}
		mu.Lock()
		defer mu.Unlock()
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		reg, ok := cfg.HA.CachedRegistry(ctx)
		if strings.HasPrefix(id, "media_player.") {
			return gastSpieltAuf(reg, e, id, reg.Rooms[id])
		}
		if time.Now().After(bis) { // one look for a list of things
			states, err := cfg.HA.States(ctx)
			if err != nil {
				return false
			}
			da, bis = map[string]ha.State{}, time.Now().Add(5*time.Second)
			for _, s := range states {
				da[s.EntityID] = s
			}
		}
		s, gibt := da[id]
		return (ok || len(e.Geraete) > 0) && gibt && gastSieht(s, reg, e)
	}
}

// gastSpieltAuf: the speaker is invited itself, or as the same device by another way
// (ha.Registry.Twins).
func gastSpieltAuf(reg ha.Registry, e gast.Einladung, id, raum string) bool {
	if e.Erlaubt(id, oneLine(raum)) {
		return true
	}
	t := reg.Twins[id]
	for x, z := range reg.Twins {
		if t != "" && z == t && strings.HasPrefix(x, "media_player.") && !reg.Hidden[x] && e.Erlaubt(x, oneLine(reg.Rooms[x])) {
			return true
		}
	}
	return false
}
