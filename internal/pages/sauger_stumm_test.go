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

// The owner, 2026-12-17: Robert showed „lädt, 85 %“ while he stood in
// another room. Charging and silent for 40 minutes, his tile on Start says
// since when he said nothing, grey, without a button; his row in his room
// the same without its tap; his page has no button (not Finden either),
// not his last battery or area as now, and says why; on the Hauskarte his
// chip says it in one short line, his sheet why. Answering again, all of it comes back.
func TestSaugerStumm(t *testing.T) {
	fake, cfg := saugerHaus(t)
	setRobert(fake, "docked")
	robertStumm(t, fake, cfg, startNow(t).Add(-40*time.Minute))

	_, body := startPage(t, cfg, "family")
	k := tileOf(t, section(t, body, "karte-deine-geraete"), robert)
	mustContain(t, k, `style="--farbe:var(--faint)"`, `<span class=worte>keine Antwort seit 09:20</span>`, `href="/raeume/`+robert+`"`)
	mustNotContain(t, k, "<form", "name=tun", "knoepfe", "aktiv", "lädt")

	_, raeume, _ := familyPage(t, Raeume, cfg, "GET", "/raeume", "family")
	mustContain(t, raeume, "keine Antwort seit 09:20")
	mustNotContain(t, raeume, `value=vacuum.start`, "lädt · 46 %")

	_, seite, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	mustContain(t, seite, "keine Antwort seit 09:20", "Robert meldet sich nicht mehr: was hier steht, ist sein letzter Stand, nicht jetzt. Die Knöpfe gehen wieder, sobald er sich meldet.",
		"<span class=teil>Filter</span>", "Letzte Reinigung") // his care parts and his last clean stay: they are no state of now
	mustNotContain(t, seite, "vacuum.start", "vacuum.pause", "vacuum.return_to_base", "vacuum.locate", "vacuum.clean_area", "data-fahrt", "46 %", "12,5 m²", "lädt", "Gewechselt</button>", "id=einstellungen")

	_, karte, _ := familyPage(t, Hauskarte, cfg, "GET", HauskartePath, "family")
	mustContain(t, karte, `">Robert antwortet nicht – Stand 09:20</button>`, "Robert meldet sich nicht mehr")
	mustNotContain(t, karte, "vacuum.clean_area", "Robert: keine Antwort")
	if n := strings.Count(karte, "Robert meldet sich nicht mehr"); n != 1 {
		t.Errorf("the hint %d times, not only in his sheet", n)
	}

	// a day on, the date instead of the time
	cfg.Now = func() time.Time { return startNow(t).Add(24 * time.Hour) }
	_, body = startPage(t, cfg, "family")
	mustContain(t, tileOf(t, section(t, body, "karte-deine-geraete"), robert), `<span class=worte>keine Antwort seit 14.10.</span>`)

	// he reports again: his state and his buttons
	cfg.Now = nil
	robertStumm(t, fake, cfg, startNow(t).Add(-2*time.Minute))
	_, body = startPage(t, cfg, "family")
	k = tileOf(t, section(t, body, "karte-deine-geraete"), robert)
	mustContain(t, k, `<span class=worte>lädt · 46 %</span>`, `<span class=knoepfe>`, "vacuum.start")
	_, seite, _ = familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	mustContain(t, seite, "vacuum.locate", "46 %", "id=einstellungen")
	mustNotContain(t, seite, "meldet sich nicht mehr")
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
