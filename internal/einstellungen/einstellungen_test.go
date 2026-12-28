package einstellungen

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

var robert = "vacuum." + hafake.Deebot

// house is the box's Deebot with a lamp of another device, read as the pages read it.
func house(t *testing.T, edit func(*hafake.HA)) ([]ha.State, ha.Registry) {
	t.Helper()
	fake := hafake.New("tok")
	t.Cleanup(fake.Close)
	fake.SetRegistries(nil, []map[string]any{{"id": "dev-lampe", "name": "Stehlampe"}},
		[]map[string]any{{"entity_id": "light.stehlampe", "device_id": "dev-lampe"}, {"entity_id": "switch.stehlampe_nachtlicht", "device_id": "dev-lampe"}})
	fake.Set("light.stehlampe", "on", map[string]any{"friendly_name": "Stehlampe"})
	fake.Set("switch.stehlampe_nachtlicht", "off", map[string]any{"friendly_name": "Stehlampe Nachtlicht"})
	fake.AddDeebot("", time.Now())
	if edit != nil {
		edit(fake)
	}
	c := &ha.Client{URL: fake.URL, Token: "tok"}
	states, err := c.States(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	reg, ok := c.CachedRegistry(context.Background())
	if !ok {
		t.Fatal("no registry")
	}
	return states, reg
}

// Robert's settings (owner 2026-12-16): his suction power first, from his
// fan_speed_list, then his device's selects, switches and numbers by name,
// each named without the device's name; sensors, buttons and the lamp's
// switch (another device) are not his.
func TestRobertsSettings(t *testing.T) {
	states, reg := house(t, nil)
	es := Fuer(states, reg, robert)
	var got []string
	for _, e := range es {
		got = append(got, e.Art+" "+e.Name+" = "+e.Wert)
	}
	want := []string{"saugkraft  = normal", "select Aktive Karte = 422199614", "number Reinigungsdurchgänge = 1",
		"switch Teppich-Boost = on", "select Wasserdurchfluss = medium"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	if !reflect.DeepEqual(es[0].Optionen, []string{"quiet", "normal", "max", "max+"}) || es[0].Dienst() != "vacuum.set_fan_speed" || !es[0].Erreichbar {
		t.Errorf("suction %+v", es[0])
	}
	if n := es[2]; n.Min != 1 || n.Max != 4 || n.Schritt != 1 || n.Dienst() != "number.set_value" {
		t.Errorf("number %+v", n)
	}
	if s := es[3]; !s.An() || s.Dienst() != "switch.turn_off" {
		t.Errorf("switch on turns off: %+v", s)
	}
	if w := es[4]; w.Dienst() != "select.select_option" || len(w.Optionen) != 4 {
		t.Errorf("select %+v", w)
	}
}

// Any device, not just a vacuum: the lamp's night light is its setting;
// one a person hid in HA stays out, one out of reach says so, and a thing
// without a device has none.
func TestAnyDevice(t *testing.T) {
	states, reg := house(t, func(f *hafake.HA) {
		f.HideByUser("select." + hafake.Deebot + "_aktive_karte")
		f.Set("switch."+hafake.Deebot+"_teppich_boost", "unavailable", map[string]any{"friendly_name": hafake.DeebotGeraet + " Teppich-Boost"})
		f.Set("switch.allein", "on", map[string]any{"friendly_name": "Allein"})
	})
	l := Fuer(states, reg, "light.stehlampe")
	if len(l) != 1 || l[0].Entity != "switch.stehlampe_nachtlicht" || l[0].Name != "Nachtlicht" || l[0].An() || l[0].Dienst() != "switch.turn_on" {
		t.Errorf("the lamp's: %+v", l)
	}
	for _, e := range Fuer(states, reg, robert) {
		if e.Entity == "select."+hafake.Deebot+"_aktive_karte" {
			t.Error("a hidden one is shown")
		}
		if e.Entity == "switch."+hafake.Deebot+"_teppich_boost" && e.Erreichbar {
			t.Error("unavailable, yet reachable")
		}
	}
	if es := Fuer(states, reg, "switch.allein"); len(es) != 0 {
		t.Errorf("no device, yet %+v", es)
	}
}

// A vacuum without fan_speed_list has no suction chips; a select without
// options and a number whose max is not above its min are none.
func TestNoneWithoutWhatTheyNeed(t *testing.T) {
	states, reg := house(t, func(f *hafake.HA) {
		f.Set(robert, "docked", map[string]any{"friendly_name": hafake.DeebotGeraet + " Robert"})
		f.Set("select."+hafake.Deebot+"_wasserdurchfluss", "medium", map[string]any{"friendly_name": "x"})
		f.Set("number."+hafake.Deebot+"_reinigungsdurchgange", "1", map[string]any{"friendly_name": "y", "min": 2.0, "max": 2.0})
	})
	for _, e := range Fuer(states, reg, robert) {
		if e.Art == Saugkraft || e.Entity == "select."+hafake.Deebot+"_wasserdurchfluss" || e.Art == Zahl {
			t.Errorf("not a setting: %+v", e)
		}
	}
}

// Owner 2026-12-28 („anders als selbsterklärend“): the lock of a dimmer's own buttons is offered, the lock of its radio,
// which would cut it off from Homes, is not, nor what the maker named in code.
func TestWhatOnlyATechnicianChangesStaysOut(t *testing.T) {
	fake := hafake.New("tok")
	t.Cleanup(fake.Close)
	ids := map[string]string{"select.lampe_local": "Local protection state", "select.lampe_rf": "RF protection state", "number.lampe_dauer": "doorOpenDuration"}
	ents := []map[string]any{{"entity_id": "light.lampe", "device_id": "d"}}
	fake.Set("light.lampe", "on", map[string]any{"friendly_name": "Lampe"})
	for id, name := range ids {
		ents = append(ents, map[string]any{"entity_id": id, "device_id": "d"})
		fake.Set(id, "Unprotected", map[string]any{"friendly_name": "Lampe " + name, "options": []any{"Unprotected", "NoOperationPossible"}, "min": 0.0, "max": 9.0})
	}
	fake.SetRegistries(nil, []map[string]any{{"id": "d", "name": "Lampe"}}, ents)
	c := &ha.Client{URL: fake.URL, Token: "tok"}
	states, err := c.States(t.Context())
	reg, ok := c.CachedRegistry(t.Context())
	if err != nil || !ok {
		t.Fatal(err, ok)
	}
	if es := Fuer(states, reg, "light.lampe"); len(es) != 1 || es[0].Entity != "select.lampe_local" {
		t.Errorf("offered: %+v", es)
	}
}
