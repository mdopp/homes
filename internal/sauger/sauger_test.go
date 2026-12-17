package sauger

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

var jobAt = time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)

// robert is the box's Deebot as HA's ecovacs integration shows it, read
// through Homes' client as the pages and /napi read it.
func robert(t *testing.T, edit func(*hafake.HA)) ([]ha.State, ha.Registry) {
	t.Helper()
	fake := hafake.New("tok")
	t.Cleanup(fake.Close)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur"}}, nil, nil)
	fake.AddDeebot("flur", jobAt)
	// a lamp in the same room and a sensor of another device: never the vacuum's
	fake.Set("light.flur", "on", map[string]any{"friendly_name": "Flur"})
	fake.Set("sensor.wetter_batterie", "5", map[string]any{"device_class": "battery", "unit_of_measurement": "%"})
	if edit != nil {
		edit(fake)
	}
	c := &ha.Client{URL: fake.URL, Token: "tok"}
	states, err := c.States(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	reg, ok := c.CachedRegistry(context.Background())
	if !ok {
		t.Fatal("no registry")
	}
	return states, reg
}

// Its entities are found through its device, never by their names: the
// battery, this run's area and time (not the totals), the four care parts
// in the page's order with the reader's words, the map, the mop, the last job.
func TestFindGathersTheDevice(t *testing.T) {
	states, reg := robert(t, nil)
	vs := Find("de", states, reg, time.Now())
	if len(vs) != 1 {
		t.Fatalf("%d vacuums: %+v", len(vs), vs)
	}
	v := vs[0]
	p := "sensor." + hafake.Deebot
	if v.Name() != "Robert" || v.Akku.EntityID != p+"_batterie" || v.Flaeche.EntityID != p+"_flache_gereinigt" || v.Dauer.EntityID != p+"_reinigungsdauer" ||
		v.Karte != "image."+hafake.Deebot+"_karte" || v.Mopp.EntityID != "binary_sensor."+hafake.Deebot+"_mopp_angebracht" ||
		v.Auftrag.EntityID != "event."+hafake.Deebot+"_letzter_auftrag" {
		t.Fatalf("gathered %+v", v)
	}
	want := []Teil{{"Filter", p + "_lebensdauer_des_filters", 12, "heap"}, {"Hauptbürste", p + "_lebensdauer_der_hauptburste", 63, "brush"},
		{"Seitenbürste", p + "_lebensdauer_der_seitenburste", 41, "sideBrush"}, {"Pflegeeinheit", p + "_lebensdauer_der_pflegeeinheit", 88, "unitCare"}}
	if len(v.Pflege) != len(want) {
		t.Fatalf("care parts %+v", v.Pflege)
	}
	for i := range want {
		if v.Pflege[i] != want[i] {
			t.Errorf("care part %d: %+v, want %+v", i, v.Pflege[i], want[i])
		}
	}
	if b := v.Bald(); len(b) != 1 || b[0].Name != "Filter" {
		t.Errorf("to replace soon: %+v", b)
	}
	if en := Find("en", states, reg, time.Now())[0]; en.Pflege[1].Name != "Main brush" {
		t.Errorf("the parts in English: %+v", en.Pflege)
	}
	if v.AktiveKarte.EntityID != "select."+hafake.Deebot+"_aktive_karte" || v.KartenID() != "422199614" {
		t.Errorf("the map in use: %+v %q", v.AktiveKarte, v.KartenID())
	}
}

// The map's id, for deleting it: only while the active map shows one (an
// unnamed map); a named map, none chosen, HA not knowing, or no such
// select give none.
func TestKartenID(t *testing.T) {
	for state, want := range map[string]string{"422199614": "422199614", "Erdgeschoss": "", "": "", "unknown": "", "unavailable": "", "12a": "", "123456789012345678901": ""} {
		if got := (Sauger{AktiveKarte: ha.State{EntityID: "select.x_aktive_karte", State: state}}).KartenID(); got != want {
			t.Errorf("%q: %q, want %q", state, got, want)
		}
	}
	if got := (Sauger{}).KartenID(); got != "" {
		t.Errorf("no select: %q", got)
	}
}

// The words: the tile's line, the state alone, why it needs a look, the tap.
func TestWords(t *testing.T) {
	for _, c := range []struct {
		state, akku, text, achtung, tippen string
	}{
		{"docked", "46", "lädt · 46 %", "", "vacuum.start"},
		{"docked", "100", "geladen · 100 %", "", "vacuum.start"},
		{"cleaning", "80", "saugt · 12,5 m²", "", "vacuum.return_to_base"},
		{"paused", "80", "pausiert · 80 %", "", "vacuum.start"},
		{"returning", "70", "fährt zur Station … · 70 %", "", "vacuum.start"},
		{"error", "70", "steckt fest", "steckt fest", "vacuum.start"},
		{"unavailable", "unavailable", "keine Antwort seit 14.10.", "nicht erreichbar", ""}, // since HA lost him (last_changed)
	} {
		states, reg := robert(t, func(f *hafake.HA) {
			f.Set("vacuum."+hafake.Deebot, c.state, map[string]any{"friendly_name": "Robert"})
			f.Set("sensor."+hafake.Deebot+"_batterie", c.akku, map[string]any{"device_class": "battery", "unit_of_measurement": "%"})
		})
		v, ok := Of("de", states, reg, "vacuum."+hafake.Deebot, time.Now())
		if !ok {
			t.Fatal("not found")
		}
		if v.Text("de") != c.text || v.Achtung("de") != c.achtung || v.Tippen() != c.tippen {
			t.Errorf("%s: %q %q %q, want %q %q %q", c.state, v.Text("de"), v.Achtung("de"), v.Tippen(), c.text, c.achtung, c.tippen)
		}
	}
}

// „ist fertig“ for an hour after a run ended on its own, not while it
// cleans again, not for a run stopped by hand, not from the future.
func TestFertig(t *testing.T) {
	states, reg := robert(t, nil)
	v, _ := Of("de", states, reg, "vacuum."+hafake.Deebot, time.Now())
	for _, c := range []struct {
		now  time.Time
		want bool
	}{{jobAt.Add(time.Minute), true}, {jobAt.Add(59 * time.Minute), true}, {jobAt.Add(time.Hour), false}, {jobAt.Add(-time.Minute), false}} {
		if got := v.Fertig(c.now); got != c.want {
			t.Errorf("at %s: %v", c.now.Sub(jobAt), got)
		}
	}
	at, wie, ok := v.Letzte("de")
	if !ok || !at.Equal(jobAt) || wie != "fertig" {
		t.Errorf("last job %s %q %v", at, wie, ok)
	}
	states, reg = robert(t, func(f *hafake.HA) {
		f.Set("event."+hafake.Deebot+"_letzter_auftrag", jobAt.Format(time.RFC3339), map[string]any{"event_type": "manually_stopped"})
	})
	v, _ = Of("de", states, reg, "vacuum."+hafake.Deebot, time.Now())
	if _, wie, _ := v.Letzte("de"); v.Fertig(jobAt.Add(time.Minute)) || wie != "von Hand beendet" {
		t.Errorf("stopped by hand: fertig %v, %q", v.Fertig(jobAt.Add(time.Minute)), wie)
	}
	states, reg = robert(t, func(f *hafake.HA) { f.Set("vacuum."+hafake.Deebot, "cleaning", nil) })
	v, _ = Of("de", states, reg, "vacuum."+hafake.Deebot, time.Now())
	if v.Fertig(jobAt.Add(time.Minute)) {
		t.Error("cleaning again, still fertig")
	}
	states, reg = robert(t, func(f *hafake.HA) { f.Set("event."+hafake.Deebot+"_letzter_auftrag", "unknown", nil) })
	v, _ = Of("de", states, reg, "vacuum."+hafake.Deebot, time.Now())
	if _, _, ok := v.Letzte("de"); ok || v.Fertig(jobAt) {
		t.Error("no job known, yet one said")
	}
}

// A vacuum without a device stands alone with its own attributes; one HA
// hides is none; anything but a vacuum's id is not one.
func TestAloneHiddenAndOthers(t *testing.T) {
	states, reg := robert(t, func(f *hafake.HA) {
		f.Set("vacuum.allein", "docked", map[string]any{"friendly_name": "Rudi", "battery_level": 80.0})
	})
	v, ok := Of("de", states, reg, "vacuum.allein", time.Now())
	if !ok || v.Text("de") != "lädt · 80 %" || len(v.Pflege) != 0 || v.Karte != "" {
		t.Errorf("alone: %v %+v %q", ok, v, v.Text("de"))
	}
	if _, ok := Of("de", states, reg, "sensor."+hafake.Deebot+"_batterie", time.Now()); ok {
		t.Error("a sensor is no vacuum")
	}
	reg.Hidden["vacuum."+hafake.Deebot] = true
	if _, ok := Of("de", states, reg, "vacuum."+hafake.Deebot, time.Now()); ok {
		t.Error("a hidden vacuum shown")
	}
}

// Without translation keys (another integration, or HA not saying), the
// device's kinds of sensor still say what each is; the four care parts are
// known by the end of their entity id, with their words and their type for
// „Gewechselt“; another part keeps its own name and has none.
func TestWithoutTranslationKeys(t *testing.T) {
	states, reg := robert(t, nil)
	for e := range reg.Keys {
		delete(reg.Keys, e)
	}
	v, _ := Of("de", states, reg, "vacuum."+hafake.Deebot, time.Now())
	if v.Flaeche.EntityID != "sensor."+hafake.Deebot+"_flache_gereinigt" || v.Dauer.EntityID != "sensor."+hafake.Deebot+"_reinigungsdauer" || len(v.Pflege) != 4 {
		t.Fatalf("without keys: %+v", v)
	}
	for i, want := range []string{"heap", "brush", "sideBrush", "unitCare"} {
		if v.Pflege[i].Typ != want || v.Pflege[i].Name != []string{"Filter", "Hauptbürste", "Seitenbürste", "Pflegeeinheit"}[i] {
			t.Errorf("care part %d without its key: %+v", i, v.Pflege[i])
		}
	}
	w := Sauger{Titel: "Robert"}
	w.nimm("de", ha.State{EntityID: "sensor.robert_lebensdauer_des_staubbeutels", State: "70", Attributes: map[string]any{"unit_of_measurement": "%"}}, "", "Robert Lebensdauer des Staubbeutels")
	if len(w.Pflege) != 1 || w.Pflege[0].Name != "Lebensdauer des Staubbeutels" || w.Pflege[0].Typ != "" {
		t.Errorf("another part: %+v", w.Pflege)
	}
}

// The tile's buttons by state (owner 2026-12-16: „damit man sieht was man
// auslöst“): what it can do next, never a button it ignores now.
func TestKnoepfe(t *testing.T) {
	for state, want := range map[string][]string{
		"cleaning":    {"vacuum.pause", "vacuum.return_to_base"},
		"returning":   {"vacuum.pause"},
		"docked":      {"vacuum.start", "vacuum.return_to_base"},
		"paused":      {"vacuum.start", "vacuum.return_to_base"},
		"idle":        {"vacuum.start", "vacuum.return_to_base"},
		"error":       {"vacuum.start", "vacuum.return_to_base"},
		"unavailable": nil, "unknown": nil, "": nil,
	} {
		if got := Knoepfe(ha.State{EntityID: "vacuum.robert", State: state}); !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", state, got, want)
		}
	}
}
