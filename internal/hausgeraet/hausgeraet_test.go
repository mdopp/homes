package hausgeraet

import (
	"fmt"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

var mittag = time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)

// kueche is an oven of device d: key → state, each said vor before noon.
func kueche(name string, vor time.Duration, werte map[string]string) ([]ha.State, ha.Registry) {
	reg := ha.Registry{Platforms: map[string]string{}, Devices: map[string]string{}, Keys: map[string]string{}, DeviceNames: map[string]string{}, Rooms: map[string]string{}, Hidden: map[string]bool{}}
	var states []ha.State
	for k, v := range werte {
		id := "sensor." + k
		at := mittag.Add(-vor).Format(time.RFC3339Nano)
		s := ha.State{EntityID: id, State: v, LastChanged: at, LastUpdated: at, Attributes: map[string]any{}}
		switch k {
		case "sensor_operation_state": // began an hour before the rest
			s.LastChanged = mittag.Add(-vor - time.Hour).Format(time.RFC3339Nano)
			if v == "finished" {
				s.LastChanged = at
			}
		case "sensor_remaining_program_time":
			s.Attributes["unit_of_measurement"] = "h"
		}
		reg.Platforms[id], reg.Devices[id], reg.Keys[id], reg.DeviceNames[id], reg.Rooms[id] = Dienst, "d", k, name, "Küche"
		states = append(states, s)
	}
	return states, reg
}

func TestWhatAnOvenSays(t *testing.T) {
	const ist, soll, rest = "sensor_oven_current_temperature", "number_oven_setpoint_temperature", "sensor_remaining_program_time"
	for _, x := range []struct {
		stand                 string
		mehr                  map[string]string
		worte, wie, oben, unt string
	}{
		{"inactive", nil, "aus", Ruht, "", ""},
		{"ready", map[string]string{rest: "0.5"}, "bereit", Ruht, "", ""},
		{"unavailable", nil, "nicht erreichbar", Ruht, "", ""},
		{"run", map[string]string{ist: "132", soll: "180"}, "heizt auf · 132 von 180 °C", Laeuft, "heizt auf", "Backofen · 132 von 180 °C"},
		{"run", map[string]string{ist: "132", soll: "180", rest: "0.75"}, "heizt auf · 132 von 180 °C", Laeuft, "noch 43 Min.", "Backofen · heizt auf · 132 von 180 °C"},
		{"run", map[string]string{ist: "178", soll: "180", rest: "0.25"}, "noch 13 Min. · 180 °C", Laeuft, "noch 13 Min.", "Backofen · 180 °C"},
		{"run", map[string]string{soll: "180", rest: "1.5"}, "noch 1:28 Std. · 180 °C", Laeuft, "noch 1:28 Std.", "Backofen · 180 °C"},
		{"run", map[string]string{rest: "0.01"}, "gleich fertig", Laeuft, "gleich fertig", "Backofen"},
		{"run", map[string]string{rest: "unknown"}, "läuft", Laeuft, "läuft", "Backofen"},
		{"pause", map[string]string{soll: "180", rest: "0.25"}, "Pause · noch 15 Min. · 180 °C", Laeuft, "Pause", "Backofen · noch 15 Min. · 180 °C"},
		{"finished", nil, "Fertig", Fertig, "Backofen ist fertig", "seit 2 Min."},
		{"actionrequired", nil, "braucht dich", Hilfe, "Backofen: braucht dich", ""},
	} {
		werte := map[string]string{"sensor_operation_state": x.stand, ist: "unknown"}
		for k, v := range x.mehr {
			werte[k] = v
		}
		states, reg := kueche("Marke Oven", 2*time.Minute, werte)
		gs := Find(states, reg, mittag)
		if len(gs) != 1 {
			t.Fatalf("%s: %d ovens", x.stand, len(gs))
		}
		g := gs[0]
		gross, klein := g.Gross("de")
		if got := [...]string{g.Name, g.Art, g.Raum, g.Worte("de"), g.Stand(), gross, klein}; got != [...]string{"Backofen", "backofen", "Küche", x.worte, x.wie, x.oben, x.unt} {
			t.Errorf("%s %v: %q", x.stand, x.mehr, got)
		}
		if a := g.Achtung("de"); (a != "") != (x.wie == Hilfe) {
			t.Errorf("%s: needs a look %q", x.stand, a)
		}
	}
}

// Some ovens say their temperature once and never again: 20 °C from before is not „heizt auf“.
func TestAnOldTemperatureIsNotHeating(t *testing.T) {
	states, reg := kueche("Marke Oven", time.Minute, map[string]string{"sensor_operation_state": "run", "sensor_oven_current_temperature": "20", "number_oven_setpoint_temperature": "180"})
	for i := range states {
		if states[i].EntityID == "sensor.sensor_oven_current_temperature" {
			states[i].LastUpdated = mittag.Add(-3 * time.Hour).Format(time.RFC3339Nano)
		}
	}
	if w := Find(states, reg, mittag)[0].Worte("de"); w != "läuft · 180 °C" {
		t.Error(w)
	}
}

func TestItsSheetAndItsName(t *testing.T) {
	states, reg := kueche("Omas Ofen", 2*time.Minute, map[string]string{"sensor_operation_state": "run", "sensor_oven_current_temperature": "179", "number_oven_setpoint_temperature": "180",
		"sensor_remaining_program_time": "0.25", "sensor_program_progress": "70", "sensor_active_program": "cooking_oven_program_heatingmode_hotair", "sensor_door_state": "closed", "sensor_oven_water_tank": "empty"})
	g, ok := Of(states, reg, "sensor.sensor_door_state", mittag)
	if p, da := g.Prozent(); !ok || g.Name != "Omas Ofen" || p != 70 || !da {
		t.Errorf("%v %q %d", ok, g.Name, p)
	}
	if got := fmt.Sprint(g.Angaben()); got != "[{Programm Heißluft} {Fertig um 12:13} {Eingestellt 180 °C} {Temperatur 179 °C} {Tür zu} {Wassertank leer}]" {
		t.Error(got)
	}
	reg.Hidden["sensor.sensor_operation_state"] = true
	if _, ok := Of(states, reg, "sensor.sensor_door_state", mittag); ok {
		t.Error("hidden in Home Assistant and shown")
	}
	if len(Find(states[:0], reg, mittag)) != 0 {
		t.Error("none")
	}
}
