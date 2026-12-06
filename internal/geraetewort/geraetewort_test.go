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
		{st("vacuum.v", "cleaning", nil), "de", "cleaning", "cleaning"}, // a kind Homes has no words for: HA's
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
	} {
		if got := Achtung(c.sp, c.s); got != c.want {
			t.Errorf("%s %s %s: %q", c.sp, c.s.EntityID, c.s.State, got)
		}
	}
}
