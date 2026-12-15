package geraetewort

import (
	"testing"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

func st(id, state string, attrs map[string]any) ha.State {
	return ha.State{EntityID: id, State: state, Attributes: attrs}
}

// One table for every kind the pages and the app show (the alignment of
// 2026-12-06): the line, the state alone, in German and in a translation.
func TestTextAndWort(t *testing.T) {
	for _, c := range []struct {
		s          ha.State
		sp         texte.Sprache
		text, wort string
	}{
		{st("light.k", "on", map[string]any{"brightness": 153.0}), "de", "an · 60 %", "an"},
		{st("light.k", "off", nil), "de", "aus", "aus"},
		{st("light.k", "on", map[string]any{"brightness": 153.0}), "en", "on · 60 %", "on"},
		{st("switch.s", "on", nil), "de", "an", "an"},
		{st("cover.w", "open", map[string]any{"current_position": 40.0}), "de", "offen · 40 %", "offen"},
		{st("cover.w", "open", map[string]any{"current_position": 100.0}), "de", "offen", "offen"},
		{st("cover.g", "closed", map[string]any{"device_class": "garage"}), "de", "zu", "zu"},
		{st("cover.w", "opening", nil), "de", "öffnet …", "öffnet …"},
		{st("cover.w", "closing", nil), "de", "schließt …", "schließt …"},
		{st("cover.w", "stopped", nil), "de", "angehalten", "angehalten"},
		{st("lock.t", "locked", nil), "de", "abgeschlossen", "abgeschlossen"},
		{st("lock.t", "unlocked", nil), "de", "aufgeschlossen", "aufgeschlossen"},
		{st("lock.t", "open", nil), "de", "entriegelt", "entriegelt"},
		{st("lock.t", "opening", nil), "de", "entriegelt …", "entriegelt …"},
		{st("light.k", "unknown", nil), "de", "—", "—"}, // the app's dash; a lock alone says unbekannt
		{st("lock.t", "locking", nil), "de", "schließt ab …", "schließt ab …"},
		{st("lock.t", "unlocking", nil), "de", "schließt auf …", "schließt auf …"},
		{st("lock.t", "jammed", nil), "de", "klemmt", "klemmt"},
		{st("lock.t", "unknown", nil), "de", "unbekannt", "unbekannt"}, // never read as abgeschlossen
		{st("lock.t", "locked", nil), "fr", "verrouillé", "verrouillé"},
		{st("lock.t", "unavailable", nil), "es", "no disponible", "no disponible"},
		{st("media_player.r", "playing", map[string]any{"media_title": "Song", "media_artist": "Band"}), "de", "spielt", "spielt"}, // its state, not its title (the app's)
		{st("media_player.r", "on", nil), "de", "bereit", "bereit"},
		{st("media_player.r", "paused", map[string]any{"media_artist": "Band"}), "de", "pausiert", "pausiert"},
		{st("media_player.r", "idle", nil), "de", "bereit", "bereit"},
		{st("media_player.r", "standby", nil), "de", "bereit", "bereit"},
		{st("media_player.r", "buffering", nil), "de", "lädt …", "lädt …"},
		{st("climate.b", "heat", map[string]any{"current_temperature": 21.54, "temperature": 22.0}), "de", "21,5 °C · Soll 22 °C", "heizt"},
		{st("climate.b", "heat", map[string]any{"current_temperature": 21.5, "temperature": 22.0}), "en", "21.5 °C · target 22 °C", "heating"},
		{st("climate.b", "off", map[string]any{"current_temperature": 19.0, "temperature": 22.0}), "de", "aus · 19 °C", "aus"},
		{st("climate.b", "auto", nil), "de", "automatisch", "automatisch"},
		{st("climate.b", "heat", map[string]any{"current_temperature": 70.0, "temperature_unit": "°F"}), "de", "70 °F", "heizt"},
		{st("binary_sensor.tuer", "on", map[string]any{"device_class": "door"}), "de", "offen", "offen"},
		{st("binary_sensor.tor", "off", map[string]any{"device_class": "garage_door"}), "de", "zu", "zu"},
		{st("binary_sensor.flur", "on", map[string]any{"device_class": "motion"}), "de", "Bewegung", "Bewegung"},
		{st("binary_sensor.keller", "off", map[string]any{"device_class": "moisture"}), "de", "trocken", "trocken"},
		{st("binary_sensor.rauch", "on", map[string]any{"device_class": "smoke"}), "de", "Alarm", "Alarm"},
		{st("binary_sensor.x", "on", nil), "de", "an", "an"},
		{st("sensor.temp", "21.5", map[string]any{"unit_of_measurement": "°C"}), "de", "21,5 °C", "21,5 °C"},
		{st("sensor.temp", "21.5", map[string]any{"unit_of_measurement": "°C"}), "en", "21.5 °C", "21.5 °C"},
		{st("sensor.wetter", "sunny", nil), "de", "sunny", "sunny"},
		{st("lawn_mower.m", "mowing", nil), "de", "mowing", "mowing"}, // a kind Homes has no words for: HA's
		// a robot vacuum (owner 2026-12-15): in its station it charges, then is full; the battery from battery_level here
		{st("vacuum.robert", "docked", map[string]any{"battery_level": 46.0}), "de", "lädt · 46 %", "in der Station"},
		{st("vacuum.robert", "docked", map[string]any{"battery_level": 100.0}), "de", "geladen · 100 %", "in der Station"},
		{st("vacuum.robert", "docked", nil), "de", "in der Station", "in der Station"},
		{st("vacuum.robert", "cleaning", map[string]any{"battery_level": 80.0}), "de", "saugt · 80 %", "saugt"},
		{st("vacuum.robert", "error", map[string]any{"battery_level": 80.0}), "de", "steckt fest", "steckt fest"},
		{st("vacuum.robert", "returning", nil), "de", "fährt zur Station …", "fährt zur Station …"},
		{st("vacuum.robert", "paused", nil), "en", "paused", "paused"},
		{st("vacuum.robert", "idle", nil), "de", "bereit", "bereit"},
		{st("vacuum.robert", "unavailable", map[string]any{"battery_level": 80.0}), "de", "nicht erreichbar", "nicht erreichbar"},
		{st("vacuum.robert", "docked", map[string]any{"battery_level": 46.0}), "fr", "en charge · 46 %", "sur la base"},
	} {
		if got := Text(c.sp, c.s, ""); got != c.text {
			t.Errorf("Text %s %s %s: %q, want %q", c.sp, c.s.EntityID, c.s.State, got, c.text)
		}
		if got := Wort(c.sp, c.s); got != c.wort {
			t.Errorf("Wort %s %s %s: %q, want %q", c.sp, c.s.EntityID, c.s.State, got, c.wort)
		}
	}
	if got := Text("de", st("climate.b", "heat", map[string]any{"current_temperature": 70.0}), "°F"); got != "70 °F" {
		t.Errorf("the house's unit: %q", got)
	}
}

// homes-android#290: why a device needs a look, in the reader's language.
func TestAchtung(t *testing.T) {
	for _, c := range []struct {
		s    ha.State
		sp   texte.Sprache
		want string
	}{
		{st("light.flur", "unavailable", nil), "de", "nicht erreichbar"},
		{st("light.flur", "unavailable", nil), "en", "not reachable"},
		{st("light.flur", "on", nil), "de", ""},
		{st("sensor.b", "12", map[string]any{"device_class": "battery"}), "de", "Batterie fast leer"},
		{st("sensor.b", "80", map[string]any{"device_class": "battery"}), "de", ""},
		{st("binary_sensor.b", "on", map[string]any{"device_class": "battery"}), "fr", "batterie faible"},
		{st("sensor.temp", "unknown", nil), "de", ""},
		{st("vacuum.robert", "error", nil), "de", "steckt fest"}, // a robot vacuum stuck (owner 2026-12-15)
		{st("vacuum.robert", "error", nil), "en", "stuck"},
		{st("vacuum.robert", "docked", nil), "de", ""},
		{st("vacuum.robert", "unavailable", nil), "de", "nicht erreichbar"},
	} {
		if got := Achtung(c.sp, c.s); got != c.want {
			t.Errorf("%s %s %s: %q", c.sp, c.s.EntityID, c.s.State, got)
		}
	}
}

// SaugerText (owner 2026-12-15): while it cleans, this run's area beats the
// battery; in its station the battery; stuck and out of reach alone.
func TestSaugerText(t *testing.T) {
	for _, c := range []struct {
		state   string
		akku    float64
		hat     bool
		flaeche string
		want    string
	}{
		{"cleaning", 80, true, "12 m²", "saugt · 12 m²"},
		{"cleaning", 80, true, "", "saugt · 80 %"},
		{"docked", 46, true, "12 m²", "lädt · 46 %"},
		{"docked", 99.6, true, "", "geladen · 100 %"}, // rounded as the line: never „lädt · 100 %“
		{"error", 46, true, "3 m²", "steckt fest"},
		{"unavailable", 46, true, "", "nicht erreichbar"},
		{"paused", 0, false, "4 m²", "pausiert"},
	} {
		if got := SaugerText("de", c.state, c.akku, c.hat, c.flaeche); got != c.want {
			t.Errorf("%s %v %q: %q, want %q", c.state, c.akku, c.flaeche, got, c.want)
		}
	}
}
