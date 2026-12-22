package sauger

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
)

// The robot's rooms in the house's rooms (owner 2026-12-15: „nur diesen
// Raum saugen“): HA's own mapping of its areas to the robot's segments,
// which Homes sets by name when an admin looks at the robot's page, or
// the owner in HA's entity settings; vacuum.clean_area then cleans an
// area by it. Read only where HA offers it: a vacuum with CLEAN_AREA.

// KannRaeume says HA can clean single areas with v (CLEAN_AREA).
func (v Sauger) KannRaeume() bool {
	f, _ := v.Vacuum.Attributes["supported_features"].(float64)
	return int(f)&ha.CleanArea != 0
}

// Raum is one of the house's areas the robot cleans alone.
type Raum struct {
	AreaID, Name string
	Segmente     []string // the robot's rooms in it, by id
}

// Raeume are v's mapping as rooms of the house, by name; namen is an
// area's id → its name. None while HA keeps no mapping; nil and no error
// for a vacuum without CLEAN_AREA.
func (v Sauger) Raeume(ctx context.Context, c *ha.Client, namen map[string]string) ([]Raum, error) {
	if !v.KannRaeume() {
		return nil, nil
	}
	m, err := c.Raumzuordnung(ctx, v.Vacuum.EntityID)
	if err != nil {
		return nil, err
	}
	out := []Raum{}
	for area, segs := range m {
		if len(segs) == 0 || namen[area] == "" { // an area deleted in HA since
			continue
		}
		out = append(out, Raum{AreaID: area, Name: namen[area], Segmente: segs})
	}
	slices.SortFunc(out, func(a, b Raum) int { return cmp.Compare(a.Name, b.Name) })
	return out, nil
}

// Zuordnung is what the mapping form shows: the robot's rooms now and,
// for each, the area it is in (segment id → area id, "" for none).
type Zuordnung struct {
	Segmente []ha.Segment
	Area     map[string]string
}

// ZuordnungLesen reads the robot's rooms and HA's mapping of them.
// ha.ErrNotSupported when HA cannot clean areas with v.
func (v Sauger) ZuordnungLesen(ctx context.Context, c *ha.Client) (Zuordnung, error) {
	if !v.KannRaeume() {
		return Zuordnung{}, ha.ErrNotSupported
	}
	segs, err := c.Segmente(ctx, v.Vacuum.EntityID)
	if err != nil {
		return Zuordnung{}, err
	}
	m, err := c.Raumzuordnung(ctx, v.Vacuum.EntityID)
	if err != nil {
		return Zuordnung{}, err
	}
	z := Zuordnung{Segmente: segs, Area: map[string]string{}}
	for _, area := range slices.Sorted(maps.Keys(m)) {
		for _, s := range m[area] {
			z.Area[s] = area
		}
	}
	return z, nil
}

// ErrUnbekannt is a mapping that names a room the robot does not know or
// an area HA does not have.
var ErrUnbekannt = protokoll.Errorf("sauger: unknown room or area")

// ZuordnungSetzen saves wahl (segment id → area id, "" for none) as HA's
// mapping, with the robot's rooms of now as the ones seen. Every segment
// must be one of the robot's, every area one of namen's.
func (v Sauger) ZuordnungSetzen(ctx context.Context, c *ha.Client, wahl map[string]string, namen map[string]string) error {
	z, err := v.ZuordnungLesen(ctx, c)
	if err != nil {
		return err
	}
	m := map[string][]string{}
	for seg, area := range wahl {
		if !slices.ContainsFunc(z.Segmente, func(s ha.Segment) bool { return s.ID == seg }) || area != "" && namen[area] == "" {
			return ErrUnbekannt
		}
		if area != "" {
			m[area] = append(m[area], seg)
		}
	}
	for _, segs := range m {
		slices.Sort(segs)
	}
	return c.SetzeRaumzuordnung(ctx, v.Vacuum.EntityID, m, z.Segmente)
}
