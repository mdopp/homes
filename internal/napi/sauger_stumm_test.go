package napi

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/sauger"
)

// robertGemeldet pins every entity of Robert's device as last heard at at.
func robertGemeldet(t *testing.T, fake *hafake.HA, at time.Time) {
	t.Helper()
	states, err := (&ha.Client{URL: fake.URL, Token: "ha-token"}).States(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range states {
		if strings.Contains(s.EntityID, hafake.Deebot) {
			fake.Gemeldet(s.EntityID, at)
		}
	}
}

// The card's "sauger" says when Robert last reported and from when he
// counts as silent (owner 2026-12-17), so a card the phone does not read
// again turns by itself; silent, "stumm", no tippen, no knoepfe, and his
// text and wort „keine Antwort seit …“ — the time today, the date before
// —, also on his sheet, whose "erreichbar" is false then.
func TestNapiSaugerStumm(t *testing.T) {
	fake, get := saugerHaus(t, time.Now().Add(-3*time.Hour))
	vor := time.Now().Add(-2 * time.Minute).Truncate(time.Millisecond)
	robertGemeldet(t, fake, vor)
	c := get("/napi/portal/state?entity_id=" + robert)["card"].(map[string]any)
	k := c["sauger"].(map[string]any)
	if c["text"] != "lädt · 46 %" || k["stumm"] != nil || k["gemeldet_ms"] != float64(vor.UnixMilli()) || k["stumm_ab_ms"] != float64(vor.Add(sauger.StummKurz).UnixMilli()) || k["tippen"] != "vacuum.start" {
		t.Errorf("answering: %v", c)
	}

	still := time.Now().Add(-40 * time.Minute).Truncate(time.Millisecond)
	robertGemeldet(t, fake, still)
	want := sauger.StummText("de", still, time.Now())
	for _, path := range []string{"/napi/portal/state?entity_id=" + robert, "/napi/geraet?entity_id=" + robert} {
		out := get(path)
		c := out["card"].(map[string]any)
		k := c["sauger"].(map[string]any)
		if !strings.HasPrefix(want, "keine Antwort seit ") || c["text"] != want || c["wort"] != want || c["achtung"] != nil ||
			k["stumm"] != true || k["gemeldet_ms"] != float64(still.UnixMilli()) || k["tippen"] != nil || k["knoepfe"] != nil || k["batterie"] != nil || k["flaeche"] != nil {
			t.Errorf("%s silent: %v", path, c)
		}
		if out["einstellungen"] != nil {
			t.Errorf("%s: settings for a silent robot: %v", path, out["einstellungen"])
		}
		if s, ok := out["sauger"].(map[string]any); ok && (s["erreichbar"] != false || s["flaeche_text"] != nil || s["dauer_text"] != nil || s["mopp"] != nil || s["pflege"] == nil) {
			t.Errorf("%s: the sheet reaches him: %v", path, s)
		}
	}
	favs := get("/napi/portal/favorites")["favorites"].([]any)
	if c := favs[0].(map[string]any); c["text"] != want || c["sauger"].(map[string]any)["knoepfe"] != nil {
		t.Errorf("favourites: %v", c)
	}

	robertGemeldet(t, fake, time.Now().Add(-30*time.Hour)) // yesterday or before: the date
	if c := get("/napi/portal/state?entity_id=" + robert)["card"].(map[string]any); c["text"] != "keine Antwort seit "+time.Now().Add(-30*time.Hour).Format("02.01.") {
		t.Errorf("since yesterday: %v", c["text"])
	}

	fake.Set("sensor."+hafake.Deebot+"_batterie", "100", map[string]any{"device_class": "battery", "unit_of_measurement": "%"}) // docked and full: no limit
	if k := get("/napi/portal/state?entity_id=" + robert)["card"].(map[string]any)["sauger"].(map[string]any); k["stumm"] != nil || k["stumm_ab_ms"] != nil || k["gemeldet_ms"] == nil {
		t.Errorf("docked and full: %v", k)
	}

	fake.Change(robert, "unavailable", map[string]any{"friendly_name": "Robert"}) // HA lost him: since then, at once
	c = get("/napi/portal/state?entity_id=" + robert)["card"].(map[string]any)
	k = c["sauger"].(map[string]any)
	if !strings.HasPrefix(c["text"].(string), "keine Antwort seit ") || k["stumm"] != true || k["stumm_ab_ms"] == nil || k["knoepfe"] != nil || c["achtung"] != "nicht erreichbar" {
		t.Errorf("unavailable: %v", c)
	}
}

// A robot stuck and silent may be anywhere now: no „steckt fest“ from his
// last word (Jetzt, the live notification).
func TestJetztSaugerStumm(t *testing.T) {
	_, fake, jetzt := jetztHaus(t, nil)
	fake.AddDeebot("", time.Now().Add(-3*time.Hour))
	fake.Set(robert, "error", map[string]any{"friendly_name": "Robert"})
	if got := texteVon(jetzt("dev1").Zeilen); !strings.Contains(got, "Robert steckt fest") {
		t.Fatalf("stuck and answering: %s", got)
	}
	robertGemeldet(t, fake, time.Now().Add(-2*time.Hour))
	if got := texteVon(jetzt("dev1").Zeilen); strings.Contains(got, "Robert") {
		t.Errorf("stuck and silent: %s", got)
	}
}
