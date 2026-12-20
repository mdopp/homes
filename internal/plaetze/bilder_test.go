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

// An alignment is kept as it was given, the mirror flag with it, and read
// back the same; one kept before the flag existed (no "spiegel") reads
// as not turned over; a new plan drops it.
func TestAusrichtungGespeichert(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	if err := s.GrundrissSetzen("keller", bild(300, 200), time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	a := Ausrichtung{Sauger: "vacuum.r", Karte: "4547", S: 0.8, W: -2.5, X: 0.9, Y: 0.1, Seite: 0.75, Spiegel: true}
	if err := s.Ausrichten("keller", a); err != nil {
		t.Fatal(err)
	}
	if gs, err := s.Grundrisse(); err != nil || gs["keller"].Ausrichtung == nil || *gs["keller"].Ausrichtung != a {
		t.Fatalf("kept %+v %v", gs["keller"].Ausrichtung, err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, GrundrisseFile))
	if !bytes.Contains(b, []byte(`"spiegel": true`)) {
		t.Errorf("file %s", b)
	}
	alt := []byte(`{"eg":{"breite":100,"hoehe":50,"stand":"2026-12-18T09:00:00Z","ausrichtung":{"sauger":"vacuum.r","karte":"1","s":1,"w":0,"x":0,"y":0,"seite":0.5}}}`)
	if err := os.WriteFile(filepath.Join(dir, GrundrisseFile), alt, 0o600); err != nil {
		t.Fatal(err)
	}
	if gs, err := s.Grundrisse(); err != nil || gs["eg"].Ausrichtung == nil || gs["eg"].Ausrichtung.Spiegel || gs["eg"].Ausrichtung.S != 1 {
		t.Errorf("an old alignment: %+v %v", gs["eg"].Ausrichtung, err)
	}
}

// Der Platz auf Roberts Karte führt zurück auf den Punkt des Plans, von dem
// er kam, gespiegelt oder nicht; gespiegelt landet er auf der anderen Seite.
func TestAufPlan(t *testing.T) {
	for _, sp := range []bool{false, true} {
		a := Ausrichtung{S: 0.7, W: 1.1, X: 0.4, Y: 0.3, Seite: 1.7, Spiegel: sp}
		for _, g := range []complex128{0, complex(0.3, 0.6), complex(1, 0.75)} {
			q := g
			if sp {
				q = cmplx.Conj(g)
			}
			k := complex(a.S, 0)*cmplx.Rect(1, a.W)*q + complex(a.X, a.Y)
			if got := a.AufPlan(real(k), imag(k)/a.Seite); cmplx.Abs(got-g) > 1e-9 {
				t.Errorf("mirror %v, %v: back at %v", sp, g, got)
			}
		}
	}
	gerade, gespiegelt := Ausrichtung{S: 1, Seite: 1}, Ausrichtung{S: 1, Seite: 1, Spiegel: true}
	if p, q := gerade.AufPlan(0.2, 0.3), gespiegelt.AufPlan(0.2, 0.3); math.Abs(imag(p)-0.3) > 1e-12 || math.Abs(imag(q)+0.3) > 1e-12 || real(p) != real(q) {
		t.Errorf("turned over: %v, %v", p, q)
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
