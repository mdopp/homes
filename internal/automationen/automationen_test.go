package automationen

import (
	"context"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// haus is a house with the Deebot in the Flur, a lamp in the Küche and
// four automations: one triggers on the vacuum's battery sensor (another
// entity of its device), one names the vacuum in its action, one names a
// lamp in its condition, one from YAML without an id names nothing.
func haus(t *testing.T) (*hafake.HA, *ha.Client) {
	t.Helper()
	fake := hafake.New("tok")
	t.Cleanup(fake.Close)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur"}, {"area_id": "kueche", "name": "Küche"}, {"area_id": "bad", "name": "Bad"}}, nil,
		[]map[string]any{{"entity_id": "light.kueche", "area_id": "kueche"}, {"entity_id": "light.bad", "area_id": "bad"},
			{"entity_id": "automation.bad_licht", "area_id": "bad"}})
	fake.AddDeebot("flur", time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC))
	fake.Set("light.kueche", "off", map[string]any{"friendly_name": "Küche"})
	fake.Set("light.bad", "off", map[string]any{"friendly_name": "Bad"})
	fake.AddAutomation("akku_leer", "Robert heim, wenn der Akku leer ist", map[string]any{
		"triggers": []any{map[string]any{"trigger": "numeric_state", "entity_id": "sensor." + hafake.Deebot + "_batterie", "below": 15}},
		"actions":  []any{map[string]any{"action": "notify.signal"}}})
	fake.AddAutomation("morgens_saugen", "Morgens saugen", map[string]any{
		"triggers": []any{map[string]any{"trigger": "time", "at": "09:00:00"}},
		"actions":  []any{map[string]any{"action": "vacuum.start", "target": map[string]any{"entity_id": "vacuum." + hafake.Deebot}}}})
	fake.AddAutomation("kueche_nachts", "Küche nachts", map[string]any{
		"triggers":   []any{map[string]any{"trigger": "time", "at": "23:00:00"}},
		"conditions": []any{map[string]any{"condition": "state", "entity_id": "light.kueche", "state": "on"}},
		"actions":    []any{map[string]any{"action": "light.turn_off", "target": map[string]any{"entity_id": []any{"light.kueche"}}}}})
	fake.AddAutomation("bad_licht", "Bad-Licht", map[string]any{"actions": []any{map[string]any{"action": "light.turn_on", "target": map[string]any{"entity_id": "light.kueche"}}}})
	fake.Set("automation.morgens_saugen", "off", map[string]any{"id": "morgens_saugen", "friendly_name": "Morgens saugen", "last_triggered": "2026-12-14T08:00:00.5+00:00"})
	fake.Set("automation.ohne_id", "on", map[string]any{"friendly_name": "Aus YAML"})
	fake.Set("automation.weg", "unavailable", map[string]any{"friendly_name": "Kaputt"})
	return fake, &ha.Client{URL: fake.URL, Token: "tok"}
}

// Aus: every automation, from YAML without an id too, by name; on or off,
// when it last ran, out of HA's reach.
func TestAus(t *testing.T) {
	_, c := haus(t)
	states, err := c.States(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	as := Aus(states)
	var names []string
	for _, a := range as {
		names = append(names, a.Name)
	}
	if len(as) != 6 || names[0] != "Aus YAML" || names[1] != "Bad-Licht" || names[5] != "Robert heim, wenn der Akku leer ist" {
		t.Fatalf("automations %q", names)
	}
	for _, a := range as {
		switch a.Entity {
		case "automation.morgens_saugen":
			if a.An || !a.Zuletzt.Equal(time.Date(2026, 12, 14, 8, 0, 0, 5e8, time.UTC)) {
				t.Errorf("morgens: %+v", a)
			}
		case "automation.akku_leer":
			if !a.An || !a.Zuletzt.IsZero() {
				t.Errorf("akku: %+v", a)
			}
		case "automation.weg":
			if !a.Weg || a.An {
				t.Errorf("weg: %+v", a)
			}
		}
	}
}

// Fuer: the vacuum's page lists what names it or another entity of its
// device, in a trigger or an action; a lamp's what names it in a
// condition; a thing nothing names, none; HA silent, an error.
func TestFuer(t *testing.T) {
	_, c := haus(t)
	ctx := context.Background()
	states, _ := c.States(ctx)
	reg, _ := c.CachedRegistry(ctx)
	got := func(entity string) []string {
		as, err := Fuer(ctx, c, states, entity, reg.Devices[entity])
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, a := range as {
			out = append(out, a.Entity)
		}
		return out
	}
	if g := got("vacuum." + hafake.Deebot); len(g) != 2 || g[0] != "automation.morgens_saugen" || g[1] != "automation.akku_leer" {
		t.Errorf("the vacuum's: %v", g) // by name: Morgens saugen, Robert heim …
	}
	if g := got("light.kueche"); len(g) != 2 || g[0] != "automation.bad_licht" || g[1] != "automation.kueche_nachts" {
		t.Errorf("the lamp's: %v", g)
	}
	if g := got("light.bad"); len(g) != 0 {
		t.Errorf("nothing names the bath's lamp: %v", g)
	}
	if _, err := Fuer(ctx, &ha.Client{URL: "http://127.0.0.1:1", Token: "tok"}, states, "light.kueche", ""); err == nil {
		t.Error("HA silent, no error")
	}
}

// MitRaum: its own area first (Bad-Licht is the bath's though it names the
// kitchen), else the one room of what it names (the vacuum's device: the
// Flur), else none (a time and a message name no room).
func TestMitRaum(t *testing.T) {
	_, c := haus(t)
	ctx := context.Background()
	states, _ := c.States(ctx)
	reg, _ := c.CachedRegistry(ctx)
	raum := map[string]string{}
	for _, a := range MitRaum(ctx, c, Aus(states), reg) {
		raum[a.Entity] = a.Raum
	}
	for e, want := range map[string]string{"automation.bad_licht": "Bad", "automation.kueche_nachts": "Küche", "automation.morgens_saugen": "Flur",
		"automation.akku_leer": "Flur", "automation.ohne_id": ""} {
		if raum[e] != want {
			t.Errorf("%s: %q, want %q", e, raum[e], want)
		}
	}
	// HA silent: only the own areas
	as := MitRaum(ctx, &ha.Client{URL: "http://127.0.0.1:1", Token: "tok"}, Aus(states), reg)
	for _, a := range as {
		if a.Raum != "" && a.Entity != "automation.bad_licht" {
			t.Errorf("silent HA, yet %s in %q", a.Entity, a.Raum)
		}
	}
}
