// Package hausgeraet is the household's oven and its kin as Home Assistant's
// local Home Connect integration shows them (homeconnect_ws; owner 2027-01-02:
// „das braucht auch eine Karte in der Geräte liste“), and how the family reads
// one: „noch 12 Min. · 180 °C“. One device's entities together, found by their
// translation keys, never by their names. Homes only reads: an oven is started
// where it stands.
package hausgeraet

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// Dienst is the integration.
const Dienst = "homeconnect_ws"

// How an appliance stands, for its card's colour.
const (
	Ruht   = "ruht"
	Laeuft = "laeuft"
	Fertig = "fertig"
	Hilfe  = "hilfe"
)

const (
	fertigBleibt = 30 * time.Minute // how long a display says so; the card says it until the appliance does not
	heiztUnter   = 10               // degrees below what was set: it heats up
)

// Geraet is one appliance; a State without an EntityID is one it does not have.
type Geraet struct {
	Status    ha.State // the operation state: its card
	teile     map[string]ha.State
	Raum      string
	Name, Art string
	jetzt     time.Time
}

// arten are the integration's own names („Bosch Oven“), which nobody says.
var arten = []struct{ ende, name, art string }{{"Oven", "Backofen", "backofen"}, {"Dishwasher", "Spülmaschine", ""}, {"Washer", "Waschmaschine", ""}, {"Dryer", "Trockner", ""}}

// Find are all of them that Home Assistant does not hide, as at now.
func Find(states []ha.State, reg ha.Registry, now time.Time) []Geraet {
	je := map[string]map[string]ha.State{}
	for _, s := range states {
		if d := reg.Devices[s.EntityID]; d != "" && reg.Platforms[s.EntityID] == Dienst {
			if je[d] == nil {
				je[d] = map[string]ha.State{}
			}
			je[d][reg.Keys[s.EntityID]] = s
		}
	}
	var out []Geraet
	for _, teile := range je {
		s, da := teile["sensor_operation_state"]
		if !da || reg.Hidden[s.EntityID] {
			continue
		}
		g := Geraet{Status: s, teile: teile, Raum: strings.Join(strings.Fields(reg.Rooms[s.EntityID]), " "), Name: reg.DeviceNames[s.EntityID], jetzt: now}
		if _, ofen := teile["sensor_oven_current_temperature"]; ofen {
			g.Art = "backofen"
		}
		for _, a := range arten {
			if strings.HasSuffix(g.Name, " "+a.ende) {
				g.Name = a.name
			}
		}
		g.Name = cmp.Or(g.Name, reg.Name(s))
		out = append(out, g)
	}
	slices.SortFunc(out, func(a, b Geraet) int { return strings.Compare(a.Status.EntityID, b.Status.EntityID) })
	return out
}

// Of is the appliance id is an entity of; !ok for anything else.
func Of(states []ha.State, reg ha.Registry, id string, now time.Time) (Geraet, bool) {
	if reg.Platforms[id] != Dienst {
		return Geraet{}, false
	}
	for _, g := range Find(states, reg, now) {
		if reg.Devices[g.Status.EntityID] == reg.Devices[id] {
			return g, true
		}
	}
	return Geraet{}, false
}

// Stand is how it stands: Ruht, Laeuft, Fertig or Hilfe.
func (g Geraet) Stand() string {
	switch g.Status.State {
	case "run", "pause", "aborting":
		return Laeuft
	case "finished":
		return Fertig
	case "actionrequired", "error":
		return Hilfe
	}
	return Ruht
}

func (g Geraet) zahl(key string) (float64, bool) {
	v, err := strconv.ParseFloat(g.teile[key].State, 64)
	return v, err == nil && !math.IsNaN(v) && !math.IsInf(v, 0)
}

// Rest is what is left of the programme; !ok without a duration. Home Assistant
// gives it in the unit somebody chose, and it goes on between two reports.
func (g Geraet) Rest() (time.Duration, bool) {
	const key = "sensor_remaining_program_time"
	v, ok := g.zahl(key)
	if !ok || v <= 0 || g.Stand() != Laeuft {
		return 0, false
	}
	je, da := map[string]time.Duration{"s": time.Second, "min": time.Minute, "h": time.Hour, "d": 24 * time.Hour}[g.einheit(key)]
	if !da {
		return 0, false
	}
	rest := time.Duration(v * float64(je))
	if at, err := time.Parse(time.RFC3339Nano, g.teile[key].LastUpdated); err == nil && g.Status.State == "run" {
		rest -= max(0, g.jetzt.Sub(at))
	}
	return max(0, rest.Round(time.Second)), true
}

func (g Geraet) einheit(key string) string {
	u, _ := g.teile[key].Attributes["unit_of_measurement"].(string)
	return u
}

// Prozent is how much of the programme is done.
func (g Geraet) Prozent() (int, bool) {
	v, ok := g.zahl("sensor_program_progress")
	return int(math.Round(v)), ok && v >= 0 && v <= 100 && g.Stand() == Laeuft
}

// heizt says it is not yet as hot as it was set, and how hot both are. Only by a
// reading since the programme began: some ovens never say another one.
func (g Geraet) heizt() (ist, soll float64, ok bool) {
	ist, da := g.zahl("sensor_oven_current_temperature")
	soll, gesetzt := g.zahl("number_oven_setpoint_temperature")
	gelesen, e1 := time.Parse(time.RFC3339Nano, g.teile["sensor_oven_current_temperature"].LastUpdated)
	seit, e2 := time.Parse(time.RFC3339Nano, g.Status.LastChanged)
	return ist, soll, da && gesetzt && g.Status.State == "run" && ist < soll-heiztUnter && e1 == nil && e2 == nil && gelesen.After(seit)
}

func (g Geraet) grad() string {
	if soll, ok := g.zahl("number_oven_setpoint_temperature"); ok && g.Stand() == Laeuft {
		return fmt.Sprintf("%.0f °C", soll)
	}
	return ""
}

// Worte are its card's line: with how long and how hot while it runs.
func (g Geraet) Worte(sp texte.Sprache) string {
	wort := g.Wort(sp)
	rest := ""
	if d, ok := g.Rest(); ok {
		rest = restWort(sp, d)
	}
	if ist, soll, ok := g.heizt(); ok {
		return wort + " · " + fmt.Sprintf(sp.T(texte.HausgeraetGrad), ist, soll)
	}
	if rest != "" && g.Status.State == "run" {
		wort, rest = rest, ""
	}
	return strings.Join(slices.DeleteFunc([]string{wort, rest, g.grad()}, func(s string) bool { return s == "" }), " · ")
}

// Wort is the state alone.
func (g Geraet) Wort(sp texte.Sprache) string {
	if _, _, ok := g.heizt(); ok {
		return sp.T(texte.HausgeraetHeizt)
	}
	id, da := map[string]texte.ID{"inactive": texte.ZustandAus, "ready": texte.ZustandBereit, "delayedstart": texte.HausgeraetSpaeter,
		"run": texte.HausgeraetLaeuft, "pause": texte.HausgeraetPause, "aborting": texte.HausgeraetAbbruch, "finished": texte.HausgeraetFertig,
		"actionrequired": texte.HausgeraetHilfe, "error": texte.HausgeraetFehler}[g.Status.State]
	if !da {
		id = texte.ZustandNichtErreichbar
	}
	return sp.T(id)
}

// Achtung is why it needs somebody, "" for nothing.
func (g Geraet) Achtung(sp texte.Sprache) string {
	if g.Stand() == Hilfe {
		return g.Wort(sp)
	}
	return ""
}

func restWort(sp texte.Sprache, d time.Duration) string {
	m := int(math.Ceil(d.Minutes()))
	switch {
	case m <= 0:
		return sp.T(texte.HausgeraetGleich)
	case m < 60:
		return fmt.Sprintf(sp.T(texte.HausgeraetMinuten), m)
	}
	return fmt.Sprintf(sp.T(texte.HausgeraetStunden), m/60, m%60)
}

// Gross is the one thing a display says of it and the line below, "" for
// nothing: what is left, else that it heats up or runs; for a while that it is done.
func (g Geraet) Gross(sp texte.Sprache) (gross, klein string) {
	switch g.Stand() {
	case Hilfe:
		return g.Name + ": " + g.Wort(sp), ""
	case Fertig:
		seit, err := time.Parse(time.RFC3339Nano, g.Status.LastChanged)
		if um := g.jetzt.Sub(seit); err == nil && um < fertigBleibt {
			return fmt.Sprintf(sp.T(texte.HausgeraetIstFertig), g.Name), fmt.Sprintf(sp.T(texte.HausgeraetSeit), max(1, int(um.Minutes())))
		}
	case Laeuft:
		teile := strings.Split(g.Worte(sp), " · ")
		if d, ok := g.Rest(); ok && g.Status.State == "run" && teile[0] == g.Wort(sp) { // it heats up, with a duration
			teile = append([]string{restWort(sp, d)}, teile...)
		}
		return teile[0], strings.Join(append([]string{g.Name}, teile[1:]...), " · ")
	}
	return "", ""
}

// Angabe is one line of its sheet.
type Angabe struct{ Titel, Text string }

// Angaben are its sheet's lines, those it can say.
func (g Geraet) Angaben() (out []Angabe) {
	dazu := func(titel, text string) {
		if text != "" {
			out = append(out, Angabe{titel, text})
		}
	}
	if g.Stand() == Laeuft {
		dazu("Programm", programme[g.teile["sensor_active_program"].State])
		if d, ok := g.Rest(); ok && g.Status.State == "run" {
			dazu("Fertig um", g.jetzt.Add(d).Format("15:04"))
		}
		dazu("Eingestellt", g.grad())
	}
	if ist, ok := g.zahl("sensor_oven_current_temperature"); ok {
		dazu("Temperatur", fmt.Sprintf("%.0f °C", ist))
	}
	dazu("Tür", map[string]string{"open": "offen", "ajar": "angelehnt", "closed": "zu", "locked": "verriegelt"}[g.teile["sensor_door_state"].State])
	dazu("Wassertank", map[string]string{"ok": "in Ordnung", "empty": "leer", "unplugged": "nicht eingesetzt"}[cmp.Or(g.teile["sensor_oven_water_tank"].State, g.teile["sensor_oven_water_tank_group"].State)])
	return out
}

// programme are the kinds of heat an oven has, by the integration's word; its hundreds of dishes stay unsaid.
var programme = func() map[string]string {
	out := map[string]string{}
	for k, v := range map[string]string{"3dhotair": "3D-Heißluft", "hotair": "Heißluft", "hotaireco": "Heißluft Eco", "hotairgentle": "Heißluft sanft",
		"topbottomheating": "Ober-/Unterhitze", "topbottomheatingeco": "Ober-/Unterhitze Eco", "bottomheating": "Unterhitze", "hotairgrilling": "Umluftgrillen",
		"grilllargearea": "Grill, große Fläche", "grillsmallarea": "Grill, kleine Fläche", "pizzasetting": "Pizzastufe", "intensiveheat": "Intensivhitze",
		"slowcook": "Sanftgaren", "keepwarm": "Warmhalten", "preheating": "Vorheizen", "preheatovenware": "Geschirr vorwärmen", "defrost": "Auftauen",
		"proofdough": "Teig gehen lassen", "breadbaking": "Brot backen"} {
		out["cooking_oven_program_heatingmode_"+k] = v
	}
	return out
}()
