package pages

import (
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
	code, _ := s.Anbieten("anna")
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
	if d := anzeigeDosen(t.Context(), cfg); len(d) != 1 || d[0].Name != "Kaffeemaschine (Küche)" {
		t.Errorf("%+v", d)
	}
	fake.Set("switch.kaffee", "unavailable", nil)
	steht("unavailable")
}
