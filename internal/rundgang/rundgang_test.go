package rundgang_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/rundgang/rundgangfake"
)

// The Rundgang is there only with its address and its key; an address that is no http(s) is none either.
func TestFromEnv(t *testing.T) {
	for _, c := range []struct {
		url, token string
		da         bool
	}{{"http://host.containers.internal:18640/", "k", true}, {"", "k", false}, {"http://x:1", "", false}, {"ftp://x", "k", false}, {"host:18640", "k", false}} {
		t.Setenv("HOMES_RUNDGANG_URL", c.url)
		t.Setenv("HOMES_RUNDGANG_TOKEN", c.token)
		if got := rundgang.FromEnv(); (got != nil) != c.da || got != nil && got.URL != "http://host.containers.internal:18640" {
			t.Errorf("%q %q: %+v", c.url, c.token, got)
		}
	}
}

// Each refusal of the Rundgang is its own error; a wrong key is none of them.
func TestFehler(t *testing.T) {
	f := rundgangfake.New("k")
	defer f.Close()
	c, ctx := f.Client(), context.Background()
	f.Spiele([]rundgangfake.Schritt{{Stand: rundgang.Stand{Name: "Inkling 2 Mini", I: 1, N: 2}, Dauer: time.Minute}}, rundgang.Raum{})
	if err := c.Starten(ctx, "kueche", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if err := c.Starten(ctx, "bad", []string{"b"}); !errors.Is(err, rundgang.ErrLaeuft) {
		t.Errorf("second start: %v", err)
	}
	if err := c.Sagen(ctx, rundgang.Wort{Raum: "flur", Name: "Sofa", Tun: "urteil", Urteil: "ja"}); !errors.Is(err, rundgang.ErrWeg) {
		t.Errorf("a room never looked at: %v", err)
	}
	f.Setze(rundgang.Sicht{Raeume: map[string]rundgang.Raum{"kueche": {Dinge: []rundgang.Ding{{Name: "Sofa"}}}}})
	if err := c.Sagen(ctx, rundgang.Wort{Raum: "kueche", Name: "Sofa", Tun: "umbenennen", Neu: "a\nb"}); !errors.Is(err, rundgang.ErrName) {
		t.Errorf("a name that is none: %v", err)
	}
	if err := c.Starten(ctx, "kueche", []string{"a"}); !errors.Is(err, rundgang.ErrKeinModell) {
		t.Errorf("no model: %v", err)
	}
	if s, err := c.Sicht(ctx); err != nil || s.Raeume["kueche"].Dinge[0].Name != "Sofa" {
		t.Errorf("the sheet's results: %+v %v", s, err)
	}
	c.Token = "falsch"
	if _, err := c.Sicht(ctx); err == nil || errors.Is(err, rundgang.ErrWeg) {
		t.Errorf("wrong key: %v", err)
	}
}
