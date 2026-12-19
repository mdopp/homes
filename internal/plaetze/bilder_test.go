package plaetze

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/kontaktantwort"
)

func bild(w, h int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)))
	return b.Bytes()
}

// The similarity takes both points where they were tapped, any turn and
// size; two points on top of each other are no alignment.
func TestNeueAusrichtung(t *testing.T) {
	for _, c := range [][4]complex128{{0, 1, 0.5 + 0.5i, 0.5 + 0.7i}, {0.1 + 0.2i, 0.9 + 0.3i, 0.8 + 0.1i, 0.1 + 0.6i}, {0, 1i, 1, 0}} {
		a, ok := NeueAusrichtung(c[0], c[1], c[2], c[3])
		if !ok {
			t.Fatalf("%v: none", c)
		}
		m := func(p complex128) complex128 { return complex(a.S, 0)*cmplx.Exp(complex(0, a.W))*p + complex(a.X, a.Y) }
		if cmplx.Abs(m(c[0])-c[2]) > 1e-12 || cmplx.Abs(m(c[1])-c[3]) > 1e-12 {
			t.Errorf("%v: %+v puts them at %v, %v", c, a, m(c[0]), m(c[1]))
		}
	}
	if a, _ := NeueAusrichtung(0, 1, 0, 1i); math.Abs(a.W-math.Pi/2) > 1e-12 || a.S != 1 {
		t.Errorf("a quarter turn: %+v", a)
	}
	for _, c := range [][4]complex128{{0.5, 0.51, 0, 1}, {0, 1, 0.3, 0.3 + 0.01i}} {
		if _, ok := NeueAusrichtung(c[0], c[1], c[2], c[3]); ok {
			t.Errorf("%v: too close, yet aligned", c)
		}
	}
}

// Plans and photos stay under the data folder, by names HA gives; a name
// that is no HA id, or a picture that is none, keeps nothing; a new plan
// drops the old one's alignment; nothing is left half written beside them.
func TestBilderStore(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	jetzt := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	for _, n := range []string{"", "../x", "EG", "eg/og", "e g"} {
		if err := s.GrundrissSetzen(n, bild(10, 10), jetzt); !errors.Is(err, ErrName) {
			t.Errorf("plan %q: %v", n, err)
		}
		if _, err := s.FotoSetzen(n, bild(10, 10), jetzt); !errors.Is(err, ErrName) {
			t.Errorf("photo %q: %v", n, err)
		}
	}
	if err := s.GrundrissSetzen("eg", []byte("nichts"), jetzt); !errors.Is(err, kontaktantwort.ErrFoto) {
		t.Errorf("no picture: %v", err)
	}
	if err := s.Ausrichten("eg", Ausrichtung{S: 1}); !errors.Is(err, ErrKeinGrundriss) {
		t.Errorf("aligned without a plan: %v", err)
	}
	if err := s.GrundrissSetzen("eg", bild(300, 100), jetzt); err != nil {
		t.Fatal(err)
	}
	if err := s.Ausrichten("eg", Ausrichtung{Sauger: "vacuum.r", S: 2}); err != nil {
		t.Fatal(err)
	}
	if err := s.GrundrissSetzen("eg", bild(100, 300), jetzt.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	gs, err := s.Grundrisse()
	if g := gs["eg"]; err != nil || g.Breite != 100 || g.Hoehe != 300 || g.Ausrichtung != nil || !g.Stand.Equal(jetzt.Add(time.Hour)) {
		t.Errorf("plan %+v %v", g, err)
	}
	id, err := s.FotoSetzen("kueche", bild(20, 20), jetzt)
	if err != nil || id[:16] != "20261218-090000-" {
		t.Fatalf("photo %q %v", id, err)
	}
	if fs, err := s.Fotos("kueche"); err != nil || len(fs) != 1 || fs[0] != id {
		t.Errorf("photos %v %v", fs, err)
	}
	if fs, err := s.Fotos("bad"); err != nil || len(fs) != 0 {
		t.Errorf("a room without photos: %v %v", fs, err)
	}
	if s.FotoPfad("kueche", "../../plaetze", false) != "" || s.FotoPfad("..", id, false) != "" {
		t.Error("a path outside the photos")
	}
	var alle []string
	_ = filepath.WalkDir(dir, func(p string, _ os.DirEntry, _ error) error { alle = append(alle, p[len(dir):]); return nil })
	want := []string{"", "/grundrisse", "/grundrisse/eg.jpg", "/grundrisse.json", "/raumfotos", "/raumfotos/kueche", "/raumfotos/kueche/" + id + ".jpg", "/raumfotos/kueche/" + id + ".klein.jpg"}
	if len(alle) != len(want) {
		t.Errorf("files %v, want %v", alle, want)
	}
	if err := s.FotoWeg("kueche", id); err != nil {
		t.Fatal(err)
	}
	if err := s.GrundrissWeg("eg"); err != nil {
		t.Fatal(err)
	}
	if err := s.GrundrissWeg("eg"); err != nil {
		t.Errorf("removed twice: %v", err)
	}
	if fs, _ := s.Fotos("kueche"); len(fs) != 0 {
		t.Errorf("photos left %v", fs)
	}
	if gs, _ := s.Grundrisse(); len(gs) != 0 {
		t.Errorf("plans left %v", gs)
	}
}

// Der Platz auf Roberts Karte führt zurück auf den Punkt des Plans, von dem er kam.
func TestAufPlan(t *testing.T) {
	a, _ := NeueAusrichtung(complex(0.1, 0.2), complex(0.8, 0.5), complex(0.4, 0.3), complex(0.2, 1.1))
	a.Seite = 1.7
	for _, g := range []complex128{0, complex(0.3, 0.6), complex(1, 0.75)} {
		k := complex(a.S, 0)*cmplx.Rect(1, a.W)*g + complex(a.X, a.Y)
		if got := a.AufPlan(real(k), imag(k)/a.Seite); cmplx.Abs(got-g) > 1e-9 {
			t.Errorf("%v: back at %v", g, got)
		}
	}
}
