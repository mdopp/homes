package plaetze

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A map's picture is kept per robot and map, its time the picture's; a
// new picture replaces it, the same one writes nothing; a PNG replaces an
// SVG. Removing one map, or every map but the robot's own, leaves the
// rest; a name Homes keeps no file under is refused.
func TestKarteBewahren(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	r, stand := "vacuum.robert", time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	if _, ok := s.KarteBewahrt(r, "1"); ok {
		t.Fatal("kept before any")
	}
	for k, typ := range map[string]string{"1059044456": "image/svg+xml", "Büro oben": "image/png", "422199614": "image/svg+xml"} {
		if err := s.KarteBewahren(r, k, []byte(k), typ, stand); err != nil {
			t.Fatal(k, err)
		}
	}
	kb, ok := s.KarteBewahrt(r, "Büro oben")
	if b, _ := os.ReadFile(kb.Pfad); !ok || kb.Typ != "image/png" || !kb.Stand.Equal(stand) || string(b) != "Büro oben" || filepath.Dir(kb.Pfad) != filepath.Join(dir, "karten", r) {
		t.Fatalf("kept: %+v %v %q", kb, ok, b)
	}
	if err := s.KarteBewahren(r, "Büro oben", []byte("neu"), "image/svg+xml", stand.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if kb, _ := s.KarteBewahrt(r, "Büro oben"); kb.Typ != "image/svg+xml" || !kb.Stand.Equal(stand.Add(time.Hour)) {
		t.Errorf("replaced: %+v", kb)
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "karten", r, "*")); len(m) != 3 {
		t.Errorf("files: %v", m)
	}
	os.WriteFile(filepath.Join(dir, "karten", r, ".halb.svg-1"), nil, 0o600) // one being written
	if err := s.KartenBehalten(r, []string{"1059044456", "Büro oben"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.KarteBewahrt(r, "422199614"); ok {
		t.Error("a map gone stayed")
	}
	if err := s.KarteWeg(r, "1059044456"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.KarteBewahrt(r, "1059044456"); ok {
		t.Error("deleted map stayed")
	}
	if _, ok := s.KarteBewahrt(r, "Büro oben"); !ok {
		t.Error("another map went too")
	}
	if _, err := os.Stat(filepath.Join(dir, "karten", r, ".halb.svg-1")); err != nil {
		t.Error("a picture being written was removed")
	}
	for _, c := range [][3]string{{"../x", "1", "image/png"}, {r, "", "image/png"}, {r, "1", "image/jpeg"}} {
		if err := s.KarteBewahren(c[0], c[1], []byte("x"), c[2], stand); err != ErrName {
			t.Errorf("%v: %v", c, err)
		}
	}
	if err := s.KartenBehalten("vacuum.keiner", nil); err != nil {
		t.Errorf("none kept: %v", err)
	}
}
