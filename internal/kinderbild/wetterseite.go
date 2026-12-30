package kinderbild

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	xdraw "golang.org/x/image/draw"
)

// The weather (owner 2026-12-29): now stands small beside the clock; asked for,
// by a finger there or by voice, it takes the whole page: today and tomorrow by
// the hour, then the days that follow.

// RaumStunde is an hour of today or tomorrow; Regen is „2 mm“ or nothing.
type RaumStunde struct{ Wann, Art, Grad, Regen string }

// RaumTag is one of the days that follow.
type RaumTag struct {
	Name, Art string
	Von, Bis  int
}

// RaumWetter is what is ahead; Leer says why there is nothing.
type RaumWetter struct {
	Heute, Morgen []RaumStunde
	Tage          []RaumTag
	Leer          string
}

// himmelIn is the sign of art at another size than on the page.
func (b *blatt) himmelIn(art string, x, y int, faktor float64) bool {
	const halb = 44
	z := neu()
	if !z.himmel(art, halb, halb) {
		return false
	}
	h := int(halb * faktor)
	xdraw.CatmullRom.Scale(b.Gray, image.Rect(x-h, y-h, x+h, y+h), z.Gray, image.Rect(0, 0, 2*halb, 2*halb), xdraw.Src, nil)
	return true
}

// kopf is the clock, the day and the weather now, inside and outside.
func (b *blatt) kopf(r RaumBild) {
	b.wort(r.Uhr, 96, rand-4, 98, color.Black)
	b.rechts(leicht(27), r.Tag, 38, 290)
	if r.Akku > 0 { // its number is in the menu
		b.akku(r.Akku, float32(Breite-rand-breitIn(leicht(27), r.Tag)-58), 18, 20)
	}
	b.strich(124, 3)
	links := rand - 4 + breit(r.Uhr, 96) + 16
	x := Breite - rand
	if r.Draussen != "" {
		x -= breit(r.Draussen, 50)
		b.wort(r.Draussen, 50, x, 106, color.Black)
		x -= 8
	}
	if r.Himmel != "" && b.himmelIn(r.Himmel, x-32, 86, 0.85) {
		x -= 72
	}
	if s := "innen " + r.Drinnen; r.Drinnen != "" {
		w := breitIn(leicht(24), s)
		if x-14-w < links {
			s = r.Drinnen
			w = breitIn(leicht(24), s)
		}
		b.in(leicht(24), s, x-14-w, 104, w, color.Black)
	}
	if r.Draussen != "" || r.Himmel != "" {
		b.feld(image.Rect(300, 0, Breite, 126), Gehe, Wetter)
	}
}

// ausblick is the page of what is ahead.
func (b *blatt) ausblick(w RaumWetter, y, ende int) {
	if w.Leer != "" {
		for i, z := range umbruch(w.Leer, 27, Breite-2*rand) {
			b.in(leicht(27), z, rand, y+32+i*38, Breite-2*rand, color.Black)
		}
		return
	}
	for _, t := range []struct {
		name string
		zs   []RaumStunde
	}{{"Heute", w.Heute}, {"Morgen", w.Morgen}} {
		if len(t.zs) == 0 || y+stundenH > ende {
			continue
		}
		b.wort(t.name, 26, rand, y+26, color.Black)
		breite := (Breite - 2*rand) / len(t.zs)
		for i, s := range t.zs {
			m := rand + i*breite + breite/2
			b.himmelIn(s.Art, m, y+93, 0.85)
			b.mitteIn(23, false, s.Wann, m, y+58)
			b.mitteIn(32, true, s.Grad, m, y+154)
			b.mitteIn(21, false, s.Regen, m, y+178)
		}
		y += stundenH
	}
	const hoch = 48
	n := min(len(w.Tage), (ende-y)/hoch)
	if n <= 0 {
		return
	}
	b.strich(y-2, 1)
	kalt, warm := w.Tage[0].Von, w.Tage[0].Bis
	for _, t := range w.Tage[:n] {
		kalt, warm = min(kalt, t.Von), max(warm, t.Bis)
	}
	for _, t := range w.Tage[:n] { // how cold and how warm, all days on one scale
		b.in(leicht(27), t.Name, rand, y+35, 150, color.Black)
		b.himmelIn(t.Art, 206, y+25, 0.6)
		von, bis := gradText(t.Von), gradText(t.Bis)
		b.in(leicht(27), von, 310-breitIn(leicht(27), von), y+35, 80, color.Black)
		const links, weit = 326, 176
		je := float32(weit) / float32(max(1, warm-kalt))
		x0, x1 := links+float32(t.Von-kalt)*je, links+float32(t.Bis-kalt)*je
		b.flaeche(color.Gray{Y: 205}, func(z *pfad) { kasten(z, links, float32(y+21), weit, 10, 5) })
		b.flaeche(color.Black, func(z *pfad) { kasten(z, min(x0, links+weit-10), float32(y+21), max(10, x1-x0), 10, 5) })
		b.wort(bis, 27, Breite-rand-breit(bis, 27), y+35, color.Black)
		y += hoch
	}
}

const stundenH = 188

func gradText(n int) string { return strings.Replace(strconv.Itoa(n), "-", "−", 1) + "°" }
