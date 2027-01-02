package napi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/drucker"
	"github.com/mdopp/homes/internal/energie"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/hausgeraet"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// The house paths (haus#10), served from Home Assistant once HOMES_HA_URL is
// set. The shapes are the app's (data/ApiClient.kt); what /napi/ha/call
// may switch is package schalter's one rule, the family's pages' too
// (haus#35).

var (
	actuatorDomains = set("light", "switch", "cover", "climate", "media_player", "lock")
	// the attributes the app's controls read off a card
	controlAttrs = []string{"supported_features", "brightness", "color_temp", "color_temp_kelvin", "rgb_color", "color_mode", "supported_color_modes",
		"current_position", "temperature", "current_temperature", "hvac_action", "target_temp_step", "min_temp", "max_temp",
		"hvac_modes", "volume_level", "media_title", "media_artist"}
)

func set(xs ...string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// homeAPI serves the HA-backed paths.
type homeAPI struct {
	ha      *ha.Client
	sources energie.Map                        // which entities the energy picture reads (energy.go)
	witness *schalter.Witness                  // who switched what (haus#89); nil: the log only
	whoami  func(bearer string) (string, bool) // the person behind the device's bearer
	favs    *favoriten.Store                   // each person's ☆ things (haus#35); nil: none
	loc     *time.Location                     // the house's midnight for today's energy; nil: time.Local
	now     func() time.Time                   // the clock; nil: time.Now
	teilen  Aufteilung                         // which thing stands in which room (raeume.go); nil: 404
}

func (h *homeAPI) routes(gs gruppen) {
	gs.add("geraete", "POST /napi/ha/call", h.call)
	gs.add("geraete", "GET /napi/portal/state", h.state)
	gs.add("geraete", "GET /napi/portal/active", h.active)
	gs.add("geraete", "GET /napi/portal/start/addable", h.addable)
	gs.add("geraete", "GET /napi/portal/favorites", h.favorites)
	gs.add("geraete", "GET /napi/geraete", h.raeume)
	gs.add("geraete", "POST /napi/geraete", h.raeumeTun)
	h.geraetRoutes(gs) // a device's sheet, a robot vacuum's map (owner 2026-12-15)
}

func answer(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// refuse is {ok:false, error}: a code the app reads (ha_unavailable) or a
// sentence it shows as it is.
func refuse(w http.ResponseWriter, code int, reason string) {
	answer(w, code, map[string]any{"ok": false, "error": reason})
}

// POST /napi/ha/call {entity_id, service, data?, confirmed?}
func (h *homeAPI) call(w http.ResponseWriter, r *http.Request) {
	var body struct {
		EntityID  string         `json:"entity_id"`
		Service   string         `json:"service"`
		Data      map[string]any `json:"data"`
		Confirmed bool           `json:"confirmed"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&body); err != nil {
		refuse(w, http.StatusBadRequest, "bad_json")
		return
	}
	said, err := schalter.Do(r.Context(), h.ha, body.EntityID, body.Service, body.Data, body.Confirmed)
	var no *schalter.Refusal
	switch {
	case err == nil:
		person := personOf(r, h.whoami)
		h.witness.Saw(person, body.Service, body.EntityID, said)
		answer(w, http.StatusOK, map[string]any{"ok": true})
	case errors.As(err, &no):
		refuse(w, no.Code, no.Reason)
	default:
		protokoll.Printf("homes: ha/call %s on %s: %v", protokoll.Wort(body.Service), body.EntityID, err) // HA's detail stays here
		var he *ha.Error
		if errors.As(err, &he) && he.Status == http.StatusBadRequest {
			refuse(w, http.StatusBadRequest, "ha_rejected")
			return
		}
		refuse(w, http.StatusBadGateway, "ha_unavailable")
	}
}

// card is one entity as the app's widgets draw it (ApiClient.parseCardJson),
// with its own page on Homes for a tap (haus#28). An absent value is left
// out, never null: Android's optString reads a JSON null as the string
// "null".
func card(s ha.State) map[string]any {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	if !cards.Domains[domain] {
		return nil
	}
	name, _ := s.Attributes["friendly_name"].(string)
	name = cmp.Or(name, s.EntityID)
	c := map[string]any{"entity_id": s.EntityID, "name": name, "domain": domain, "state": s.State, "page": cards.ThingPage(s.EntityID)}
	if v := s.Attributes["device_class"]; v != nil {
		c["device_class"] = v
	}
	if v := s.Attributes["unit_of_measurement"]; v != nil {
		c["unit"] = v
	}
	if t, err := time.Parse(time.RFC3339Nano, s.LastUpdated); err == nil {
		c["updated_at_ms"] = t.UnixMilli()
	}
	for _, k := range controlAttrs {
		if v := s.Attributes[k]; v != nil {
			c[k] = v
		}
	}
	return c
}

const coverPosition = 4 // HA's supported_features bit

// gastStufen is what a guest's lamp or blind says of its level and colour.
var gastStufen = map[string]map[string]bool{
	"light": set("brightness", "color_temp", "color_temp_kelvin", "rgb_color", "color_mode", "supported_color_modes"),
	"cover": set("current_position"),
}

// GastKarte is card for a guest (homes ADR 0007 §2): the thing, its state and
// words, and of its features only what gast.Darf's switches are for: no page,
// nothing of what a player plays; a lamp's and a blind's level and a lamp's
// colour with stufen, for the app's own screens (§14).
func GastKarte(s ha.State, sp texte.Sprache, houseUnit string, stufen bool) map[string]any {
	c := card(s)
	if c == nil {
		return nil
	}
	f, _ := s.Attributes["supported_features"].(float64)
	domain, _ := c["domain"].(string)
	for _, k := range append([]string{"page"}, controlAttrs...) {
		if !stufen || !gastStufen[domain][k] {
			delete(c, k)
		}
	}
	switch domain {
	case "cover":
		c["supported_features"] = int(f)
		if !stufen {
			c["supported_features"] = int(f) &^ coverPosition
		}
	case "media_player":
		c["supported_features"] = int(f)
	}
	return worte(c, s, sp, houseUnit)
}

// worte adds the card's family words in sp (internal/geraetewort, the one
// table the pages read too; the alignment of 2026-12-06): text, the state
// in one line („an · 60 %“, „abgeschlossen“), wort, the state alone, for
// the app's level line („an“, „offen“), and achtung, why it needs a look.
// Words already there (a printer's, withText) stay.
func worte(c map[string]any, s ha.State, sp texte.Sprache, houseUnit string) map[string]any {
	if c == nil {
		return nil
	}
	if text, wort, ok := saugerWorte(c, s, sp); ok { // a robot vacuum's, with its device's battery
		c["text"], c["wort"] = text, wort
	}
	if _, ok := c["text"]; !ok {
		c["text"], c["wort"] = geraetewort.Text(sp, s, houseUnit), geraetewort.Wort(sp, s)
	}
	if a := geraetewort.Achtung(sp, s); a != "" {
		c["achtung"] = a
	}
	return c
}

// withText puts a printer's own words over worte's (owner 2026-11-14:
// „Bitte in der App und auf der Webseite gleich“): its state sensor,
// „druckt · Schwarz 12 %“, „schläft“, „nicht erreichbar“ (internal/drucker),
// and its own achtung, none while it sleeps.
func withText(c map[string]any, states []ha.State, reg ha.Registry, sp texte.Sprache, now time.Time) {
	id, _ := c["entity_id"].(string)
	if g, ok := hausgeraet.Of(states, reg, id, now); ok && g.Status.EntityID == id {
		mitHausgeraet(c, g, sp)
	}
	if p, ok := drucker.Of(states, reg, id); ok && p.Status.EntityID == id {
		c["text"], c["wort"] = p.Text(sp, now), p.Word(sp, now)
		delete(c, "achtung")
		if a := p.Achtung(now); a != "" { // the printer's own: unreachable, paper, ink
			c["achtung"] = a
		}
	}
}

// mitHausgeraet makes an oven's operation state the oven's card (owner
// 2027-01-02): its name and words, and "hausgeraet" {"bild","stand",
// "prozent"?} for the app's picture, colour and bar.
func mitHausgeraet(c map[string]any, g hausgeraet.Geraet, sp texte.Sprache) {
	c["name"], c["text"], c["wort"] = g.Name, g.Worte(sp), g.Wort(sp)
	mehr := map[string]any{"bild": g.Art, "stand": g.Stand()}
	if p, ok := g.Prozent(); ok {
		mehr["prozent"] = p
	}
	c["hausgeraet"] = mehr
	delete(c, "achtung")
	if a := g.Achtung(sp); a != "" {
		c["achtung"] = a
	}
}

// uhr is the time now, by h.now when the tests set one.
func (h *homeAPI) uhr() time.Time {
	if h.now != nil {
		return h.now()
	}
	return time.Now()
}

// GET /napi/portal/state?entity_id= → {ok, card}
func (h *homeAPI) state(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("entity_id")
	if !ha.EntityRE.MatchString(id) {
		refuse(w, http.StatusBadRequest, "invalid entity_id")
		return
	}
	s, err := h.ha.State(r.Context(), id)
	switch {
	case errors.Is(err, ha.ErrNotFound):
		refuse(w, http.StatusNotFound, "unknown_entity")
		return
	case err != nil:
		refuse(w, http.StatusBadGateway, "ha_unavailable")
		return
	}
	reg, ok := h.ha.CachedRegistry(r.Context())
	c := card(s)
	if strings.HasPrefix(id, "vacuum.") { // its battery and this run's area are its device's
		if states, err := h.ha.States(r.Context()); err == nil {
			mitSauger(c, states, reg, h.uhr())
		}
	}
	c = worte(c, s, texte.Von(r), reg.TempUnit)
	if c == nil {
		refuse(w, http.StatusNotFound, "no_card")
		return
	}
	if ok && (reg.Platforms[id] == "ipp" || reg.Platforms[id] == hausgeraet.Dienst) { // its words need its device's other sensors
		if states, err := h.ha.States(r.Context()); err == nil {
			withText(c, states, reg, texte.Von(r), h.uhr())
		}
	}
	answer(w, http.StatusOK, map[string]any{"ok": true, "card": c})
}

// GET /napi/portal/favorites → {ok, favorites:[card]}: the things the
// device's person pinned with ☆ (haus#35), in their order, as the app's
// start screen shows them first. A pinned thing HA no longer has, or one
// Homes draws no card for, is left out; a person with none, or no store, is
// an empty list. A store that does not read is a 500, never "none".
func (h *homeAPI) favorites(w http.ResponseWriter, r *http.Request) {
	person := personOf(r, h.whoami)
	out := []map[string]any{}
	if h.favs == nil || person == "" {
		answer(w, http.StatusOK, map[string]any{"ok": true, "favorites": out})
		return
	}
	ids, err := h.favs.For(person)
	if err != nil {
		protokoll.Printf("homes: favorites of %s: %v", person, err)
		refuse(w, http.StatusInternalServerError, "favorites_unreadable")
		return
	}
	if len(ids) == 0 {
		answer(w, http.StatusOK, map[string]any{"ok": true, "favorites": out})
		return
	}
	states, err := h.ha.States(r.Context())
	if err != nil {
		refuse(w, http.StatusBadGateway, "ha_unavailable")
		return
	}
	byID := make(map[string]ha.State, len(states))
	for _, s := range states {
		byID[s.EntityID] = s
	}
	reg, _ := h.ha.CachedRegistry(r.Context())
	for _, id := range ids {
		s, ok := byID[id]
		if !ok {
			continue
		}
		c := card(s)
		mitSauger(c, states, reg, h.uhr())
		if c := worte(c, s, texte.Von(r), reg.TempUnit); c != nil {
			withText(c, states, reg, texte.Von(r), h.uhr())
			out = append(out, c)
		}
	}
	answer(w, http.StatusOK, map[string]any{"ok": true, "favorites": out})
}

// GET /napi/portal/active → {ok, active:[card + room]}: the actuators that
// are on or open, ordered by room and name.
func (h *homeAPI) active(w http.ResponseWriter, r *http.Request) {
	states, err := h.ha.States(r.Context())
	if err != nil {
		refuse(w, http.StatusBadGateway, "ha_unavailable")
		return
	}
	// rooms only label, they never break a list: the last good map, empty at first
	actx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	reg, _ := h.ha.CachedRegistry(actx)
	rooms := reg.Rooms
	cancel()
	out := []map[string]any{}
	for _, s := range states {
		domain, _, _ := strings.Cut(s.EntityID, ".")
		if !actuatorDomains[domain] {
			continue
		}
		if st := strings.ToLower(s.State); st != "on" && st != "open" {
			continue
		}
		c := worte(card(s), s, texte.Von(r), reg.TempUnit)
		if c == nil {
			continue
		}
		c["room"] = rooms[s.EntityID]
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := strings.ToLower(out[i]["room"].(string)), strings.ToLower(out[j]["room"].(string))
		if ri != rj {
			return ri < rj
		}
		return strings.ToLower(out[i]["name"].(string)) < strings.ToLower(out[j]["name"].(string))
	})
	answer(w, http.StatusOK, map[string]any{"ok": true, "active": out})
}
