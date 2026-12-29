package kinderbild

import (
	"image"
	"image/color"

	"golang.org/x/image/font"
	"golang.org/x/image/vector"
)

// The page of what one hears (owner 2026-12-29): what plays stands at the
// bottom, white on black, as on every other page; above it how loud, and the
// way to the next; above that a book's chapters or a playlist's songs, else
// what else there is to hear.

// RaumFolge are the chapters or songs of what plays, the one at An is on.
type RaumFolge struct {
	Kopf   string // „Kapitel“, „Lieder“
	Zeilen []RaumZeile
	An     int
}

func (b *blatt) medien(r RaumBild, an string, seite, y, ende int) {
	m := r.Musik
	if m != nil && !m.Wartet {
		ende = b.regler(*m, len(r.Timer) > 0, ende)
	}
	switch {
	case an == Hoeren && len(r.Folge.Zeilen) > 0:
		b.folge(r, seite, y, ende)
	case m == nil || !m.Film: // nobody looks for a station beside a film (owner 2026-12-29)
		b.auswahl(r.Auswahl, seite, y, ende)
	case m.Bild != nil:
		g := min(ende-y-24, 320)
		b.cover(image.Rect((Breite-g)/2, y+12, (Breite+g)/2, y+12+g), Ding{Bild: m.Bild})
	}
}

// regler is the row above what plays, and says where it begins. pause: a timer has the bottom, and with it the button there.
func (b *blatt) regler(m RaumMusik, pause bool, ende int) int {
	const hoch = 78
	if !m.Laut && !m.Vor && !pause {
		return ende
	}
	y := ende - hoch
	mitte := float32(y + hoch/2 + 4)
	taste := func(tun string, x int) { b.feld(image.Rect(x-44, y, x+44, y+hoch), tun, "") }
	x := Breite - rand - 30 // from the right: next, pause, the one before
	if m.Vor {
		b.sprung(float32(x), mitte, true)
		taste(Naechste, x)
		x -= 92
	}
	if pause {
		tun := Weiter
		if m.Spielt {
			tun = Pause
		}
		b.zeichen(tun, float32(x), mitte, 32)
		taste(tun, x)
		x -= 92
	}
	if m.Vor {
		b.sprung(float32(x), mitte, false)
		taste(Vorige, x)
		x -= 92
	}
	if m.Laut {
		b.lautsprecher(52, mitte, 0)
		taste(Leiser, 52)
		b.lautsprecher(float32(x-8), mitte, 2)
		taste(Lauter, x-8)
		b.wieLaut(m.Stufe, 104, x-60, int(mitte)-6)
	}
	b.strich(y-2, 1)
	return y - 6
}

// wieLaut is how loud it is, from the quiet sign to the loud one: 0 to 100.
func (b *blatt) wieLaut(prozent, von, zu, y int) {
	const h = 12
	w := float32(zu - von)
	b.flaeche(color.Gray{Y: 190}, func(z *vector.Rasterizer) { kasten(z, float32(von), float32(y), w, h, h/2) })
	if voll := w * float32(min(max(prozent, 0), 100)) / 100; voll >= h {
		b.flaeche(color.Black, func(z *vector.Rasterizer) { kasten(z, float32(von), float32(y), voll, h, h/2) })
	}
}

// folge is the list of what plays, opened where it is; the page's number is one more than the list's, 0 is „where it is“.
func (b *blatt) folge(r RaumBild, seite, y, ende int) {
	const hoch, anderes = 56, "Etwas anderes"
	f := r.Folge
	b.wort(f.Kopf, 26, rand, y+30, color.Black)
	wohin := Sender
	if len(r.Auswahl.Listen) > 0 {
		wohin = r.Auswahl.Listen[0].ID
	}
	w := font.MeasureString(leicht(26), anderes).Ceil()
	b.in(leicht(26), anderes, Breite-rand-w-24, y+30, w, color.Black)
	b.flaeche(color.Black, func(z *vector.Rasterizer) {
		x, m := float32(Breite-rand-13), float32(y+21)
		vieleck(z, x, m-9, x+12, m, x, m+9)
	})
	b.feld(image.Rect(Breite-rand-w-60, y-6, Breite, y+46), Gehe, wohin)
	y += 48
	fuss := ende - 50
	je := max(1, (ende-y)/hoch)
	if len(f.Zeilen) > je {
		je = max(1, (fuss-y)/hoch)
	}
	seiten := (len(f.Zeilen) + je - 1) / je
	if seite--; seite < 0 {
		seite = f.An / je
	}
	seite = min(seite, seiten-1)
	for i, z := range ausschnitt(f.Zeilen, seite, je) {
		schrift, x := leicht(28), rand
		if seite*je+i == f.An {
			schrift = satz(28)
			b.flaeche(color.Black, func(v *vector.Rasterizer) {
				vieleck(v, rand, float32(y+17), rand+17, float32(y+27), rand, float32(y+37))
			})
			x += 28
		} else {
			b.feld(image.Rect(0, y, Breite, y+hoch), Springen, z.ID)
		}
		rechts := font.MeasureString(leicht(24), z.Wann).Ceil()
		b.in(leicht(24), z.Wann, Breite-rand-rechts, y+36, rechts, color.Black)
		b.in(schrift, z.Text, x, y+37, Breite-rand-x-rechts-16, color.Black)
		y += hoch
		b.strich(y-1, 1)
	}
	if seiten > 1 {
		b.blaetternAb(seite, seiten, fuss+27, 1)
	}
}
