package pages

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/modul"
)

// Ein Sprachgerät und ein Display: Der Raum koppelt sie. Danach gibt es dort
// eine Liste Timer, egal wer sie stellt, und nur das Sprachgerät klingelt.
func TestStimmeUndDisplayTeilenDieTimer(t *testing.T) {
	const liste, box = "timer_list.voice_1", "media_player.voice_1"
	fake, cfg, _ := gastHaus(t)
	now := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	cfg.Now, cfg.Loc = func() time.Time { return now }, time.UTC
	fake.Set(liste, "0", map[string]any{"friendly_name": "Hersteller Voice 1 Timer"})
	fake.SetRegistries([]map[string]any{{"area_id": "kueche", "name": "Küche"}, {"area_id": "wohn", "name": "Wohnzimmer"}},
		[]map[string]any{{"id": "voice", "name": "Hersteller Voice 1", "area_id": "wohn"}, {"id": "ma", "name": "Hersteller Voice 1"}, {"id": "lampe", "name": "Lampe", "area_id": "wohn"}},
		[]map[string]any{{"entity_id": liste, "device_id": "voice", "platform": "esphome"}, {"entity_id": box, "device_id": "ma", "area_id": "wohn", "name": "Flora", "platform": "music_assistant"},
			{"entity_id": "light.lampe", "device_id": "lampe"}})
	cfg.HA = &ha.Client{URL: fake.URL, Token: "ha-token"}
	var err error
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	cfg.Anzeigen.Now = cfg.Now
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"anna"}, true }}}
	code, _, _ := cfg.Anzeigen.Anbieten("anna")
	a, key, err := cfg.Anzeigen.Einloesen(code)
	if err != nil {
		t.Fatal(err)
	}
	ip := imWLAN
	admin := func(body string) (out azListe, code int) {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/napi/anzeigen", strings.NewReader(body))
		r.Header.Set("X-Forwarded-For", ip)
		AnzeigenApp(cfg)(rec, r.WithContext(daheim.NachAdresse(r)), "anna")
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out, rec.Code
	}
	tuer := Anzeige(cfg)
	ruf := func(body string) (out azAntwort) {
		t.Helper()
		r := httptest.NewRequest("GET", AnzeigePfad, nil)
		if body != "" {
			r = httptest.NewRequest("POST", AnzeigePfad, strings.NewReader(body))
		}
		r.Header.Set("X-Forwarded-For", imWLAN)
		r.Header.Set("Authorization", "Bearer "+key)
		rec := httptest.NewRecorder()
		if tuer(rec, r); rec.Code != 200 {
			t.Fatalf("%s: %d %s", body, rec.Code, rec.Body)
		}
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out
	}

	if _, code := admin(`{"tun":"stimme","id":"` + a.ID + `","name":"` + liste + `"}`); code != 410 {
		t.Errorf("a display without a room has nothing to pair in: %d", code)
	}
	admin(`{"tun":"raum","id":"` + a.ID + `","name":"Küche"}`)
	ruf(`{"tun":"timer","name":"Vorher","sekunden":600}`)
	if len(cfg.Anzeigen.Timer("Küche")) != 1 {
		t.Fatal("without a voice device the display keeps its timers itself")
	}
	ip = vonFern
	if _, code := admin(`{"tun":"stimme","id":"` + a.ID + `","name":"` + liste + `"}`); code != 403 {
		t.Errorf("moving a device from outside: %d", code)
	}
	ip = imWLAN
	l, code2 := admin(`{"tun":"stimme","id":"` + a.ID + `","name":"` + liste + `"}`)
	if code2 != 200 || len(l.Stimmen) != 1 || l.Stimmen[0] != (azStimme{liste, "Flora", "Küche"}) {
		t.Fatalf("%d %+v", code2, l.Stimmen)
	}
	reg, _ := cfg.HA.CachedRegistry(t.Context())
	if reg.Rooms[box] != "Küche" || reg.Rooms["light.lampe"] != "Wohnzimmer" {
		t.Errorf("its speaker comes along and nothing else: %v", reg.Rooms)
	}

	out := ruf(`{"tun":"timer","name":"Nudeln","sekunden":480}`)
	if len(out.Timer) != 2 || out.Timer[0].Name != "Nudeln" || !out.Timer[0].Stimme || out.Timer[0].Rest != 480_000 || out.Timer[1].Stimme {
		t.Fatalf("%+v", out.Timer)
	}
	nudeln, vorher := out.Timer[0].ID, out.Timer[1].ID
	if len(cfg.Anzeigen.Timer("Küche")) != 1 {
		t.Error("the timer is kept twice")
	}
	if out = ruf(`{"tun":"weg","id":"` + vorher + `"}`); len(out.Timer) != 1 {
		t.Errorf("the display's own from before: %+v", out.Timer)
	}
	if out = ruf(`{"tun":"mehr","id":"` + nudeln + `","sekunden":60}`); out.Timer[0].Rest != 540_000 {
		t.Errorf("%+v", out.Timer)
	}
	if out = ruf(`{"tun":"pause","id":"` + nudeln + `"}`); !out.Timer[0].Steht {
		t.Errorf("%+v", out.Timer)
	}
	ruf(`{"tun":"weiter","id":"` + nudeln + `"}`)
	fake.TimerKlingelt(liste, "Nudeln", now.Add(-time.Minute))
	if out = ruf(""); len(out.Timer) != 1 || out.Timer[0].Rest != -60_000 {
		t.Fatalf("one that rang: %+v", out.Timer)
	}
	if out = ruf(`{"tun":"mehr","id":"` + nudeln + `","sekunden":60}`); len(out.Timer) != 1 || out.Timer[0].Rest != 60_000 || out.Timer[0].Name != "Nudeln" {
		t.Errorf("a minute more after it rang: %+v", out.Timer)
	}
	if out = ruf(`{"tun":"weg","id":"` + out.Timer[0].ID + `"}`); out.Timer == nil || len(out.Timer) != 0 {
		t.Errorf("%+v", out.Timer)
	}
	// „Weg“ ends the ringing as well, where the device lets it be ended; an older one is not said to be silent
	const schalter = "switch.voice_1_timer_ringing"
	for _, x := range []struct {
		da, rang bool
		will     error
	}{{false, false, nil}, {false, true, errKlingelt}, {true, true, nil}, {true, false, nil}} {
		ents := []map[string]any{{"entity_id": liste, "device_id": "voice", "platform": "esphome", "area_id": "kueche"}, {"entity_id": "switch.anderes_timer_ringing", "device_id": "lampe"}}
		if x.da {
			ents = append(ents, map[string]any{"entity_id": schalter, "device_id": "voice", "platform": "esphome"})
		}
		fake.SetRegistries([]map[string]any{{"area_id": "kueche", "name": "Küche"}}, []map[string]any{{"id": "voice", "name": "Hersteller Voice 1"}, {"id": "lampe", "name": "Lampe"}}, ents)
		cfg.HA = &ha.Client{URL: fake.URL, Token: "ha-token"}
		ctx, hier := daheim.Erlaubt(t.Context()), a
		hier.Raum = "Küche"
		if err := timerTat(ctx, cfg, hier, azFrage{Tun: "timer", Name: "Tee"}, time.Minute); err != nil {
			t.Fatal(err)
		}
		if x.rang {
			fake.TimerKlingelt(liste, "Tee", now.Add(-time.Minute))
		}
		ts, _ := stimmeTimer(ctx, cfg.HA, liste, now)
		vorher := len(fake.Calls())
		if err := timerTat(ctx, cfg, hier, azFrage{Tun: "weg", ID: ts[0].ID}, 0); !errors.Is(err, x.will) {
			t.Errorf("%+v: %v", x, err)
		}
		if ts, _ := stimmeTimer(ctx, cfg.HA, liste, now); len(ts) != 0 {
			t.Errorf("%+v: still there: %+v", x, ts)
		}
		var aus []any
		for _, c := range fake.Calls()[vorher:] {
			if c.Domain == "switch" {
				aus = append(aus, c.Service, c.Data["entity_id"])
			}
		}
		if still := x.da && x.rang; still != (len(aus) == 2 && aus[0] == "turn_off" && aus[1] == schalter) || !still && len(aus) != 0 {
			t.Errorf("%+v: %v", x, aus)
		}
	}
	fake.Set(liste, "unavailable", nil)
	ruf(`{"tun":"timer","sekunden":60}`)
	if len(cfg.Anzeigen.Timer("Küche")) != 1 {
		t.Error("a voice device that is off keeps no timers")
	}
}

// „Stelle den Timer auf 5 Minuten“ ist kein Timer, der „den“ heißt.
func TestTimerName(t *testing.T) {
	for gesagt, will := range map[string]string{"den": "", " Einen": "", "Nudeln": "Nudeln", "Den Haag": "Den Haag", "": ""} {
		if got := timerName(gesagt); got != will {
			t.Errorf("%q: %q", gesagt, got)
		}
	}
}
