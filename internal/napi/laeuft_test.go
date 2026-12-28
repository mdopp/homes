package napi

import (
	"slices"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

// Anna lays songs on; Ben sees them on his phone with her name, adds one,
// pauses, takes it to another room (owner 2026-12-28).
func TestLaeuftImHaus(t *testing.T) {
	s := hoerenHaus(t)
	const alles = 1 | 2 | 4 | 512 | 4096
	s.ha.ApplyCalls(true)
	s.ha.Set("media_player.kueche", "idle", map[string]any{"friendly_name": "Küche", "supported_features": alles, "app_id": "music_assistant"})
	s.ha.Set("media_player.bad", "idle", map[string]any{"friendly_name": "Bad", "supported_features": alles, "app_id": "music_assistant"})
	s.ha.SetRegistries(nil, nil, []map[string]any{{"entity_id": "media_player.kueche", "platform": "music_assistant"}, {"entity_id": "media_player.bad", "platform": "music_assistant"}})
	if out := s.will(200, "GET", "/napi/hoeren/laeuft", "dev2", ""); len(out["raeume"].([]any)) != 0 {
		t.Fatalf("a quiet house: %v", out)
	}
	s.will(403, "GET", "/napi/hoeren/laeuft", "dev3", "")
	s.will(200, "POST", "/napi/hoeren/lautsprecher", "dev1", `{"entity_id":"media_player.kueche","url":"`+s.feed+`/f.mp3","sekunden":0,"titel":"Folge 1"}`)
	r := s.will(200, "GET", "/napi/hoeren/laeuft", "dev2", "")["raeume"].([]any)[0].(map[string]any)
	if r["wer"] != "Anna" || r["titel"] != "Folge 1" || r["art"] != "folge" || r["spielt"] != true || r["umzug"] != true || r["liste"] != false {
		t.Errorf("%v", r)
	}
	s.will(400, "POST", "/napi/hoeren/laeuft", "dev2", `{"entity_id":"media_player.kueche","was":"tanzen"}`)
	s.will(400, "POST", "/napi/hoeren/laeuft/umziehen", "dev2", `{"entity_id":"media_player.kueche","nach":"Bad"}`)
	s.will(409, "POST", "/napi/hoeren/laeuft/umziehen", "dev2", `{"entity_id":"media_player.bad","nach":"media_player.kueche"}`)
	s.will(200, "GET", "/napi/hoeren/laeuft/liste?entity_id=media_player.kueche", "dev2", "")
	s.will(400, "POST", "/napi/hoeren/laeuft/liste", "dev2", `{"entity_id":"media_player.kueche","was":"dazu"}`)
	s.will(409, "POST", "/napi/hoeren/laeuft/liste", "dev2", `{"entity_id":"media_player.kueche","was":"weg","id":"x"}`)
	s.will(200, "POST", "/napi/hoeren/laeuft", "dev2", `{"entity_id":"media_player.kueche","was":"pause"}`)
}

// Another song on any speaker is one laeuft frame to the phones that asked;
// the place in it and the loudness are none.
func TestLaeuftFrame(t *testing.T) {
	l := newLive(nil, time.Minute, time.Minute)
	l.laeuft.alle = 40 * time.Millisecond
	a := &listener{device: "a", ch: make(chan []byte, 8), kick: make(chan struct{})}
	b := &listener{device: "b", ch: make(chan []byte, 8), kick: make(chan struct{})}
	l.mu.Lock()
	l.subs[a], l.subs[b], l.onKnown = true, true, true
	l.watches["a"] = watchSet{laeuft: true, until: time.Now().Add(time.Hour)}
	l.watches["b"] = watchSet{until: time.Now().Add(time.Hour)}
	l.mu.Unlock()
	var got []int
	for _, attrs := range []map[string]any{{"media_title": "A"}, {"media_title": "A", "media_position": 5.0, "volume_level": 0.4}, {"media_title": "B"}} {
		l.changed(ha.State{EntityID: "media_player.x", State: "playing", Attributes: attrs})
		time.Sleep(60 * time.Millisecond)
		got = append(got, len(a.ch))
	}
	if !slices.Equal(got, []int{1, 1, 2}) || string(<-a.ch) != "event: laeuft\ndata: {}\n\n" || len(b.ch) != 0 {
		t.Errorf("frames %v, the other phone %d", got, len(b.ch))
	}
}

func TestGross(t *testing.T) {
	for in, want := range map[string]string{"anna": "Anna", "änne": "Änne", "Ben": "Ben"} {
		if got := gross(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
