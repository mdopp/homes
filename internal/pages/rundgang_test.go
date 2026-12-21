package pages

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"log"
	"math"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/bumper/bumperfake"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/plaetze"
)

const rundgangSchluessel = "rundgang-schluessel"

// erkennenAltJSON is Homes' erkennen.json as the furniture probe left it: both models, then the owner's word.
const erkennenAltJSON = `{"wohnzimmer":[{"Modell":"inkling-2-mini","Dinge":[{"name":"Sofa","groesse":"2,2×0,9×0,85"}]},{"Modell":"hand","Dinge":[{"name":"Sofa","urteil":"ja"}]}]}`

// rundgangHausTest is a house of two floors: the Erdgeschoss with its
// plan (1000×800 px) aligned on Robert's map turned over, the Wohnzimmer's lamp (on,
// red) placed on that map, its blind (open) and the radio (playing) not
// placed, the garage door, a lamp HA hides, a temperature sensor; the
// Obergeschoss without a plan, its bathroom lamp (off) placed all the
// same. The Wohnzimmer has two photos (1600×1200); Homes keeps erkennen.json
// from before the recognition moved to the Rundgang (ADR 0008 step 3).
func rundgangHausTest(t *testing.T) (*hafake.HA, StartConfig, plaetze.Ausrichtung) {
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
	dir := t.TempDir()
	store := plaetze.Open(dir)
	a := plaetze.Ausrichtung{S: 0.5, W: 0.3, X: 0.3, Y: 0.5, Seite: 1.5, Spiegel: true} // laid on turned over, as the cellar's map was (owner 2026-12-20)
	planLegen(t, store, "erdgeschoss", testJPEG(t, 1000, 800), 1000, 800)
	ausrichtenTest(t, store, "erdgeschoss", a)
	// the lamp sits where the plan's pixel (250, 400) lies on the map: plan (0.25, 0.4) in plan widths, turned over to (0.25, -0.4)
	k := complex(a.S, 0) * complex(math.Cos(a.W), math.Sin(a.W)) * complex(0.25, -0.4)
	k += complex(a.X, a.Y)
	jsonLegen(t, dir, plaetze.File, map[string]plaetze.Platz{"light.wohnzimmer": {X: real(k), Y: imag(k) / a.Seite, Karte: karteID, Etage: "erdgeschoss"},
		"light.bad": {X: 0.5, Y: 0.5, Karte: karteID, Etage: "obergeschoss"}})
	for _, id := range []string{"20261218-090000-abcdef", "20261218-090100-012345"} {
		fotoLegen(t, store, "wohnzimmer", id, testJPEG(t, 1600, 1200))
	}
	if err := os.WriteFile(filepath.Join(dir, "erkennen.json"), []byte(erkennenAltJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	return fake, StartConfig{HA: hc, Plaetze: store, Daten: dir}, a
}

// jsonLegen keeps v as Homes' file name in dir, as Homes kept the house model before the Rundgang did (ADR 0008).
func jsonLegen(t *testing.T, dir, name string, v any) {
	t.Helper()
	j, _ := json.Marshal(v)
	if err := os.WriteFile(filepath.Join(dir, name), j, 0o600); err != nil {
		t.Fatal(err)
	}
}

// karteAltLegen keeps b (an SVG) as vacuum's map name's picture, drawn at stand, as Homes kept them.
func karteAltLegen(t *testing.T, dir, vacuum, name string, b []byte, stand time.Time) {
	t.Helper()
	pfad := filepath.Join(dir, "karten", vacuum, plaetze.KartenID(name)+".svg")
	if err := errors.Join(os.MkdirAll(filepath.Dir(pfad), 0o700), os.WriteFile(pfad, b, 0o600), os.Chtimes(pfad, stand, stand)); err != nil {
		t.Fatal(err)
	}
}

// planLegen keeps a plan of etage w×h as the Hauskarte kept one before the setup moved to the Rundgang (ADR 0008):
// its picture b and its line in grundrisse.json.
func planLegen(t *testing.T, s *plaetze.Store, etage string, b []byte, w, h int) {
	t.Helper()
	pfad := s.GrundrissPfad(etage)
	gs, err := s.Grundrisse()
	if err != nil {
		t.Fatal(err)
	}
	gs[etage] = plaetze.Grundriss{Breite: w, Hoehe: h, Stand: time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)}
	j, _ := json.Marshal(gs)
	if err := errors.Join(os.MkdirAll(filepath.Dir(pfad), 0o700), os.WriteFile(pfad, b, 0o600), os.WriteFile(filepath.Join(filepath.Dir(filepath.Dir(pfad)), plaetze.GrundrisseFile), j, 0o600)); err != nil {
		t.Fatal(err)
	}
}

// ausrichtenTest keeps a as etage's plan's alignment, as the Hauskarte kept it.
func ausrichtenTest(t *testing.T, s *plaetze.Store, etage string, a plaetze.Ausrichtung) {
	t.Helper()
	gs, err := s.Grundrisse()
	g, ok := gs[etage]
	if err != nil || !ok {
		t.Fatalf("no plan of %s: %v", etage, err)
	}
	g.Ausrichtung = &a
	gs[etage] = g
	j, _ := json.Marshal(gs)
	if err := os.WriteFile(filepath.Join(filepath.Dir(filepath.Dir(s.GrundrissPfad(etage))), plaetze.GrundrisseFile), j, 0o600); err != nil {
		t.Fatal(err)
	}
}

// fotoLegen keeps photo id of raum, and its thumbnail, as the Hauskarte kept them.
func fotoLegen(t *testing.T, s *plaetze.Store, raum, id string, b []byte) {
	t.Helper()
	for _, klein := range []bool{false, true} {
		pfad := s.FotoPfad(raum, id, klein)
		if err := errors.Join(os.MkdirAll(filepath.Dir(pfad), 0o700), os.WriteFile(pfad, b, 0o600)); pfad == "" || err != nil {
			t.Fatalf("%q: %v", pfad, err)
		}
	}
}

// testJPEG is a w×h photo whose file carries an EXIF block with a place.
func testJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	exif := append([]byte("Exif\x00\x00"), []byte("GPS 52.5200N 13.4050E")...)
	seg := append([]byte{0xFF, 0xE1, byte((len(exif) + 2) >> 8), byte(len(exif) + 2)}, exif...)
	return append(append(append([]byte{}, b.Bytes()[:2]...), seg...), b.Bytes()[2:]...)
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
	_, cfg, _ := rundgangHausTest(t)
	for _, c := range []struct {
		hdr  map[string]string
		code int
	}{
		{map[string]string{"Authorization": ""}, 401}, {map[string]string{"Authorization": "Bearer falsch"}, 401},
		{map[string]string{"X-Forwarded-For": "203.0.113.9"}, 403}, {map[string]string{"Remote-User": "anna"}, 403}, {map[string]string{"X-Homes-Proxy": "x"}, 403},
	} {
		for _, p := range []string{RundgangPfad + ".json", RundgangPfad + "/foto/wohnzimmer/x.jpg", RundgangPfad + "/sauger.json", RundgangPfad + "/sauger/" + robert + "/bild", RundgangPfad + "/hausmodell-alt.json", RundgangPfad + "/hausmodell-alt/karte/vacuum.robert/4547"} {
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

// Das Haus, wie der Rundgang es zeichnet: je Etage die Größe ihres Plans,
// die Geräte mit Art, Raum, Zustand, Farbe und ob ein Tippen sie schaltet;
// wo ein Gerät auf der ausgerichteten Etage seinen Platz hat, liegt es im
// Plan auf dem Pixel, von dem es kam; sonst geschätzt (ohne Plan auch,
// wenn es einen Platz hat); ein Garagentor heißt tor. Nie, was HA versteckt,
// nie ein Sensor. Die Räume mit ihren Fotos; die Möbel von den Fotos hat
// der Rundgang selbst (ADR 0008 Schritt 3), Homes schickt keine.
func TestRundgangHaus(t *testing.T) {
	_, cfg, _ := rundgangHausTest(t)
	rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil)
	var got rundgangJSON
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got.Etagen) != 2 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	eg, og := got.Etagen[0], got.Etagen[1]
	if eg.ID != "erdgeschoss" || eg.Grundriss == nil || *eg.Grundriss != [2]int{1000, 800} || og.Grundriss != nil {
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
	if l.PlanPx == nil || math.Abs(l.PlanPx[0]-250) > 0.5 || math.Abs(l.PlanPx[1]-400) > 0.5 || l.Geschaetzt {
		t.Errorf("the lamp's place on the plan: %+v %v", l, l.PlanPx)
	}
	if l.Art != "licht" || !l.An || l.Raum != "wohnzimmer" || !l.Schaltbar || len(l.Farbe) != 3 || l.Farbe[0] != 255 || l.Name != "Stehlampe" {
		t.Errorf("the lamp: %+v", l)
	}
	for id, want := range map[string]string{"cover.wohnzimmer": "rollo", "media_player.radio": "lautsprecher", "cover.garage": "rollo", "light.bad": "licht"} {
		if d := ding[id]; d.Art != want || d.PlanPx != nil || !d.Geschaetzt {
			t.Errorf("%s: %+v", id, d)
		}
	}
	if ding["cover.garage"].Schaltbar || !ding["cover.wohnzimmer"].Schaltbar || !ding["media_player.radio"].Schaltbar {
		t.Errorf("what a tap switches: %+v", ding)
	}
	if !ding["cover.garage"].Tor || ding["cover.wohnzimmer"].Tor || ding["light.wohnzimmer"].Tor {
		t.Errorf("a garage is tor, a blind not: %+v", ding)
	}
	if len(eg.Raeume) != 2 || eg.Raeume[1].ID != "wohnzimmer" || len(eg.Raeume[1].Fotos) != 2 || len(og.Raeume) != 1 {
		t.Fatalf("rooms: %+v / %+v", eg.Raeume, og.Raeume)
	}
	if bytes.Contains(rec.Body.Bytes(), []byte(`"moebel"`)) {
		t.Errorf("Homes sends furniture: %s", rec.Body)
	}
}

// Ein Tippen schaltet für die Person, die der Rundgang nennt, wie eine
// Seite der Familie: die Lampe aus, das Rollo zu, das Radio auf Pause;
// im Journal steht die Person. Ohne Person, ein Garagentor, was HA
// versteckt, ein Sensor: ein deutscher Satz, und HA hört nichts.
func TestRundgangSchalten(t *testing.T) {
	fake, cfg, _ := rundgangHausTest(t)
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

// Fotos: das Bild, sein kleines und, für „Möbel erkennen“, höchstens 1024
// Pixel groß; ein Raum oder eine Datei, die es nicht gibt, sagt es, nie ein
// Pfad außerhalb.
func TestRundgangFoto(t *testing.T) {
	_, cfg, _ := rundgangHausTest(t)
	ids, _ := cfg.Plaetze.Fotos("wohnzimmer")
	for p, breit := range map[string]int{"/foto/wohnzimmer/" + ids[0] + ".jpg": 1600, "/foto/wohnzimmer/" + ids[0] + ".jpg?klein=1": 0, "/foto/wohnzimmer/" + ids[0] + ".jpg?px=1024": 1024,
		"/foto/wohnzimmer/" + ids[0] + ".jpg?px=99999": 1600} {
		rec := rundgangReq(t, cfg, "GET", RundgangPfad+p, "", nil)
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" {
			t.Errorf("%s: %d", p, rec.Code)
		}
		if b, err := jpegBreite(rec.Body.Bytes()); breit > 0 && (err != nil || b != breit) {
			t.Errorf("%s: %d px wide, want %d (%v)", p, b, breit, err)
		}
	}
	for _, p := range []string{"/foto/wohnzimmer/20260101-000000-abcdef.jpg", "/foto/../grundrisse/erdgeschoss.jpg", "/foto/bad/x.jpg"} {
		if rec := rundgangReq(t, cfg, "GET", RundgangPfad+p, "", nil); rec.Code != 404 || !strings.Contains(rec.Body.String(), "gibt es nicht") {
			t.Errorf("%s: %d %s", p, rec.Code, rec.Body)
		}
	}
}

// jpegBreite is a JPEG's width.
func jpegBreite(b []byte) (int, error) {
	c, _, err := image.DecodeConfig(bytes.NewReader(b))
	return c.Width, err
}

// Die alten Ergebnisse von „Möbel erkennen“ gehen einmal an den Rundgang (ADR 0008 Schritt 3): GET gibt
// erkennen.json, wie es ist, DELETE löscht es, sobald der Rundgang es hat; danach (und ohne Datei) 410, und
// nochmal löschen ändert nichts. Nur mit dem Schlüssel des Rundgangs, nie über Caddy.
func TestRundgangErkennenAlt(t *testing.T) {
	_, cfg, _ := rundgangHausTest(t)
	pfad := RundgangPfad + "/erkennen-alt.json"
	if rec := rundgangReq(t, cfg, "GET", pfad, "", map[string]string{"X-Forwarded-For": "203.0.113.9"}); rec.Code != 403 {
		t.Errorf("through Caddy: %d", rec.Code)
	}
	if rec := rundgangReq(t, cfg, "DELETE", pfad, "", map[string]string{"Authorization": "Bearer falsch"}); rec.Code != 401 {
		t.Errorf("wrong key: %d", rec.Code)
	}
	for range 2 {
		if rec := rundgangReq(t, cfg, "GET", pfad, "", nil); rec.Code != 200 || rec.Body.String() != erkennenAltJSON {
			t.Fatalf("handed over: %d %s", rec.Code, rec.Body)
		}
	}
	if rec := rundgangReq(t, cfg, "POST", pfad, "", nil); rec.Code != 405 {
		t.Errorf("POST: %d", rec.Code)
	}
	if rec := rundgangReq(t, cfg, "DELETE", pfad, "", nil); rec.Code != 200 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if _, err := os.Stat(filepath.Join(cfg.Daten, "erkennen.json")); !os.IsNotExist(err) {
		t.Errorf("Homes' copy stays: %v", err)
	}
	for _, m := range []string{"GET", "DELETE"} {
		if rec := rundgangReq(t, cfg, m, pfad, "", nil); rec.Code != 410 || !strings.Contains(rec.Body.String(), "keine alten Ergebnisse") {
			t.Errorf("%s after: %d %s", m, rec.Code, rec.Body)
		}
	}
	cfg.Daten = ""
	if rec := rundgangReq(t, cfg, "GET", pfad, "", nil); rec.Code != 410 {
		t.Errorf("no data dir: %d", rec.Code)
	}
}

// Die Grundrisse und Raumfotos, die die Hauskarte vor dem Umzug der Einrichtung in den Rundgang aufnahm (owner
// 2026-12-21, ADR 0008), gehen einmal an den Rundgang: die Liste nennt je Etage die Größe ihres Plans und je Raum die
// Kennungen seiner Fotos (nie ein kleines), der Plan kommt als Bild, ein Foto wie immer über /foto; ein Geschoss ohne
// Plan oder ein Name, unter dem Homes nichts ablegt, ist 404. Bis zum DELETE bleibt rundgang.json, wie es war; DELETE
// löscht Pläne, ihre Ausrichtung und Fotos, im Log gezählt, und die Plätze bleiben; danach 410, nochmal löschen ändert
// nichts, und rundgang.json hat keinen Plan und keine Fotos mehr. Nur mit dem Schlüssel des Rundgangs, nie über Caddy.
func TestRundgangBilderAlt(t *testing.T) {
	_, cfg, _ := rundgangHausTest(t)
	logs := logZeilen(t)
	liste, plan := RundgangPfad+"/bilder-alt.json", RundgangPfad+"/bilder-alt/grundriss/"
	for _, m := range []string{"GET", "DELETE"} {
		if rec := rundgangReq(t, cfg, m, liste, "", map[string]string{"Authorization": "Bearer falsch"}); rec.Code != 401 {
			t.Errorf("%s with a wrong key: %d", m, rec.Code)
		}
		if rec := rundgangReq(t, cfg, m, liste, "", map[string]string{"Authorization": ""}); rec.Code != 401 {
			t.Errorf("%s without a key: %d", m, rec.Code)
		}
		if rec := rundgangReq(t, cfg, m, liste, "", map[string]string{"X-Forwarded-For": "203.0.113.9"}); rec.Code != 403 {
			t.Errorf("%s through Caddy: %d", m, rec.Code)
		}
	}
	if rec := rundgangReq(t, cfg, "GET", plan+"erdgeschoss.jpg", "", map[string]string{"Authorization": "Bearer falsch"}); rec.Code != 401 {
		t.Errorf("the plan with a wrong key: %d", rec.Code)
	}
	ids, _ := cfg.Plaetze.Fotos("wohnzimmer")
	for range 2 {
		rec := rundgangReq(t, cfg, "GET", liste, "", nil)
		want := `{"fotos":{"wohnzimmer":["` + ids[0] + `","` + ids[1] + `"]},"grundrisse":{"erdgeschoss":{"breite":1000,"hoehe":800}}}`
		if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != want || rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
			t.Fatalf("the list: %d %s, want %s", rec.Code, rec.Body, want)
		}
	}
	rec := rundgangReq(t, cfg, "GET", plan+"erdgeschoss.jpg", "", nil)
	if b, _ := os.ReadFile(cfg.Plaetze.GrundrissPfad("erdgeschoss")); rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" || !bytes.Equal(rec.Body.Bytes(), b) {
		t.Errorf("the plan: %d %q", rec.Code, rec.Header())
	}
	for _, p := range []string{"obergeschoss.jpg", "../plaetze.json", "..%2Fgrundrisse.json", "Erdgeschoss.jpg", "erdgeschoss", "erdgeschoss.jpg/x", ".jpg", ""} {
		if rec := rundgangReq(t, cfg, "GET", plan+p, "", nil); rec.Code != 404 || !strings.Contains(rec.Body.String(), `"satz"`) {
			t.Errorf("%q: %d %s", p, rec.Code, rec.Body)
		}
	}
	if rec := rundgangReq(t, cfg, "GET", RundgangPfad+"/foto/wohnzimmer/"+ids[1]+".jpg", "", nil); rec.Code != 200 {
		t.Errorf("a photo: %d", rec.Code)
	} else if w, err := jpegBreite(rec.Body.Bytes()); err != nil || w != 1600 {
		t.Errorf("a photo %d px wide: %v", w, err)
	}
	haus := func() rundgangEtage {
		t.Helper()
		var got rundgangJSON
		if rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil); rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return got.Etagen[0]
	}
	if e := haus(); e.Grundriss == nil || !slices.ContainsFunc(e.Geraete, func(d rundgangGeraet) bool { return d.PlanPx != nil }) {
		t.Errorf("before the delete: %+v", e)
	}
	if rec := rundgangReq(t, cfg, "POST", liste, "", nil); rec.Code != 405 {
		t.Errorf("POST: %d", rec.Code)
	}
	logs()
	if rec := rundgangReq(t, cfg, "DELETE", liste, "", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"satz"`) {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if l := logs(); !strings.Contains(l, "deleted here: 1 plans, 2 photos") {
		t.Errorf("logged: %s", l)
	}
	for _, rel := range []string{plaetze.GrundrisseFile, "grundrisse", "raumfotos"} {
		if _, err := os.Stat(filepath.Join(cfg.Daten, rel)); !os.IsNotExist(err) {
			t.Errorf("%s stays: %v", rel, err)
		}
	}
	if ps, err := cfg.Plaetze.Alle(); err != nil || len(ps) != 2 {
		t.Errorf("the places went too: %v %v", ps, err)
	}
	for _, m := range []string{"GET", "DELETE"} {
		if rec := rundgangReq(t, cfg, m, liste, "", nil); rec.Code != 410 || !strings.Contains(rec.Body.String(), "keine alten Grundrisse") {
			t.Errorf("%s after: %d %s", m, rec.Code, rec.Body)
		}
	}
	if rec := rundgangReq(t, cfg, "GET", plan+"erdgeschoss.jpg", "", nil); rec.Code != 404 {
		t.Errorf("the plan after: %d", rec.Code)
	}
	e := haus()
	if e.Grundriss != nil || e.Karte != nil || len(e.Raeume) == 0 || slices.ContainsFunc(e.Raeume, func(r rundgangRaum) bool { return len(r.Fotos) > 0 }) ||
		slices.ContainsFunc(e.Geraete, func(d rundgangGeraet) bool { return d.PlanPx != nil || !d.Geschaetzt }) {
		t.Errorf("after the delete: %+v", e)
	}
	cfg.Plaetze = nil
	if rec := rundgangReq(t, cfg, "GET", liste, "", nil); rec.Code != 410 {
		t.Errorf("no store: %d", rec.Code)
	}
}

// Ohne Home Assistant: ein Satz, kein Absturz.
func TestRundgangOhneHaus(t *testing.T) {
	_, cfg, _ := rundgangHausTest(t)
	cfg.HA = nil
	if rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil); rec.Code != 503 || !strings.Contains(rec.Body.String(), "antworten gerade nicht") {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

// Roberts Karte für den Rundgang (owner 2026-12-19: wo der Roboter nie
// hinkommt, steht etwas Großes): liegt der Grundriss einer Etage auf einer
// Karte, deren Bild Homes bewahrt, sagt die Etage Typ, Stand und die
// Ausrichtung, und /karte/<etage> gibt das Bild, wie Homes es hat. Ohne
// Bild, ohne Ausrichtung, für eine Etage ohne Plan oder einen Namen, unter
// dem Homes nichts ablegt: keine Karte und 404 mit einem Satz.
func TestRundgangKarte(t *testing.T) {
	_, cfg, a := rundgangHausTest(t)
	karte := func() *rundgangKarte {
		var got rundgangJSON
		rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil)
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || got.Etagen[1].Karte != nil {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return got.Etagen[0].Karte
	}
	if k := karte(); k != nil {
		t.Errorf("an alignment without a robot's map kept: %+v", k)
	}
	if rec := rundgangReq(t, cfg, "GET", RundgangPfad+"/karte/erdgeschoss", "", nil); rec.Code != 404 || !strings.Contains(rec.Body.String(), "keiner Karte") {
		t.Errorf("no picture: %d %s", rec.Code, rec.Body)
	}
	a.Sauger, a.Karte = "vacuum.robert", "Erdgeschoss"
	ausrichtenTest(t, cfg.Plaetze, "erdgeschoss", a)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 180"><image href="data:image/png;base64,AAAA"/></svg>`)
	stand := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	karteAltLegen(t, cfg.Daten, "vacuum.robert", "Erdgeschoss", svg, stand)
	k := karte()
	if k == nil || k.Typ != "image/svg+xml" || !k.Stand.Equal(stand) || k.S != a.S || k.W != a.W || k.X != a.X || k.Y != a.Y || k.Seite != 1.5 || !k.Spiegel || k.Karte != "Erdgeschoss" {
		t.Fatalf("the floor's map: %+v (want %+v)", k, a)
	}
	rec := rundgangReq(t, cfg, "GET", RundgangPfad+"/karte/erdgeschoss", "", nil)
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), svg) || rec.Header().Get("Content-Type") != "image/svg+xml" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("the picture: %d %q %s", rec.Code, rec.Header(), rec.Body)
	}
	for _, p := range []string{"obergeschoss", "../erdgeschoss", "Erdgeschoss", ""} {
		if rec := rundgangReq(t, cfg, "GET", RundgangPfad+"/karte/"+p, "", nil); rec.Code != 404 || rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
			t.Errorf("%q: %d %q", p, rec.Code, rec.Header())
		}
	}
	if rec := rundgangReq(t, cfg, "GET", RundgangPfad+"/karte/erdgeschoss", "", map[string]string{"Authorization": "Bearer falsch"}); rec.Code != 401 {
		t.Errorf("wrong key: %d", rec.Code)
	}
	a.Seite = 0 // an alignment made before the picture's side was known
	ausrichtenTest(t, cfg.Plaetze, "erdgeschoss", a)
	if k := karte(); k != nil {
		t.Errorf("an alignment without its picture's side: %+v", k)
	}
}

// Roberts Karten einer Etage, ob ein Grundriss ausgerichtet ist oder nicht
// (owner 2026-12-19: der Rundgang legt die Karte selbst aufs Haus): die
// Etage nennt jede auf sie gelegte Karte, deren Bild Homes bewahrt, mit
// Sauger, Kennung, Name, Typ, Stand und Größe; /karte/<etage> gibt ohne
// Ausrichtung die erste, mit ?sauger=&karte= genau die genannte, mit einer
// fremden Kennung 404. Eine Karte einer anderen Etage steht dort nicht.
func TestRundgangRoboterkarten(t *testing.T) {
	_, cfg, _ := rundgangHausTest(t)
	stand := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 152, 224))); err != nil {
		t.Fatal(err)
	}
	svg := []byte(`<svg viewBox="-69 -102 152 224"><image height="224" href="data:image/png;base64,` + base64.StdEncoding.EncodeToString(buf.Bytes()) + `" width="152"/></svg>`)
	jsonLegen(t, cfg.Daten, plaetze.EtagenFile, map[string]map[string]string{"vacuum.robert": {"1059044456": "obergeschoss", "EG": "erdgeschoss"}})
	for _, k := range []string{"1059044456", "EG"} {
		karteAltLegen(t, cfg.Daten, "vacuum.robert", k, svg, stand)
	}
	var got rundgangJSON
	rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil)
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	og := got.Etagen[1].Karten
	if len(og) != 1 || og[0].Sauger != "vacuum.robert" || og[0].Karte != "31303539303434343536" || og[0].Name != "1059044456" || og[0].Typ != "image/svg+xml" ||
		!og[0].Stand.Equal(stand) || og[0].BildPx == nil || *og[0].BildPx != [2]int{152, 224} || got.Etagen[1].Karte != nil {
		t.Fatalf("the Obergeschoss' maps: %+v", og)
	}
	if eg := got.Etagen[0].Karten; len(eg) != 1 || eg[0].Name != "EG" {
		t.Errorf("the Erdgeschoss' maps: %+v", eg)
	}
	for p, code := range map[string]int{"/karte/obergeschoss": 200, "/karte/obergeschoss?sauger=vacuum.robert&karte=31303539303434343536": 200,
		"/karte/obergeschoss?sauger=vacuum.robert&karte=4547": 404, "/karte/obergeschoss?karte=31303539303434343536": 404, "/karte/keller": 404} {
		rec := rundgangReq(t, cfg, "GET", RundgangPfad+p, "", nil)
		if rec.Code != code || code == 200 && (!bytes.Equal(rec.Body.Bytes(), svg) || rec.Header().Get("Content-Type") != "image/svg+xml") {
			t.Errorf("%s: %d %q", p, rec.Code, rec.Header())
		}
	}
}

// Roberts WLAN-Messung im Rundgang (owner 2026-12-21: „Wäre cool, wenn man
// Roberts WLAN-Abdeckung auch beim Haus begehen sieht.“): die Etage, auf der
// die gemessene Karte liegt (gelegt oder die des ausgerichteten Grundrisses),
// bekommt sie mit Name der Karte, Zeit und Rechtecken; eine andere Etage
// nicht; eine Messung einer Karte, die auf keiner Etage liegt, nirgends;
// ohne Messung oder ohne Bumper fehlt das Feld, und der Rest steht.
func TestRundgangWLAN(t *testing.T) {
	_, cfg, a := rundgangHausTest(t)
	b := bumperfake.New()
	t.Cleanup(b.Server.Close)
	cfg.WLAN = &bumper.Client{URL: b.Server.URL, Key: bumperfake.Key, HTTP: b.Server.Client()}
	alt := rundgangWLANZeit
	rundgangWLANZeit = 0 // each answer asks anew
	t.Cleanup(func() { rundgangWLANZeit = alt })
	stand := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 180"><image href="data:image/png;base64,AAAA"/></svg>`)
	jsonLegen(t, cfg.Daten, plaetze.EtagenFile, map[string]map[string]string{"vacuum.robert": {"1059044456": "obergeschoss"}})
	karteAltLegen(t, cfg.Daten, "vacuum.robert", "1059044456", svg, stand)
	a.Sauger, a.Karte = "vacuum.robert", "Erdgeschoss"
	ausrichtenTest(t, cfg.Plaetze, "erdgeschoss", a)
	karteAltLegen(t, cfg.Daten, "vacuum.robert", "Erdgeschoss", svg, stand)
	etagen := func() []rundgangEtage {
		var got rundgangJSON
		rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil)
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return got.Etagen
	}
	if e := etagen(); e[0].WLAN != nil || e[1].WLAN != nil {
		t.Errorf("nothing measured yet: %+v %+v", e[0].WLAN, e[1].WLAN)
	}
	gemessen := time.Date(2026, 12, 19, 11, 23, 2, 0, time.UTC)
	stufen := map[string][][4]float64{"gut": {{1, 2, 3, 4}}, "mittel": {}, "schwach": {{5, 6, 7, 8}}}
	b.Setze(&bumperfake.Ebene{Gemessen: gemessen, Karte: "1059044456", Stufen: stufen})
	e := etagen()
	if w := e[1].WLAN; w == nil || w.Karte != "1059044456" || !w.Gemessen.Equal(gemessen) || len(w.Stufen["gut"]) != 1 || w.Stufen["schwach"][0] != [4]float64{5, 6, 7, 8} {
		t.Errorf("the Obergeschoss, its map put on it: %+v", w)
	}
	if e[0].WLAN != nil {
		t.Errorf("not on the Erdgeschoss: %+v", e[0].WLAN)
	}
	b.Setze(&bumperfake.Ebene{Gemessen: gemessen, Karte: "Erdgeschoss", Stufen: stufen})
	if e := etagen(); e[0].WLAN == nil || e[1].WLAN != nil {
		t.Errorf("the map the Erdgeschoss' plan lies on: %+v %+v", e[0].WLAN, e[1].WLAN)
	}
	b.Setze(&bumperfake.Ebene{Gemessen: gemessen, Karte: "201046556", Stufen: stufen})
	if e := etagen(); e[0].WLAN != nil || e[1].WLAN != nil {
		t.Errorf("a map on no floor: %+v %+v", e[0].WLAN, e[1].WLAN)
	}
	b.Status(500)
	if e := etagen(); e[0].WLAN != nil || len(e[0].Geraete) == 0 {
		t.Errorf("Bumper failing: the rest stands, no Wi-Fi: %+v", e[0])
	}
}

// Ein Gerät, mehrere Einträge (owner 2026-12-21: der Fernseher steht als media_player.tv, tv_2, wohnzimmer_tv … in HA):
// jedes Gerät nennt sein HA-Gerät; zwei Geräte verschiedener Integrationen mit derselben Kennung (Cast und Music
// Assistant eines Lautsprechers) nennen dieselbe; ein Eintrag ohne Gerät nennt keines.
func TestRundgangHAGeraet(t *testing.T) {
	fake, cfg, _ := rundgangHausTest(t)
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
