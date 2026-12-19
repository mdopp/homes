package plaetze

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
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

// Die Karten einer Etage für den Rundgang: die auf sie gelegten, deren
// Bild Homes bewahrt, je Sauger und Karte; eine ohne Bild, eine auf einer
// anderen Etage nicht. Die Größe eines PNG und des PNG in einem SVG; ein
// SVG ohne Bild darin hat keine. Die Kennung ist der Name in Hex.
func TestKartenAuf(t *testing.T) {
	s := Open(t.TempDir())
	stand := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	png1 := kleinesPNG(t, 152, 224)
	svg := []byte(`<svg viewBox="-69 -102 152 224"><image height="224" href="data:image/png;base64,` + base64.StdEncoding.EncodeToString(kleinesPNG(t, 30, 20)) + `" width="152"/></svg>`)
	for _, c := range []struct {
		v, k, etage string
		bild        []byte
		typ         string
	}{{"vacuum.robert", "1059044456", "keller", svg, "image/svg+xml"}, {"vacuum.robert", "Büro", "keller", png1, "image/png"},
		{"vacuum.robert", "EG", "erdgeschoss", png1, "image/png"}, {"vacuum.robert", "ohne Bild", "keller", nil, ""}, {"vacuum.rosa", "leer", "keller", []byte(`<svg viewBox="0 0 1 1"></svg>`), "image/svg+xml"}} {
		if err := s.SetzeEtage(c.v, c.k, c.etage); err != nil {
			t.Fatal(err)
		}
		if c.bild != nil {
			if err := s.KarteBewahren(c.v, c.k, c.bild, c.typ, stand); err != nil {
				t.Fatal(err)
			}
		}
	}
	ks := s.KartenAuf("keller")
	if len(ks) != 3 || ks[0].Karte != "1059044456" || ks[1].Karte != "Büro" || ks[2].Sauger != "vacuum.rosa" {
		t.Fatalf("%+v", ks)
	}
	for i, want := range []struct {
		px [2]int
		ok bool
	}{{[2]int{30, 20}, true}, {[2]int{152, 224}, true}, {[2]int{}, false}} {
		if px, ok := ks[i].Bild.Groesse(); px != want.px || ok != want.ok {
			t.Errorf("%s: %v %v, want %v", ks[i].Karte, px, ok, want)
		}
	}
	if id := KartenID("1059044456"); id != "31303539303434343536" {
		t.Errorf("id %s", id)
	}
	if ks := s.KartenAuf(""); ks != nil {
		t.Errorf("no floor: %+v", ks)
	}
}

func kleinesPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
