package pages

import (
	"strings"
	"testing"
)

// Owner 2026-10-24, 2026-12-06: the energy on Start is the Energie tile's
// line — the roof, the house, the battery's charge; Geräte shows what plays
// on top, once, with its buttons landing back on Geräte.
func TestStartHasTheEnergyLineAndGeraeteWhatPlays(t *testing.T) {
	fake, hc := house(t)
	flowLegs(t, fake, "3200", "800", "-1600", "800")
	fake.Set("sensor.soc", "74", map[string]any{"friendly_name": "Akku-Füllstand in Prozent", "unit_of_measurement": "%"})
	fake.Set("media_player.wz", "playing", map[string]any{"friendly_name": "Sonos", "media_title": "Abbey Road", "supported_features": fullPlayer})
	cfg := StartConfig{HA: hc, Module: modulListe(t, "geraete", "energie")}
	_, body, _ := familyPage(t, Start, cfg, "GET", "/start", "family")
	if got := tileLine(t, body, "/energie"); got != "<small>Dach 3,2 kW · Haus 800 W · Akku 74\u00a0%</small>" {
		t.Errorf("Energie's line: %q", got)
	}
	mustNotContain(t, body, "karte-energie", "ins Netz", "Sonos")
	cfg.OhneEnergie = true // energie switched off: no line
	_, body, _ = familyPage(t, Start, cfg, "GET", "/start", "family")
	mustNotContain(t, body, "Dach 3,2 kW")
	cfg.OhneEnergie = false

	_, body, _ = familyPage(t, Raeume, cfg, "GET", "/raeume", "family")
	mustContain(t, body, "<title>Geräte · Homes</title>", "<h1>Geräte</h1>")
	laeuft := section(t, body, "karte-laeuft-gerade")
	mustContain(t, laeuft, `<a href="/raeume/media_player.wz">Sonos</a>`, `value="media_player.media_pause"`, `name=zurueck value="/raeume"`)
	if strings.Count(body, ">Sonos</a>") != 1 {
		t.Error("Sonos twice on Geräte")
	}
	// nothing plays: no card
	fake.Set("media_player.wz", "idle", map[string]any{"friendly_name": "Sonos"})
	_, body, _ = familyPage(t, Raeume, cfg, "GET", "/raeume", "family")
	mustNotContain(t, body, "karte-laeuft-gerade")
}
