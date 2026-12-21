package bumper_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/bumper/bumperfake"
)

func TestWLAN(t *testing.T) {
	f := bumperfake.New()
	defer f.Server.Close()
	c := &bumper.Client{URL: f.Server.URL, Key: bumperfake.Key, HTTP: f.Server.Client()}
	if _, err := c.WLAN(context.Background()); !errors.Is(err, bumper.ErrNochNicht) {
		t.Fatalf("before the first clean: %v, want ErrNochNicht", err)
	}
	f.Setze(&bumperfake.Demo)
	alle, err := c.WLAN(context.Background())
	if err != nil || len(alle) != 1 {
		t.Fatalf("the map: %+v, %v", alle, err)
	}
	if e := alle[0]; e.Karte != "422199614" || e.Gemessen != bumperfake.Demo.Gemessen || len(e.Stufen["schwach"]) != 2 || e.Stufen["gut"][0] != [4]float64{8, 8, 50, 40} || e.Leer() {
		t.Fatalf("the map: %+v", e)
	}
	leer := bumperfake.Ebene{Karte: "7", Stufen: map[string][][4]float64{"gut": nil}}
	f.SetzeAlle(bumperfake.Demo, leer)
	if _, err := c.WLAN(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.SetzeAlle(leer)
	if _, err := c.WLAN(context.Background()); !errors.Is(err, bumper.ErrNochNicht) {
		t.Fatalf("only an empty one: %v, want ErrNochNicht", err)
	}
	f.Status(http.StatusInternalServerError)
	if _, err := c.WLAN(context.Background()); err == nil || errors.Is(err, bumper.ErrNochNicht) {
		t.Fatalf("a failing bumper-wlan: %v, want an error that is not ErrNochNicht", err)
	}
	f.Status(0)
	c.Key = "falsch"
	if _, err := c.WLAN(context.Background()); err == nil || errors.Is(err, bumper.ErrNochNicht) {
		t.Fatalf("a wrong key: %v", err)
	}
	if !(bumper.Ebene{Stufen: map[string][][4]float64{"gut": nil}}).Leer() {
		t.Fatal("no rectangle is an empty map")
	}
}

// bumper-wlan keeps one measurement per map (laib-apps#63): every one, newest
// first, each found by its map's id or its name; one of before, that
// answers only the newest, is that one.
func TestWLANProKarte(t *testing.T) {
	f := bumperfake.New()
	defer f.Server.Close()
	c := &bumper.Client{URL: f.Server.URL, Key: bumperfake.Key, HTTP: f.Server.Client()}
	oben := bumperfake.DemoOben
	oben.Name = "1.OG"
	f.SetzeAlle(bumperfake.Demo, oben)
	alle, err := c.WLAN(context.Background())
	if err != nil || len(alle) != 2 || alle[0].Karte != "422199614" || alle[1].Karte != "1059044456" || alle[1].Name != "1.OG" {
		t.Fatalf("%+v %v", alle, err)
	}
	for karte, want := range map[string]string{"422199614": "422199614", "1059044456": "1059044456", "1.OG": "1059044456", "496172622": "", "": ""} {
		e, ok := bumper.Fuer(alle, karte)
		if ok != (want != "") || e.Karte != want {
			t.Errorf("%q: %+v %v, want %q", karte, e, ok, want)
		}
	}
	vorher := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"mid":"422199614","gemessen":"2026-12-16T10:04:00Z","stufen":{"gut":[[8,8,50,40]]}}`))
	}))
	defer vorher.Close()
	c.URL = vorher.URL
	if alle, err := c.WLAN(context.Background()); err != nil || len(alle) != 1 || alle[0].Karte != "422199614" {
		t.Fatalf("a bumper-wlan of before (the newest only): %+v %v", alle, err)
	}
}

func TestFromEnv(t *testing.T) {
	for _, c := range []struct {
		url, key string
		ok       bool
	}{{"http://host.containers.internal:18743/", "k", true}, {"", "k", false}, {"ftp://x", "k", false}, {"http://x", "", false}} {
		t.Setenv("HOMES_BUMPER_URL", c.url)
		t.Setenv("HOMES_BUMPER_KEY", c.key)
		got := bumper.FromEnv()
		if (got != nil) != c.ok {
			t.Fatalf("%q %q: %+v", c.url, c.key, got)
		}
		if got != nil && got.URL != "http://host.containers.internal:18743" {
			t.Fatalf("the trailing slash stays: %q", got.URL)
		}
	}
}
