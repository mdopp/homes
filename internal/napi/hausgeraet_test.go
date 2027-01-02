package napi

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

const ofenID = "sensor.ofen_betriebszustand"

// ofen is an oven at 180 °C with a quarter of an hour to go.
func ofen(fake *hafake.HA) {
	eine := func(id, key string) map[string]any {
		return map[string]any{"entity_id": id, "device_id": "dev-ofen", "platform": "homeconnect_ws", "translation_key": key}
	}
	fake.SetRegistries([]map[string]any{{"area_id": "k", "name": "Küche"}}, []map[string]any{{"id": "dev-ofen", "area_id": "k", "name": "Marke Oven"}}, []map[string]any{
		eine(ofenID, "sensor_operation_state"), eine("sensor.ofen_rest", "sensor_remaining_program_time"), eine("sensor.ofen_fortschritt", "sensor_program_progress"),
		eine("sensor.ofen_temperatur", "sensor_oven_current_temperature"), eine("number.ofen_soll", "number_oven_setpoint_temperature"), eine("switch.ofen_kindersicherung", "switch_child_lock")})
	fake.Set(ofenID, "run", map[string]any{"friendly_name": "Marke Oven Betriebszustand", "device_class": "enum"})
	fake.Set("sensor.ofen_rest", "0.25", map[string]any{"friendly_name": "Marke Oven Rest", "unit_of_measurement": "h", "device_class": "duration"})
	fake.Set("sensor.ofen_fortschritt", "70", map[string]any{"friendly_name": "Marke Oven Fortschritt", "unit_of_measurement": "%"})
	fake.Set("sensor.ofen_temperatur", "179", map[string]any{"friendly_name": "Marke Oven Temperatur", "unit_of_measurement": "°C"})
	fake.Set("number.ofen_soll", "180", map[string]any{"friendly_name": "Marke Oven Soll"})
	fake.Set("switch.ofen_kindersicherung", "off", map[string]any{"friendly_name": "Marke Oven Kindersicherung"})
}

// The oven is one card (owner 2027-01-02), the same words in the list, on the start screen and for its widget; its sheet offers nothing to start or set.
func TestTheOvenIsACard(t *testing.T) {
	fake, h := houseWith(t, func(c *Config) {
		c.Favorites = favoriten.Open(t.TempDir())
		c.Whoami = func(string) (string, bool) { return "anna", true }
		c.Raeume = func([]ha.State, ha.Registry) ([]Raum, []string) {
			return []Raum{{Name: "Küche", Dinge: []string{ofenID}}}, nil
		}
		c.Now = func() time.Time { return time.UnixMilli(1791972000123) } // the fake's clock
	})
	ofen(fake)
	if code, b := raw(t, h, "POST", "/napi/geraete", "dev1", `{"tun":"stern","entity_id":"`+ofenID+`","an":true}`); code != 200 {
		t.Fatalf("star: %d %s", code, b)
	}
	for _, pfad := range []string{"/napi/geraete", "/napi/portal/favorites", "/napi/portal/state?entity_id=" + ofenID, "/napi/geraet?entity_id=" + ofenID} {
		code, b := raw(t, h, "GET", pfad, "dev1", "")
		for _, w := range []string{`"name":"Backofen"`, `"text":"noch 15 Min. · 180 °C"`, `"hausgeraet":{"bild":"backofen","prozent":70,"stand":"laeuft"}`} {
			if code != 200 || !strings.Contains(string(b), w) {
				t.Errorf("%s: %d, want %s in %s", pfad, code, w, b)
			}
		}
		if strings.Contains(string(b), "einstellungen\"") || strings.Contains(string(b), "achtung") {
			t.Errorf("%s: %s", pfad, b)
		}
	}
	if _, b := raw(t, h, "GET", "/napi/geraet?entity_id="+ofenID, "dev1", ""); !strings.Contains(string(b), `{"text":"180 °C","titel":"Eingestellt"}`) || !strings.Contains(string(b), `"titel":"Fertig um"`) {
		t.Errorf("sheet: %s", b)
	}
}

// What is left comes by another sensor: the oven's card goes out again.
func TestLiveOven(t *testing.T) {
	fake := hafake.New("ha-token")
	ofen(fake)
	hc := &ha.Client{URL: fake.URL, Token: "ha-token"}
	if _, ok := hc.CachedRegistry(context.Background()); !ok {
		t.Fatal("registry")
	}
	states, _ := hc.States(context.Background())
	fake.Close()
	l := newLive(hc, 0, time.Millisecond)
	me := &listener{device: "en", sp: "en", ch: make(chan []byte, 8), kick: make(chan struct{})}
	l.watches["en"] = watchSet{ids: map[string]bool{ofenID: true}, until: time.Now().Add(time.Hour)}
	l.subs[me] = true
	l.mu.Lock()
	for _, s := range states {
		l.cardOf(s)
	}
	for len(me.ch) > 0 {
		<-me.ch
	}
	l.mu.Unlock()
	time.Sleep(5 * time.Millisecond)
	for _, s := range states {
		if s.EntityID == "sensor.ofen_rest" {
			s.State, s.LastUpdated = "0.1", time.Now().Format(time.RFC3339Nano)
			l.mu.Lock()
			l.cardOf(s)
			l.mu.Unlock()
		}
	}
	zuletzt := ""
	for bis := time.After(time.Second); !strings.Contains(zuletzt, `6 min left · 180 °C`); {
		select {
		case f := <-me.ch:
			zuletzt = string(f)
		case <-bis:
			t.Fatalf("last: %s", zuletzt)
		}
	}
}
