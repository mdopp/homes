package ha

import (
	"context"
	"slices"

	"github.com/mdopp/homes/internal/protokoll"
)

// InRaum puts devices into the area areaID, whole: an entity of theirs with an
// area of its own would stay behind, so that one goes. The cached registry is
// read again after.
func (c *Client) InRaum(ctx context.Context, areaID string, devices []string) error {
	var entities []struct {
		EntityID string `json:"entity_id"`
		DeviceID string `json:"device_id"`
		AreaID   string `json:"area_id"`
	}
	if err := c.command(ctx, map[string]any{"type": "config/entity_registry/list"}, &entities); err != nil {
		return err
	}
	for _, d := range devices {
		if err := c.command(ctx, map[string]any{"type": "config/device_registry/update", "device_id": d, "area_id": areaID}, nil); err != nil {
			return protokoll.Errorf("ha: the room of a device: %w", err)
		}
	}
	for _, e := range entities {
		if e.AreaID == "" || !slices.Contains(devices, e.DeviceID) {
			continue
		}
		if err := c.command(ctx, map[string]any{"type": "config/entity_registry/update", "entity_id": e.EntityID, "area_id": nil}, nil); err != nil {
			return protokoll.Errorf("ha: %s: %w", e.EntityID, err)
		}
	}
	if reg, err := c.registries(ctx); err == nil {
		c.registry.put(reg)
	}
	return nil
}
