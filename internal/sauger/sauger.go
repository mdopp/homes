// Package sauger is the household's robot vacuums as Home Assistant shows
// them (owner 2026-12-15: „einen Saugroboter in Homes“; the box's is an
// Ecovacs Deebot T9 through Bumper, HA's ecovacs integration), and how the
// family reads one: the same words on a tile, its own page, the app and
// the live notification.
//
// One vacuum entity and the other entities of its device, found through
// HA's device registry, never by their names: the battery (a sensor of
// device_class battery), this run's area and duration (translation keys
// stats_area, stats_time; else a sensor in m² and one of device_class
// duration that is no total), the care parts (lifespan_…, in %), the map
// (an image entity), the map in use (a select), the mop (a binary sensor) and the last job (an event entity: its state the time, event_type how it
// ended). A vacuum without a device stands alone, with what its own
// attributes say (battery_level).
package sauger

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// Tauschen is the lifespan under which a care part is „bald tauschen“.
const Tauschen = 15

// FertigFuer is how long „ist fertig“ stays a line after a run ended.
const FertigFuer = time.Hour

// Sauger is one robot vacuum and its device's entities; a State whose
// EntityID is "" is one its device does not have.
type Sauger struct {
	Vacuum       ha.State
	Akku         ha.State // the battery sensor
	Flaeche      ha.State // this run's area
	Dauer        ha.State // this run's duration
	Pflege       []Teil   // filter, main brush, side brush, care unit, the others by name
	Karte, Stand string   // the map's image entity, and its state: HA changes it with every new picture
	Mopp         ha.State
	Auftrag      ha.State // the last job's event
	// AktiveKarte is the select of the map in use (translation key
	// active_map): its state the map's name, or its id while it has none
	AktiveKarte ha.State
	// Titel is its own name (ha.Registry.Name: „Robert“, not its device's
	// name in front); "" when its registry is not read
	Titel string
	// Gemeldet is when it last said anything (Stumm); zero when HA does not say
	Gemeldet time.Time
	jetzt    time.Time // the time it is looked at (Find's now)
}

// Teil is one care part: its name in the reader's words, its entity,
// how much of its lifespan is left, in %, and its type for the robot's
// resetLifeSpan ("" for a part Homes does not reset; schalter.Gewechselt).
type Teil struct {
	Name    string
	Entity  string
	Prozent int
	Typ     string
}

// Bald says whether the part is to be replaced soon.
func (t Teil) Bald() bool { return t.Prozent < Tauschen }

// teil is a care part the ecovacs integration names: its translation key,
// its words, its type in deebot-client's LifeSpan (resetLifeSpan's type),
// the end of its entity id in German, for a sensor whose key HA does not
// say, and the question before it is reset.
type teil struct {
	key   string
	id    texte.ID
	typ   string
	ende  string
	frage texte.ID
}

// teile are the care parts the ecovacs integration names, in the page's order.
var teile = []teil{{"lifespan_filter", texte.SaugerFilter, "heap", "_lebensdauer_des_filters", texte.SaugerFrageFilter},
	{"lifespan_brush", texte.SaugerHauptbuerste, "brush", "_lebensdauer_der_hauptburste", texte.SaugerFrageHaupt},
	{"lifespan_side_brush", texte.SaugerSeitenbuerste, "sideBrush", "_lebensdauer_der_seitenburste", texte.SaugerFrageSeite},
	{"lifespan_unit_care", texte.SaugerPflegeeinheit, "unitCare", "_lebensdauer_der_pflegeeinheit", texte.SaugerFragePflege}}

// teilVon is the known care part a sensor is, by its key, else by the end
// of its entity id; !ok for another.
func teilVon(key, entity string) (teil, bool) {
	for _, t := range teile {
		if key == t.key || key == "" && strings.HasSuffix(entity, t.ende) {
			return t, true
		}
	}
	return teil{}, false
}

// Find gathers every vacuum HA does not hide with its device's entities,
// as at now (Stumm).
func Find(sp texte.Sprache, states []ha.State, reg ha.Registry, now time.Time) []Sauger {
	byDevice := map[string][]ha.State{}
	for _, s := range states {
		if d := reg.Devices[s.EntityID]; d != "" {
			byDevice[d] = append(byDevice[d], s)
		}
	}
	var out []Sauger
	for _, s := range states {
		if !strings.HasPrefix(s.EntityID, "vacuum.") || reg.Hidden[s.EntityID] {
			continue
		}
		v := Sauger{Vacuum: s, Titel: reg.Name(s), Gemeldet: gemeldet(s), jetzt: now}
		if d := reg.Devices[s.EntityID]; d != "" {
			for _, e := range byDevice[d] {
				v.nimm(sp, e, reg.Keys[e.EntityID], reg.Name(e))
				if domain, _, _ := strings.Cut(e.EntityID, "."); (domain == "sensor" || domain == "binary_sensor") && gemeldet(e).After(v.Gemeldet) {
					v.Gemeldet = gemeldet(e)
				}
			}
		}
		slices.SortStableFunc(v.Pflege, func(a, b Teil) int {
			return cmp.Compare(rang(reg.Keys[a.Entity], a.Entity), rang(reg.Keys[b.Entity], b.Entity))
		})
		out = append(out, v)
	}
	return out
}

// Of is the vacuum whose entity is id, as at now; !ok for anything else.
func Of(sp texte.Sprache, states []ha.State, reg ha.Registry, id string, now time.Time) (Sauger, bool) {
	if !strings.HasPrefix(id, "vacuum.") {
		return Sauger{}, false
	}
	for _, v := range Find(sp, states, reg, now) {
		if v.Vacuum.EntityID == id {
			return v, true
		}
	}
	return Sauger{}, false
}

// rang is a care part's place: the known ones in teile's order, then the rest.
func rang(key, entity string) int {
	if t, ok := teilVon(key, entity); ok {
		return slices.Index(teile, t)
	}
	return len(teile)
}

// nimm files one entity of the vacuum's device under what it is.
func (v *Sauger) nimm(sp texte.Sprache, e ha.State, key, eigen string) {
	domain, _, _ := strings.Cut(e.EntityID, ".")
	dc, _ := e.Attributes["device_class"].(string)
	unit, _ := e.Attributes["unit_of_measurement"].(string)
	total := strings.HasPrefix(key, "total_")
	switch {
	case domain == "image" && v.Karte == "":
		v.Karte, v.Stand = e.EntityID, e.State
	case domain == "binary_sensor" && (key == "water_mop_attached" || key == "" && v.Mopp.EntityID == ""):
		v.Mopp = e
	case domain == "select" && key == "active_map":
		v.AktiveKarte = e
	case domain == "event" && (key == "last_job" || key == "" && v.Auftrag.EntityID == ""):
		v.Auftrag = e
	case domain != "sensor" || total:
	case dc == "battery":
		v.Akku = e
	case key == "stats_area" || key == "" && unit == "m²" && v.Flaeche.EntityID == "":
		v.Flaeche = e
	case key == "stats_time" || key == "" && dc == "duration" && v.Dauer.EntityID == "":
		v.Dauer = e
	case strings.HasPrefix(key, "lifespan_") || key == "" && unit == "%":
		if p, err := strconv.ParseFloat(e.State, 64); err == nil {
			t := Teil{Name: teilName(eigen, v.Name()), Entity: e.EntityID, Prozent: int(math.Round(p))}
			if k, ok := teilVon(key, e.EntityID); ok {
				t.Name, t.Typ = sp.T(k.id), k.typ
			}
			v.Pflege = append(v.Pflege, t)
		}
	}
}

// teilName is a care part's own name (eigen, its device's name off) less
// the vacuum's; a known part's words are teile's.
func teilName(eigen, vacuum string) string {
	if rest := strings.TrimSpace(strings.TrimPrefix(eigen, vacuum)); rest != "" {
		return rest
	}
	return eigen
}

// name is an entity's friendly name, else its id.
func name(s ha.State) string {
	if n, _ := s.Attributes["friendly_name"].(string); strings.TrimSpace(n) != "" {
		return strings.Join(strings.Fields(n), " ")
	}
	return s.EntityID
}

// KartenID is the id of the map in use, for deleting it: the active map's
// state while it is an id (digits; the integration shows a named map by
// its name, whose id HA does not say); "" when it is not known.
func (v Sauger) KartenID() string {
	id := v.AktiveKarte.State
	if id == "" || len(id) > 20 || strings.Trim(id, "0123456789") != "" {
		return ""
	}
	return id
}

// Name is the vacuum's name: „Robert“.
func (v Sauger) Name() string { return cmp.Or(v.Titel, name(v.Vacuum)) }

// Batterie is the battery in %, from its sensor, else the vacuum's battery_level.
func (v Sauger) Batterie() (int, bool) {
	if f, err := strconv.ParseFloat(v.Akku.State, 64); err == nil && v.Akku.EntityID != "" {
		return int(math.Round(f)), true
	}
	if f, ok := v.Vacuum.Attributes["battery_level"].(float64); ok {
		return int(math.Round(f)), true
	}
	return 0, false
}

// FlaecheText is this run's area with its unit, „12 m²“; "" not known.
func (v Sauger) FlaecheText(sp texte.Sprache) string { return messwert(sp, v.Flaeche) }

// DauerText is this run's duration with its unit, „23 min“; "" not known.
func (v Sauger) DauerText(sp texte.Sprache) string { return messwert(sp, v.Dauer) }

// messwert is a sensor's reading with its unit; "" when it has none.
func messwert(sp texte.Sprache, s ha.State) string {
	f, err := strconv.ParseFloat(s.State, 64)
	if s.EntityID == "" || err != nil {
		return ""
	}
	out := geraetewort.Zahl(sp, strconv.FormatFloat(math.Round(f*10)/10, 'f', -1, 64))
	if u, _ := s.Attributes["unit_of_measurement"].(string); u != "" {
		out += " " + u
	}
	return out
}

// Text is the tile's line: „lädt · 46 %“, „saugt · 12 m²“, „steckt
// fest“; „keine Antwort seit 10:15“ while it says nothing (Stumm).
func (v Sauger) Text(sp texte.Sprache) string {
	if seit, ok := v.Stumm(); ok {
		return StummText(sp, seit, v.jetzt)
	}
	akku, ok := v.Batterie()
	return geraetewort.SaugerText(sp, v.Vacuum.State, float64(akku), ok, v.FlaecheText(sp))
}

// Achtung is why it needs a look: stuck, or out of HA's reach; "" for
// none, and for one that says nothing (Text says so; its last state is
// no news).
func (v Sauger) Achtung(sp texte.Sprache) string {
	if v.stumm() && da(v.Vacuum) {
		return ""
	}
	return geraetewort.Achtung(sp, v.Vacuum)
}

// Laeuft says whether it is at work, so a tap sends it home.
func (v Sauger) Laeuft() bool { return v.Vacuum.State == "cleaning" && !v.stumm() }

// Erreichbar says whether HA reaches it and it answers, so its buttons can do anything.
func (v Sauger) Erreichbar() bool { return da(v.Vacuum) && !v.stumm() }

// da says whether HA has a state of it at all.
func da(s ha.State) bool { return s.State != "unavailable" && s.State != "unknown" && s.State != "" }

// StummKurz and StummLang are how long a vacuum may say nothing before
// Homes stops showing its state as now (owner 2026-12-17: Robert showed
// „lädt, 85 %“ while he stood in another room, his connection gone; HA
// keeps the last state of a robot that no longer reports). StummKurz for
// a state that cannot stand still — charging (docked under 100 %: the
// battery rises), cleaning, driving home: the robot sends its battery,
// area and position as they change. StummLang for one at rest — idle,
// paused, stuck, docked without a battery: only the battery creeps down.
// Docked and full has no limit: nothing changes there, so a robot that is
// fine says nothing for hours (deebot-client sends no event that repeats
// the last one, and HA writes no state that did not change).
const (
	StummKurz = 15 * time.Minute
	StummLang = time.Hour
)

// gemeldet is when HA last heard from s: its last_reported (HA ≥ 2024.3,
// also a report that changed nothing), else its last_updated; zero for
// none, and for a state that is no report („unavailable“, „unknown“).
func gemeldet(s ha.State) time.Time {
	if !da(s) {
		return time.Time{}
	}
	for _, at := range []string{s.LastReported, s.LastUpdated} {
		if t, err := time.Parse(time.RFC3339Nano, at); err == nil {
			return t
		}
	}
	return time.Time{}
}

// StummAb is from when it counts as silent if it says nothing new: its
// last report (Gemeldet: the newest of the vacuum and its device's sensors
// and binary sensors — not its map, select, event or buttons, which HA can
// write without the robot) and the limit of its state; at once while HA
// has no state of it, from when that began. !ok: never by time (docked and
// full, or HA says no time).
func (v Sauger) StummAb() (time.Time, bool) {
	if !da(v.Vacuum) {
		at, err := time.Parse(time.RFC3339Nano, v.Vacuum.LastChanged)
		return at, err == nil
	}
	akku, hat := v.Batterie()
	switch s := v.Vacuum.State; {
	case v.Gemeldet.IsZero(), s == "docked" && hat && akku >= 100:
		return time.Time{}, false
	case s == "cleaning", s == "returning", s == "docked" && hat:
		return v.Gemeldet.Add(StummKurz), true
	}
	return v.Gemeldet.Add(StummLang), true
}

// Stumm says whether it says nothing as at Find's now, and since when (its
// last report, or when HA lost it; zero when HA does not say): HA has no
// state of it, or its limit (StummAb) passed.
func (v Sauger) Stumm() (time.Time, bool) {
	if !da(v.Vacuum) {
		at, _ := v.StummAb()
		return at, true
	}
	ab, ok := v.StummAb()
	return v.Gemeldet, ok && !v.jetzt.IsZero() && !v.jetzt.Before(ab)
}

// stumm is Stumm's yes alone.
func (v Sauger) stumm() bool {
	_, ok := v.Stumm()
	return ok
}

// StummText is its line while it says nothing (Stumm), in sp: „keine
// Antwort seit 10:15“ today, „keine Antwort seit 16.12.“ before, in now's
// time zone; „nicht erreichbar“ when HA says no time.
func StummText(sp texte.Sprache, seit, now time.Time) string {
	if seit.IsZero() {
		return sp.T(texte.ZustandNichtErreichbar)
	}
	seit = seit.In(now.Location())
	if y, m, d := now.Date(); seit.Year() == y && seit.Month() == m && seit.Day() == d {
		return fmt.Sprintf(sp.T(texte.SaugerStummUhr), seit.Format("15:04"))
	}
	return fmt.Sprintf(sp.T(texte.SaugerStummTag), seit.Format(sp.T(texte.SaugerStummDatum)))
}

// Frage is the question before t is reset, in sp: „Neuen Filter
// eingesetzt? Robert zählt dann wieder ab 100 %.“; "" for a part Homes
// does not reset.
func (v Sauger) Frage(sp texte.Sprache, t Teil) string {
	for _, k := range teile {
		if t.Typ != "" && k.typ == t.Typ {
			return fmt.Sprintf(sp.T(k.frage), v.Name())
		}
	}
	return ""
}

// Bald are the care parts to replace soon, in their order.
func (v Sauger) Bald() []Teil {
	var out []Teil
	for _, t := range v.Pflege {
		if t.Bald() {
			out = append(out, t)
		}
	}
	return out
}

// Letzte is the last job: when it ended and how, in the reader's words
// (fertig, fertig mit Hinweisen, von Hand beendet; "" for another end);
// !ok while HA knows none.
func (v Sauger) Letzte(sp texte.Sprache) (time.Time, string, bool) {
	at, err := time.Parse(time.RFC3339Nano, v.Auftrag.State)
	if v.Auftrag.EntityID == "" || err != nil {
		return time.Time{}, "", false
	}
	typ, _ := v.Auftrag.Attributes["event_type"].(string)
	wie := map[string]texte.ID{"finished": texte.SaugerLetzteFertig, "finished_with_warnings": texte.SaugerLetzteHinweise,
		"manually_stopped": texte.SaugerLetzteVonHand}[typ]
	if wie == "" {
		return at, "", true
	}
	return at, sp.T(wie), true
}

// Fertig says whether a run ended on its own within FertigFuer before
// now, and it is not at work again: „Robert ist fertig“.
func (v Sauger) Fertig(now time.Time) bool {
	at, err := time.Parse(time.RFC3339Nano, v.Auftrag.State)
	typ, _ := v.Auftrag.Attributes["event_type"].(string)
	return err == nil && (typ == "finished" || typ == "finished_with_warnings") && !v.Laeuft() && v.Vacuum.State != "error" &&
		!at.After(now) && now.Sub(at) < FertigFuer
}

// Tippen is what a tap does: home while it works, else start; "" while
// HA does not reach it or it says nothing.
func (v Sauger) Tippen() string {
	if v.stumm() {
		return ""
	}
	return Tippen(v.Vacuum)
}

// Knoepfe are its tile's buttons (Knoepfe); none while it says nothing.
func (v Sauger) Knoepfe() []string {
	if v.stumm() {
		return nil
	}
	return Knoepfe(v.Vacuum)
}

// Tippen is a vacuum state's tap: vacuum.return_to_base while it
// cleans, vacuum.start otherwise; "" while HA does not reach it.
func Tippen(s ha.State) string {
	switch s.State {
	case "unavailable", "unknown", "":
		return ""
	case "cleaning":
		return "vacuum.return_to_base"
	}
	return "vacuum.start"
}

// Knoepfe are a vacuum state's tile buttons (owner 2026-12-16: „damit man
// sieht was man auslöst“): Pause and Zur Station while it cleans, Pause
// while it drives home, Saugen and Zur Station otherwise (docked, paused,
// idle, stuck); none while HA does not reach it.
func Knoepfe(s ha.State) []string {
	switch s.State {
	case "unavailable", "unknown", "":
		return nil
	case "cleaning":
		return []string{"vacuum.pause", "vacuum.return_to_base"}
	case "returning":
		return []string{"vacuum.pause"}
	}
	return []string{"vacuum.start", "vacuum.return_to_base"}
}
