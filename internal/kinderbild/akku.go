package kinderbild

import (
	"image"
	"image/color"
)

// AkkuLeer is from how many percent down a display asks for its charger.
const AkkuLeer = 20

// akku is a battery h high with its left edge at x, filled to p percent.
func (b *blatt) akku(p int, x, y, h float32) {
	w, d := h*2, h/9
	b.bk(color.Black, x, y, w, h, h/4)
	b.bk(color.White, x+d, y+d, w-2*d, h-2*d, h/6)
	b.bk(color.Black, x+w+1, y+h*0.3, h/7, h*0.4, 1)
	b.bk(color.Black, x+2*d, y+2*d, max(d, (w-4*d)*float32(p)/100), h-4*d, 1)
}

// Akku draws the reader's battery at the top right of a child's page with the
// tabs (owner 2026-12-30: „wir sollten wirklich irgendwo den akkustand
// darstellen“); where the time stands there, below it. Behind a sign the page
// keeps to what one came for.
func Akku(m *image.Gray, felder []Feld, p int) {
	tabs, uhr := false, true
	for _, f := range felder {
		if f.Tun == Reiter {
			tabs, uhr = true, uhr && f.ID != KindUhr
		}
	}
	b := &blatt{Gray: m}
	const x = Breite - rand - 58
	switch {
	case !tabs:
	case uhr:
		b.akku(p, x, 80, 26)
	default:
		b.akku(p, x, 32, 26)
		b.mitteIn(20, p <= AkkuLeer, zahl(p)+" %", x+28, 84)
	}
}
