package napi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

// The alignment of 2026-12-06: a card carries its state in the family's
// words (internal/zustand, the pages' table), in the phone's language —
// text, the line, and wort, the state alone — so the app says what Homes'
// pages say.
func TestCardWordsInThePhonesLanguage(t *testing.T) {
	fake, h := house(t)
	fake.Set("lock.haustuer", "locked", map[string]any{"friendly_name": "Haustür"})
	fake.Set("cover.wohnzimmer", "open", map[string]any{"friendly_name": "Rollladen", "current_position": 40.0})
	for _, c := range []struct{ id, lang, text, wort string }{
		{"lock.haustuer", "de-DE,de;q=0.9", "abgeschlossen", "abgeschlossen"},
		{"lock.haustuer", "en-GB", "locked", "locked"},
		{"cover.wohnzimmer", "", "offen · 40 %", "offen"},
		{"cover.wohnzimmer", "fr", "ouvert · 40 %", "ouvert"},
	} {
		req := httptest.NewRequest("GET", "/napi/portal/state?entity_id="+c.id, nil)
		req.Header.Set("Authorization", "Bearer dev1")
		req.Header.Set("Accept-Language", c.lang)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var out struct{ Card map[string]any }
		json.Unmarshal(rec.Body.Bytes(), &out)
		if out.Card["text"] != c.text || out.Card["wort"] != c.wort {
			t.Errorf("%s in %q: %s", c.id, c.lang, rec.Body)
		}
	}
}

// The stream's card_state says each phone's words: one card, a frame per
// language.
func TestLiveCardInEachListenersLanguage(t *testing.T) {
	l := newLive(nil, time.Minute, time.Second)
	de := &listener{device: "de", sp: "de", ch: make(chan []byte, 4), kick: make(chan struct{})}
	en := &listener{device: "en", sp: "en", ch: make(chan []byte, 4), kick: make(chan struct{})}
	l.mu.Lock()
	for _, me := range []*listener{de, en} {
		l.watches[me.device] = watchSet{ids: map[string]bool{"lock.haustuer": true}, until: time.Now().Add(time.Hour)}
		l.subs[me] = true
	}
	l.cardOf(ha.State{EntityID: "lock.haustuer", State: "unlocked", Attributes: map[string]any{"friendly_name": "Haustür"}})
	l.mu.Unlock()
	for me, want := range map[*listener]string{de: `"text":"aufgeschlossen"`, en: `"text":"unlocked"`} {
		select {
		case f := <-me.ch:
			if !strings.Contains(string(f), want) {
				t.Errorf("%s: %s", me.device, f)
			}
		default:
			t.Errorf("%s got no frame", me.device)
		}
	}
}
