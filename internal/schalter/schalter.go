// Package schalter is the one rule for what Homes switches in Home
// Assistant (haus#10, haus#35): the widgets' /napi/ha/call and the
// family's pages both call Do, so neither can be wider than the other.
// Only actuator domains; a call names its one entity; sensitive actions
// (any lock, an unlock or open anywhere, a garage, door or gate cover
// doing anything but closing or stopping) want confirmed; a media player
// only pauses, goes on and steps its volume.
package schalter

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"github.com/mdopp/homes/internal/ha"
)

var (
	nameRE = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	areaRE = regexp.MustCompile(`^[a-z0-9_]{1,64}$`) // an HA area's id (slugified, may start with a digit)

	// what a card may switch. `button` stays off on purpose: a door opener's
	// press unlatches the door and no confirm rule covers it.
	domains = set("light", "switch", "cover", "climate", "lock", "media_player", "vacuum", "automation", "select", "number")
	// a domain listed here does only these services; the rest are refused
	only = map[string]map[string]bool{
		// Start's "Pause" (haus#35), Medien's Weiter, Leiser, Lauter
		// (haus#12); playing a URL on the speakers, setting a volume,
		// muting, stopping, a source, turning a player off stay out
		"media_player": set("media_pause", "media_play", "volume_down", "volume_up"),
		// a robot vacuum's Saugen, Pause, Zur Station, Finden (owner 2026-12-15)
		// and its suction power (owner 2026-12-16)
		"vacuum": set("start", "pause", "return_to_base", "locate", "send_command", "clean_area", "set_fan_speed"),
		// a device's settings on its page (owner 2026-12-16): a select's
		// option, a number's value, nothing else
		"select": set("select_option"),
		"number": set("set_value"),
		// an automation on or off, like a lamp (owner 2026-12-15); writing,
		// triggering or reloading one stays out (homes ADR 0004 §3)
		"automation": set("turn_on", "turn_off"),
	}
	// sensitive: these need confirmed, or the call is refused
	sensitiveDomains      = set("lock", "alarm_control_panel")
	sensitiveServices     = set("open", "unlock", "alarm_disarm")
	sensitiveCoverClasses = set("garage", "door", "gate")
	// on a garage/door/gate cover (or one whose class is unknown) only these
	// are free; everything else, toggles and tilts and future services
	// included, needs confirmed
	coverFreeServices = set("close_cover", "stop_cover", "close_cover_tilt", "stop_cover_tilt")
	// a vacuum's joystick (owner 2026-12-15, measured on the box: the
	// ecovacs integration drives it with command move, params {act}) —
	// send_command takes this one command and these acts, nothing else
	fahrten = set("forward", "backward", "turnLeft", "turnRight", "stop")
	// a care part changed (owner 2026-12-16: „wie sage ich dem System, dass
	// die Filter und Bürsten gewechselt sind?“): send_command resetLifeSpan
	// with one of these types, deebot-client's LifeSpan for the filter, the
	// main brush, the side brush and the care unit — no other part
	gewechselt = set("heap", "brush", "sideBrush", "unitCare")
	// a call names its one entity; data may not widen it to another target
	targetKeys = set("entity_id", "device_id", "area_id", "floor_id", "label_id", "target")
)

func set(xs ...string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// Refusal is a call the rule does not allow: the HTTP status and the
// reason the app reads (unsupported_domain, sensitive_action, …).
type Refusal struct {
	Code   int
	Reason string
}

func (r *Refusal) Error() string { return r.Reason }

func refuse(code int, reason string) error { return &Refusal{code, reason} }

// Do checks one call against the rule and, allowed, makes it: service
// ("light.turn_off") on entityID, with data, and says HA's context id for
// it (haus#89; "" when HA named none). A *Refusal when the rule says no —
// HA hears nothing then; HA's own error when it does not answer.
func Do(ctx context.Context, c *ha.Client, entityID, service string, data map[string]any, confirmed bool) (string, error) {
	domain, _, _ := strings.Cut(entityID, ".")
	if !domains[domain] {
		return "", refuse(http.StatusBadRequest, "unsupported_domain")
	}
	if !ha.EntityRE.MatchString(entityID) {
		return "", refuse(http.StatusBadRequest, "invalid entity_id")
	}
	sdomain, action, dotted := strings.Cut(service, ".")
	if !dotted || !nameRE.MatchString(sdomain) || !nameRE.MatchString(action) {
		return "", refuse(http.StatusBadRequest, "invalid service")
	}
	if sdomain != domain {
		return "", refuse(http.StatusBadRequest, "service domain does not match entity")
	}
	if allowed, ok := only[domain]; ok && !allowed[action] {
		return "", refuse(http.StatusBadRequest, "unsupported_service")
	}
	for k := range data {
		if targetKeys[k] {
			return "", refuse(http.StatusBadRequest, "data may not name a target")
		}
	}
	if !settingData(domain, action, data) || domain == "vacuum" && action != "set_fan_speed" && !vacuumData(action, data) {
		return "", refuse(http.StatusBadRequest, "unsupported_service")
	}
	if !confirmed && sensitive(ctx, c, entityID, domain, action) {
		return "", refuse(http.StatusForbidden, "sensitive_action")
	}
	payload := map[string]any{}
	for k, v := range data {
		payload[k] = v
	}
	payload["entity_id"] = entityID
	return c.Call(ctx, domain, action, payload)
}

// vacuumData: send_command only as the joystick's move, {command: move,
// params: {act}}, or a care part changed, {command: resetLifeSpan,
// params: {type}}; clean_area only with cleaning_area_id, a list of area
// ids; the other vacuum services take no data.
func vacuumData(action string, data map[string]any) bool {
	switch action {
	case "send_command":
		p, _ := data["params"].(map[string]any)
		act, _ := p["act"].(string)
		typ, _ := p["type"].(string)
		return len(data) == 2 && len(p) == 1 && (data["command"] == "move" && fahrten[act] || data["command"] == "resetLifeSpan" && gewechselt[typ])
	case "clean_area":
		ids, ok := data["cleaning_area_id"].([]any)
		if !ok || len(data) != 1 || len(ids) == 0 {
			return false
		}
		for _, id := range ids {
			if s, ok := id.(string); !ok || !areaRE.MatchString(s) {
				return false
			}
		}
		return true
	}
	return len(data) == 0
}

// settingData: a setting takes its one value — set_fan_speed a fan_speed,
// select_option an option (strings), set_value a value (a number);
// anything else is not a setting's call and passes.
func settingData(domain, action string, data map[string]any) bool {
	key, ok := map[string]string{"vacuum.set_fan_speed": "fan_speed", "select.select_option": "option", "number.set_value": "value"}[domain+"."+action]
	if !ok {
		return true
	}
	switch v := data[key].(type) {
	case string:
		return len(data) == 1 && key != "value" && v != "" && len(v) <= 100
	case float64:
		return len(data) == 1 && key == "value"
	}
	return false
}

// Move is the joystick's data for send_command: act one of forward,
// backward, turnLeft, turnRight, stop.
func Move(act string) map[string]any {
	return map[string]any{"command": "move", "params": map[string]any{"act": act}}
}

// Gewechselt is send_command's data for a care part put in new: typ one
// of heap, brush, sideBrush, unitCare (deebot-client's ResetLifeSpan; the
// robot counts that part from 100 % again).
func Gewechselt(typ string) map[string]any {
	return map[string]any{"command": "resetLifeSpan", "params": map[string]any{"type": typ}}
}

// kartenRE is a robot's map id as the ecovacs integration's „Aktive
// Karte“ shows an unnamed map: digits only.
var kartenRE = regexp.MustCompile(`^[0-9]{1,20}$`)

// KarteLoeschen deletes the map mid of the robot vacuum entityID, so it
// maps the home afresh on its next run (owner 2026-12-16): send_command
// with command setCachedMapInfo, params {act: del, mid} — the Ecovacs
// app's own command for deleting one map, as ecovacs-deebot.js
// (SetCachedMapInfo) and ecovacs-stack (deleteMap, on a T9 AIVI) send it.
// Not part of Do: the widgets' /napi/ha/call can never send it; only the
// Hauskarte, an admin's, after its confirmation. HA's own error when it
// does not take the call; HA does not say what the robot answered.
func KarteLoeschen(ctx context.Context, c *ha.Client, entityID, mid string) error {
	if !strings.HasPrefix(entityID, "vacuum.") || !ha.EntityRE.MatchString(entityID) || !kartenRE.MatchString(mid) {
		return refuse(http.StatusBadRequest, "not a vacuum's map")
	}
	_, err := c.Call(ctx, "vacuum", "send_command", map[string]any{"entity_id": entityID, "command": "setCachedMapInfo",
		"params": map[string]any{"act": "del", "mid": mid}})
	return err
}

// CleanArea is clean_area's data for one HA area.
func CleanArea(area string) map[string]any {
	return map[string]any{"cleaning_area_id": []any{area}}
}

// CoverFree says a cover is one the rule lets open and be set without
// confirmed (haus#64): its device_class is named and is not a garage, a
// door or a gate. A page offers Hoch and a position only for such a
// cover; Do still decides each call.
func CoverFree(s ha.State) bool {
	dc, _ := s.Attributes["device_class"].(string)
	return dc != "" && !sensitiveCoverClasses[strings.ToLower(dc)]
}

// sensitive: any lock, an unlock or open anywhere, and on a cover whose
// device_class is garage, door or gate anything but closing and stopping.
// A cover whose class cannot be read (HA down, unknown entity, no class)
// counts as such a cover: fail closed.
func sensitive(ctx context.Context, c *ha.Client, entityID, domain, action string) bool {
	if sensitiveDomains[domain] || sensitiveServices[action] {
		return true
	}
	if domain != "cover" || coverFreeServices[action] {
		return false
	}
	s, err := c.State(ctx, entityID)
	if err != nil {
		return true
	}
	dc, _ := s.Attributes["device_class"].(string)
	if dc == "" {
		return true
	}
	return sensitiveCoverClasses[strings.ToLower(dc)]
}
