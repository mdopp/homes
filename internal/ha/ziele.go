package ha

import "strings"

// ziele are the entities a request acts on: a service call's entity_id, and
// nothing for everything else, a call that names a room, a device or a label
// among it. A person with a limit gets through with entities alone.
func ziele(path string, body any) []string {
	p, ok := body.(map[string]any)
	if !ok || !strings.HasPrefix(path, "/api/services/") {
		return nil
	}
	for _, k := range []string{"area_id", "device_id", "floor_id", "label_id", "target"} {
		if _, da := p[k]; da {
			return nil
		}
	}
	// a speaker joined, a scene's or a script's own list: more than the one named
	for _, k := range []string{"group_members", "entities", "snapshot_entities", "source_player"} {
		if _, da := p[k]; da {
			return nil
		}
	}
	switch e := p["entity_id"].(type) {
	case string:
		return liste(e)
	case []string:
		return e
	}
	return nil
}

func liste(e string) (out []string) {
	for _, x := range strings.Split(e, ",") {
		out = append(out, strings.TrimSpace(x))
	}
	return out
}
