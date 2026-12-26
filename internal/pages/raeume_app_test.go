package pages

import (
	"slices"
	"testing"

	"github.com/mdopp/homes/internal/ha"
)

// The app's rooms are the page's: by name, „Ohne Raum“ last, no group and
// nothing HA hides, one thing per twin pair (owner 2026-12-26).
func TestRaeumeApp(t *testing.T) {
	st := func(id, state string, a map[string]any) ha.State {
		if a == nil {
			a = map[string]any{}
		}
		return ha.State{EntityID: id, State: state, Attributes: a}
	}
	raeume, an := RaeumeApp(StartConfig{})([]ha.State{
		st("lock.tuer", "locked", nil), st("light.b", "on", nil), st("light.a", "off", nil), st("light.weg", "on", nil),
		st("light.alle", "on", map[string]any{"entity_id": []any{"light.a", "light.b"}}),
		st("sensor.temp", "21", nil), st("switch.frei", "off", nil), st("cover.bad", "open", nil),
	}, ha.Registry{
		Rooms:  map[string]string{"lock.tuer": "Küche", "light.a": "Küche", "light.b": "Küche", "cover.bad": "Bad", "light.weg": "Küche"},
		Hidden: map[string]bool{"light.weg": true},
	})
	if len(raeume) == 0 || raeume[0].Name != "Bad" || raeume[1].Name != "Küche" {
		t.Fatalf("rooms by name: %+v", raeume)
	}
	if !slices.Equal(raeume[1].Dinge, []string{"light.a", "light.b", "lock.tuer"}) {
		t.Errorf("by kind, then name: %v", raeume[1].Dinge)
	}
	if !slices.Equal(an, []string{"light.b"}) {
		t.Errorf("„Alle aus“ is the lamps that are on: %v", an)
	}
}
