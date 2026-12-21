package plaetze

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"testing"
	"time"
)

// Die Karten einer Etage für den Rundgang: die auf sie gelegten, deren
// Bild Homes bewahrt, je Sauger und Karte; eine ohne Bild, eine auf einer
// anderen Etage nicht. Die Größe eines PNG und des PNG in einem SVG; ein
// SVG ohne Bild darin hat keine. Die Kennung ist der Name in Hex.
func TestKartenAuf(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	stand := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	etagen := map[string]map[string]string{}
	png1 := kleinesPNG(t, 152, 224)
	svg := []byte(`<svg viewBox="-69 -102 152 224"><image height="224" href="data:image/png;base64,` + base64.StdEncoding.EncodeToString(kleinesPNG(t, 30, 20)) + `" width="152"/></svg>`)
	for _, c := range []struct {
		v, k, etage string
		bild        []byte
		typ         string
	}{{"vacuum.robert", "1059044456", "keller", svg, "image/svg+xml"}, {"vacuum.robert", "Büro", "keller", png1, "image/png"},
		{"vacuum.robert", "EG", "erdgeschoss", png1, "image/png"}, {"vacuum.robert", "ohne Bild", "keller", nil, ""}, {"vacuum.rosa", "leer", "keller", []byte(`<svg viewBox="0 0 1 1"></svg>`), "image/svg+xml"}} {
		if etagen[c.v] == nil {
			etagen[c.v] = map[string]string{}
		}
		etagen[c.v][c.k] = c.etage
		if c.bild != nil {
			karteLegen(t, dir, c.v, c.k, map[string]string{"image/png": ".png", "image/svg+xml": ".svg"}[c.typ], c.bild, stand)
		}
	}
	j, _ := json.Marshal(etagen)
	legen(t, dir, map[string]string{EtagenFile: string(j)})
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
