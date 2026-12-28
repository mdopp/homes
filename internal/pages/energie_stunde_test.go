package pages

import (
	"testing"

	"github.com/mdopp/homes/internal/ha"
)

// A counter that once reported nonsense (owner 2026-12-27): that day is no
// use of the device, its other days are; the counter's own word is not said.
func TestEnergieNonsenseOfACounter(t *testing.T) {
	a := amounts{"bezug": {1: 6, 2: 6}, "solar": {1: 4, 2: 4}, "geraet:rollo": {1: 5400170, 2: 0.1, 3: 0.2}, "geraet:wp": {1: 9, 2: -3}}
	glaubhaft(a)
	if m := a["geraet:rollo"]; len(m) != 2 || m[2] != 0.1 || m[3] != 0.2 {
		t.Errorf("the shutter: %v", m)
	}
	if m := a["geraet:wp"]; len(m) != 1 || m[1] != 9 {
		t.Errorf("the heat pump: %v", m)
	}
	for in, want := range map[string]string{"Rollo Electric Consumption [kWh]": "Rollo", "Trockner Consumption": "Trockner", "Dose Energie": "Dose", "Energie": "Energie"} {
		got := geraeteOf(ha.EnergyPrefs{Devices: []ha.Device{{Stat: "sensor.x"}}}, []ha.State{{EntityID: "sensor.x", Attributes: map[string]any{"friendly_name": in}}})
		if got[0].name != want {
			t.Errorf("%q: %q, want %q", in, got[0].name, want)
		}
	}
}
