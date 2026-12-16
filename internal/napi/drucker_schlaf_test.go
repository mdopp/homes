package napi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// seitFake is when the fake's states changed (hafake.Set).
var seitFake = time.Date(2026, 10, 14, 10, 0, 0, 0, time.UTC)

// schlafHaus is anna's house, ago after the Epson and a lamp went
// unavailable, both pinned.
func schlafHaus(t *testing.T, ago time.Duration) http.Handler {
	t.Helper()
	store := favoriten.Open(t.TempDir())
	for _, id := range []string{"sensor.epson_wf_3540_series", "light.weg"} {
		store.Set("anna", id, true)
	}
	fake, h := houseWith(t, func(c *Config) {
		c.Favorites = store
		c.Whoami = func(string) (string, bool) { return "anna", true }
		c.Now = func() time.Time { return seitFake.Add(ago) }
	})
	epson(fake, "unavailable")
	fake.Set("light.weg", "unavailable", map[string]any{"friendly_name": "Weg-Lampe"})
	return h
}

// getIn is path for dev1 in the phone's language lang ("" none).
func getIn(t *testing.T, h http.Handler, path, lang string) []byte {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("Authorization", "Bearer dev1")
	if lang != "" {
		req.Header.Set("Accept-Language", lang)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Body.Bytes()
}

// favs are the favourites' cards by entity id.
func favs(t *testing.T, h http.Handler, lang string) map[string]map[string]any {
	t.Helper()
	var out struct {
		Favorites []map[string]any `json:"favorites"`
	}
	json.Unmarshal(getIn(t, h, "/napi/portal/favorites", lang), &out)
	m := map[string]map[string]any{}
	for _, c := range out.Favorites {
		m[c["entity_id"].(string)] = c
	}
	return m
}

// The owner (2026-12-16): a printer unavailable for less than a day
// „schläft“ in the app's card (text, wort; in the phone's language), with
// no achtung, and the permanent notification leaves it out; a lamp
// unavailable as briefly stays „nicht erreichbar“, with its line.
func TestNapiDruckerSchlaeft(t *testing.T) {
	h := schlafHaus(t, 8*time.Hour)
	c := favs(t, h, "")
	p := c["sensor.epson_wf_3540_series"]
	if p["text"] != "schläft" || p["wort"] != "schläft" || p["achtung"] != nil || p["state"] != "unavailable" {
		t.Errorf("printer %v", p)
	}
	if l := c["light.weg"]; l["achtung"] != "nicht erreichbar" || l["text"] != "nicht erreichbar" {
		t.Errorf("lamp %v", l)
	}
	for lang, want := range map[string]string{"en": "asleep", "es": "en reposo", "fr": "en veille"} {
		if got := favs(t, h, lang)["sensor.epson_wf_3540_series"]["text"]; got != want {
			t.Errorf("%s: %v, want %s", lang, got, want)
		}
	}
	var one struct{ Card map[string]any }
	json.Unmarshal(getIn(t, h, "/napi/portal/state?entity_id=sensor.epson_wf_3540_series", ""), &one)
	if one.Card["text"] != "schläft" || one.Card["achtung"] != nil {
		t.Errorf("state %v", one.Card)
	}
	var a jetztAntwort
	json.Unmarshal(getIn(t, h, "/napi/jetzt", ""), &a)
	if got := texteVon(a.Zeilen); strings.Contains(got, "EPSON") || !strings.Contains(got, "geraet=Weg-Lampe: nicht erreichbar") {
		t.Errorf("jetzt %s", got)
	}
}

// After a day it is as before: „nicht erreichbar“ with its achtung and its
// line in the notification.
func TestNapiDruckerNachEinemTag(t *testing.T) {
	h := schlafHaus(t, 24*time.Hour+time.Second)
	p := favs(t, h, "")["sensor.epson_wf_3540_series"]
	if p["text"] != "nicht erreichbar" || p["wort"] != "nicht erreichbar" || p["achtung"] != "nicht erreichbar" {
		t.Errorf("printer %v", p)
	}
	var a jetztAntwort
	json.Unmarshal(getIn(t, h, "/napi/jetzt", ""), &a)
	if got := texteVon(a.Zeilen); !strings.Contains(got, "geraet=EPSON WF-3540 Series: nicht erreichbar") {
		t.Errorf("jetzt %s", got)
	}
}

// The stream's card_state says the same, in each phone's language, and
// carries no achtung while the printer sleeps; a day on, it does.
func TestLiveDruckerSchlaeft(t *testing.T) {
	for _, c := range []struct {
		ago             time.Duration
		de, en, achtung string
	}{
		{time.Hour, `"text":"schläft"`, `"text":"asleep"`, ""},
		{25 * time.Hour, `"text":"nicht erreichbar"`, `"text":"not reachable"`, `"achtung":"nicht erreichbar"`},
	} {
		fake := hafake.New("ha-token")
		epson(fake, "unavailable")
		hc := &ha.Client{URL: fake.URL, Token: "ha-token"}
		if _, ok := hc.CachedRegistry(context.Background()); !ok {
			t.Fatal("registry")
		}
		states, _ := hc.States(context.Background())
		fake.Close()
		l := newLive(hc, 0, 0)
		de := &listener{device: "de", sp: "de", ch: make(chan []byte, 4), kick: make(chan struct{})}
		en := &listener{device: "en", sp: "en", ch: make(chan []byte, 4), kick: make(chan struct{})}
		l.mu.Lock()
		for _, me := range []*listener{de, en} {
			l.watches[me.device] = watchSet{ids: map[string]bool{"sensor.epson_wf_3540_series": true}, until: time.Now().Add(time.Hour)}
			l.subs[me] = true
		}
		var status ha.State
		for _, s := range states {
			if s.EntityID == "sensor.epson_wf_3540_series" {
				status = s
				status.LastChanged = time.Now().Add(-c.ago).Format(time.RFC3339Nano) // the stream's clock is the real one
			} else {
				l.card(s)
			}
		}
		l.cardOf(status)
		l.mu.Unlock()
		for me, want := range map[*listener]string{de: c.de, en: c.en} {
			select {
			case f := <-me.ch:
				if !strings.Contains(string(f), want) || c.achtung == "" && strings.Contains(string(f), "achtung") ||
					c.achtung != "" && me == de && !strings.Contains(string(f), c.achtung) {
					t.Errorf("%v %s: %s", c.ago, me.device, f)
				}
			default:
				t.Errorf("%v %s got no frame", c.ago, me.device)
			}
		}
	}
}
