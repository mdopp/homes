package pages

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha/hafake"
)

// robertStumm pins every entity of Robert's device as last heard at at.
func robertStumm(t *testing.T, fake *hafake.HA, cfg StartConfig, at time.Time) {
	t.Helper()
	states, err := cfg.HA.States(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range states {
		if strings.Contains(s.EntityID, hafake.Deebot) {
			fake.Gemeldet(s.EntityID, at)
		}
	}
}

// Docked and full, he may say nothing all day: still his state.
func TestSaugerVollStill(t *testing.T) {
	fake, cfg := saugerHaus(t)
	setRobert(fake, "docked")
	fake.Set("sensor."+hafake.Deebot+"_batterie", "100", map[string]any{"device_class": "battery", "unit_of_measurement": "%"})
	robertStumm(t, fake, cfg, startNow(t).Add(-20*time.Hour))
	_, body := startPage(t, cfg, "family")
	mustContain(t, tileOf(t, section(t, body, "karte-deine-geraete"), robert), `<span class=worte>geladen · 100 %</span>`, "vacuum.start")
}
