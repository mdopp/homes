package stapel_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/stapel"
	"github.com/mdopp/homes/internal/stapel/stapelfake"
)

func TestFrage(t *testing.T) {
	f := stapelfake.New("geheim")
	defer f.Close()
	c := f.Client("geheim")
	f.Text = "Letzter Scan: heute 17:07"
	if s, err := c.Frage(context.Background(), stapel.Wunsch{Person: "anna", Aktion: stapel.Letzter}); err != nil || s != f.Text {
		t.Fatalf("%q, %v", s, err)
	}
	f.Nein = "Von dir habe ich keinen Scan."
	if s, err := c.Frage(context.Background(), stapel.Wunsch{Person: "ben", Aktion: stapel.Zusammen}); s != "" || err == nil || err.Error() != f.Nein {
		t.Fatalf("a refusal is an error in Dokumente's words: %q, %v", s, err)
	}
	if _, err := f.Client("falsch").Frage(context.Background(), stapel.Wunsch{Person: "anna", Aktion: stapel.Trennen}); !errors.Is(err, stapel.ErrStumm) {
		t.Fatalf("an answer that is none: %v", err)
	}
}

// The scanner is a device of the house: away from home nothing starts,
// while a scan that is there may be put right from anywhere.
func TestStartOnlyAtHome(t *testing.T) {
	f := stapelfake.New("geheim")
	defer f.Close()
	c, bg := f.Client("geheim"), context.Background()
	if _, err := c.Frage(bg, stapel.Wunsch{Person: "anna", Aktion: stapel.Start, Wie: "eins"}); err == nil || len(f.Wuensche()) != 0 {
		t.Fatalf("started without the permission to act: %v, %v", err, f.Wuensche())
	}
	if _, err := c.Frage(daheim.Erlaubt(bg), stapel.Wunsch{Person: "anna", Aktion: stapel.Start, Wie: "eins"}); err != nil || len(f.Wuensche()) != 1 {
		t.Fatalf("at home: %v, %v", err, f.Wuensche())
	}
}

func TestFromEnv(t *testing.T) {
	for _, e := range []struct {
		url, token string
		da         bool
	}{{"", "t", false}, {"http://box:8720", "", false}, {"box:8720", "t", false}, {"http://box:8720/", "t", true}} {
		t.Setenv("HOMES_DOKUMENTE_URL", e.url)
		t.Setenv("HOMES_HAUSHALT_TOKEN", e.token)
		if c := stapel.FromEnv(); (c != nil) != e.da || c != nil && c.URL != "http://box:8720" {
			t.Errorf("%+v: %+v", e, c)
		}
	}
}
