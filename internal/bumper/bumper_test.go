package bumper_test

import (
	"context"
	"errors"
	"net/http"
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
	e, err := c.WLAN(context.Background())
	if err != nil || e.Karte != "1" || e.Gemessen != bumperfake.Demo.Gemessen || len(e.Stufen["schwach"]) != 2 || e.Stufen["gut"][0] != [4]float64{8, 8, 50, 40} || e.Leer() {
		t.Fatalf("the map: %+v, %v", e, err)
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
