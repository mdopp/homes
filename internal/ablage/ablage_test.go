package ablage

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const anna, ben = "00000000000000aa", "00000000000000bb"

func leg(t *testing.T, a *Ablage, wer, n, was string) string {
	t.Helper()
	got, err := a.Legen(wer, n, strings.NewReader(was))
	if err != nil {
		t.Fatalf("%s: %v", n, err)
	}
	return got
}

// Legen, sehen, holen, löschen; ein Name, den es schon gibt, bekommt eine Nummer.
func TestAblage(t *testing.T) {
	a := &Ablage{Dir: t.TempDir(), Platz: 100}
	if n := leg(t, a, anna, "brief.pdf", "eins"); n != "brief.pdf" {
		t.Errorf("the name is %q", n)
	}
	if n := leg(t, a, anna, "Brief.pdf", "zwei"); n != "Brief (2).pdf" {
		t.Errorf("the second one's name is %q", n)
	}
	ds, frei, err := a.Liste(anna)
	if err != nil || len(ds) != 2 || frei != 92 {
		t.Fatalf("list %v, %d free, %v", ds, frei, err)
	}
	f, err := a.Oeffnen(anna, "brief.pdf")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if b, _ := io.ReadAll(f); string(b) != "eins" {
		t.Errorf("read %q", b)
	}
	if err := a.Weg(anna, "brief.pdf"); err != nil {
		t.Fatal(err)
	}
	if err := a.Weg(anna, "brief.pdf"); !errors.Is(err, ErrWeg) {
		t.Errorf("gone twice: %v", err)
	}
	if ds, _, _ := a.Liste(ben); len(ds) != 0 {
		t.Errorf("another friend sees %v", ds)
	}
}

// Kein Name führt aus dem eigenen Ordner, auch kein Verweis darin.
func TestAblageBleibtImOrdner(t *testing.T) {
	dir := t.TempDir()
	a := &Ablage{Dir: dir}
	leg(t, a, ben, "geheim", "x")
	leg(t, a, anna, "meins", "x")
	for _, n := range []string{"", ".", "..", "../" + ben + "/geheim", "/etc/passwd", `..\geheim`, ".versteckt", "a\x00b", "a\nb", " a", strings.Repeat("a", 201), "\xff"} {
		if _, err := a.Legen(anna, n, strings.NewReader("x")); !errors.Is(err, ErrName) {
			t.Errorf("put as %q: %v", n, err)
		}
		if _, err := a.Oeffnen(anna, n); !errors.Is(err, ErrWeg) {
			t.Errorf("read %q: %v", n, err)
		}
		if err := a.Weg(anna, n); !errors.Is(err, ErrWeg) {
			t.Errorf("deleted %q: %v", n, err)
		}
	}
	for _, wer := range []string{"", "..", "../x", ben + "/", strings.ToUpper(ben)} {
		if _, _, err := a.Liste(wer); !errors.Is(err, ErrName) {
			t.Errorf("the folder of %q: %v", wer, err)
		}
	}
	if err := os.Symlink(filepath.Join(dir, ben, "geheim"), filepath.Join(dir, anna, "link")); err != nil {
		t.Fatal(err)
	}
	if f, err := a.Oeffnen(anna, "link"); err == nil {
		f.Close()
		t.Error("a link leads out of the folder")
	}
}

// Ist der Platz voll, bleibt nichts Halbes liegen und das Alte unberührt.
func TestAblageVoll(t *testing.T) {
	a := &Ablage{Dir: t.TempDir(), Platz: 10}
	leg(t, a, anna, "a", "12345")
	if _, err := a.Legen(anna, "b", strings.NewReader("123456")); !errors.Is(err, ErrVoll) {
		t.Errorf("six bytes into five: %v", err)
	}
	leg(t, a, anna, "c", "12345")
	if es, _ := os.ReadDir(filepath.Join(a.Dir, anna)); len(es) != 2 {
		t.Errorf("the folder holds %v", es)
	}
}
