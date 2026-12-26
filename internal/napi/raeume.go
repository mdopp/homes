package napi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// Raum is one room of the page Geräte: its things' entity ids in its order.
type Raum struct {
	Name  string
	Dinge []string
}

// Aufteilung is the page Geräte's own rule (pages.RaeumeApp): which things
// stand in which room, and the lamps „Alle aus“ turns off.
type Aufteilung func(states []ha.State, reg ha.Registry) (raeume []Raum, lichter []string)

// raeume is GET /napi/geraete (owner 2026-12-26: „Alles auf dem Handy“):
//
//	{"ok":true,"lichter":3,"raeume":[{"room":"Küche","cards":[card + "stern"]}]}
//
// the cards as the favourites' ones; stern: pinned to the person's start.
// The rooms not known yet, or HA silent: 502, the app keeps what it shows.
func (h *homeAPI) raeume(w http.ResponseWriter, r *http.Request) {
	if h.teilen == nil {
		http.NotFound(w, r)
		return
	}
	states, err := h.ha.States(r.Context())
	reg, ok := h.ha.CachedRegistry(r.Context())
	if err != nil || !ok {
		refuse(w, http.StatusBadGateway, "ha_unavailable")
		return
	}
	stern := map[string]bool{}
	if person := personOf(r, h.whoami); h.favs != nil && person != "" {
		ids, err := h.favs.For(person)
		if err != nil {
			protokoll.Printf("homes: favorites of %s: %v", person, err)
			refuse(w, http.StatusInternalServerError, "favorites_unreadable")
			return
		}
		for _, id := range ids {
			stern[id] = true
		}
	}
	byID := make(map[string]ha.State, len(states))
	for _, s := range states {
		byID[s.EntityID] = s
	}
	raeume, lichter := h.teilen(states, reg)
	sp, now, out := texte.Von(r), h.uhr(), []map[string]any{}
	for _, raum := range raeume {
		karten := []map[string]any{}
		for _, id := range raum.Dinge {
			c := card(byID[id])
			mitSauger(c, states, reg, now)
			if c = worte(c, byID[id], sp, reg.TempUnit); c != nil {
				withText(c, states, reg, sp, now)
				c["stern"] = stern[id]
				karten = append(karten, c)
			}
		}
		if len(karten) > 0 {
			out = append(out, map[string]any{"room": raum.Name, "cards": karten})
		}
	}
	answer(w, http.StatusOK, map[string]any{"ok": true, "lichter": len(lichter), "raeume": out})
}

// raeumeTun is POST /napi/geraete: {"tun":"licht_aus"} turns off every lamp
// that is on; {"tun":"stern","entity_id":…,"an":true} pins a thing to the
// person's start, or takes it off. {"ok":true}, or {"ok":false,"error":…}.
func (h *homeAPI) raeumeTun(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Tun      string `json:"tun"`
		EntityID string `json:"entity_id"`
		An       bool   `json:"an"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&body); err != nil {
		refuse(w, http.StatusBadRequest, "bad_json")
		return
	}
	person := personOf(r, h.whoami)
	switch {
	case body.Tun == "licht_aus" && h.teilen != nil:
		h.lichterAus(w, r, person)
	case body.Tun == "stern" && h.favs != nil && person != "" && ha.EntityRE.MatchString(body.EntityID):
		err := h.favs.Set(person, body.EntityID, body.An)
		switch {
		case err == nil:
			answer(w, http.StatusOK, map[string]any{"ok": true})
		case errors.Is(err, favoriten.ErrFull):
			refuse(w, http.StatusConflict, "favorites_full")
		default:
			protokoll.Printf("homes: pinning for %s: %v", person, err)
			refuse(w, http.StatusInternalServerError, "favorites_unreadable")
		}
	default:
		refuse(w, http.StatusBadRequest, "unknown")
	}
}

// lichterAus turns off each lamp the page counts as on; the first that
// fails ends it, and the answer says so.
func (h *homeAPI) lichterAus(w http.ResponseWriter, r *http.Request, person string) {
	states, err := h.ha.States(r.Context())
	if err == nil {
		reg, _ := h.ha.CachedRegistry(r.Context())
		_, lichter := h.teilen(states, reg)
		for _, id := range lichter {
			var said string
			if said, err = schalter.Do(r.Context(), h.ha, id, "light.turn_off", nil, false); err != nil {
				break
			}
			h.witness.Saw(person, "light.turn_off", id, said)
		}
	}
	if err != nil {
		protokoll.Printf("homes: all lights off: %v", err)
		refuse(w, http.StatusBadGateway, "ha_unavailable")
		return
	}
	answer(w, http.StatusOK, map[string]any{"ok": true})
}
