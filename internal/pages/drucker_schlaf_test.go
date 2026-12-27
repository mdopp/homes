package pages

import (
	"testing"
)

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
