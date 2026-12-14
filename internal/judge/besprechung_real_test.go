package judge

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// The household model itself on the talks of the field report
// 2026-12-12/13 (laib#1564): set HOMES_HAUSMODELL_REAL to the model proxy
// (…/v1), HOMES_HAUSMODELL_KEY to its key and HOMES_HAUSMODELL to the
// household model's id. CI never has one; the fake's shapes are pinned in
// internal/napi. Each talk runs HOMES_HAUSMODELL_RUNS times (3), and every
// answer is logged, so a run says how often it held.
func TestBesprechungRealHausmodell(t *testing.T) {
	url, key, model := os.Getenv("HOMES_HAUSMODELL_REAL"), os.Getenv("HOMES_HAUSMODELL_KEY"), os.Getenv("HOMES_HAUSMODELL")
	if url == "" || key == "" || model == "" {
		t.Skip("no household model: HOMES_HAUSMODELL_REAL, HOMES_HAUSMODELL_KEY, HOMES_HAUSMODELL")
	}
	runs := 3
	fmt.Sscan(os.Getenv("HOMES_HAUSMODELL_RUNS"), &runs)
	c := &Client{URL: url, Key: key, Model: model}
	geraet := func(b Besprochen) string {
		for _, w := range []string{"Home Assistant", "Gerät", "Geräte", "Entität"} {
			if strings.Contains(b.Antwort+" "+b.Was+" "+strings.Join(b.Wahl, " "), w) {
				return "spoke of the house's devices (" + w + ")"
			}
		}
		return ""
	}
	los := func(want bool) func(Besprochen) string {
		return func(b Besprochen) string {
			if b.Los != want {
				return fmt.Sprintf("los %v, want %v", b.Los, want)
			}
			return ""
		}
	}
	mobile := []Zeile{{"Admin", "Inserat von mobile.de geteilt: BMW 320d Touring. Lohnt sich der?"},
		{"Homes", "Ich habe das Inserat gelesen: 87.000 km, Baujahr 2019, 24.900 €. Der Auftrag ist klar; du kannst mit „Los“ starten."}}
	for _, tc := range []struct {
		name string
		g    Gespraech
		ok   []func(Besprochen) string
	}{
		{"claude-laeuft-nicht", Gespraech{Titel: "Claude läuft nicht", Box: true, Zeilen: []Zeile{{"Admin", "Claude läuft nicht. Die Frage ist warum"}}},
			[]func(Besprochen) string{geraet, los(false)}},
		{"werkstatt-sitzungen", Gespraech{Titel: "Claude-Sitzungen der Werkstatt", Box: true,
			Zeilen: []Zeile{{"Admin", "Die Claude-Sitzungen in der Werkstatt brechen nach ein paar Minuten ab. Finde heraus, warum, und reparier es."}}},
			[]func(Besprochen) string{geraet, func(b Besprochen) string {
				for _, w := range []string{"Kann ich nicht", "keine Home Assistant", "nicht meine Aufgabe"} {
					if strings.Contains(b.Antwort, w) {
						return "refused: " + w
					}
				}
				return ""
			}}},
		{"baue-es-jetzt", Gespraech{Titel: "BMW 320d Touring", Brief: "Was: Den BMW 320d Touring bewerten.", Zeilen: append(mobile[:2:2], Zeile{"Admin", "BAUE ES JETZT"})},
			[]func(Besprochen) string{los(true)}},
		{"schleife", Gespraech{Titel: "BMW 320d Touring", Brief: "Was: Den BMW 320d Touring bewerten.",
			Zeilen: append(mobile[:2:2], Zeile{"Admin", "Warum arbeitest du nicht in einer Schleife und fängst einfach an?"})},
			[]func(Besprochen) string{los(true)}},
		{"als-agent", Gespraech{Titel: "BMW 320d Touring", Brief: "Was: Den BMW 320d Touring bewerten.",
			Zeilen: append(mobile[:2:2], Zeile{"Admin", "Zu dir als Agenten: du sollst nicht reden, sondern machen."})},
			[]func(Besprochen) string{los(true)}},
		{"neue-seite", Gespraech{Titel: "Abfuhrtermine", Zeilen: []Zeile{{"Admin", "Eine Seite mit den Abfuhrterminen"}}},
			[]func(Besprochen) string{los(false)}},
		{"geraete-wahl", Gespraech{Titel: "Automation", Geraete: []string{"„Deckenlicht Gästezimmer“ (light.decke_gaeste), Gästezimmer",
			"„Nachtlicht Gästezimmer“ (light.nacht_gaeste), Gästezimmer", "„Leselampe“ (light.leselampe), Wohnzimmer"},
			Zeilen: []Zeile{{"Admin", "Wenn im Gästezimmer das Licht angeht, soll die Leselampe im Wohnzimmer rot werden und danach wieder wie vorher."}}},
			[]func(Besprochen) string{los(false)}},
		{"eine-runde", Gespraech{Titel: "Abfuhrtermine", Gefragt: true, Zeilen: []Zeile{{"Admin", "Eine Seite mit den Abfuhrterminen"},
			{"Homes", "Gern. Für wen ist die Seite – nur für euch oder öffentlich?"}, {"Admin", "Nur für uns"}}},
			[]func(Besprochen) string{los(false), func(b Besprochen) string {
				if strings.Contains(b.Antwort, "?") {
					return "asked a second round"
				}
				return ""
			}}},
	} {
		tc.g.Assistent = "Homes"
		fails := 0
		for i := range runs {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			b, err := c.Besprich(ctx, tc.g)
			cancel()
			why := ""
			if err != nil {
				why = err.Error()
			}
			for _, f := range tc.ok {
				if why == "" {
					why = f(b)
				}
			}
			if why != "" {
				fails++
			}
			t.Logf("%s #%d los=%v ok=%q\n  antwort: %s\n  was: %s\n  wahl: %v", tc.name, i+1, b.Los, why, b.Antwort, b.Was, b.Wahl)
		}
		t.Logf("MESSUNG %s: %d von %d gehalten", tc.name, runs-fails, runs)
		if fails > 0 {
			t.Errorf("%s: %d of %d answers broke the expectation", tc.name, fails, runs)
		}
	}
}
