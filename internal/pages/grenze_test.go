package pages

import (
	"errors"
	"testing"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/schalter"
)

// Behind the guest's own checks Home Assistant's client refuses too: a call
// past them, for anything the invitation does not name, is never sent.
func TestAGuestsLimitHoldsBehindThePage(t *testing.T) {
	fake, cfg, _ := gastHaus(t)
	e := gast.Einladung{Raeume: []string{"Küche"}, Geraete: []string{"light.flur", "cover.garage"}}
	ctx := daheim.Nur(daheim.Erlaubt(t.Context()), gastGrenze(t.Context(), cfg, e))
	for id, soll := range map[string]bool{"light.kueche": true, "cover.kueche": true, "media_player.radio": true, "light.flur": true,
		"light.bad": false, "light.versteckt": false, "cover.garage": false, "lock.haustuer": false, "automation.kueche": false, "light.gibtesnicht": false} {
		if (daheim.Ziel(ctx, id) == nil) != soll {
			t.Errorf("%s: %v", id, !soll)
		}
	}
	vorher := len(fake.Calls())
	if _, err := schalter.Do(ctx, cfg.HA, "light.bad", "light.turn_on", nil, true); !errors.Is(err, daheim.ErrGrenze) || len(fake.Calls()) != vorher {
		t.Errorf("another room's lamp: %v", err)
	}
	if _, err := schalter.Do(ctx, cfg.HA, "light.kueche", "light.turn_off", nil, false); err != nil || len(fake.Calls()) != vorher+1 {
		t.Errorf("their own: %v", err)
	}
}
