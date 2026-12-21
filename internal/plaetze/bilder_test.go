package plaetze

import (
	"errors"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"testing"
)

// legen keeps files as the Hauskarte kept its pictures before the setup moved to the Rundgang: rel → bytes.
func legen(t *testing.T, dir string, dateien map[string]string) {
	t.Helper()
	for rel, b := range dateien {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(b), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// An alignment reads back as it was kept, the mirror flag with it; one
// kept before the flag existed (no "spiegel") reads as not turned over.
func TestAusrichtungGelesen(t *testing.T) {
	dir := t.TempDir()
	legen(t, dir, map[string]string{GrundrisseFile: `{"keller":{"breite":300,"hoehe":200,"stand":"2026-12-20T09:00:00Z","ausrichtung":{"sauger":"vacuum.r","karte":"4547","s":0.8,"w":-2.5,"x":0.9,"y":0.1,"seite":0.75,"spiegel":true}},` +
		`"eg":{"breite":100,"hoehe":50,"stand":"2026-12-18T09:00:00Z","ausrichtung":{"sauger":"vacuum.r","karte":"1","s":1,"w":0,"x":0,"y":0,"seite":0.5}}}`})
	gs, err := Open(dir).Grundrisse()
	want := Ausrichtung{Sauger: "vacuum.r", Karte: "4547", S: 0.8, W: -2.5, X: 0.9, Y: 0.1, Seite: 0.75, Spiegel: true}
	if err != nil || gs["keller"].Ausrichtung == nil || *gs["keller"].Ausrichtung != want || gs["keller"].Breite != 300 {
		t.Fatalf("kept %+v %v", gs["keller"], err)
	}
	if a := gs["eg"].Ausrichtung; a == nil || a.Spiegel || a.S != 1 {
		t.Errorf("an old alignment: %+v", a)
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

// What Homes still keeps for the Rundgang: a plan only with its picture
// and its line, a room only with photos, never a thumbnail or a stray
// file, never a name that is no HA id; deleting takes the plans, their
// file and every photo, counted, and leaves the rest of the data folder;
// a second time there is nothing, and none is no error.
func TestBilderAltUndWeg(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	if gs, fs, err := s.BilderAlt(); err != nil || len(gs) != 0 || len(fs) != 0 {
		t.Fatalf("an empty folder: %v %v %v", gs, fs, err)
	}
	foto, klein := "20261218-090000-abcdef", "20261218-090000-abcdef.klein"
	legen(t, dir, map[string]string{GrundrisseFile: `{"eg":{"breite":300,"hoehe":100,"stand":"2026-12-18T09:00:00Z","ausrichtung":{"sauger":"vacuum.r","s":2}},"og":{"breite":10,"hoehe":10}}`,
		"grundrisse/eg.jpg": "eg", "grundrisse/keller.jpg": "kein Eintrag", "raumfotos/kueche/" + foto + ".jpg": "k", "raumfotos/kueche/" + klein + ".jpg": "kk",
		"raumfotos/kueche/notiz.txt": "x", "raumfotos/bad/.tmp": "x", "raumfotos/Flur/" + foto + ".jpg": "x", "plaetze.json": "{}"})
	gs, fs, err := s.BilderAlt()
	if err != nil || len(gs) != 1 || gs["eg"].Breite != 300 || gs["eg"].Hoehe != 100 {
		t.Errorf("plans %+v %v", gs, err)
	}
	if len(fs) != 1 || len(fs["kueche"]) != 1 || fs["kueche"][0] != foto {
		t.Errorf("photos %v", fs)
	}
	if p, f, err := s.BilderWeg(); err != nil || p != 1 || f != 1 {
		t.Errorf("deleted %d plans, %d photos: %v", p, f, err)
	}
	for _, rel := range []string{GrundrisseFile, "grundrisse", "raumfotos"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s stays: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "plaetze.json")); err != nil {
		t.Errorf("the places went too: %v", err)
	}
	if p, f, err := s.BilderWeg(); err != nil || p != 0 || f != 0 {
		t.Errorf("a second time: %d %d %v", p, f, err)
	}
	if s.FotoPfad("kueche", "../../plaetze", false) != "" || s.FotoPfad("..", foto, false) != "" {
		t.Error("a path outside the photos")
	}
}
