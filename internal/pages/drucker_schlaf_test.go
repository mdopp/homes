package pages

import (
	"testing"
)

// The owner (2026-12-16): a printer whose sensors HA has not reached for
// less than a day sleeps. Räume, its tile on Start and its own page say
// „schläft“, grey and calm: no warning, no hint under Jetzt, not first
// among Deine Geräte. druckerCfg's now is five hours after the fake's
// last_changed.
func TestDruckerSchlaeft(t *testing.T) {
	fake, hc := house(t)
	epson(t, fake, "unavailable", 12)
	fake.Set("light.ok", "on", map[string]any{"friendly_name": "Gute Lampe"})
	cfg := druckerCfg(hc)
	cfg.Favorites = favorites(t, `{"anna": ["light.ok", "sensor.epson_wf_3540_series"]}`)

	_, body, _ := familyPage(t, Raeume, cfg, "GET", "/raeume", "")
	buero := section(t, body, "karte-buero")
	mustContain(t, buero, `<a href="/raeume/sensor.epson_wf_3540_series">Drucker · schläft</a> <span class=k>seit heute 10:00</span>`)
	mustNotContain(t, buero, "nicht erreichbar", "warn")

	_, start := startPageAs(t, cfg, "anna", "family")
	g := section(t, start, "karte-deine-geraete")
	mustContain(t, g, `style="--farbe:var(--faint)" data-seite="/raeume/sensor.epson_wf_3540_series"`, `<span class=worte>schläft</span>`)
	mustNotContain(t, g, "nicht erreichbar")
	before(t, g, "Gute Lampe", "schläft") // on comes first; a sleeping printer needs no look
	mustNotContain(t, start, "karte-jetzt", "geraet:sensor.epson")

	_, en := startPageIn(t, cfg, "anna", "family", "en")
	mustContain(t, section(t, en, "karte-deine-geraete"), `<span class=worte>asleep</span>`)

	_, page, _ := familyPage(t, Ding, cfg, "GET", "/raeume/sensor.epson_wf_3540_series", "")
	mustContain(t, page, "<li>schläft <span class=k>seit heute 10:00</span></li>")
}

// After a day it is as before: „nicht erreichbar“, first among Deine
// Geräte, and a hint under Jetzt.
func TestDruckerNachEinemTagNichtErreichbar(t *testing.T) {
	fake, hc := house(t)
	epson(t, fake, "unavailable", 12)
	fake.Set("light.ok", "on", map[string]any{"friendly_name": "Gute Lampe"})
	cfg := zweiTageSpaeter(hc)
	cfg.Favorites = favorites(t, `{"anna": ["light.ok", "sensor.epson_wf_3540_series"]}`)

	_, start := startPageAs(t, cfg, "anna", "family")
	g := section(t, start, "karte-deine-geraete")
	mustContain(t, g, `<span class=worte>nicht erreichbar</span>`)
	mustNotContain(t, g, "schläft")
	before(t, g, "nicht erreichbar", "Gute Lampe")
	mustContain(t, section(t, start, "karte-jetzt"), `data-hinweis="geraet:sensor.epson_wf_3540_series" data-stand="nicht erreichbar"`)

	_, body, _ := familyPage(t, Raeume, cfg, "GET", "/raeume", "")
	mustContain(t, section(t, body, "karte-buero"), "Drucker · nicht erreichbar")
}

// Sleep is a printer's: a lamp unavailable for as short a time stays „nicht
// erreichbar“, with its hint.
func TestUnerreichbarKeinDruckerSchlaeftNicht(t *testing.T) {
	fake, hc := house(t)
	fake.Set("light.weg", "unavailable", map[string]any{"friendly_name": "Weg-Lampe"}) // since 10:00, five hours
	cfg := druckerCfg(hc)
	cfg.Favorites = favorites(t, `{"anna": ["light.weg"]}`)
	_, start := startPageAs(t, cfg, "anna", "family")
	mustContain(t, section(t, start, "karte-jetzt"), "Weg-Lampe: nicht erreichbar")
	mustContain(t, section(t, start, "karte-deine-geraete"), `<span class=worte>nicht erreichbar</span>`)
	mustNotContain(t, start, "schläft")
}
