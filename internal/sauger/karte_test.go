package sauger

import (
	"testing"

	"github.com/mdopp/homes/internal/ha"
)

// A picture belongs to the map the select names only when the select is
// the same before and after the fetch and the picture was drawn after its
// last change; a picture HA cannot date, or no select, never.
func TestKarteStand(t *testing.T) {
	v := func(karte, geaendert, bild string) Sauger {
		return Sauger{Karte: "image.x_karte", Stand: bild, AktiveKarte: ha.State{EntityID: "select.x_aktive_karte", State: karte, LastChanged: geaendert}}
	}
	vor := v("1059044456", "2026-12-18T09:00:00+00:00", "2026-12-18T09:05:00.5+00:00")
	for name, c := range map[string]struct {
		vor, nach Sauger
		want      bool
	}{
		"same map, drawn after":    {vor, vor, true},
		"select changed meanwhile": {vor, v("422199614", "2026-12-18T09:06:00+00:00", vor.Stand), false},
		"select rewritten":         {vor, v("1059044456", "2026-12-18T09:06:00+00:00", vor.Stand), false},
		"drawn before the change":  {v("1059044456", "2026-12-18T09:00:00+00:00", "2026-12-18T08:59:00+00:00"), vor, false},
		"picture unavailable":      {v("1059044456", vor.AktiveKarte.LastChanged, "unavailable"), vor, false},
		"no select":                {v("", "", vor.Stand), v("", "", vor.Stand), false},
	} {
		if stand, ok := c.vor.KarteStand(c.nach); ok != c.want || ok && stand.Format("15:04:05") != "09:05:00" {
			t.Errorf("%s: %v %v", name, stand, ok)
		}
	}
}

// The kept map shows neither the robot nor his path; the charger and the
// map stay; a PNG stays as it is.
func TestOhneRoboter(t *testing.T) {
	svg := `<svg><defs><g id="d"><circle r="5"/></g></defs><image href="x"/><g transform-origin="50% 50%" transform="scale(1 -1)"><path stroke="#fff" d="M 1 2" fill="none"/></g><use href="#c" x="1" y="2"/><use href="#d" x="3.5" y="4"/></svg>`
	if got := string(OhneRoboter([]byte(svg), "image/svg+xml")); got != `<svg><defs><g id="d"><circle r="5"/></g></defs><image href="x"/><use href="#c" x="1" y="2"/></svg>` {
		t.Errorf("svg: %s", got)
	}
	if got := string(OhneRoboter([]byte(svg), "image/png")); got != svg {
		t.Errorf("png: %s", got)
	}
}
