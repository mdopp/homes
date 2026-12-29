package hafake

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"time"
)

// A voice device's timers as Home Assistant 2026.12 keeps them (timer_list,
// in_memory.py): what ended stays in the list until it is removed.
type timer struct {
	id, name, status string
	rest             float64
	ende             time.Time
}

// TimerKlingelt ends the timer called name of the list id at am.
func (h *HA) TimerKlingelt(id, name string, am time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, t := range h.timer[id] {
		if t.name == name {
			t.status, t.rest, t.ende = "finished", 0, am
		}
	}
}

// timerDienst does timer_list's services. h.mu is held.
func (h *HA) timerDienst(w http.ResponseWriter, dienst string, data map[string]any) {
	id, _ := data["entity_id"].(string)
	if _, ok := h.states[id]; !ok {
		http.Error(w, "no such list", http.StatusBadRequest)
		return
	}
	if h.timer == nil {
		h.timer = map[string][]*timer{}
	}
	dauer, _ := data["duration"].(float64)
	switch dienst {
	case "get_timers":
		ts := []any{}
		for _, t := range h.timer[id] {
			m := map[string]any{"timer_id": t.id, "name": nil, "status": t.status, "remaining": t.rest, "ended_at": nil}
			if t.name != "" {
				m["name"] = t.name
			}
			if !t.ende.IsZero() {
				m["ended_at"] = t.ende.Format(time.RFC3339Nano)
			}
			ts = append(ts, m)
		}
		json.NewEncoder(w).Encode(map[string]any{"changed_states": []any{}, "service_response": map[string]any{id: map[string]any{"timers": ts}}})
		return
	case "create_timer":
		name, _ := data["name"].(string)
		h.timerNr++
		h.timer[id] = append(h.timer[id], &timer{id: "01T" + strconv.Itoa(h.timerNr), name: name, status: "active", rest: dauer})
	default:
		i := slices.IndexFunc(h.timer[id], func(t *timer) bool { return t.id == data["timer_id"] })
		if i < 0 {
			http.Error(w, "timer_not_found", http.StatusBadRequest)
			return
		}
		t := h.timer[id][i]
		lebt := t.status == "active" || t.status == "paused"
		switch {
		case dienst == "remove_timer":
			h.timer[id] = slices.Delete(h.timer[id], i, i+1)
		case !lebt: // an ended one answers nothing and changes nothing
		case dienst == "pause_timer":
			t.status = "paused"
		case dienst == "unpause_timer":
			t.status = "active"
		case dienst == "add_time":
			t.rest += dauer
		case dienst == "cancel_timer":
			t.status = "cancelled"
		}
	}
	w.Write([]byte("[]"))
}
