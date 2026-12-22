package pages

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha/hafake"
)

const rundgangSchluessel = "rundgang-schluessel"

// rundgangHausTest is a house of two floors: in the Erdgeschoss the
// Wohnzimmer's lamp (on, red), its blind (open) and the radio (playing),
// the garage door, a lamp HA hides, a temperature sensor; in the
// Obergeschoss the bathroom lamp (off).
func rundgangHausTest(t *testing.T) (*hafake.HA, StartConfig) {
	t.Helper()
	fake, hc := house(t)
	fake.ApplyCalls(true)
	fake.SetFloors([]map[string]any{{"floor_id": "erdgeschoss", "name": "Erdgeschoss"}, {"floor_id": "obergeschoss", "name": "Obergeschoss"}})
	fake.SetRegistries([]map[string]any{{"area_id": "wohnzimmer", "name": "Wohnzimmer", "floor_id": "erdgeschoss"}, {"area_id": "garage", "name": "Garage", "floor_id": "erdgeschoss"},
		{"area_id": "bad", "name": "Bad", "floor_id": "obergeschoss"}}, nil,
		[]map[string]any{{"entity_id": "light.wohnzimmer", "area_id": "wohnzimmer"}, {"entity_id": "cover.wohnzimmer", "area_id": "wohnzimmer"},
			{"entity_id": "media_player.radio", "area_id": "wohnzimmer"}, {"entity_id": "light.versteckt", "area_id": "wohnzimmer", "hidden_by": "user"},
			{"entity_id": "sensor.temperatur", "area_id": "wohnzimmer"}, {"entity_id": "cover.garage", "area_id": "garage"}, {"entity_id": "light.bad", "area_id": "bad"}})
	fake.Set("light.wohnzimmer", "on", map[string]any{"friendly_name": "Stehlampe", "rgb_color": []any{255.0, 0.0, 0.0}})
	fake.Set("cover.wohnzimmer", "open", map[string]any{"friendly_name": "Wohnzimmerrollo", "device_class": "shutter", "supported_features": 11.0})
	fake.Set("media_player.radio", "playing", map[string]any{"friendly_name": "Radio", "supported_features": 1.0 + 4 + 16384})
	fake.Set("light.versteckt", "off", map[string]any{"friendly_name": "Versteckte Lampe"})
	fake.Set("sensor.temperatur", "21", map[string]any{"friendly_name": "Temperatur"})
	fake.Set("cover.garage", "closed", map[string]any{"friendly_name": "Garagentor", "device_class": "garage", "supported_features": 3.0})
	fake.Set("light.bad", "off", map[string]any{"friendly_name": "Badlicht"})
	return fake, StartConfig{HA: hc, Daten: t.TempDir()}
}

func rundgangReq(t *testing.T, cfg StartConfig, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+rundgangSchluessel)
	for k, v := range hdr {
		if v == "" {
			req.Header.Del(k)
		} else {
			req.Header.Set(k, v)
		}
	}
	rec := httptest.NewRecorder()
	Rundgang(cfg, rundgangSchluessel).ServeHTTP(rec, req)
	return rec
}

// Nur der Rundgang, mit seinem Schlüssel, und nie über die öffentliche
// Route: ohne oder mit falschem Schlüssel 401, mit Caddys Köpfen 403;
// ohne eingestellten Schlüssel fragt niemand.
func TestRundgangNurMitSchluessel(t *testing.T) {
	_, cfg := rundgangHausTest(t)
	for _, c := range []struct {
		hdr  map[string]string
		code int
	}{
		{map[string]string{"Authorization": ""}, 401}, {map[string]string{"Authorization": "Bearer falsch"}, 401},
		{map[string]string{"X-Forwarded-For": "203.0.113.9"}, 403}, {map[string]string{"Remote-User": "anna"}, 403}, {map[string]string{"X-Homes-Proxy": "x"}, 403},
	} {
		for _, p := range []string{RundgangPfad + ".json", RundgangPfad + "/sauger.json", RundgangPfad + "/sauger/" + robert + "/bild"} {
			if rec := rundgangReq(t, cfg, "GET", p, "", c.hdr); rec.Code != c.code || !strings.Contains(rec.Body.String(), `"satz"`) {
				t.Errorf("%s %v: %d %s", p, c.hdr, rec.Code, rec.Body)
			}
		}
		if rec := rundgangReq(t, cfg, "POST", RundgangPfad+"/schalten", `{"geraet":"light.wohnzimmer","person":"anna"}`, c.hdr); rec.Code != c.code {
			t.Errorf("schalten %v: %d", c.hdr, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", RundgangPfad+".json", nil)
	req.Header.Set("Authorization", "Bearer ")
	Rundgang(cfg, "").ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Errorf("no token set: %d", rec.Code)
	}
}

type rundgangJSON struct {
	Etagen []rundgangEtage `json:"etagen"`
}

// Das Haus, wie Home Assistant es kennt, für den Rundgang: je Etage ihre
// Räume und die Geräte mit Art, Raum, Zustand, Farbe und ob ein Tippen sie
// schaltet; ein Garagentor heißt tor. Nie, was HA versteckt, nie ein
// Sensor, der nichts im Raum misst (TestRundgangBlattFelder). Wo ein Gerät steht, die Möbel, Pläne, Fotos und Karten hat der
// Rundgang selbst (ADR 0008): Homes schickt nichts davon.
func TestRundgangHaus(t *testing.T) {
	_, cfg := rundgangHausTest(t)
	rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil)
	var got rundgangJSON
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got.Etagen) != 2 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	eg, og := got.Etagen[0], got.Etagen[1]
	if eg.ID != "erdgeschoss" || eg.Name != "Erdgeschoss" || og.ID != "obergeschoss" {
		t.Fatalf("floors: %+v %+v", eg, og)
	}
	ding := map[string]rundgangGeraet{}
	for _, d := range append(eg.Geraete, og.Geraete...) {
		ding[d.ID] = d
	}
	if len(ding) != 5 || ding["light.versteckt"].ID != "" || ding["sensor.temperatur"].ID != "" {
		t.Fatalf("devices: %+v", ding)
	}
	l := ding["light.wohnzimmer"]
	if l.Art != "licht" || !l.An || l.Raum != "wohnzimmer" || !l.Schaltbar || len(l.Farbe) != 3 || l.Farbe[0] != 255 || l.Name != "Stehlampe" {
		t.Errorf("the lamp: %+v", l)
	}
	for id, want := range map[string]string{"cover.wohnzimmer": "rollo", "media_player.radio": "lautsprecher", "cover.garage": "rollo", "light.bad": "licht"} {
		if d := ding[id]; d.Art != want {
			t.Errorf("%s: %+v", id, d)
		}
	}
	if ding["cover.garage"].Schaltbar || !ding["cover.wohnzimmer"].Schaltbar || !ding["media_player.radio"].Schaltbar {
		t.Errorf("what a tap switches: %+v", ding)
	}
	if !ding["cover.garage"].Tor || ding["cover.wohnzimmer"].Tor || ding["light.wohnzimmer"].Tor {
		t.Errorf("a garage is tor, a blind not: %+v", ding)
	}
	if len(eg.Raeume) != 2 || eg.Raeume[0].ID != "garage" || eg.Raeume[0].Name != "Garage" || eg.Raeume[1].ID != "wohnzimmer" || len(og.Raeume) != 1 {
		t.Fatalf("rooms: %+v / %+v", eg.Raeume, og.Raeume)
	}
	for _, feld := range []string{`"moebel"`, `"plan_px"`, `"geschaetzt"`, `"grundriss_px"`, `"karte"`, `"roboterkarten"`, `"wlan"`, `"fotos"`} {
		if bytes.Contains(rec.Body.Bytes(), []byte(feld)) {
			t.Errorf("Homes sends %s: %s", feld, rec.Body)
		}
	}
}

// Ein Tippen schaltet für die Person, die der Rundgang nennt, wie eine
// Seite der Familie: die Lampe aus, das Rollo zu, das Radio auf Pause;
// im Journal steht die Person. Ohne Person, ein Garagentor, was HA
// versteckt, ein Sensor: ein deutscher Satz, und HA hört nichts.
func TestRundgangSchalten(t *testing.T) {
	fake, cfg := rundgangHausTest(t)
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	for _, c := range []struct{ body, satz string }{
		{`{"geraet":"light.wohnzimmer"}`, saysRundgangWer}, {`{"geraet":"light.wohnzimmer","person":"anna mit leerzeichen"}`, saysRundgangWer},
		{`{"geraet":"cover.garage","person":"anna"}`, saysRundgangTor}, {`{"geraet":"light.versteckt","person":"anna"}`, saysRundgangNicht},
		{`{"geraet":"sensor.temperatur","person":"anna"}`, saysRundgangNicht}, {`kein json`, saysRundgangNicht},
	} {
		rec := rundgangReq(t, cfg, "POST", RundgangPfad+"/schalten", c.body, nil)
		if rec.Code/100 != 4 || !strings.Contains(rec.Body.String(), c.satz) {
			t.Errorf("%s: %d %s", c.body, rec.Code, rec.Body)
		}
	}
	if len(fake.Calls()) != 0 {
		t.Fatalf("HA heard %v", calls(fake))
	}
	for _, id := range []string{"light.wohnzimmer", "cover.wohnzimmer", "media_player.radio", "light.bad"} {
		rec := rundgangReq(t, cfg, "POST", RundgangPfad+"/schalten", `{"geraet":"`+id+`","person":"anna"}`, nil)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"geraet":{"id":"`+id) {
			t.Errorf("%s: %d %s", id, rec.Code, rec.Body)
		}
	}
	if got, want := strings.Join(calls(fake), ","), "light.turn_off light.wohnzimmer,cover.close_cover cover.wohnzimmer,media_player.media_pause media_player.radio,light.turn_on light.bad"; got != want {
		t.Fatalf("calls\n got %s\nwant %s", got, want)
	}
	if !strings.Contains(logs.String(), "ha person=anna service=light.turn_off entity=light.wohnzimmer") {
		t.Errorf("no witness line: %s", logs.String())
	}
	rec := rundgangReq(t, cfg, "POST", RundgangPfad+"/schalten", `{"geraet":"light.bad","person":"anna"}`, nil)
	if !strings.Contains(rec.Body.String(), `"an":false`) || !strings.Contains(rec.Body.String(), `"satz":"Badlicht: aus"`) {
		t.Errorf("the state after: %s", rec.Body)
	}
}

// Was Homes vom Haus hielt, hat der Rundgang (ADR 0008): die einmaligen
// Türen (erkennen-alt, bilder-alt, hausmodell-alt), die Raumfotos und die
// bewahrten Karten gibt es nicht mehr; jede Frage danach ist 404 mit einem
// Satz, mit jeder Methode.
func TestRundgangOhneHausmodell(t *testing.T) {
	_, cfg := rundgangHausTest(t)
	for _, p := range []string{"/erkennen-alt.json", "/bilder-alt.json", "/bilder-alt/grundriss/erdgeschoss.jpg", "/hausmodell-alt.json",
		"/hausmodell-alt/karte/vacuum.robert/4547", "/foto/wohnzimmer/20261218-090000-abcdef.jpg", "/karte/erdgeschoss"} {
		for _, m := range []string{"GET", "DELETE"} {
			if rec := rundgangReq(t, cfg, m, RundgangPfad+p, "", nil); rec.Code != 404 || !strings.Contains(rec.Body.String(), `"satz"`) {
				t.Errorf("%s %s: %d %s", m, p, rec.Code, rec.Body)
			}
		}
	}
}

// Ohne Home Assistant: ein Satz, kein Absturz.
func TestRundgangOhneHaus(t *testing.T) {
	_, cfg := rundgangHausTest(t)
	cfg.HA = nil
	if rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil); rec.Code != 503 || !strings.Contains(rec.Body.String(), "antworten gerade nicht") {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

// Ein Gerät, mehrere Einträge (owner 2026-12-21: der Fernseher steht als media_player.tv, tv_2, wohnzimmer_tv … in HA):
// jedes Gerät nennt sein HA-Gerät; zwei Geräte verschiedener Integrationen mit derselben Kennung (Cast und Music
// Assistant eines Lautsprechers) nennen dieselbe; ein Eintrag ohne Gerät nennt keines.
func TestRundgangHAGeraet(t *testing.T) {
	fake, cfg := rundgangHausTest(t)
	fake.SetRegistries([]map[string]any{{"area_id": "wohnzimmer", "name": "Wohnzimmer", "floor_id": "erdgeschoss"}},
		[]map[string]any{{"id": "d-cast", "area_id": "wohnzimmer", "identifiers": []any{[]any{"cast", "ddd3b6870701aaaa"}}},
			{"id": "d-ma", "area_id": "wohnzimmer", "identifiers": []any{[]any{"music_assistant", "ddd3b687-0701-aaaa"}}},
			{"id": "d-lampe", "area_id": "wohnzimmer", "identifiers": []any{[]any{"hue", "lampe-1"}}}},
		[]map[string]any{{"entity_id": "media_player.tv", "device_id": "d-cast"}, {"entity_id": "media_player.tv_2", "device_id": "d-ma"},
			{"entity_id": "light.wohnzimmer", "device_id": "d-lampe"}, {"entity_id": "cover.wohnzimmer", "area_id": "wohnzimmer"}})
	fake.Set("media_player.tv", "off", map[string]any{"friendly_name": "TV"})
	fake.Set("media_player.tv_2", "off", map[string]any{"friendly_name": "TV"})
	var got rundgangJSON
	rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil)
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	ha := map[string]string{}
	for _, d := range got.Etagen[0].Geraete {
		ha[d.ID] = d.HAGeraet
	}
	if ha["media_player.tv"] == "" || ha["media_player.tv"] != ha["media_player.tv_2"] || !strings.HasPrefix(ha["media_player.tv"], "zwilling:") {
		t.Errorf("one speaker, two integrations: %v", ha)
	}
	if ha["light.wohnzimmer"] != "d-lampe" || ha["cover.wohnzimmer"] != "" {
		t.Errorf("its own device, none: %v", ha)
	}
}
