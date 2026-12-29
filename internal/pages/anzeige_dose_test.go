package pages

import (
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
)

// Die Steckdose eines Displays: an bei 30 %, aus bei 80 %, dazwischen bleibt
// sie, wie sie ist, und nach einer halben Stunde Stille geht sie an.
func TestAnzeigenLaden(t *testing.T) {
	fake, cfg, _ := gastHaus(t)
	s, err := anzeige.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	s.Now, cfg.Anzeigen = func() time.Time { return now }, s
	code, _, _ := s.Anbieten("anna")
	a, _, err := s.Einloesen(code)
	if err != nil {
		t.Fatal(err)
	}
	steht := func(want string) {
		t.Helper()
		anzeigenLaden(t.Context(), cfg)
		if st, err := cfg.HA.State(t.Context(), "switch.kaffee"); err != nil || st.State != want {
			t.Errorf("the plug is %q (%v), want %q", st.State, err, want)
		}
	}
	s.Akku(a.ID, 10)
	steht("off") // no plug named: nobody's switch is touched
	if err := s.Stecken(a.ID, "switch.kaffee"); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		prozent int
		want    string
	}{{50, "off"}, {30, "on"}, {55, "on"}, {80, "off"}, {60, "off"}} {
		s.Akku(a.ID, x.prozent)
		steht(x.want)
	}
	now = now.Add(anzeige.Still + time.Minute)
	steht("on")
	if _, ok := s.Prozent(a.ID); ok {
		t.Error("an old reading passes for today's")
	}
	if d := anzeigeDosen(t.Context(), cfg); len(d) != 1 || d[0].Name != "Kaffeemaschine (Küche)" || d[0].Raum != "Küche" {
		t.Errorf("%+v", d)
	}
	fake.Set("switch.kaffee", "unavailable", nil)
	steht("unavailable")
}

// Eine Steckdose, an der eine Lampe hängt oder die eine Automatisierung
// schaltet, bekommt vor der Wahl einen Satz; eine freie keinen.
func TestDoseVorsicht(t *testing.T) {
	fake, cfg, _ := gastHaus(t)
	sagt := func(dose, will string) {
		t.Helper()
		if s := doseVorsicht(t.Context(), cfg, dose); (s == "") != (will == "") || !strings.Contains(s, will) {
			t.Errorf("%s: %q, want %q", dose, s, will)
		}
	}
	sagt("switch.kaffee", "")
	fake.Set("switch.schrank", "on", map[string]any{"friendly_name": "Schranklicht"})
	sagt("switch.schrank", "eine Lampe")
	fake.AddAutomation("morgens", "Kaffee am Morgen", map[string]any{"actions": []any{map[string]any{"action": "switch.turn_on", "target": map[string]any{"entity_id": "switch.kaffee"}}}})
	sagt("switch.kaffee", "„Kaffee am Morgen“")
	fake.Close()
	sagt("switch.kaffee", "nicht nachsehen")
}

// Nach der Wahl eines Raums fragt Homes nach der Steckdose, einmal, und nach
// einem Umzug neu; die alte Steckdose fasst es dann nicht mehr an.
func TestDoseGefragt(t *testing.T) {
	s, err := anzeige.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	code, _, _ := s.Anbieten("anna")
	a, _, _ := s.Einloesen(code)
	ist := func(raum, dose string, gefragt bool) {
		t.Helper()
		if x := s.Alle()[0]; x.Raum != raum || x.Dose != dose || x.Gefragt != gefragt {
			t.Errorf("%+v", x)
		}
	}
	s.Stellen(a.ID, "Küche")
	ist("Küche", "", false)
	s.Stecken(a.ID, "switch.kaffee")
	s.Stellen(a.ID, "Küche")
	ist("Küche", "switch.kaffee", true)
	s.Stellen(a.ID, "Büro")
	ist("Büro", "", false)
	s.Stecken(a.ID, "")
	ist("Büro", "", true)
}
