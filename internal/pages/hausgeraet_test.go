package pages

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/kinderbild"
)

// The oven stands in its room's list (owner 2027-01-02) and, while it has something to say, at the bottom of that room's displays only.
func TestTheOvenInItsRoom(t *testing.T) {
	now := time.Date(2027, 1, 2, 18, 30, 0, 0, time.UTC)
	reg := ha.Registry{Rooms: map[string]string{}, Platforms: map[string]string{}, Devices: map[string]string{}, Keys: map[string]string{}, DeviceNames: map[string]string{}, Hidden: map[string]bool{}}
	lage := func(stand string) (out []ha.State) {
		for k, v := range map[string]string{"sensor_operation_state": stand, "sensor_oven_current_temperature": "180", "sensor_remaining_program_time": "720", "sensor_door_state": "closed"} {
			id := "sensor." + k
			at := now.Format(time.RFC3339Nano)
			reg.Rooms[id], reg.Platforms[id], reg.Devices[id], reg.Keys[id], reg.DeviceNames[id] = "Küche", "homeconnect_ws", "d", k, "Marke Oven"
			out = append(out, ha.State{EntityID: id, State: v, LastChanged: at, LastUpdated: at, Attributes: map[string]any{"unit_of_measurement": "s"}})
		}
		return append(out, ha.State{EntityID: "light.decke", State: "on", Attributes: map[string]any{"friendly_name": "Decke"}})
	}
	reg.Rooms["light.decke"] = "Küche"
	rs, _ := RaeumeApp()(lage("run"), reg)
	if len(rs) != 1 || !slices.Equal(rs[0].Dinge, []string{"light.decke", "sensor.sensor_operation_state"}) {
		t.Errorf("the list: %+v", rs)
	}
	for _, x := range []struct{ stand, raum, soll string }{
		{"run", "Küche", `{"gross":"noch 12 Min.","klein":"Backofen"}`}, {"finished", "Küche", `{"gross":"Backofen ist fertig","klein":"seit 1 Min.","fertig":true}`},
		{"ready", "Küche", "null"}, {"run", "Bad", "null"}, {"run", "", "null"},
	} {
		if b, _ := json.Marshal(anzeigeOfen(lage(x.stand), reg, x.raum, now)); string(b) != x.soll {
			t.Errorf("%s in %q: %s", x.stand, x.raum, b)
		}
	}
	b := raumBild(azAntwort{Raum: "Küche", Ofen: &azOfen{Gross: "noch 12 Min.", Klein: "Backofen"}}, now)
	if b.Ofen == nil || b.Ofen.Gross != "noch 12 Min." {
		t.Errorf("%+v", b.Ofen)
	}
	if _, felder := kinderbild.Raum(b, "", 0); slices.ContainsFunc(felder, func(f kinderbild.Feld) bool { return strings.Contains(f.ID, "operation") }) {
		t.Error("a display must not switch it")
	}
}
