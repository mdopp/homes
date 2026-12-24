// Package automationen is the house's Home Assistant automations as the
// family sees them on Homes (owner 2026-12-15: „Automationen in Homes“):
// each one's name, whether it is on, when it last ran, and its room; the
// ones that use a device, for that device's page. Homes switches one on
// or off like a lamp (automation.turn_on / turn_off, package schalter's
// rule); it never writes one (homes ADR 0004 §3: by language, in the
// Werkstatt or with the Bote).
//
// Which automations use a device is HA's own answer (search/related, what
// HA's device page shows as „Verwandt“): those whose trigger, condition or
// action names the entity, its device, or another entity of that device.
// An automation's room is its own area in HA, else the one room of every
// entity, device and area it names; none or several: no room.
package automationen

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

// Automation is one automation as a row says it.
type Automation struct {
	Entity  string
	ID      string // its config id; "": written in HA's files, not to be changed from here
	Name    string
	An      bool
	Zuletzt time.Time // when it last ran; zero: never
	Raum    string    // its room's name; "": none, or several
	Weg     bool      // HA does not reach it (unavailable)
}

// Aus are the automations among states, by name.
func Aus(states []ha.State) []Automation {
	var out []Automation
	for _, s := range states {
		if !strings.HasPrefix(s.EntityID, "automation.") {
			continue
		}
		a := Automation{Entity: s.EntityID, Name: name(s), An: s.State == "on", Weg: s.State == "unavailable"}
		a.ID, _ = s.Attributes["id"].(string)
		if v, _ := s.Attributes["last_triggered"].(string); v != "" {
			a.Zuletzt, _ = time.Parse(time.RFC3339Nano, v)
		}
		out = append(out, a)
	}
	slices.SortFunc(out, func(a, b Automation) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

func name(s ha.State) string {
	if n, _ := s.Attributes["friendly_name"].(string); strings.TrimSpace(n) != "" {
		return strings.Join(strings.Fields(n), " ")
	}
	return strings.TrimPrefix(s.EntityID, "automation.")
}

// Fuer are the automations that use entity (and its device, deviceID ""
// for none), by name; HA not answering is an error, never „none“.
func Fuer(ctx context.Context, c *ha.Client, states []ha.State, entity, deviceID string) ([]Automation, error) {
	bs := []ha.Bezug{{Art: "entity", ID: entity}}
	if deviceID != "" {
		bs = append(bs, ha.Bezug{Art: "device", ID: deviceID})
	}
	vs, err := c.Verwandt(ctx, bs...)
	if err != nil {
		return nil, err
	}
	nutzt := map[string]bool{}
	for _, v := range vs {
		for _, a := range v["automation"] {
			nutzt[a] = true
		}
	}
	var out []Automation
	for _, a := range Aus(states) {
		if nutzt[a.Entity] && a.Entity != entity {
			out = append(out, a)
		}
	}
	return out, nil
}

// MitRaum gives each automation its room: its own area in reg, else the
// one room of all it names (one search/related per automation, over one
// connection). HA not answering leaves those without an own area roomless.
func MitRaum(ctx context.Context, c *ha.Client, as []Automation, reg ha.Registry) []Automation {
	var offen []int
	var bs []ha.Bezug
	for i := range as {
		if as[i].Raum = reg.Rooms[as[i].Entity]; as[i].Raum == "" {
			offen, bs = append(offen, i), append(bs, ha.Bezug{Art: "automation", ID: as[i].Entity})
		}
	}
	if len(bs) == 0 {
		return as
	}
	vs, err := c.Verwandt(ctx, bs...)
	if err != nil {
		return as
	}
	areaName := map[string]string{}
	for n, id := range reg.AreaIDs {
		areaName[id] = n
	}
	geraetRaum := map[string]string{} // a device's room: the room of its entities, as reg keeps it
	for e, d := range reg.Devices {
		if r := reg.Rooms[e]; r != "" {
			geraetRaum[d] = r
		}
	}
	for k, i := range offen {
		raeume := map[string]bool{}
		for _, a := range vs[k]["area"] {
			raeume[areaName[a]] = true
		}
		for _, e := range vs[k]["entity"] {
			raeume[reg.Rooms[e]] = true
		}
		for _, d := range vs[k]["device"] {
			raeume[geraetRaum[d]] = true
		}
		delete(raeume, "")
		if len(raeume) == 1 {
			for r := range raeume {
				as[i].Raum = r
			}
		}
	}
	return as
}
