package pages

import (
	"testing"
	"time"
)

// The Energie tile's line is the app's (owner 2026-12-06: web and app said
// it differently): the house now, then the sun's today, else the grid's;
// a feed-in counter is not the grid's; a history that fails leaves today
// out; HA's history is asked at most every five minutes.
func TestEnergieKurzSagtWieDieApp(t *testing.T) {
	loc := time.FixedZone("CET", 3600)
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, loc)
	kwh := func(name string) map[string]any {
		return map[string]any{"friendly_name": name, "device_class": "energy", "unit_of_measurement": "kWh"}
	}
	at := func(state string) []map[string]any {
		return []map[string]any{{"state": state, "last_changed": now.Add(-2 * time.Hour).UTC().Format(time.RFC3339)}}
	}

	fake, hc := house(t)
	flowLegs(t, fake, "0", "999.6", "999.6", "0")
	fake.Set("sensor.einsp_total", "2306", kwh("Netzeinspeisung"))
	fake.SetHistory("sensor.einsp_total", at("2300"))
	fake.Set("sensor.bezug_total", "1803.1", kwh("Netzbezug"))
	fake.SetHistory("sensor.bezug_total", at("1800"))
	cfg := StartConfig{HA: hc, Loc: loc, Now: func() time.Time { return now }}
	states, err := hc.States(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := EnergieKurz(t.Context(), cfg, states); got != "Haus 1000 W · heute 3,1 kWh Netzbezug" {
		t.Errorf("the grid's today: %q", got)
	}
	starts, _ := fake.HistoryQueries()
	EnergieKurz(t.Context(), cfg, states)
	if again, _ := fake.HistoryQueries(); len(again) != len(starts) {
		t.Errorf("the history asked again within five minutes: %v", again)
	}
	cfg.Now = func() time.Time { return now.Add(6 * time.Minute) }
	EnergieKurz(t.Context(), cfg, states)
	if again, _ := fake.HistoryQueries(); len(again) == len(starts) {
		t.Errorf("not asked again after five minutes: %v", again)
	}

	fake, hc = house(t)
	flowLegs(t, fake, "0", "1000", "0", "0")
	fake.Set("sensor.pv_total", "5012.4", kwh("PV Erzeugung"))
	fake.HistoryDown(true)
	states, _ = hc.States(t.Context())
	cfg.HA = hc
	if got := EnergieKurz(t.Context(), cfg, states); got != "Haus 1,0 kW" {
		t.Errorf("history down: %q", got)
	}
	cfg.OhneEnergie = true
	if got := EnergieKurz(t.Context(), cfg, states); got != "" {
		t.Errorf("energie off: %q", got)
	}
}
