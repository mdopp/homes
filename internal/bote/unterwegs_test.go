package bote

import (
	"errors"
	"testing"

	"github.com/mdopp/homes/internal/daheim"
)

// The Hermes without a switch is another program with another key: the
// Bote's own address or key under its name would switch the house from
// outside, and is no such Hermes (ADR 0009 §4).
func TestDerLesendeIstNieDerBote(t *testing.T) {
	t.Setenv("HOMES_BOTE_URL", "http://host.containers.internal:8642/v1")
	t.Setenv("HOMES_BOTE_KEY", "k")
	for _, c := range []struct {
		url, key string
		da       bool
	}{
		{"http://host.containers.internal:8648/v1", "lesen", true},
		{"http://host.containers.internal:8648/v1", "", false},
		{"http://host.containers.internal:8648/v1", "k", false},
		{"http://Host.containers.internal:8642/v1", "lesen", false},
		{"http://host.containers.internal:8642", "lesen", false},
		{"", "lesen", false},
		{"ftp://x/v1", "lesen", false},
	} {
		t.Setenv("HOMES_BOTE_UNTERWEGS_URL", c.url)
		t.Setenv("HOMES_BOTE_UNTERWEGS_KEY", c.key)
		b := FromEnv()
		if b == nil || (b.Unterwegs != nil) != c.da {
			t.Errorf("%q %q: %+v", c.url, c.key, b)
		}
	}
}

// Without the permission to act the Bote is not asked, with that Hermes or not.
func TestDerBoteBrauchtDieErlaubnis(t *testing.T) {
	b := &Client{URL: "http://127.0.0.1:1/v1", Key: "k", Unterwegs: &Client{URL: "http://127.0.0.1:1/v1", Key: "l", schaltetNie: true}}
	if _, err := b.Stream(t.Context(), Person{User: "anna"}, "Licht aus", nil); !errors.Is(err, daheim.ErrDraussen) {
		t.Errorf("the Bote without the permission: %v", err)
	}
	if _, err := b.Unterwegs.Stream(t.Context(), Person{User: "anna"}, "Was ist morgen?", nil); err == nil || errors.Is(err, daheim.ErrDraussen) {
		t.Errorf("the Hermes without a switch is asked without it: %v", err)
	}
}
