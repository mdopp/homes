package ha

import (
	"context"
	"maps"
	"slices"
)

// A robot vacuum's own rooms and HA's areas (owner 2026-12-15: „nur diesen
// Raum saugen“). HA (2026) calls the robot's rooms segments: an entity
// with CLEAN_AREA lists them (vacuum/get_segments, an administrator's),
// the owner maps HA's areas to them once — HA keeps that mapping in the
// entity registry's options under "vacuum" (area_mapping, with the
// segments seen then, last_seen_segments) — and vacuum.clean_area cleans
// areas by it. The ecovacs integration offers it when the robot can clean
// areas and has a map.

// CleanArea is VacuumEntityFeature.CLEAN_AREA in supported_features.
const CleanArea = 16384

// Segment is one of the robot's own rooms: its id (unique for the entity),
// its name in the robot's app, its group (a map, a floor).
type Segment struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Group string `json:"group,omitempty"`
}

// Segmente are the rooms the robot knows now; ErrNotSupported for a
// vacuum without CLEAN_AREA.
func (c *Client) Segmente(ctx context.Context, entity string) ([]Segment, error) {
	var out struct {
		Segments []Segment `json:"segments"`
	}
	if err := c.command(ctx, map[string]any{"type": "vacuum/get_segments", "entity_id": entity}, &out); err != nil {
		return nil, err
	}
	return out.Segments, nil
}

// Raumzuordnung is the mapping HA keeps for entity: an area's id → its
// segments' ids; nil while none was saved.
func (c *Client) Raumzuordnung(ctx context.Context, entity string) (map[string][]string, error) {
	var e struct {
		Options struct {
			Vacuum struct {
				AreaMapping map[string][]string `json:"area_mapping"`
			} `json:"vacuum"`
		} `json:"options"`
	}
	if err := c.command(ctx, map[string]any{"type": "config/entity_registry/get", "entity_id": entity}, &e); err != nil {
		return nil, notFound(err)
	}
	return e.Options.Vacuum.AreaMapping, nil
}

// SetzeRaumzuordnung saves mapping (area → segments) for entity where HA's
// own dialog does, with seen as the segments of that moment (HA's repair
// „the robot's rooms changed“ compares against them). An area without a
// segment is left out.
func (c *Client) SetzeRaumzuordnung(ctx context.Context, entity string, mapping map[string][]string, seen []Segment) error {
	m := map[string][]string{}
	for _, area := range slices.Sorted(maps.Keys(mapping)) {
		if len(mapping[area]) > 0 {
			m[area] = slices.Clone(mapping[area])
		}
	}
	return c.command(ctx, map[string]any{"type": "config/entity_registry/update", "entity_id": entity, "options_domain": "vacuum",
		"options": map[string]any{"area_mapping": m, "last_seen_segments": seen}}, nil)
}
