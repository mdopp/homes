package rundgang_test

import (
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

// The house as the Rundgang serves it, each floor's maps and places; a
// picture with its type; one it does not have, or a name that is none,
// ErrKeinBild; a wrong key and a Rundgang that fails are errors.
func TestHauskarteUndBild(t *testing.T) {
	rg := rundgangfake.New()
	defer rg.Close()
	stand := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	rg.Setze(rundgang.Haus{Etagen: []rundgang.Etage{{ID: "eg", Karten: []rundgang.Karte{{Sauger: "vacuum.robert", Karte: "EG", Typ: "image/png", Stand: stand, Px: [2]int{3, 2}, Bild: rundgangfake.Pfad("vacuum.robert", "EG")}},
		Plaetze: map[string]rundgang.Platz{"light.kueche": {X: 0.4, Y: 0.2, Karte: "EG"}}}}})
	rg.Legen("vacuum.robert", "EG", rundgangfake.Bild{Typ: "image/png", Daten: []byte("png")})
	c := rg.Client()
	h, err := c.Hauskarte(t.Context())
	e, ok := h.Von("eg")
	if err != nil || !ok || len(e.Karten) != 1 || e.Karten[0].Bild != "/intern/hauskarte/karte/vacuum.robert/4547" || !e.Karten[0].Stand.Equal(stand) || e.Plaetze["light.kueche"].X != 0.4 {
		t.Fatalf("%+v %v", h, err)
	}
	if _, ok := h.Von("og"); ok {
		t.Error("a floor it does not name")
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
