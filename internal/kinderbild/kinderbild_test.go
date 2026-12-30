package kinderbild

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func dinge(n int) []Ding {
	ds := make([]Ding, n)
	for i := range ds {
		ds[i] = Ding{ID: string(rune('a' + i)), Titel: "Der kleine Drache und das sehr große Abenteuer"}
	}
	return ds
}

// Vier Bilder je Seite; geblättert wird nur, wo es eine Seite gibt, und kein
// Feld liegt auf einem anderen.
func TestCovers(t *testing.T) {
	for name, x := range map[string]struct {
		n, seite int
		tun      string
	}{"nothing": {0, 0, ""}, "one": {1, 0, "oeffnen:a"}, "first page": {6, 0, "oeffnen:a oeffnen:b oeffnen:c oeffnen:d seite:1"},
		"last page": {6, 1, "oeffnen:e oeffnen:f seite:0"}, "past the end": {6, 9, "oeffnen:e oeffnen:f seite:0"}} {
		b, fs := Covers(dinge(x.n), x.seite, nil, false)
		var tun []string
		for _, f := range fs {
			tun = append(tun, f.Tun+":"+f.ID)
		}
		if strings.Join(tun, " ") != x.tun || b.Bounds() != image.Rect(0, 0, Breite, Hoehe) {
			t.Errorf("%s: %v", name, tun)
		}
	}
	for name, fs := range map[string][]Feld{"covers": zweites(Covers(dinge(12), 1, &Stueck{Spielt: true}, false)), "series": zweites(Covers(dinge(12), 1, &Stueck{Spielt: true}, true)),
		"player": zweites(Spielt(Stueck{Ding: dinge(1)[0], Folge: "Eins", Laut: 3, Vor: true, Zurueck: true}))} {
		for i, a := range fs {
			if !a.Wo.In(image.Rect(0, 0, Breite, Hoehe)) || a.Wo.Dx() < 100 || a.Wo.Dy() < 100 {
				t.Errorf("%s: %s is no place for a child's finger: %v", name, a.Tun, a.Wo)
			}
			for _, b := range fs[i+1:] {
				if a.Wo.Overlaps(b.Wo) {
					t.Errorf("%s: %s and %s overlap", name, a.Tun, b.Tun)
				}
			}
		}
	}
}

func zweites(_ *image.Gray, fs []Feld) []Feld { return fs }

// Der Spieler zeigt Pause, solange es spielt, sonst Weiter; vor und zurück nur, wenn es etwas gibt.
func TestSpielt(t *testing.T) {
	for _, spielt := range []bool{true, false} {
		_, fs := Spielt(Stueck{Ding: dinge(1)[0], Spielt: spielt})
		f, ok := Wo(fs, 300, 590)
		if !ok || f.Tun != map[bool]string{true: Pause, false: Weiter}[spielt] {
			t.Errorf("%v: %+v", spielt, f)
		}
		for _, x := range []int{120, 480} {
			if f, ok := Wo(fs, x, 590); ok {
				t.Errorf("nothing is there: %+v", f)
			}
		}
	}
}

// Ein einfarbiges Bild und ein sehr schmales bringen nichts durcheinander.
func TestCoverSonderlinge(t *testing.T) {
	weiss := image.NewUniform(color.White)
	schmal := image.NewGray(image.Rect(0, 0, 1, 900))
	for _, m := range []image.Image{schmal, &image.Uniform{C: weiss.C}} {
		if _, einf := m.(*image.Uniform); einf {
			g := image.NewGray(image.Rect(0, 0, 10, 10))
			for i := range g.Pix {
				g.Pix[i] = 255
			}
			m = g
		}
		Covers([]Ding{{ID: "a", Titel: "", Bild: m}}, 0, nil, false)
	}
	if len(umbruch("", 20, 100)) != 1 || kurz("Donaudampfschifffahrt", 30, 80) == "Donaudampfschifffahrt" {
		t.Error("the words")
	}
}

// Eine Reihe sieht aus wie mehrere Bilder übereinander; in ihr führt das
// Zeichen in der Mitte wieder hinaus, auch wenn es nur eine Seite gibt.
func TestReihe(t *testing.T) {
	ds := dinge(2)
	ds[0].Mehrere = true
	mit, _ := Covers(ds, 0, nil, false)
	ds[0].Mehrere = false
	ohne, _ := Covers(ds, 0, nil, false)
	if bytes.Equal(mit.Pix, ohne.Pix) {
		t.Error("a series looks like one book")
	}
	for n, will := range map[int]string{3: "regal", 12: "seite regal seite"} {
		_, fs := Covers(dinge(n), n/12, nil, true)
		var tun []string
		for _, x := range []int{340, 445, 550} {
			if f, ok := Wo(fs, x, 730); ok {
				tun = append(tun, f.Tun)
			}
		}
		if strings.Join(tun, " ") != will {
			t.Errorf("%d books: %v", n, tun)
		}
	}
	if dir := os.Getenv("SEITEN"); dir != "" {
		ds = nil
		for i, s := range []string{"Die Waldbande", "Drachenfreunde", "Rakete Rosa", "Gute-Nacht-Funk"} {
			ds = append(ds, Ding{ID: s, Titel: s, Mehrere: i < 2})
		}
		baende := []Ding{}
		for i := range 11 {
			baende = append(baende, Ding{ID: string(rune('a' + i)), Titel: "Waldbande " + string(rune('1'+i))})
		}
		alle, _ := Covers(ds, 0, nil, false)
		darin, _ := Covers(baende, 1, &Stueck{Ding: baende[4], Spielt: true}, true)
		for name, m := range map[string]image.Image{"kind-reihen": alle, "kind-reihe": darin} {
			f, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, m)
			f.Close()
		}
	}
}
