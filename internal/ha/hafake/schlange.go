package hafake

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// schlange is a queue of Music Assistant's as its integration answers and
// changes it (Home Assistant 2026.12.3, music_assistant/media_player.py):
// the title at stelle plays; fest more after it are with the speaker already.
type schlange struct {
	stelle, fest int
	teile        []stueck
}

type stueck struct{ id, uri string }

// SetQueue gives Music Assistant's player a queue of uris, of which the one
// at stelle plays and the speaker holds fest more.
func (h *HA) SetQueue(player string, stelle, fest int, uris ...string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.queue(player).legen(h, "replace", uris)
	q := h.queue(player)
	q.stelle, q.fest = stelle, fest
}

// Queue are the uris of the player's queue from the one that plays on.
func (h *HA) Queue(player string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	q := h.queue(player)
	for _, s := range q.teile[min(q.stelle, len(q.teile)):] {
		out = append(out, s.uri)
	}
	return out
}

func (h *HA) queue(player string) *schlange {
	if h.schlangen == nil {
		h.schlangen = map[string]*schlange{}
	}
	if h.schlangen[player] == nil {
		h.schlangen[player] = &schlange{}
	}
	return h.schlangen[player]
}

func (q *schlange) legen(h *HA, wie string, uris []string) {
	neu := []stueck{}
	for _, u := range uris {
		h.teilNr++
		neu = append(neu, stueck{fmt.Sprintf("q%d", h.teilNr), u})
	}
	ab := min(q.stelle+q.fest+1, len(q.teile)) // behind what the speaker holds
	switch wie {
	case "replace":
		*q = schlange{teile: neu}
	case "add":
		q.teile = append(q.teile, neu...)
	case "next":
		q.teile = slices.Insert(q.teile, ab, neu...)
	case "replace_next":
		q.teile = append(q.teile[:ab:ab], neu...)
	}
}

// MANimmtNicht makes Music Assistant refuse to play what begins with uri ("": it takes all).
func (h *HA) MANimmtNicht(uri string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.maNicht = uri
}

// maDienst does Music Assistant's own services; false: it is none of them,
// or one the general way does too.
func (h *HA) maDienst(w http.ResponseWriter, r *http.Request, dienst string, data map[string]any) bool {
	id, _ := data["entity_id"].(string)
	switch dienst {
	case "get_queue":
		if _, ok := r.URL.Query()["return_response"]; !ok {
			http.Error(w, "service call requires responses", http.StatusBadRequest)
			return true
		}
		q := h.queue(id)
		sagen := func(i int) any {
			if i < 0 || i >= len(q.teile) {
				return nil
			}
			s := q.teile[i]
			name := s.uri[strings.LastIndex(s.uri, "/")+1:]
			return map[string]any{"queue_item_id": s.id, "name": "Band - " + name, "duration": 200, "media_item": map[string]any{
				"uri": s.uri, "name": "Lied " + name, "media_type": "track", "artists": []any{map[string]any{"name": "Band"}}}}
		}
		a := map[string]any{"queue_id": "ma-" + id, "items": len(q.teile), "current_index": q.stelle, "current_item": sagen(q.stelle), "next_item": sagen(q.stelle + 1)}
		if n, _ := data["limit"].(float64); n > 0 {
			ab, _ := data["offset"].(float64)
			teile := []any{}
			for i := int(ab); i < min(int(ab+n), len(q.teile)); i++ {
				teile = append(teile, sagen(i))
			}
			a["queue_items"] = teile
		}
		json.NewEncoder(w).Encode(map[string]any{"changed_states": []any{}, "service_response": map[string]any{id: a}})
		return true
	case "play_media":
		wie, _ := data["enqueue"].(string)
		var uris []string
		ids, _ := data["media_id"].([]any)
		for _, u := range ids {
			uris = append(uris, fmt.Sprint(u))
		}
		if h.maNicht != "" && slices.ContainsFunc(uris, func(u string) bool { return strings.HasPrefix(u, h.maNicht) }) {
			http.Error(w, "IsChapterFile", http.StatusInternalServerError)
			return true
		}
		h.queue(id).legen(h, wie, uris)
		if wie != "replace" { // what plays goes on
			w.Write([]byte("[]"))
			return true
		}
	case "transfer_queue":
		von, _ := data["source_player"].(string)
		h.schlangen[id], h.schlangen[von] = h.queue(von), &schlange{}
		if s, ok := h.states[von]; ok && h.apply {
			attrs, _ := s["attributes"].(map[string]any)
			h.set(id, "playing", attrs)
			h.set(von, "idle", map[string]any{})
		}
		w.Write([]byte("[]"))
		return true
	}
	return false
}
