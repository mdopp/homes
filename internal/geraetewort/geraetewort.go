// Package geraetewort is a device's state in the family's words: one table for
// Homes' pages and /napi, so a lock reads the same on Start, on Räume and
// in the app (owner 2026-11-14: „Bitte in der App und auf der Webseite
// gleich“; the alignment of 2026-12-06). The words are internal/texte's,
// in the reader's language; the app shows what /napi sends (text, wort,
// achtung) and keeps its own only for an older Homes.
//
// The choices: a lock speaks of its bolt, never of the door (there is no
// door sensor; homes-android#84): abgeschlossen, aufgeschlossen, and
// geöffnet once its latch was pulled. A cover, a garage and a gate are
// offen or geschlossen, as a door's or a window's contact. What is on its
// way ends in „…“.
package geraetewort

import (
	"math"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// woerter are the state words by domain and HA's state; a domain absent
// here, or a state it lacks, says HA's state as it is.
var woerter = map[string]map[string]texte.ID{
	"light":  {"on": texte.ZustandAn, "off": texte.ZustandAus},
	"switch": {"on": texte.ZustandAn, "off": texte.ZustandAus},
	"cover": {"open": texte.ZustandOffen, "closed": texte.ZustandGeschlossen, "opening": texte.ZustandOeffnet,
		"closing": texte.ZustandSchliesst, "stopped": texte.ZustandAngehalten},
	"lock": {"locked": texte.ZustandAbgeschlossen, "unlocked": texte.ZustandAufgeschlossen, "open": texte.ZustandGeoeffnet,
		"locking": texte.ZustandSchliesstAb, "unlocking": texte.ZustandSchliesstAuf, "opening": texte.ZustandOeffnet, "jammed": texte.ZustandKlemmt},
	"media_player": {"playing": texte.ZustandSpielt, "paused": texte.ZustandPausiert, "idle": texte.ZustandBereit, "standby": texte.ZustandBereit,
		"on": texte.ZustandAn, "off": texte.ZustandAus, "buffering": texte.ZustandLaedt},
	"climate": {"off": texte.ZustandAus, "heat": texte.ZustandHeizt, "cool": texte.ZustandKuehlt, "heat_cool": texte.ZustandAutomatisch,
		"auto": texte.ZustandAutomatisch, "dry": texte.ZustandTrocknet, "fan_only": texte.ZustandLueftet},
}

// melder are a binary sensor's words by its device_class: on, then off;
// any other class is an, aus.
var melder = map[string][2]texte.ID{
	"door": {texte.ZustandOffen, texte.ZustandGeschlossen}, "garage_door": {texte.ZustandOffen, texte.ZustandGeschlossen},
	"opening": {texte.ZustandOffen, texte.ZustandGeschlossen}, "window": {texte.ZustandOffen, texte.ZustandGeschlossen},
	"lock":   {texte.ZustandAufgeschlossen, texte.ZustandAbgeschlossen}, // HA's on is unlocked
	"motion": {texte.ZustandBewegung, texte.ZustandRuhig}, "occupancy": {texte.ZustandBewegung, texte.ZustandRuhig},
	"presence": {texte.ZustandDa, texte.ZustandWeg}, "moisture": {texte.ZustandNass, texte.ZustandTrocken},
	"smoke": {texte.ZustandAlarm, texte.ZustandInOrdnung}, "gas": {texte.ZustandAlarm, texte.ZustandInOrdnung},
	"carbon_monoxide": {texte.ZustandAlarm, texte.ZustandInOrdnung}, "safety": {texte.ZustandAlarm, texte.ZustandInOrdnung},
	"problem": {texte.ZustandProblem, texte.ZustandInOrdnung}, "battery": {texte.ZustandBatterieLeer, texte.ZustandInOrdnung},
	"connectivity": {texte.ZustandVerbunden, texte.ZustandGetrennt},
}

// Wort is the state alone, without a level, a reading or a title: „an“,
// „offen“, „abgeschlossen“, „spielt“; a sensor's is its reading.
func Wort(sp texte.Sprache, s ha.State) string {
	switch s.State {
	case "unavailable":
		return sp.T(texte.ZustandNichtErreichbar)
	case "unknown", "":
		return sp.T(texte.ZustandUnbekannt)
	}
	domain, _, _ := strings.Cut(s.EntityID, ".")
	switch domain {
	case "binary_sensor":
		dc, _ := s.Attributes["device_class"].(string)
		w, ok := melder[dc]
		if !ok {
			w = [2]texte.ID{texte.ZustandAn, texte.ZustandAus}
		}
		if id := map[string]texte.ID{"on": w[0], "off": w[1]}[s.State]; id != "" {
			return sp.T(id)
		}
	case "sensor":
		v := Zahl(sp, kurz(s.State, 40))
		if u, _ := s.Attributes["unit_of_measurement"].(string); kurz(u, 8) != "" {
			return v + " " + kurz(u, 8)
		}
		return v
	}
	if id, ok := woerter[domain][s.State]; ok {
		return sp.T(id)
	}
	return kurz(s.State, 40)
}

// Text is the state in one line, as a row, a tile and the app's „Deine
// Geräte“ say it: the word and what goes with it — „an · 60 %“, „offen ·
// 40 %“, „21,5 °C · Soll 22 °C“, „spielt: Titel · Künstler“. houseUnit is
// HA's temperature unit; an entity's own temperature_unit wins, °C last.
func Text(sp texte.Sprache, s ha.State, houseUnit string) string {
	wort := Wort(sp, s)
	if s.State == "unavailable" || s.State == "unknown" || s.State == "" {
		return wort
	}
	domain, _, _ := strings.Cut(s.EntityID, ".")
	switch domain {
	case "light":
		if v, ok := number(s.Attributes["brightness"]); ok && s.State == "on" {
			return wort + " · " + strconv.Itoa(int(math.Round(v/255*100))) + " %"
		}
	case "cover":
		if v, ok := number(s.Attributes["current_position"]); ok && s.State == "open" && v < 100 {
			return wort + " · " + strconv.Itoa(int(math.Round(v))) + " %"
		}
	case "climate":
		return heizung(sp, s, houseUnit)
	case "media_player":
		if s.State != "playing" && s.State != "paused" {
			break
		}
		title, _ := s.Attributes["media_title"].(string)
		artist, _ := s.Attributes["media_artist"].(string)
		what := kurz(title, 80)
		if a := kurz(artist, 60); a != "" {
			what = strings.TrimPrefix(what+" · "+a, " · ")
		}
		if what != "" {
			return wort + ": " + what
		}
	}
	return wort
}

// heizung is a heating's line: „aus · 19 °C“, „21,5 °C · Soll 22 °C“; its
// mode's word when HA says no temperature.
func heizung(sp texte.Sprache, s ha.State, houseUnit string) string {
	unit := kurz(houseUnit, 8)
	if u, _ := s.Attributes["temperature_unit"].(string); kurz(u, 8) != "" {
		unit = kurz(u, 8)
	}
	if unit == "" {
		unit = "°C"
	}
	var parts []string
	if s.State == "off" {
		parts = append(parts, sp.T(texte.ZustandAus))
	}
	if v, ok := number(s.Attributes["current_temperature"]); ok {
		parts = append(parts, Zahl(sp, strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64))+" "+unit)
	}
	if v, ok := number(s.Attributes["temperature"]); ok && s.State != "off" {
		parts = append(parts, sp.T(texte.ZustandSoll)+" "+Zahl(sp, strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64))+" "+unit)
	}
	if len(parts) == 0 {
		return Wort(sp, s)
	}
	return strings.Join(parts, " · ")
}

// Achtung is why a device needs a look, in a few words, for the app's
// start screen (homes-android#290): HA does not reach it, or its battery
// is low; "" for none.
func Achtung(sp texte.Sprache, s ha.State) string {
	low := false
	if s.Attributes["device_class"] == "battery" {
		v, err := strconv.ParseFloat(s.State, 64)
		low = strings.HasPrefix(s.EntityID, "binary_sensor.") && s.State == "on" || err == nil && v < 20
	}
	switch {
	case s.State == "unavailable":
		return sp.T(texte.ZustandNichtErreichbar)
	case low:
		return sp.T(texte.ZustandBatterieFastLeer)
	}
	return ""
}

// Zahl is a decimal number in sp: a comma but in English („21,5“, „21.5“);
// anything that is no number as it is.
func Zahl(sp texte.Sprache, v string) string {
	if _, err := strconv.ParseFloat(v, 64); err != nil || sp == "en" {
		return v
	}
	return strings.Replace(v, ".", ",", 1)
}

// number reads an attribute HA sends as a JSON number.
func number(v any) (float64, bool) {
	f, ok := v.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// kurz is s on one line, at most n letters.
func kurz(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
