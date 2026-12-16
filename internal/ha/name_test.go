package ha

import "testing"

// A thing's name on its own page (owner 2026-12-16, the box's page said
// „homeassistant@bumper.local Robert“): the name a person gave it, else its
// friendly name less its device's, else its friendly name, else its id.
func TestRegistryName(t *testing.T) {
	reg := Registry{
		Names:       map[string]string{"vacuum.r": "Robert"},
		DeviceNames: map[string]string{"vacuum.r": "homeassistant@bumper.local", "sensor.r_akku": "homeassistant@bumper.local", "light.l": "Stehlampe", "sensor.x": "Wetter"},
	}
	st := func(id, friendly string) State {
		return State{EntityID: id, Attributes: map[string]any{"friendly_name": friendly}}
	}
	for _, c := range []struct {
		s    State
		want string
	}{
		{st("vacuum.r", "homeassistant@bumper.local Robert"), "Robert"},
		{st("sensor.r_akku", "homeassistant@bumper.local  Batterie"), "Batterie"},
		{st("light.l", "Stehlampe"), "Stehlampe"},          // the device's own name: kept whole
		{st("sensor.x", "Wetterstation"), "Wetterstation"}, // a prefix of a word is no device name
		{st("sensor.y", ""), "sensor.y"},
	} {
		if got := reg.Name(c.s); got != c.want {
			t.Errorf("%s: %q, want %q", c.s.EntityID, got, c.want)
		}
	}
}
