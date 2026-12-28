package pages

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha/hafake"
)

// a house with what haus#64 is about: a dimmer on and one off, a lamp
// that only switches, a blind with a position, one wired the wrong way
// round, a cover HA does not say what it is, a garage door
func dimHouse(t *testing.T, fake *hafake.HA) {
	t.Helper()
	fake.SetRegistries([]map[string]any{{"area_id": "ess", "name": "Esszimmer"}},
		[]map[string]any{{"id": "dev-bambi", "area_id": "ess"}},
		[]map[string]any{
			{"entity_id": "light.bambi", "device_id": "dev-bambi"},
			{"entity_id": "light.dimmer", "area_id": "ess"},
			{"entity_id": "light.schalter", "area_id": "ess"},
			{"entity_id": "cover.rollo", "area_id": "ess"},
			{"entity_id": "cover.esszimmer", "area_id": "ess"},
			{"entity_id": "cover.ohne", "area_id": "ess"},
			{"entity_id": "cover.garage", "area_id": "ess"},
		})
	fake.Set("light.bambi", "on", map[string]any{"friendly_name": "Bambi", "brightness": 153.0, "supported_color_modes": []any{"brightness"}})
	fake.Set("light.dimmer", "off", map[string]any{"friendly_name": "Z-Wave-Dimmer", "supported_color_modes": []any{"brightness"}})
	fake.Set("light.schalter", "on", map[string]any{"friendly_name": "Stehlampe", "supported_color_modes": []any{"onoff"}})
	fake.Set("cover.rollo", "open", map[string]any{"friendly_name": "Rollo", "device_class": "shutter", "current_position": 40.0, "supported_features": 15.0})
	fake.Set("cover.esszimmer", "open", map[string]any{"friendly_name": "Esszimmerjalousie", "device_class": "blind", "current_position": 100.0, "supported_features": 15.0})
	fake.Set("cover.ohne", "closed", map[string]any{"friendly_name": "Unbekannt zu", "current_position": 0.0, "supported_features": 15.0})
	fake.Set("cover.garage", "closed", map[string]any{"friendly_name": "Garage", "device_class": "garage", "current_position": 0.0, "supported_features": 15.0})
}

// fmtData is a call's data as "key:value …", by key.
func fmtData(m map[string]any) string {
	var parts []string
	for k, v := range m {
		parts = append(parts, k+":"+fmt.Sprint(v))
	}
	sort.Strings(parts)
	return strings.Join(parts, " ")
}
