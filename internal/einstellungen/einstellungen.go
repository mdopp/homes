// Package einstellungen is what a device lets a person set from its page
// (owner 2026-12-16, „die Einstellungen, die HA anbietet: Saugkraft und
// so“): a robot vacuum's suction power (vacuum.set_fan_speed over its
// fan_speed_list) and every select, switch and number entity of the same
// device in HA's device registry (select.select_option, switch.turn_on and
// turn_off, number.set_value), each named as HA names it less the device's
// name. Any device, not just a vacuum. Package schalter allows exactly
// these calls; a person hid an entity in HA, it stays out, as does what is only a technician's (nurTechnik).
package einstellungen

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/ha"
)

// The kinds of a setting.
const (
	Saugkraft = "saugkraft" // a vacuum's fan_speed: chips
	Auswahl   = "select"    // a select: chips
	Schalter  = "switch"    // a switch: on or off
	Zahl      = "number"    // a number: a value between Min and Max
)

// Einstellung is one setting of a device.
type Einstellung struct {
	Entity     string   // the entity it sets
	Name       string   // its name, "" for Saugkraft (the page says it in the reader's words)
	Art        string   // Saugkraft, Auswahl, Schalter, Zahl
	Wert       string   // what it is now: the option, "on"/"off", the number
	Optionen   []string // Saugkraft and Auswahl: what it may be
	Min, Max   float64  // Zahl
	Schritt    float64  // Zahl: its step, 1 when HA does not say
	Einheit    string   // Zahl: its unit, "" without one
	Erreichbar bool     // HA reaches it: not unavailable
}

// An says a Schalter is on.
func (e Einstellung) An() bool { return e.Wert == "on" }

// Dienst is the HA service that sets it (to wert, for all but Schalter).
func (e Einstellung) Dienst() string {
	switch e.Art {
	case Saugkraft:
		return "vacuum.set_fan_speed"
	case Auswahl:
		return "select.select_option"
	case Zahl:
		return "number.set_value"
	}
	if e.An() {
		return "switch.turn_off"
	}
	return "switch.turn_on"
}

// Fuer are the settings of id's device: a vacuum's suction power first,
// then its device's selects, switches and numbers by name.
func Fuer(states []ha.State, reg ha.Registry, id string) []Einstellung {
	var out []Einstellung
	byID := map[string]ha.State{}
	for _, s := range states {
		byID[s.EntityID] = s
	}
	if s, ok := byID[id]; ok && strings.HasPrefix(id, "vacuum.") {
		if os := strs(s.Attributes["fan_speed_list"]); len(os) > 0 {
			fan, _ := s.Attributes["fan_speed"].(string)
			out = append(out, Einstellung{Entity: id, Art: Saugkraft, Wert: fan, Optionen: os, Erreichbar: s.State != "unavailable"})
		}
	}
	dev := reg.Devices[id]
	if dev == "" {
		return out
	}
	var mehr []Einstellung
	for _, s := range states {
		if s.EntityID == id || reg.Devices[s.EntityID] != dev || reg.UserHidden[s.EntityID] || nurTechnik(reg.Name(s)) {
			continue
		}
		if e, ok := eine(s, reg); ok {
			mehr = append(mehr, e)
		}
	}
	sort.SliceStable(mehr, func(i, j int) bool { return strings.ToLower(mehr[i].Name) < strings.ToLower(mehr[j].Name) })
	return append(out, mehr...)
}

// nurTechnik is a setting no person changes on purpose (owner 2026-12-28: „anders als selbsterklärend“): a device's radio
// lock, which would cut it off from Homes, the voice and every automation, and what HA names in the maker's code
// (a garage door's doorOpenDuration).
func nurTechnik(name string) bool {
	return strings.EqualFold(name, "RF protection state") || kamel.MatchString(name)
}

var kamel = regexp.MustCompile(`^[a-z]+([A-Z][a-z]+)+$`)

// eine is s as a setting, !ok when it is none (another domain, a select
// without options).
func eine(s ha.State, reg ha.Registry) (Einstellung, bool) {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	e := Einstellung{Entity: s.EntityID, Name: reg.Name(s), Art: domain, Wert: s.State, Erreichbar: s.State != "unavailable"}
	switch domain {
	case Auswahl:
		e.Optionen = strs(s.Attributes["options"])
		return e, len(e.Optionen) > 0
	case Schalter:
		return e, true
	case Zahl:
		e.Min, e.Max, e.Schritt = zahl(s.Attributes["min"], 0), zahl(s.Attributes["max"], 100), zahl(s.Attributes["step"], 1)
		e.Einheit, _ = s.Attributes["unit_of_measurement"].(string)
		return e, e.Max > e.Min && e.Schritt > 0
	}
	return Einstellung{}, false
}

// strs is a JSON list of strings.
func strs(v any) []string {
	l, _ := v.([]any)
	out := make([]string, 0, len(l))
	for _, x := range l {
		if s, ok := x.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// zahl is a JSON number (or a numeric string), else def.
func zahl(v any, def float64) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case string:
		if f, err := strconv.ParseFloat(n, 64); err == nil {
			return f
		}
	}
	return def
}
