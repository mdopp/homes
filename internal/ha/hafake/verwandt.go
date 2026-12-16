package hafake

import (
	"net/http"
	"slices"
	"strings"
	"time"
)

// Bild is an image entity's picture: its bytes and content type.
type Bild struct {
	Daten []byte
	Typ   string
}

// SetBild gives image entity its picture, as /api/image_proxy/<entity>
// serves it with the token; none: HA's 404.
func (h *HA) SetBild(entity string, b Bild) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.bilder == nil {
		h.bilder = map[string]Bild{}
	}
	h.bilder[entity] = b
}

// bild answers /api/image_proxy/<entity>. h.mu is held.
func (h *HA) bild(w http.ResponseWriter, entity string) {
	b, ok := h.bilder[entity]
	if !ok {
		http.Error(w, "404: Not Found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", b.Typ)
	w.Write(b.Daten)
}

// verwandt answers search/related as HA does for what Homes asks: an
// entity's or a device's automations (those whose config names the
// entity, the device, or for a device one of its entities, anywhere in
// triggers, conditions or actions), and an automation's entities,
// devices and areas (every value its config names that HA has as such).
// h.mu is held.
func (h *HA) verwandt(art, id string) map[string][]string {
	out := map[string][]string{}
	if art == "automation" {
		for aid, cfg := range h.autos {
			if "automation."+strings.ReplaceAll(strings.ToLower(aid), "-", "_") != id {
				continue
			}
			for _, v := range werte(cfg) {
				switch {
				case h.states[v] != nil:
					out["entity"] = append(out["entity"], v)
				case slices.ContainsFunc(h.devices, func(d map[string]any) bool { return d["id"] == v }):
					out["device"] = append(out["device"], v)
				case slices.ContainsFunc(h.areas, func(a map[string]any) bool { return a["area_id"] == v }):
					out["area"] = append(out["area"], v)
				}
			}
		}
		return out
	}
	gesucht := map[string]bool{id: true}
	if art == "device" {
		for _, e := range h.entities {
			if e["device_id"] == id {
				gesucht[e["entity_id"].(string)] = true
			}
		}
	}
	for aid, cfg := range h.autos {
		if slices.ContainsFunc(werte(cfg), func(v string) bool { return gesucht[v] }) {
			out["automation"] = append(out["automation"], "automation."+strings.ReplaceAll(strings.ToLower(aid), "-", "_"))
		}
	}
	slices.Sort(out["automation"])
	return out
}

// werte are every string in v, in maps and lists at any depth.
func werte(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		var out []string
		for _, e := range x {
			out = append(out, werte(e)...)
		}
		return out
	case map[string]any:
		var out []string
		for _, e := range x {
			out = append(out, werte(e)...)
		}
		return out
	}
	return nil
}

// Deebot is the prefix of the robot vacuum AddDeebot puts in: the box's
// Ecovacs Deebot T9 through Bumper, its entities as HA's ecovacs
// integration names them in German.
const Deebot = "homeassistant_bumper_local"

// DeebotKarte is the map AddDeebot gives its image entity: an SVG, as the
// ecovacs integration serves it.
var DeebotKarte = Bild{Typ: "image/svg+xml", Daten: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 80">` +
	`<path d="M8 8h104v64H8z" fill="dimgray" fill-opacity=".25" stroke="gray" stroke-width="1.5"/>` + // the flat: Küche, Wohnzimmer, Flur, Bad
	`<path d="M48 8v26M48 42v30M48 46h22M78 46h34M80 46v26" fill="none" stroke="gray" stroke-width="1.5"/>` +
	`<circle cx="60" cy="58" r="2.5" fill="silver"/></svg>`)} // the robot on his dock

// DeebotGeraet is the Deebot's device name, as on the box: Bumper's account.
const DeebotGeraet = "homeassistant@bumper.local"

// AddDeebot adds the robot vacuum „Robert“ in area (its device's) as the
// box's HA shows it (owner 2026-12-15): docked with 46 %, this run's
// 12.5 m² in 23 min, the filter at 12 % (to replace), the brushes and the
// care unit, its map, the mop off, the water select, the last job finished
// at lastJob, the relocate button. The care parts and the battery are
// diagnostic entities, as the integration has them; every entity is on
// one device, dev-deebot, found through the registries alone. Its
// settings: the water select, the active map, a switch and a number.
func (h *HA) AddDeebot(area string, lastJob time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// named as on the box (owner 2026-12-16): the device is Bumper's
	// account, every friendly name starts with it, the vacuum's own name is
	// the one a person gave it in the registry
	h.devices = append(h.devices, map[string]any{"id": "dev-deebot", "area_id": area, "name": DeebotGeraet, "identifiers": []any{[]any{"ecovacs", "E0000000000000001234"}}})
	e := func(id, key, category string, state string, attrs map[string]any) {
		ent := map[string]any{"entity_id": id, "device_id": "dev-deebot", "platform": "ecovacs", "translation_key": key, "entity_category": category, "has_entity_name": true}
		if n, ok := attrs["friendly_name"].(string); ok {
			if n == "Robert" && strings.HasPrefix(id, "vacuum.") {
				ent["name"] = "Robert"
			}
			attrs["friendly_name"] = DeebotGeraet + " " + strings.TrimPrefix(n, "Robert ")
		}
		h.entities = append(h.entities, ent)
		h.set(id, state, attrs)
	}
	p := Deebot
	e("vacuum."+p, "", "", "docked", map[string]any{"friendly_name": "Robert", "fan_speed": "normal", "fan_speed_list": []any{"quiet", "normal", "max", "max+"}, "supported_features": 13180.0 + 16384, // and CLEAN_AREA
		"rooms": map[string]any{"kuche": 1.0, "wohnzimmer": 2.0, "flur": 3.0, "bad": 4.0}})
	e("sensor."+p+"_batterie", "", "diagnostic", "46", map[string]any{"friendly_name": "Robert Batterie", "device_class": "battery", "unit_of_measurement": "%"})
	e("sensor."+p+"_flache_gereinigt", "stats_area", "", "12.5", map[string]any{"friendly_name": "Robert Fläche gereinigt", "unit_of_measurement": "m²"})
	e("sensor."+p+"_reinigungsdauer", "stats_time", "", "23", map[string]any{"friendly_name": "Robert Reinigungsdauer", "device_class": "duration", "unit_of_measurement": "min"})
	e("sensor."+p+"_gesamtflache_gereinigt", "total_stats_area", "", "1840", map[string]any{"friendly_name": "Robert Gesamtfläche gereinigt", "unit_of_measurement": "m²"})
	for _, l := range [][4]string{{"des_filters", "lifespan_filter", "12", "des Filters"}, {"der_hauptburste", "lifespan_brush", "63", "der Hauptbürste"},
		{"der_seitenburste", "lifespan_side_brush", "41", "der Seitenbürste"}, {"der_pflegeeinheit", "lifespan_unit_care", "88", "der Pflegeeinheit"}} {
		e("sensor."+p+"_lebensdauer_"+l[0], l[1], "diagnostic", l[2], map[string]any{"friendly_name": "Robert Lebensdauer " + l[3], "unit_of_measurement": "%"})
	}
	e("image."+p+"_karte", "map", "", "2026-12-15T09:12:00+00:00", map[string]any{"friendly_name": "Robert Karte", "entity_picture": "/api/image_proxy/image." + p + "_karte?token=x"})
	e("binary_sensor."+p+"_mopp_angebracht", "water_mop_attached", "", "off", map[string]any{"friendly_name": "Robert Mopp angebracht"})
	e("select."+p+"_wasserdurchfluss", "water_amount", "config", "medium", map[string]any{"friendly_name": "Robert Wasserdurchfluss", "options": []any{"low", "medium", "high", "ultrahigh"}})
	e("event."+p+"_letzter_auftrag", "last_job", "diagnostic", lastJob.UTC().Format(time.RFC3339Nano),
		map[string]any{"friendly_name": "Robert Letzter Auftrag", "event_type": "finished", "event_types": []any{"finished", "finished_with_warnings", "manually_stopped"}})
	e("button."+p+"_verlegen", "relocate", "", "unknown", map[string]any{"friendly_name": "Robert Verlegen"})
	e("select."+p+"_aktive_karte", "active_map", "config", "422199614", map[string]any{"friendly_name": "Robert Aktive Karte", "options": []any{"422199614"}})
	// what deebot-client exposes on other models (a switch, a number): the demo's, not seen on the box
	e("switch."+p+"_teppich_boost", "carpet_auto_fan_boost", "config", "on", map[string]any{"friendly_name": "Robert Teppich-Boost"})
	e("number."+p+"_reinigungsdurchgange", "clean_count", "config", "1", map[string]any{"friendly_name": "Robert Reinigungsdurchgänge", "min": 1.0, "max": 4.0, "step": 1.0})
	if h.bilder == nil {
		h.bilder = map[string]Bild{}
	}
	h.bilder["image."+p+"_karte"] = DeebotKarte
	h.segmente = map[string][]map[string]any{"vacuum." + p: {
		{"id": "422199614_1", "name": "Küche", "group": "Erdgeschoss"}, {"id": "422199614_2", "name": "Wohnzimmer", "group": "Erdgeschoss"},
		{"id": "422199614_3", "name": "Flur", "group": "Erdgeschoss"}, {"id": "422199614_4", "name": "Bad", "group": "Erdgeschoss"}}}
}

// segments answers vacuum/get_segments as HA does: the robot's rooms for a
// vacuum with CLEAN_AREA, not_supported for one without, not_found else. h.mu is held.
func (h *HA) segments(entity string) (any, string) {
	st, ok := h.states[entity]
	if !ok {
		return nil, "not_found"
	}
	attrs, _ := st["attributes"].(map[string]any)
	f, _ := attrs["supported_features"].(float64)
	if int(f)&16384 == 0 {
		return nil, "not_supported"
	}
	return map[string]any{"segments": h.segmente[entity]}, ""
}

// HideByUser marks an entity hidden by a person in the registry (hidden_by user).
func (h *HA) HideByUser(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, e := range h.entities {
		if e["entity_id"] == id {
			e["hidden_by"] = "user"
		}
	}
}
