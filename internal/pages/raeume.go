package pages

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/hausgeraet"
)

// what a room card shows, in this order (laib DEKONSTRUKTION: Lichter,
// Heizung, Rollläden, Medien), and the locks: a door lock is a device of
// the house too (owner 2026-11-03, the Nuki was missing). A robot vacuum last.
var roomKinds = map[string]int{"light": 0, "climate": 1, "cover": 2, "media_player": 3, "lock": 4, "vacuum": 5}

// noRoom is the card for what HA puts in no area.
const noRoom = "Ohne Raum"

// raumMitDingen is a room ("" for none) and what stands in it, in order.
type raumMitDingen struct {
	raum  string
	dinge []roomThing
}

// raumDinge is the one rule which thing stands where; the printers and the oven stand last.
func raumDinge(states []ha.State, reg ha.Registry) []raumMitDingen {
	byRoom := map[string][]roomThing{}
	twins := twinPlayers(states, reg) // one tile per thing (haus#83)
	for _, s := range states {
		if kind, ok := raumArt(s, reg); ok && !twins[s.EntityID] {
			room := oneLine(reg.Rooms[s.EntityID])
			byRoom[room] = append(byRoom[room], roomThing{kind, s.EntityID, friendly(s)})
		}
	}
	for _, p := range findPrinters(states, reg) {
		byRoom[p.Room] = append(byRoom[p.Room], roomThing{len(roomKinds), p.Status.EntityID, friendly(p.Status)})
	}
	for _, g := range hausgeraet.Find(states, reg, time.Time{}) {
		byRoom[g.Raum] = append(byRoom[g.Raum], roomThing{len(roomKinds), g.Status.EntityID, g.Name})
	}
	out := make([]raumMitDingen, 0, len(byRoom))
	for n, dinge := range byRoom {
		out = append(out, raumMitDingen{n, nachArt(dinge)})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].raum, out[j].raum
		if (a == "") != (b == "") {
			return b == ""
		}
		return strings.ToLower(a) < strings.ToLower(b)
	})
	return out
}

// raumArt is s's place among roomKinds; false for what a room does not show: no kind of them, a
// group, what HA hides.
func raumArt(s ha.State, reg ha.Registry) (int, bool) {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	kind, ok := roomKinds[domain]
	_, group := s.Attributes["entity_id"].([]any) // a group is not a thing in a room; its members are
	return kind, ok && !group && !reg.Hidden[s.EntityID]
}

// nachArt is things by kind, each kind by name.
func nachArt(things []roomThing) []roomThing {
	sort.SliceStable(things, func(i, j int) bool {
		if things[i].kind != things[j].kind {
			return things[i].kind < things[j].kind
		}
		return strings.ToLower(things[i].name) < strings.ToLower(things[j].name)
	})
	return things
}

// roomTitle is a room card's title: the room's name, „Ohne Raum“ for none.
func roomTitle(n string) string {
	if n == "" {
		return noRoom
	}
	return trimRunes(n, 60)
}

// roomThing is one thing in a room.
type roomThing struct {
	kind     int
	id, name string
}

// number reads an attribute HA sends as a JSON number.
func number(v any) (float64, bool) {
	f, ok := v.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// decimal is a number the German way, to one place: 21,5 · 22.
func decimal(v float64) string {
	return strings.Replace(strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64), ".", ",", 1)
}
