package napi

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/warten"
)

const robert = "vacuum." + hafake.Deebot

// saugerHaus is houseWith plus the box's Deebot „Robert“ (its last run
// ended at job) and an automation that starts it, pinned by dev1's person.
func saugerHaus(t *testing.T, job time.Time) (*hafake.HA, func(path string) map[string]any) {
	t.Helper()
	favs := favoriten.Open(t.TempDir())
	if err := favs.Set("anna", robert, true); err != nil {
		t.Fatal(err)
	}
	fake, h := houseWith(t, func(c *Config) {
		c.Favorites = favs
		c.Whoami = func(b string) (string, bool) { return map[string]string{"dev1": "anna"}[b], b == "dev1" }
	})
	fake.ApplyCalls(true)
	fake.AddDeebot("", job)
	fake.AddAutomation("morgens", "Morgens saugen", map[string]any{"actions": []any{map[string]any{"action": "vacuum.start", "target": map[string]any{"entity_id": robert}}}})
	fake.Set("automation.morgens", "on", map[string]any{"id": "morgens", "friendly_name": "Morgens saugen", "last_triggered": "2026-12-14T08:00:00+00:00"})
	return fake, func(path string) map[string]any {
		t.Helper()
		code, body := raw(t, h, "GET", path, "dev1", "")
		var out map[string]any
		if code != 200 || json.Unmarshal([]byte(body), &out) != nil {
			t.Fatalf("%s: %d %s", path, code, body)
		}
		return out
	}
}

// GET /napi/geraet (owner 2026-12-15): the vacuum's card with its words
// and "sauger", its sheet's parts (care, the last job, the map's path, the
// web page's), the automations that use it with their switch's state.
func TestNapiGeraetSauger(t *testing.T) {
	job := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	_, get := saugerHaus(t, job)
	out := get("/napi/geraet?entity_id=" + robert)
	c := out["card"].(map[string]any)
	if c["domain"] != "vacuum" || c["name"] != "Robert" || c["text"] != "lädt · 46 %" || c["wort"] != "lädt" || c["page"] != "/raeume/"+robert {
		t.Errorf("card %v", c)
	}
	if k := c["sauger"].(map[string]any); k["tippen"] != "vacuum.start" || k["batterie"] != 46.0 || k["flaeche"] != 12.5 || k["flaeche_einheit"] != "m²" {
		t.Errorf("card's sauger %v", k)
	}
	s := out["sauger"].(map[string]any)
	pflege := s["pflege"].([]any)
	if len(pflege) != 4 || pflege[0].(map[string]any)["name"] != "Filter" || pflege[0].(map[string]any)["bald"] != true || pflege[1].(map[string]any)["bald"] != false {
		t.Errorf("care %v", pflege)
	}
	// each of the four with its type and its question for „Gewechselt“ (owner 2026-12-16)
	for i, typ := range []string{"heap", "brush", "sideBrush", "unitCare"} {
		if p := pflege[i].(map[string]any); p["typ"] != typ || !strings.HasSuffix(p["frage"].(string), " eingesetzt? Robert zählt dann wieder ab 100 %.") {
			t.Errorf("care part %d: %v", i, p)
		}
	}
	if f := pflege[0].(map[string]any)["frage"]; f != "Neuen Filter eingesetzt? Robert zählt dann wieder ab 100 %." {
		t.Errorf("the filter's question %v", f)
	}
	if s["karte"] != "/napi/geraet/karte?entity_id="+robert+"&v=2026-12-15T09%3A12%3A00%2B00%3A00" || s["karte_seite"] != "/raeume/"+robert+"#karte" || s["erreichbar"] != true ||
		s["flaeche_text"] != "12,5 m²" || s["dauer_text"] != "23 min" || s["mopp"] != "nicht angebracht" {
		t.Errorf("sheet %v", s)
	}
	if l := s["letzte"].(map[string]any); l["zeit_ms"] != float64(job.UnixMilli()) || l["wie"] != "fertig" {
		t.Errorf("last job %v", l)
	}
	as := out["automationen"].([]any)
	if len(as) != 1 || as[0].(map[string]any)["entity_id"] != "automation.morgens" || as[0].(map[string]any)["an"] != true ||
		as[0].(map[string]any)["zuletzt_ms"] != float64(time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC).UnixMilli()) {
		t.Errorf("automations %v", as)
	}
	if _, ok := out["automationen_fehlt"]; ok {
		t.Error("automations said missing")
	}
}

// A lamp's sheet: its card and its automations, no sauger; HA's search
// refused: the sentence, the list empty; a thing Homes draws no card for,
// one HA does not have: refused.
func TestNapiGeraetOthers(t *testing.T) {
	fake, get := saugerHaus(t, time.Now())
	fake.AddAutomation("kueche", "Küche aus", map[string]any{"conditions": []any{map[string]any{"entity_id": "light.kueche"}}})
	out := get("/napi/geraet?entity_id=light.kueche")
	if _, ok := out["sauger"]; ok || len(out["automationen"].([]any)) != 1 || out["card"].(map[string]any)["text"] != "an · 50 %" {
		t.Errorf("lamp %v", out)
	}
	fake.AssistAdmin(false)
	out = get("/napi/geraet?entity_id=light.kueche")
	if out["automationen_fehlt"] != "Welche Automationen dieses Gerät nutzen, sagt Home Assistant gerade nicht." || len(out["automationen"].([]any)) != 0 {
		t.Errorf("refused search %v", out)
	}
	fake.AssistAdmin(true)
	_, h := houseWith(t, nil)
	for path, want := range map[string]int{"/napi/geraet?entity_id=button.tuer": 400, "/napi/geraet?entity_id=light.nirgends": 404,
		"/napi/geraet?entity_id=automation.x": 400, "/napi/geraet": 400} {
		if code, _ := raw(t, h, "GET", path, "dev1", ""); code != want {
			t.Errorf("%s: %d, want %d", path, code, want)
		}
	}
	if code, _ := raw(t, h, "GET", "/napi/geraet?entity_id=light.kueche", "", ""); code != 401 {
		t.Errorf("no device: %d", code)
	}
}

// GET /napi/geraet/karte: the vacuum's map as HA serves it, nothing else.
func TestNapiGeraetKarte(t *testing.T) {
	fake, _ := saugerHaus(t, time.Now())
	c := &ha.Client{URL: fake.URL, Token: "ha-token"}
	hh := Handler(Config{Validate: StaticValidator([]string{"dev1"}), HA: c})
	req := httptest.NewRequest("GET", "/napi/geraet/karte?entity_id="+robert, nil)
	req.Header.Set("Authorization", "Bearer dev1")
	rec := httptest.NewRecorder()
	hh.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/svg+xml" || rec.Body.String() != string(hafake.DeebotKarte.Daten) ||
		!strings.Contains(rec.Header().Get("Content-Security-Policy"), "sandbox") || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("map %d %v", rec.Code, rec.Header())
	}
	// the sheet's versioned path is the same picture; a PNG goes out too, any other picture does not
	karte := "/napi/geraet/karte?entity_id=" + robert + "&v=2026-12-15T09%3A12%3A00%2B00%3A00"
	for typ, want := range map[string]int{"image/png": 200, "image/jpeg": 502, "image/gif": 502} {
		fake.SetBild("image."+hafake.Deebot+"_karte", hafake.Bild{Typ: typ, Daten: []byte("bild")})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", karte, nil)
		req.Header.Set("Authorization", "Bearer dev1")
		hh.ServeHTTP(rec, req)
		if rec.Code != want || (want == 200) != (rec.Body.String() == "bild") || (want == 200 && rec.Header().Get("Content-Type") != typ) {
			t.Errorf("%s: %d %v %q", typ, rec.Code, rec.Header(), rec.Body)
		}
	}
	if code, _ := raw(t, hh, "GET", karte, "", ""); code != 401 {
		t.Errorf("no device token: %d", code)
	}
	fake.SetBild("image.kamera", hafake.Bild{Typ: "image/jpeg", Daten: []byte("x")})
	for path, want := range map[string]int{"/napi/geraet/karte?entity_id=image.kamera": 400, "/napi/geraet/karte?entity_id=vacuum.keiner": 404,
		"/napi/geraet/karte?entity_id=light.kueche": 400} {
		if code, _ := raw(t, hh, "GET", path, "dev1", ""); code != want {
			t.Errorf("%s: %d, want %d", path, code, want)
		}
	}
}

// The vacuum's card elsewhere: Start's favourites and one card carry
// "sauger" and its words; /napi/ha/call starts it and switches an automation.
func TestNapiSaugerCardAndCall(t *testing.T) {
	fake, get := saugerHaus(t, time.Now())
	favs := get("/napi/portal/favorites")["favorites"].([]any)
	if len(favs) != 1 || favs[0].(map[string]any)["text"] != "lädt · 46 %" || favs[0].(map[string]any)["sauger"] == nil {
		t.Errorf("favourites %v", favs)
	}
	if c := get("/napi/portal/state?entity_id=" + robert)["card"].(map[string]any); c["text"] != "lädt · 46 %" || c["sauger"].(map[string]any)["tippen"] != "vacuum.start" {
		t.Errorf("state %v", c)
	}
	fake.Set(robert, "cleaning", map[string]any{"friendly_name": "Robert"})
	if c := get("/napi/portal/state?entity_id=" + robert)["card"].(map[string]any); c["text"] != "saugt · 12,5 m²" || c["sauger"].(map[string]any)["tippen"] != "vacuum.return_to_base" {
		t.Errorf("cleaning %v", c)
	}
	// the tile's buttons follow its state (owner 2026-12-16), and none out of reach
	for state, want := range map[string]string{"cleaning": "[vacuum.pause vacuum.return_to_base]", "returning": "[vacuum.pause]",
		"docked": "[vacuum.start vacuum.return_to_base]", "paused": "[vacuum.start vacuum.return_to_base]", "unavailable": "<nil>"} {
		fake.Set(robert, state, map[string]any{"friendly_name": "Robert"})
		if k := get("/napi/portal/state?entity_id=" + robert)["card"].(map[string]any)["sauger"].(map[string]any)["knoepfe"]; fmt.Sprint(k) != want {
			t.Errorf("%s: knoepfe %v, want %s", state, k, want)
		}
	}
	hh := Handler(Config{Validate: StaticValidator([]string{"dev1"}), HA: &ha.Client{URL: fake.URL, Token: "ha-token"}})
	for _, b := range []string{`{"entity_id":"` + robert + `","service":"vacuum.return_to_base"}`, `{"entity_id":"automation.morgens","service":"automation.turn_off"}`} {
		if code, body := raw(t, hh, "POST", "/napi/ha/call", "dev1", b); code != 200 {
			t.Errorf("%s: %d %s", b, code, body)
		}
	}
	if code, _ := raw(t, hh, "POST", "/napi/ha/call", "dev1", `{"entity_id":"`+robert+`","service":"vacuum.send_command"}`); code != 400 {
		t.Errorf("send_command: %d", code)
	}
}

// /napi/jetzt (owner 2026-12-15): „Robert steckt fest“ with das Wichtigste,
// for anyone (the household's, as the lamps); „Robert ist fertig“ for an
// hour after a run ended, with the house.
func TestJetztSauger(t *testing.T) {
	_, fake, jetzt := jetztHaus(t, nil)
	fake.AddDeebot("", time.Now().Add(-10*time.Minute))
	a := jetzt("dev1")
	if got := texteVon(a.Zeilen); got != "offen=Offen: Garagentor | an=Robert ist fertig | an=An: Küche" {
		t.Errorf("fertig: %s", got)
	}
	fake.Set(robert, "error", map[string]any{"friendly_name": "Robert"})
	a = jetzt("dev1")
	if got := texteVon(a.Zeilen); got != "geraet=Robert steckt fest | offen=Offen: Garagentor | an=An: Küche" || a.Zeilen[0].Seite != "/raeume/"+robert {
		t.Errorf("stuck: %s %+v", got, a.Zeilen)
	}
	fake.Set(robert, "docked", map[string]any{"friendly_name": "Robert"})
	fake.Set("event."+hafake.Deebot+"_letzter_auftrag", time.Now().Add(-2*time.Hour).UTC().Format(time.RFC3339), map[string]any{"event_type": "finished"})
	if got := texteVon(jetzt("dev1").Zeilen); strings.Contains(got, "Robert") {
		t.Errorf("two hours on: %s", got)
	}
}

// „Filter tauschen“ under Wartet auf dich: one count with the rest, for an
// admin (the owner, petra); anna, no admin, has none, as with all of it.
func TestWartetPflege(t *testing.T) {
	_, fake, h := brettHaus(t, func(c *Config) {
		c.Wartet = &warten.Quellen{Laib: c.Laib, Brett: c.Brett, HA: c.HA, HomesURL: "https://homes.example"}
	})
	fake.AddDeebot("", time.Now())
	for _, dev := range []string{"devM", "devP"} {
		_, body := raw(t, h, "GET", "/napi/wartet", dev, "")
		var st warten.Stand
		json.Unmarshal([]byte(body), &st)
		last := st.Eintraege[len(st.Eintraege)-1]
		if st.Anzahl != 4 || st.Zahl(warten.Pflege) != 1 || last.Titel != "Robert: Filter tauschen" || last.Link != "https://homes.example/raeume/"+robert ||
			!strings.HasPrefix(last.Warum, "Noch 12 % Lebensdauer.") || !strings.HasSuffix(st.Satz, "1 Teil zum Tauschen") {
			t.Errorf("%s: %s", dev, body)
		}
	}
	if _, body := raw(t, h, "GET", "/napi/wartet", "dev1", ""); body != `{"anzahl":0,"teile":[],"eintraege":[]}`+"\n" {
		t.Errorf("anna: %s", body)
	}
	// the filter put in new and back above 15 % (owner 2026-12-16): its entry goes
	fake.Set("sensor."+hafake.Deebot+"_lebensdauer_des_filters", "100", map[string]any{"unit_of_measurement": "%"})
	_, body := raw(t, h, "GET", "/napi/wartet", "devM", "")
	var st warten.Stand
	json.Unmarshal([]byte(body), &st)
	if st.Anzahl != 3 || st.Zahl(warten.Pflege) != 0 || strings.Contains(body, "Filter tauschen") {
		t.Errorf("after the change: %s", body)
	}
}

// The sheet's rooms (owner 2026-12-15): HA can clean single rooms with
// Robert; none mapped yet, then the mapped ones by name; and the app
// drives him and cleans one room through /napi/ha/call, exactly these.
func TestNapiSaugerRaeumeUndFahren(t *testing.T) {
	fake, get := saugerHaus(t, time.Now())
	fake.SetRegistries([]map[string]any{{"area_id": "kueche", "name": "Küche"}, {"area_id": "flur", "name": "Flur"}}, nil, nil)
	fake.AddDeebot("", time.Now())
	s := get("/napi/geraet?entity_id=" + robert)["sauger"].(map[string]any)
	if s["kann_raeume"] != true || s["hauskarte"] != "/hauskarte" || len(s["raeume"].([]any)) != 0 {
		t.Errorf("unmapped %v", s)
	}
	c := &ha.Client{URL: fake.URL, Token: "ha-token"}
	if err := c.SetzeRaumzuordnung(daheim.Erlaubt(t.Context()), robert, map[string][]string{"kueche": {"422199614_1"}, "flur": {"422199614_3"}}, nil); err != nil {
		t.Fatal(err)
	}
	s = get("/napi/geraet?entity_id=" + robert)["sauger"].(map[string]any)
	rs := s["raeume"].([]any)
	if len(rs) != 2 || rs[0].(map[string]any)["name"] != "Flur" || rs[1].(map[string]any)["area_id"] != "kueche" {
		t.Errorf("mapped %v", rs)
	}
	hh := Handler(Config{Validate: StaticValidator([]string{"dev1"}), HA: c})
	for b, want := range map[string]int{
		`{"entity_id":"` + robert + `","service":"vacuum.send_command","data":{"command":"move","params":{"act":"forward"}}}`:  200,
		`{"entity_id":"` + robert + `","service":"vacuum.send_command","data":{"command":"move","params":{"act":"stop"}}}`:     200,
		`{"entity_id":"` + robert + `","service":"vacuum.clean_area","data":{"cleaning_area_id":["kueche"]}}`:                  200,
		`{"entity_id":"` + robert + `","service":"vacuum.send_command","data":{"command":"spot_area","params":{"rooms":"1"}}}`: 400,
		`{"entity_id":"` + robert + `","service":"vacuum.clean_area","data":{"cleaning_area_id":"kueche"}}`:                    400,
		// a care part put in new (owner 2026-12-16): one of the four types, nothing else
		`{"entity_id":"` + robert + `","service":"vacuum.send_command","data":{"command":"resetLifeSpan","params":{"type":"heap"}}}`:     200,
		`{"entity_id":"` + robert + `","service":"vacuum.send_command","data":{"command":"resetLifeSpan","params":{"type":"unitCare"}}}`: 200,
		`{"entity_id":"` + robert + `","service":"vacuum.send_command","data":{"command":"resetLifeSpan","params":{"type":"dustBag"}}}`:  400,
		`{"entity_id":"` + robert + `","service":"vacuum.send_command","data":{"command":"resetLifeSpan","params":{}}}`:                  400,
	} {
		if code, body := raw(t, hh, "POST", "/napi/ha/call", "dev1", b); code != want {
			t.Errorf("%s: %d %s", b, code, body)
		}
	}
	fake.Set(robert, "docked", map[string]any{"friendly_name": "Robert", "supported_features": 13180.0})
	if s = get("/napi/geraet?entity_id=" + robert)["sauger"].(map[string]any); s["kann_raeume"] != false || len(s["raeume"].([]any)) != 0 {
		t.Errorf("without CLEAN_AREA %v", s)
	}
}

// The sheet's settings (owner 2026-12-16): Robert's own name on his card,
// his suction power with its options in words, then his device's
// settings, each with the service that sets it; the app sets them through
// /napi/ha/call with their one value, nothing wider.
func TestNapiEinstellungen(t *testing.T) {
	fake, get := saugerHaus(t, time.Now())
	g := get("/napi/geraet?entity_id=" + robert)
	if g["card"].(map[string]any)["name"] != "Robert" {
		t.Errorf("card name %v", g["card"].(map[string]any)["name"])
	}
	es := g["einstellungen"].([]any)
	first := es[0].(map[string]any)
	if first["art"] != "saugkraft" || first["name"] != "Saugkraft" || first["wert"] != "normal" || first["dienst"] != "vacuum.set_fan_speed" || first["erreichbar"] != true {
		t.Errorf("suction %v", first)
	}
	if o := first["optionen"].([]any)[3].(map[string]any); o["wert"] != "max+" || o["text"] != "Maximal" {
		t.Errorf("option %v", o)
	}
	var names []string
	for _, e := range es[1:] {
		m := e.(map[string]any)
		names = append(names, m["name"].(string)+" "+m["art"].(string)+" "+m["dienst"].(string))
		if m["art"] == "number" && (m["min"] != 1.0 || m["max"] != 4.0 || m["schritt"] != 1.0) {
			t.Errorf("number %v", m)
		}
	}
	want := "[Aktive Karte select select.select_option Reinigungsdurchgänge number number.set_value Teppich-Boost switch switch.turn_off Wasserdurchfluss select select.select_option]"
	if fmt.Sprint(names) != want {
		t.Errorf("settings %v", names)
	}
	hh := Handler(Config{Validate: StaticValidator([]string{"dev1"}), HA: &ha.Client{URL: fake.URL, Token: "ha-token"}})
	for b, code := range map[string]int{
		`{"entity_id":"` + robert + `","service":"vacuum.set_fan_speed","data":{"fan_speed":"max"}}`:                                        200,
		`{"entity_id":"select.` + hafake.Deebot + `_wasserdurchfluss","service":"select.select_option","data":{"option":"high"}}`:           200,
		`{"entity_id":"number.` + hafake.Deebot + `_reinigungsdurchgange","service":"number.set_value","data":{"value":2}}`:                 200,
		`{"entity_id":"switch.` + hafake.Deebot + `_teppich_boost","service":"switch.turn_off"}`:                                            200,
		`{"entity_id":"number.` + hafake.Deebot + `_reinigungsdurchgange","service":"number.set_value","data":{"value":2,"entity_id":"x"}}`: 400,
		`{"entity_id":"select.` + hafake.Deebot + `_wasserdurchfluss","service":"select.select_first"}`:                                     400,
	} {
		if c, body := raw(t, hh, "POST", "/napi/ha/call", "dev1", b); c != code {
			t.Errorf("%s: %d %s", b, c, body)
		}
	}
}
