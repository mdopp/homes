package pages

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/bumper/bumperfake"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/plaetze"
)

// relaisJSON is sauger.json as the Rundgang reads it.
type relaisJSON struct {
	Sauger []struct {
		ID     string   `json:"id"`
		Name   string   `json:"name"`
		Etage  string   `json:"etage"`
		Karte  string   `json:"karte"`
		Karten []string `json:"karten"`
		Bild   *struct {
			Typ   string    `json:"typ"`
			Stand time.Time `json:"stand"`
		} `json:"bild"`
		WLAN *struct {
			Karte    string                  `json:"karte"`
			Gemessen time.Time               `json:"gemessen"`
			Stufen   map[string][][4]float64 `json:"stufen"`
		} `json:"wlan"`
	} `json:"sauger"`
}

func relais(t *testing.T, cfg StartConfig) relaisJSON {
	t.Helper()
	var got relaisJSON
	rec := rundgangReq(t, cfg, "GET", RundgangPfad+"/sauger.json", "", nil)
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || !strings.Contains(rec.Body.String(), `"sauger":[`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	return got
}

// The robots as HA shows them, relayed for the Rundgang, nothing kept
// (owner 2026-12-21, ADR 0008): none in a house without one; Robert with
// his name, his area's floor, the map loaded and every map he reports,
// when HA drew his picture and its type; his Wi-Fi with its map when
// Bumper has measured, none before; a robot without a map picture has
// none. Homes writes no file.
func TestRundgangSaugerRelais(t *testing.T) {
	_, ohne, _ := rundgangHausTest(t)
	if got := relais(t, ohne); len(got.Sauger) != 0 {
		t.Errorf("no robot: %+v", got)
	}
	fake, cfg, _ := rundgangHausTest(t)
	fake.SetRegistries([]map[string]any{{"area_id": "wohnzimmer", "name": "Wohnzimmer", "floor_id": "erdgeschoss"}, {"area_id": "bad", "name": "Bad", "floor_id": "obergeschoss"}}, nil, nil)
	fake.AddDeebot("wohnzimmer", time.Date(2026, 12, 13, 14, 0, 0, 0, time.UTC))
	fake.Set("select."+hafake.Deebot+"_aktive_karte", "Büro oben", map[string]any{"friendly_name": "Robert Aktive Karte", "options": []any{"422199614", "Büro oben"}})
	fake.Set("vacuum.rosa", "docked", map[string]any{"friendly_name": "Rosa"})
	b := bumperfake.New()
	t.Cleanup(b.Server.Close)
	cfg.WLAN = &bumper.Client{URL: b.Server.URL, Key: bumperfake.Key, HTTP: b.Server.Client()}
	alt := rundgangWLANZeit
	rundgangWLANZeit = 0
	t.Cleanup(func() { rundgangWLANZeit = alt })
	got := relais(t, cfg)
	if len(got.Sauger) != 2 {
		t.Fatalf("%+v", got)
	}
	r, rosa := got.Sauger[0], got.Sauger[1]
	if r.ID != robert {
		r, rosa = rosa, r
	}
	if r.Name != "Robert" || r.Etage != "erdgeschoss" || r.Karte != "Büro oben" || strings.Join(r.Karten, "|") != "422199614|Büro oben" || r.Bild == nil || r.Bild.Typ != "image/svg+xml" ||
		!r.Bild.Stand.Equal(time.Date(2026, 12, 15, 9, 12, 0, 0, time.UTC)) || r.WLAN != nil {
		t.Errorf("Robert: %+v %+v", r, r.Bild)
	}
	if rosa.ID != "vacuum.rosa" || rosa.Bild != nil || rosa.Karte != "" || len(rosa.Karten) != 0 || rosa.Etage != "" || rosa.WLAN != nil {
		t.Errorf("Rosa: %+v", rosa)
	}
	gemessen := time.Date(2026, 12, 19, 11, 23, 2, 0, time.UTC)
	b.Setze(&bumperfake.Ebene{Gemessen: gemessen, Karte: "Büro oben", Stufen: map[string][][4]float64{"gut": {{1, 2, 3, 4}}}})
	for _, s := range relais(t, cfg).Sauger {
		if w := s.WLAN; s.ID == robert && (w == nil || w.Karte != "Büro oben" || !w.Gemessen.Equal(gemessen) || w.Stufen["gut"][0] != [4]float64{1, 2, 3, 4}) || s.ID != robert && w != nil {
			t.Errorf("%s's Wi-Fi: %+v", s.ID, w)
		}
	}
	fake.SetBild("image."+hafake.Deebot+"_karte", hafake.Bild{Typ: "image/jpeg", Daten: []byte("x")})
	for _, s := range relais(t, cfg).Sauger {
		if s.Bild != nil {
			t.Errorf("%s: a picture that is no map: %+v", s.ID, s.Bild)
		}
	}
	if a, da, err := plaetze.Open(t.TempDir()).HausmodellAlt(); da || err != nil || len(a.Karten) != 0 {
		t.Error("the relay kept something")
	}
}

// Robert's map picture for the Rundgang: as HA drew it, he and his path
// taken out, X-Karte the map it shows (URL-escaped); none for a robot HA
// does not show, one without a picture, a picture that is no map, or one
// drawn before he loaded the map he names (it may still be the last one).
func TestRundgangSaugerBild(t *testing.T) {
	_, ohne, _ := rundgangHausTest(t)
	pfad := RundgangPfad + "/sauger/" + robert + "/bild"
	if rec := rundgangReq(t, ohne, "GET", pfad, "", nil); rec.Code != 404 || !strings.Contains(rec.Body.String(), `"satz"`) {
		t.Errorf("no robot: %d %s", rec.Code, rec.Body)
	}
	fake, cfg, _ := rundgangHausTest(t)
	fake.AddDeebot("wohnzimmer", time.Date(2026, 12, 13, 14, 0, 0, 0, time.UTC))
	fake.Set("select."+hafake.Deebot+"_aktive_karte", "Büro oben", map[string]any{"friendly_name": "Robert Aktive Karte", "options": []any{"422199614", "Büro oben"}})
	mitRobert := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 80"><path d="M1 1h9"/><g transform-origin="50% 50%" transform="scale(1 -1)"><path stroke="#fff" d="M 1 2 L 3 4"/></g><use href="#d" x="40.5" y="22"/></svg>`
	fake.SetBild("image."+hafake.Deebot+"_karte", hafake.Bild{Typ: "image/svg+xml", Daten: []byte(mitRobert)})
	rec := rundgangReq(t, cfg, "GET", pfad, "", nil)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/svg+xml" || rec.Header().Get("X-Karte") != url.PathEscape("Büro oben") || rec.Header().Get("X-Content-Type-Options") != "nosniff" ||
		rec.Body.String() != `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 80"><path d="M1 1h9"/></svg>` {
		t.Errorf("the picture: %d %v %s", rec.Code, rec.Header(), rec.Body)
	}
	for _, c := range []struct {
		name string
		tun  func()
		pfad string
	}{
		{"a robot HA does not show", func() {}, RundgangPfad + "/sauger/vacuum.keiner/bild"},
		{"not a robot", func() {}, RundgangPfad + "/sauger/light.wohnzimmer/bild"},
		{"drawn before the map was loaded", func() {
			fake.Set("image."+hafake.Deebot+"_karte", "2026-10-01T09:00:00+00:00", map[string]any{"friendly_name": "Robert Karte"})
		}, pfad},
		{"no map", func() {
			fake.Set("image."+hafake.Deebot+"_karte", "2026-12-20T09:00:00+00:00", map[string]any{"friendly_name": "Robert Karte"})
			fake.SetBild("image."+hafake.Deebot+"_karte", hafake.Bild{Typ: "image/jpeg", Daten: []byte("x")})
		}, pfad},
	} {
		c.tun()
		if rec := rundgangReq(t, cfg, "GET", c.pfad, "", nil); rec.Code != 404 || rec.Header().Get("X-Karte") != "" {
			t.Errorf("%s: %d %v", c.name, rec.Code, rec.Header())
		}
	}
}

// The one-time door to the house model Homes kept (owner 2026-12-21, ADR
// 0008): none is 410; the list with the three files as they are and the
// map pictures; each picture as kept, a name that is none or one Homes
// does not keep 404; POST refused; DELETE takes them all, logged, and
// then 410, again 410; the rest (plans, photos) stays.
func TestRundgangHausmodellAlt(t *testing.T) {
	_, cfg, _ := rundgangHausTest(t)
	liste := RundgangPfad + "/hausmodell-alt.json"
	leer := cfg
	leer.Plaetze = plaetze.Open(t.TempDir())
	if rec := rundgangReq(t, leer, "GET", liste, "", nil); rec.Code != 410 || !strings.Contains(rec.Body.String(), "Homes hat kein altes Hausmodell mehr.") {
		t.Errorf("none: %d %s", rec.Code, rec.Body)
	}
	leer.Plaetze = nil
	if rec := rundgangReq(t, leer, "GET", liste, "", nil); rec.Code != 410 {
		t.Errorf("no store: %d", rec.Code)
	}
	stand := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	jsonLegen(t, cfg.Daten, plaetze.EtagenFile, map[string]map[string]string{"vacuum.robert": {"EG": "erdgeschoss"}})
	jsonLegen(t, cfg.Daten, plaetze.StandFile, map[string]map[string]plaetze.Platz{})
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"/>`)
	karteAltLegen(t, cfg.Daten, "vacuum.robert", "EG", svg, stand)
	rec := rundgangReq(t, cfg, "GET", liste, "", nil)
	var got struct {
		Etagen      map[string]map[string]string    `json:"etagen"`
		Kartenstand map[string]any                  `json:"kartenstand"`
		Plaetze     map[string]map[string]any       `json:"plaetze"`
		Karten      []map[string]string             `json:"karten"`
		Rest        map[string]map[string]time.Time `json:"-"`
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || got.Etagen["vacuum.robert"]["EG"] != "erdgeschoss" || got.Kartenstand == nil || len(got.Plaetze) != 2 ||
		got.Plaetze["light.wohnzimmer"]["etage"] != "erdgeschoss" || len(got.Karten) != 1 || got.Karten[0]["sauger"] != "vacuum.robert" || got.Karten[0]["karte"] != "EG" ||
		got.Karten[0]["typ"] != "image/svg+xml" || got.Karten[0]["stand"] != "2026-12-19T09:00:00Z" {
		t.Fatalf("the list: %d %s", rec.Code, rec.Body)
	}
	bild := RundgangPfad + "/hausmodell-alt/karte/vacuum.robert/" + plaetze.KartenID("EG")
	if rec := rundgangReq(t, cfg, "GET", bild, "", nil); rec.Code != 200 || rec.Header().Get("Content-Type") != "image/svg+xml" || rec.Body.String() != string(svg) {
		t.Errorf("the picture: %d %v %s", rec.Code, rec.Header(), rec.Body)
	}
	for _, p := range []string{"vacuum.robert/" + plaetze.KartenID("OG"), "vacuum.robert/4547.svg", "vacuum.robert/zz", "../karten/vacuum.robert/4547", "vacuum.robert", "", "vacuum.rosa/4547", "VACUUM.robert/4547"} {
		if rec := rundgangReq(t, cfg, "GET", RundgangPfad+"/hausmodell-alt/karte/"+p, "", nil); rec.Code != 404 || !strings.Contains(rec.Body.String(), `"satz"`) {
			t.Errorf("%q: %d %s", p, rec.Code, rec.Body)
		}
	}
	if rec := rundgangReq(t, cfg, "POST", liste, "", nil); rec.Code != 405 {
		t.Errorf("POST: %d", rec.Code)
	}
	logs := logZeilen(t)
	if rec := rundgangReq(t, cfg, "DELETE", liste, "", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"satz"`) {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if l := logs(); !strings.Contains(l, "deleted here: 2 places, 1 map pictures") {
		t.Errorf("logged: %s", l)
	}
	for _, m := range []string{"GET", "DELETE"} {
		if rec := rundgangReq(t, cfg, m, liste, "", nil); rec.Code != 410 {
			t.Errorf("%s after: %d", m, rec.Code)
		}
	}
	if rec := rundgangReq(t, cfg, "GET", bild, "", nil); rec.Code != 404 {
		t.Errorf("the picture after: %d", rec.Code)
	}
	if rec := rundgangReq(t, cfg, "GET", RundgangPfad+"/bilder-alt.json", "", nil); rec.Code != 200 {
		t.Errorf("the plans and photos went too: %d", rec.Code)
	}
	var haus rundgangJSON
	if rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil); rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &haus) != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	for _, e := range haus.Etagen {
		for _, d := range e.Geraete {
			if d.PlanPx != nil || !d.Geschaetzt {
				t.Errorf("a place after the delete: %+v", d)
			}
		}
		if len(e.Karten) != 0 || e.WLAN != nil || e.Karte != nil {
			t.Errorf("a map after the delete: %+v", e)
		}
	}
}
