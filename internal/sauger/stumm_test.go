package sauger

import (
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/texte"
)

// stummJetzt is the house's now in these tests: 17 December, 12:00 in Berlin.
func stummJetzt(t *testing.T) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	return time.Date(2026, 12, 17, 12, 0, 0, 0, loc)
}

// roberts is Robert in state with battery akku, every entity of his
// device last heard at gemeldet (zero: no last_reported, an HA older than
// 2024.3, and last_updated then), seen at now.
func roberts(t *testing.T, state, akku string, gemeldet, now time.Time) Sauger {
	t.Helper()
	states, reg := robert(t, func(f *hafake.HA) {
		f.Set("vacuum."+hafake.Deebot, state, map[string]any{"friendly_name": "Robert"})
		f.Set("sensor."+hafake.Deebot+"_batterie", akku, map[string]any{"device_class": "battery", "unit_of_measurement": "%"})
	})
	for i := range states {
		if strings.Contains(states[i].EntityID, hafake.Deebot) {
			states[i].LastReported = ""
			if !gemeldet.IsZero() {
				states[i].LastReported = gemeldet.UTC().Format(time.RFC3339Nano)
			}
		}
	}
	v, ok := Of("de", states, reg, "vacuum."+hafake.Deebot, now)
	if !ok {
		t.Fatal("no Robert")
	}
	return v
}

// The owner, 2026-12-17: Robert showed „lädt, 85 %“ while he stood in
// another room, his connection gone. A robot that answers shows its state;
// one whose state cannot stand still (charging under 100 %, cleaning,
// driving home) and that said nothing for 15 minutes shows „keine Antwort
// seit …“ instead, with no buttons; one at rest after an hour; docked and
// full never; one HA lost at once, since HA lost it.
func TestStumm(t *testing.T) {
	now := stummJetzt(t)
	for _, c := range []struct {
		name, state, akku string
		vor               time.Duration
		text              string
		stumm             bool
	}{
		{"answering, charging", "docked", "85", 2 * time.Minute, "lädt · 85 %", false},
		{"charging, quiet 14 min", "docked", "85", 14 * time.Minute, "lädt · 85 %", false},
		{"charging, silent since today", "docked", "85", 15 * time.Minute, "keine Antwort seit 11:45", true},
		{"cleaning, silent", "cleaning", "60", 40 * time.Minute, "keine Antwort seit 11:20", true},
		{"driving home, silent", "returning", "60", 20 * time.Minute, "keine Antwort seit 11:40", true},
		{"idle, quiet 40 min", "idle", "60", 40 * time.Minute, "bereit · 60 %", false},
		{"idle, silent an hour", "idle", "60", time.Hour, "keine Antwort seit 11:00", true},
		{"docked and full, quiet all day", "docked", "100", 30 * time.Hour, "geladen · 100 %", false},
		{"charging, silent since yesterday", "docked", "85", 14 * time.Hour, "keine Antwort seit 16.12.", true},
	} {
		v := roberts(t, c.state, c.akku, now.Add(-c.vor), now)
		seit, stumm := v.Stumm()
		if v.Text("de") != c.text || stumm != c.stumm {
			t.Errorf("%s: %q stumm %v, want %q %v", c.name, v.Text("de"), stumm, c.text, c.stumm)
		}
		if stumm && (!seit.Equal(now.Add(-c.vor)) || v.Erreichbar() || v.Tippen() != "" || v.Knoepfe() != nil || v.Laeuft() || v.Achtung("de") != "") {
			t.Errorf("%s: silent since %s, yet erreichbar %v, tippen %q, knoepfe %v, läuft %v, achtung %q", c.name, seit, v.Erreichbar(), v.Tippen(), v.Knoepfe(), v.Laeuft(), v.Achtung("de"))
		}
		if !stumm && (!v.Erreichbar() || v.Knoepfe() == nil) {
			t.Errorf("%s: answering, yet no buttons", c.name)
		}
	}
}

// What counts as a report: the newest of the vacuum and its device's
// sensors and binary sensors — a battery that moved keeps it answering —,
// not its map, select or event, which HA writes without the robot; HA
// without last_reported: last_updated.
func TestStummGemeldet(t *testing.T) {
	now := stummJetzt(t)
	states, reg := robert(t, func(f *hafake.HA) {
		f.Set("vacuum."+hafake.Deebot, "docked", map[string]any{"friendly_name": "Robert"})
		f.Set("sensor."+hafake.Deebot+"_batterie", "85", map[string]any{"device_class": "battery", "unit_of_measurement": "%"})
	})
	alt, frisch := now.Add(-time.Hour).UTC().Format(time.RFC3339Nano), now.Add(-time.Minute).UTC().Format(time.RFC3339Nano)
	setze := func(frischBei func(id string) bool) {
		for i := range states {
			if strings.Contains(states[i].EntityID, hafake.Deebot) {
				states[i].LastReported = map[bool]string{true: frisch, false: alt}[frischBei(states[i].EntityID)]
			}
		}
	}
	setze(func(id string) bool { return id == "sensor."+hafake.Deebot+"_batterie" })
	if v, _ := Of("de", states, reg, "vacuum."+hafake.Deebot, now); v.stumm() || !v.Gemeldet.Equal(now.Add(-time.Minute)) {
		t.Errorf("the battery reported a minute ago, yet %v since %s", v.stumm(), v.Gemeldet)
	}
	setze(func(id string) bool {
		return !strings.HasPrefix(id, "vacuum.") && !strings.HasPrefix(id, "sensor.") && !strings.HasPrefix(id, "binary_sensor.")
	})
	if v, _ := Of("de", states, reg, "vacuum."+hafake.Deebot, now); !v.stumm() || v.Text("de") != "keine Antwort seit 11:00" {
		t.Errorf("only its map, select and event fresh: %q", v.Text("de"))
	}
	for i := range states { // an HA older than 2024.3
		states[i].LastReported, states[i].LastUpdated = "", now.Add(-20*time.Minute).UTC().Format(time.RFC3339Nano)
	}
	if v, _ := Of("de", states, reg, "vacuum."+hafake.Deebot, now); v.Text("de") != "keine Antwort seit 11:40" {
		t.Errorf("by last_updated: %q", v.Text("de"))
	}
	for i := range states { // HA says no time at all: no rule by time
		states[i].LastReported, states[i].LastUpdated = "", ""
	}
	if v, _ := Of("de", states, reg, "vacuum."+hafake.Deebot, now); v.stumm() || v.Text("de") != "lädt · 85 %" {
		t.Errorf("no time known: %q", v.Text("de"))
	}
}

// One HA lost („unavailable“, „unknown“) says nothing at once, since HA
// lost it (its last_changed), no button; its achtung stays.
func TestStummUnavailable(t *testing.T) {
	now := stummJetzt(t)
	for _, state := range []string{"unavailable", "unknown"} {
		states, reg := robert(t, func(f *hafake.HA) { f.Set("vacuum."+hafake.Deebot, state, map[string]any{"friendly_name": "Robert"}) })
		for i := range states {
			if states[i].EntityID == "vacuum."+hafake.Deebot {
				states[i].LastChanged = now.Add(-3 * time.Minute).UTC().Format(time.RFC3339Nano)
			}
		}
		v, _ := Of("de", states, reg, "vacuum."+hafake.Deebot, now)
		if seit, stumm := v.Stumm(); !stumm || !seit.Equal(now.Add(-3*time.Minute)) || v.Text("de") != "keine Antwort seit 11:57" || v.Erreichbar() || v.Knoepfe() != nil {
			t.Errorf("%s: %q since %s", state, v.Text("de"), seit)
		}
		if ab, ok := v.StummAb(); !ok || !ab.Equal(now.Add(-3*time.Minute)) {
			t.Errorf("%s: silent from %s %v", state, ab, ok)
		}
	}
	if got := StummText("de", time.Time{}, now); got != "nicht erreichbar" {
		t.Errorf("no time: %q", got)
	}
}

// From when it counts as silent, for a card the phone does not read
// again: its last report and its state's limit; none docked and full.
func TestStummAb(t *testing.T) {
	now := stummJetzt(t)
	gemeldet := now.Add(-time.Minute)
	for _, c := range []struct {
		state, akku string
		nach        time.Duration
		ok          bool
	}{{"docked", "85", StummKurz, true}, {"cleaning", "60", StummKurz, true}, {"returning", "60", StummKurz, true},
		{"paused", "60", StummLang, true}, {"error", "60", StummLang, true}, {"docked", "unknown", StummLang, true}, {"docked", "100", 0, false}} {
		ab, ok := roberts(t, c.state, c.akku, gemeldet, now).StummAb()
		if ok != c.ok || ok && !ab.Equal(gemeldet.Add(c.nach)) {
			t.Errorf("%s %s: %s %v, want +%s %v", c.state, c.akku, ab.Sub(gemeldet), ok, c.nach, c.ok)
		}
	}
}

// The sentence in the reader's language: the time today, the day before.
func TestStummText(t *testing.T) {
	now := stummJetzt(t)
	heute, gestern := now.Add(-45*time.Minute), now.Add(-20*time.Hour)
	for sp, want := range map[string][2]string{
		"de": {"keine Antwort seit 11:15", "keine Antwort seit 16.12."},
		"en": {"no answer since 11:15", "no answer since Dec 16"},
		"es": {"sin respuesta desde las 11:15", "sin respuesta desde el 16/12"},
		"fr": {"pas de réponse depuis 11:15", "pas de réponse depuis le 16/12"},
	} {
		if a, b := StummText(texte.Sprache(sp), heute, now), StummText(texte.Sprache(sp), gestern, now); a != want[0] || b != want[1] {
			t.Errorf("%s: %q %q", sp, a, b)
		}
	}
}
