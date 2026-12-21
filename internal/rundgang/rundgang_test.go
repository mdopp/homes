package rundgang_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/rundgang/rundgangfake"
)

// The Rundgang from the environment: both set and an http(s) address, else none.
func TestFromEnv(t *testing.T) {
	for _, c := range []struct {
		url, token string
		da         bool
	}{{"http://host.containers.internal:18640/", "k", true}, {"", "k", false}, {"http://x", "", false}, {"ftp://x", "k", false}, {"x", "k", false}} {
		t.Setenv("HOMES_RUNDGANG_URL", c.url)
		t.Setenv("HOMES_RUNDGANG_TOKEN", c.token)
		if c2 := rundgang.FromEnv(); (c2 != nil) != c.da || c2 != nil && c2.URL != "http://host.containers.internal:18640" {
			t.Errorf("%+v: %+v", c, c2)
		}
	}
}

// The house as the Rundgang serves it, each floor's name, plan and maps,
// a map laid on the plan with its Lage; a Rundgang of before (no name, no
// plan, no Lage) read as well; a picture with its type; one it does not have, or a name that is none,
// ErrKeinBild; a wrong key and a Rundgang that fails are errors.
func TestHauskarteUndBild(t *testing.T) {
	rg := rundgangfake.New()
	defer rg.Close()
	stand := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	rg.Setze(rundgang.Haus{Etagen: []rundgang.Etage{{ID: "eg", Name: "Erdgeschoss", Karten: []rundgang.Karte{{Sauger: "vacuum.robert", Karte: "EG", Typ: "image/png", Stand: stand, Px: [2]int{3, 2},
		Bild: rundgangfake.Pfad("vacuum.robert", "EG"), Lage: &[6]float64{12, 0, 0, 0, -8, 8}}}}}})
	rg.Legen("vacuum.robert", "EG", rundgangfake.Bild{Typ: "image/png", Daten: []byte("png")})
	c := rg.Client()
	h, err := c.Hauskarte(t.Context())
	e, ok := h.Von("eg")
	if err != nil || !ok || len(e.Karten) != 1 || e.Karten[0].Bild != "/intern/hauskarte/karte/vacuum.robert/4547" || !e.Karten[0].Stand.Equal(stand) || e.Name != "Erdgeschoss" ||
		e.Karten[0].Lage == nil || e.Karten[0].Lage[4] != -8 || e.Zeichnung != nil {
		t.Fatalf("%+v %v", h, err)
	}
	if _, ok := h.Von("og"); ok {
		t.Error("a floor it does not name")
	}
	if err := json.Unmarshal([]byte(zeichnungJSON), &h); err != nil {
		t.Fatal(err)
	}
	z := h.Etagen[0].Zeichnung
	if h.Etagen[0].Name != "1 OG" || z == nil || z.HAEtage != "og" || z.Rahmen != [4]float64{-1, 0, 11.5, 8} || len(z.Raeume) != 2 || z.Raeume[0].Etikett == nil || *z.Raeume[0].Etikett != (rundgang.Punkt{2, 3}) ||
		z.Raeume[1].Etikett != nil || z.Raeume[1].Art != "draussen" || z.Waende[0].D != 0.24 || z.Geraete[0].AY != 7 || z.Treppen[0].Umriss[2] != (rundgang.Punkt{1, 1}) || len(z.Moebel) != 1 || z.Hash != "ab" {
		t.Errorf("the plan: %+v", z)
	}
	alt := rundgang.Haus{}
	if err := json.Unmarshal([]byte(`{"etagen":[{"id":"eg","karten":[{"sauger":"vacuum.robert","karte":"EG"}],"plaetze":{"light.kueche":{"x":0.4,"y":0.2,"karte":"EG"}}}]}`), &alt); err != nil ||
		alt.Etagen[0].Name != "" || alt.Etagen[0].Zeichnung != nil || alt.Etagen[0].Karten[0].Lage != nil {
		t.Errorf("a Rundgang of before: %+v %v", alt, err)
	}
	if b, typ, err := c.Bild(t.Context(), "vacuum.robert", "4547"); err != nil || typ != "image/png" || string(b) != "png" {
		t.Errorf("picture: %q %q %v", b, typ, err)
	}
	for _, n := range [][2]string{{"vacuum.robert", "4f47"}, {"vacuum.robert", "4547/../x"}, {"light.x", "4547"}, {"vacuum.robert", "4G"}} {
		if _, _, err := c.Bild(t.Context(), n[0], n[1]); !errors.Is(err, rundgang.ErrKeinBild) {
			t.Errorf("%v: %v", n, err)
		}
	}
	falsch := *c
	falsch.Token = "falsch"
	if _, err := falsch.Hauskarte(t.Context()); err == nil {
		t.Error("a wrong key answered")
	}
	rg.Status(http.StatusServiceUnavailable)
	if _, err := c.Hauskarte(t.Context()); err == nil || errors.Is(err, rundgang.ErrKeinBild) {
		t.Errorf("failing: %v", err)
	}
}

// zeichnungJSON is a floor as the contract (round 7) has the Rundgang send it.
const zeichnungJSON = `{"etagen":[{"id":"og","name":"1 OG","karten":[],"zeichnung":{"etage":"1_og","ha_etage":"og","name":"1 OG","rahmen":[-1,0,11.5,8],
"raeume":[{"umriss":[[0,0],[4,0],[4,6]],"art":"raum","name":"Büro","area":"buero","etikett":[2,3]},{"umriss":[[5,0],[6,0],[6,1]],"art":"draussen","name":"Schuppen","area":"","etikett":null}],
"treppen":[{"umriss":[[0,0],[1,0],[1,1],[0,1]]}],"waende":[{"a":[0,0],"b":[4,0],"d":0.24}],"moebel":[{"umriss":[[1,1],[2,1],[2,2]]}],
"geraete":[{"entity":"light.buero","art":"lampe","x":2,"y":6.5,"ax":2,"ay":7}],"hash":"ab"}}]}`
