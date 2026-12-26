package napi

import (
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/ha"
)

// The app's „Alle Geräte“ (owner 2026-12-26): the page's rooms with the
// favourites' cards, the person's ☆ on each, and „Alle aus“.
func TestGeraeteRaeume(t *testing.T) {
	fake, h := houseWith(t, func(c *Config) {
		c.Favorites = favoriten.Open(t.TempDir())
		c.Whoami = func(b string) (string, bool) { return map[string]string{"dev1": "anna", "dev2": "ben"}[b], true }
		c.Raeume = func(states []ha.State, _ ha.Registry) ([]Raum, []string) {
			var an []string
			for _, s := range states {
				if s.EntityID == "light.kueche" && s.State == "on" {
					an = append(an, s.EntityID)
				}
			}
			return []Raum{{Name: "Küche", Dinge: []string{"light.kueche", "switch.weg"}}, {Name: "Leer"}}, an
		}
	})
	fake.SetRegistries([]map[string]any{{"area_id": "k", "name": "Küche"}}, nil, nil)
	lies := func(wer string) string {
		t.Helper()
		code, body := raw(t, h, "GET", "/napi/geraete", wer, "")
		if code != 200 {
			t.Fatalf("geraete: %d %s", code, body)
		}
		return string(body)
	}
	b := lies("dev1")
	for _, w := range []string{`"lichter":1`, `"room":"Küche"`, `"entity_id":"light.kueche"`, `"text":"an`, `"stern":false`} {
		if !strings.Contains(b, w) {
			t.Errorf("want %s in %s", w, b)
		}
	}
	if strings.Contains(b, "Leer") || strings.Contains(b, "switch.weg") {
		t.Errorf("an empty room, or a thing HA no longer has: %s", b)
	}
	if code, body := raw(t, h, "POST", "/napi/geraete", "dev1", `{"tun":"stern","entity_id":"light.kueche","an":true}`); code != 200 {
		t.Fatalf("pin: %d %s", code, body)
	}
	if !strings.Contains(lies("dev1"), `"stern":true`) || strings.Contains(lies("dev2"), `"stern":true`) {
		t.Error("a ☆ is its person's own")
	}
	if code, _ := raw(t, h, "POST", "/napi/geraete", "dev1", `{"tun":"licht_aus"}`); code != 200 {
		t.Errorf("all off: %d", code)
	}
	if n := len(fake.Calls()); n != 1 {
		t.Errorf("one call for the one lamp that is on, got %d", n)
	}
	for _, body := range []string{`{`, `{"tun":"anderes"}`, `{"tun":"stern","entity_id":"x"}`} {
		if code, _ := raw(t, h, "POST", "/napi/geraete", "dev1", body); code != 400 {
			t.Errorf("%s: %d", body, code)
		}
	}
}

func TestGeraeteRaeumeWithoutThePage(t *testing.T) {
	_, h := house(t)
	if code, _ := raw(t, h, "GET", "/napi/geraete", "dev1", ""); code != 404 {
		t.Errorf("the app opens the page then: %d", code)
	}
}
