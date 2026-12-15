package ha_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// An image entity's picture comes with the token, as HA serves it; none
// is ErrNotFound; what is no picture, or too large, is refused.
func TestBild(t *testing.T) {
	fake := hafake.New("tok")
	defer fake.Close()
	fake.AddDeebot("", time.Now())
	c := &ha.Client{URL: fake.URL, Token: "tok"}
	b, typ, err := c.Bild(context.Background(), "image."+hafake.Deebot+"_karte")
	if err != nil || typ != "image/svg+xml" || string(b) != string(hafake.DeebotKarte.Daten) {
		t.Fatalf("map: %q %q %v", b, typ, err)
	}
	if _, _, err := c.Bild(context.Background(), "image.keins"); !errors.Is(err, ha.ErrNotFound) {
		t.Errorf("none: %v", err)
	}
	if _, _, err := (&ha.Client{URL: fake.URL, Token: "falsch"}).Bild(context.Background(), "image."+hafake.Deebot+"_karte"); err == nil {
		t.Error("a wrong token got the map")
	}
	for name, h := range map[string]http.HandlerFunc{
		"html": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<script>"))
		},
		"large": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			w.Write(make([]byte, 5<<20+1))
		},
	} {
		srv := httptest.NewServer(h)
		_, _, err := (&ha.Client{URL: srv.URL, Token: "tok"}).Bild(context.Background(), "image.x")
		srv.Close()
		var he *ha.Error
		if !errors.As(err, &he) || he.Status != http.StatusBadGateway {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// search/related over one connection, each Bezug's answer in its order;
// the registry keeps each entity's translation key.
func TestVerwandtAndKeys(t *testing.T) {
	fake := hafake.New("tok")
	defer fake.Close()
	fake.AddDeebot("", time.Now())
	fake.AddAutomation("a1", "Akku", map[string]any{"triggers": []any{map[string]any{"entity_id": "sensor." + hafake.Deebot + "_batterie"}}})
	c := &ha.Client{URL: fake.URL, Token: "tok"}
	vs, err := c.Verwandt(context.Background(), ha.Bezug{Art: "device", ID: "dev-deebot"}, ha.Bezug{Art: "entity", ID: "vacuum." + hafake.Deebot},
		ha.Bezug{Art: "automation", ID: "automation.a1"})
	if err != nil || len(vs) != 3 {
		t.Fatalf("%v %v", vs, err)
	}
	if strings.Join(vs[0]["automation"], ",") != "automation.a1" || len(vs[1]["automation"]) != 0 || strings.Join(vs[2]["entity"], ",") != "sensor."+hafake.Deebot+"_batterie" {
		t.Errorf("related %v", vs)
	}
	reg, ok := c.CachedRegistry(context.Background())
	if !ok || reg.Keys["sensor."+hafake.Deebot+"_lebensdauer_des_filters"] != "lifespan_filter" || reg.Keys["vacuum."+hafake.Deebot] != "" {
		t.Errorf("keys %v", reg.Keys)
	}
}
