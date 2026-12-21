package pages

import (
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/bumper/bumperfake"
	"github.com/mdopp/homes/internal/ha/hafake"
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
		WLAN       *relaisWLAN  `json:"wlan"`
		WLANKarten []relaisWLAN `json:"wlan_karten"`
	} `json:"sauger"`
}

// relaisWLAN is one measurement in sauger.json.
type relaisWLAN struct {
	Karte    string                  `json:"karte"`
	Name     string                  `json:"name"`
	Gemessen time.Time               `json:"gemessen"`
	Stufen   map[string][][4]float64 `json:"stufen"`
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
// Bumper has measured, the newest and every map's, none before; a robot without a map picture has
// none. Homes writes no file.
func TestRundgangSaugerRelais(t *testing.T) {
	_, ohne := rundgangHausTest(t)
	if got := relais(t, ohne); len(got.Sauger) != 0 {
		t.Errorf("no robot: %+v", got)
	}
	fake, cfg := rundgangHausTest(t)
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
		!r.Bild.Stand.Equal(time.Date(2026, 12, 15, 9, 12, 0, 0, time.UTC)) || r.WLAN != nil || r.WLANKarten == nil || len(r.WLANKarten) != 0 {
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
	// every map's measurement beside the newest (laib-apps#63): the 1 OG's
	// stays when Robert has measured the EG since (2026-12-21)
	frueher := gemessen.Add(-time.Hour)
	b.SetzeAlle(bumperfake.Ebene{Gemessen: gemessen, Karte: "27182818", Stufen: map[string][][4]float64{"schwach": {{5, 6, 7, 8}}}},
		bumperfake.Ebene{Gemessen: frueher, Karte: "31415926", Name: "Büro oben", Stufen: map[string][][4]float64{"gut": {{1, 2, 3, 4}}}})
	for _, s := range relais(t, cfg).Sauger {
		if s.ID != robert {
			if s.WLAN != nil || len(s.WLANKarten) != 0 {
				t.Errorf("%s: %+v %+v", s.ID, s.WLAN, s.WLANKarten)
			}
			continue
		}
		if s.WLAN == nil || s.WLAN.Karte != "27182818" || len(s.WLANKarten) != 2 {
			t.Fatalf("the newest and every map's: %+v %+v", s.WLAN, s.WLANKarten)
		}
		if k := s.WLANKarten[1]; k.Karte != "31415926" || k.Name != "Büro oben" || !k.Gemessen.Equal(frueher) || k.Stufen["gut"][0] != [4]float64{1, 2, 3, 4} {
			t.Errorf("the 1 OG's: %+v", k)
		}
		if k := s.WLANKarten[0]; k.Karte != "27182818" || k.Name != "" || k.Stufen["schwach"][0] != [4]float64{5, 6, 7, 8} {
			t.Errorf("the EG's: %+v", k)
		}
	}
	fake.SetBild("image."+hafake.Deebot+"_karte", hafake.Bild{Typ: "image/jpeg", Daten: []byte("x")})
	for _, s := range relais(t, cfg).Sauger {
		if s.Bild != nil {
			t.Errorf("%s: a picture that is no map: %+v", s.ID, s.Bild)
		}
	}
	if es, err := os.ReadDir(cfg.Daten); err != nil || len(es) != 0 {
		t.Errorf("the relay kept something: %v %v", es, err)
	}
}

// Robert's map picture for the Rundgang: as HA drew it, he and his path
// taken out, X-Karte the map it shows (URL-escaped); none for a robot HA
// does not show, one without a picture, a picture that is no map, or one
// drawn before he loaded the map he names (it may still be the last one).
func TestRundgangSaugerBild(t *testing.T) {
	_, ohne := rundgangHausTest(t)
	pfad := RundgangPfad + "/sauger/" + robert + "/bild"
	if rec := rundgangReq(t, ohne, "GET", pfad, "", nil); rec.Code != 404 || !strings.Contains(rec.Body.String(), `"satz"`) {
		t.Errorf("no robot: %d %s", rec.Code, rec.Body)
	}
	fake, cfg := rundgangHausTest(t)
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
