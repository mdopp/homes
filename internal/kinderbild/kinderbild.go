// Package kinderbild draws what the e-reader in the children's room shows
// (owner 2026-12-28, homes#647: „den kobo als Podcasts Player und Hörbücher
// im Kinderzimmer“): a finished grey picture and where a finger on it does
// what. The reader itself knows nothing; it shows the picture and says where
// it was touched. Who looks at it cannot read yet, so the covers and the signs
// say everything and the words are for practising. In a room of its own the
// same reader shows the room's page (raum.go).
package kinderbild

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// The Kobo Touch's screen, upright.
const (
	Breite = 600
	Hoehe  = 800
	rand   = 24
	kachel = (Breite - 3*rand) / 2
	leiste = 650 // where the bar below the covers begins
	// JeSeite is how many covers one page holds.
	JeSeite = 4
)

// What a field does.
const (
	Oeffnen  = "oeffnen" // play the thing with this ID
	Seite    = "seite"   // turn to the page ID, "1", "2", …
	Regal    = "regal"   // back to the covers
	Spieler  = "spieler" // to what plays
	Pause    = "pause"
	Weiter   = "weiter"
	Vorige   = "vorige"
	Naechste = "naechste"
	Lauter   = "lauter"
	Leiser   = "leiser"
)

// Feld is where a finger does something; Schild is where its sign hangs, if the
// reader's key does the same.
type Feld struct {
	Wo      image.Rectangle
	Tun, ID string
	Schild  image.Rectangle
}

// Ding is a podcast or a book with its cover; Bild nil: only its name.
type Ding struct {
	ID, Titel string
	Bild      image.Image
	Mehrere   bool    // a series: a finger opens it
	Weit      float64 // how much of it was heard, 0 to 1; 1: all
}

// Stueck is what plays, or is paused.
type Stueck struct {
	Ding
	Folge        string // the episode; "" for a book
	Spielt       bool
	Laut         int       // 0 to Stufen
	Vor, Zurueck bool      // there is a next, an earlier one
	Stelle       float64   // seconds
	Dauer        float64   // 0: nobody knows
	Kapitel      []float64 // where each begins; nil: it has none
	Liste        bool      // there are chapters to choose from
	Andere       bool      // there is more in its series
}

// Stufen is how many steps the loudness has; the last is what the parents allow.
const Stufen = 5

type blatt struct {
	*image.Gray
	felder []Feld
	hub    int // room kept at the bottom for the key's sign
}

func neu() *blatt {
	b := &blatt{Gray: image.NewGray(image.Rect(0, 0, Breite, Hoehe))}
	draw.Draw(b, b.Bounds(), image.White, image.Point{}, draw.Src)
	return b
}

func (b *blatt) feld(r image.Rectangle, tun, id string) {
	b.felder = append(b.felder, Feld{Wo: r, Tun: tun, ID: id})
}

// Wo is the field under x, y; ok false when nothing is there.
func Wo(fs []Feld, x, y int) (Feld, bool) {
	for _, f := range fs {
		if image.Pt(x, y).In(f.Wo) {
			return f, true
		}
	}
	return Feld{}, false
}

// Covers draws what there is to hear, four a page. kopf is the series that is
// open, "" on the first page: the house then stands where the signs are else,
// and a name has two lines, for the volumes differ in it.
func Covers(dinge []Ding, seite int, laeuft *Stueck, kopf string) (*image.Gray, []Feld) {
	b := neu()
	seiten := max(1, (len(dinge)+JeSeite-1)/JeSeite)
	seite = min(max(seite, 0), seiten-1)
	g, links := 212, 60
	if kopf == "" {
		b.oben(KindMedien)
	} else {
		b.kindKopf(kopf)
		g, links = 196, 68
	}
	for i, d := range ausschnitt(dinge, seite, JeSeite) {
		x, y := links+(i%2)*268, 114+(i/2)*268
		r := image.Rect(x, y, x+g, y+g)
		if d.Mehrere {
			b.stapel(r, d)
		} else {
			b.cover(r, d)
		}
		b.gehoert(r, d.Weit)
		if kopf == "" {
			b.mitteIn(24, true, kurz(d.Titel, 24, 252), x+g/2, y+g+30)
		} else {
			teile := umbruch(d.Titel, 22, 244)
			if len(teile) > 2 {
				teile = []string{teile[0], kurz(teile[1]+" "+teile[2], 22, 244)}
			}
			for k, s := range teile {
				s = kurz(s, 22, 244)
				b.zeile(s, 22, x+(g-breit(s, 22))/2, y+g+25+k*26, 244)
			}
		}
		b.feld(image.Rect(x, y, x+g, y+g+40), Oeffnen, d.ID)
	}
	b.unten(laeuft)
	b.weiterblaettern(seite, seiten)
	return b.Gray, b.felder
}

// gehoert says on a cover how far it was heard: a bar, or a tick when it is through.
func (b *blatt) gehoert(r image.Rectangle, weit float64) {
	x, y, w := float32(r.Min.X+16), float32(r.Max.Y-36), float32(r.Dx()-32)
	switch {
	case weit >= 1:
		b.scheibe(color.White, float32(r.Max.X-34), float32(r.Max.Y-34), 28)
		b.scheibe(color.Black, float32(r.Max.X-34), float32(r.Max.Y-34), 24)
		b.haken(color.White, float32(r.Max.X-34), float32(r.Max.Y-34))
	case weit > 0:
		b.bk(color.White, x, y, w, 20, 10)
		b.bk(color.Black, x+3, y+3, w-6, 14, 7)
		b.bk(color.White, x+5, y+5, w-10, 10, 5)
		b.bk(color.Black, x+3, y+3, max(14, (w-6)*float32(weit)), 14, 7)
	}
}

// Spielt draws the one thing that plays: its cover, large, how far it is, and what a hand needs.
func Spielt(s Stueck) (*image.Gray, []Feld) {
	b := neu()
	b.heim()
	g := 380
	if s.Dauer > 0 {
		g = 296
	}
	x := (Breite - g) / 2
	b.cover(image.Rect(x, 24, x+g, 24+g), s.Ding)
	b.mitte(s.Titel, 34, 24+g+44, Breite-2*rand)
	b.mitte(s.Folge, 24, 24+g+80, Breite-2*rand)
	if s.Dauer > 0 {
		b.weit(s, rand, 418, Breite-2*rand, 26)
		x := rand + float32(Breite-2*rand)*float32(min(1, max(0, s.Stelle/s.Dauer))) // a knob: here it can be moved
		x = min(max(x, rand+19), Breite-rand-19)
		b.scheibe(color.White, x, 431, 23)
		b.scheibe(color.Black, x, 431, 19)
		b.feld(image.Rect(0, 402, Breite, 500), Zeit, "")
		b.mitte(rest(s.Dauer-s.Stelle), 24, 478, Breite-2*rand)
	}
	if s.Liste { // beside the cover, for above is the battery's place: the chapters
		for i := range 3 {
			y := float32(152 + i*20)
			b.scheibe(color.Black, 518, y, 5)
			b.linie(color.Black, 534, y, 566, y, 7)
		}
		b.feld(image.Rect(460, 110, Breite, 234), Folgen, "")
	}

	if s.Andere { // on the other side the others of its series, a pile as on the shelf
		for i, c := range []color.Gray{{0xaa}, {0x66}, {}} {
			ein := float32(2-i) * 6
			b.bk(c, 30+ein, 140+float32(i)*9, 60-2*ein, 46, 7)
			if i < 2 {
				b.bk(color.White, 30+ein, 145+float32(i)*9, 60-2*ein, 46, 7)
			}
		}
		b.feld(image.Rect(0, 110, 140, 234), Andere, "")
	}

	tun := map[bool]string{true: Pause, false: Weiter}[s.Spielt]
	b.zeichen(tun, Breite/2, 586, 66)
	b.feld(image.Rect(210, 516, 390, 664), tun, "")
	if s.Zurueck {
		b.sprung(120, 586, false)
		b.feld(image.Rect(40, 516, 205, 664), Vorige, "")
	}
	if s.Vor {
		b.sprung(480, 586, true)
		b.feld(image.Rect(395, 516, 560, 664), Naechste, "")
	}

	b.lautsprecher(84, 732, 0)
	b.lautsprecher(504, 732, 2)
	for i := range Stufen {
		h := 18 + 11*i
		r := image.Rect(180+i*52, 732+31-h, 180+i*52+32, 732+31)
		b.stufe(r, i < s.Laut)
	}
	b.feld(image.Rect(0, 672, 170, Hoehe), Leiser, "")
	b.feld(image.Rect(440, 672, Breite, Hoehe), Lauter, "")
	return b.Gray, b.felder
}

func rest(sekunden float64) string {
	n := int(math.Ceil(sekunden / 60))
	switch {
	case n < 2:
		return "gleich zu Ende"
	case n < 60:
		return "noch " + zahl(n) + " Minuten"
	}
	return "noch " + zahl(n/60) + " Std. " + zahl(n%60) + " Min."
}

// Satz is a page with one sentence, for whoever sets the reader up.
func Satz(titel, text string) *image.Gray {
	b := neu()
	b.haus(Breite/2, 220)
	b.mitte(titel, 38, 330, Breite-2*rand)
	for i, z := range umbruch(text, 26, Breite-4*rand) {
		b.mitte(z, 26, 385+i*36, Breite-2*rand)
	}
	return b.Gray
}

// --- the signs ---

func (b *blatt) flaeche(c color.Color, f func(*pfad)) {
	z := &pfad{}
	f(z)
	z.malen(b, image.NewUniform(c))
}

// pfad is an outline: kept first, so that only the pixels around it are
// worked through, not the whole screen for every stroke.
type pfad struct {
	schritte []schritt
	um       image.Rectangle
}

type schritt struct {
	art byte // m, l, c, z
	p   [6]float32
}

func (z *pfad) dazu(art byte, p ...float32) {
	s := schritt{art: art}
	copy(s.p[:], p)
	z.schritte = append(z.schritte, s)
	for i := 0; i < len(p); i += 2 {
		x, y := int(math.Floor(float64(p[i]))), int(math.Floor(float64(p[i+1])))
		z.um = z.um.Union(image.Rect(x, y, x+2, y+2))
	}
}

func (z *pfad) MoveTo(x, y float32)             { z.dazu('m', x, y) }
func (z *pfad) LineTo(x, y float32)             { z.dazu('l', x, y) }
func (z *pfad) CubeTo(a, b, c, d, x, y float32) { z.dazu('c', a, b, c, d, x, y) }
func (z *pfad) ClosePath()                      { z.dazu('z') }
func (z *pfad) malen(b draw.Image, src image.Image) {
	um := z.um.Intersect(b.Bounds())
	if um.Empty() {
		return
	}
	r := vector.NewRasterizer(um.Dx(), um.Dy())
	x, y := float32(um.Min.X), float32(um.Min.Y)
	for _, s := range z.schritte {
		p := s.p
		switch s.art {
		case 'm':
			r.MoveTo(p[0]-x, p[1]-y)
		case 'l':
			r.LineTo(p[0]-x, p[1]-y)
		case 'c':
			r.CubeTo(p[0]-x, p[1]-y, p[2]-x, p[3]-y, p[4]-x, p[5]-y)
		default:
			r.ClosePath()
		}
	}
	r.Draw(b, um, src, image.Point{})
}

func vieleck(z *pfad, p ...float32) {
	z.MoveTo(p[0], p[1])
	for i := 2; i < len(p); i += 2 {
		z.LineTo(p[i], p[i+1])
	}
	z.ClosePath()
}

func kreis(z *pfad, x, y, r float32) {
	const n = 64
	for i := range n {
		a := 2 * math.Pi * float64(i) / n
		px, py := x+r*float32(math.Cos(a)), y+r*float32(math.Sin(a))
		if i == 0 {
			z.MoveTo(px, py)
		} else {
			z.LineTo(px, py)
		}
	}
	z.ClosePath()
}

// kasten is a box with round corners.
func kasten(z *pfad, x, y, w, h, r float32) {
	const k = 0.5523
	z.MoveTo(x+r, y)
	z.LineTo(x+w-r, y)
	z.CubeTo(x+w-r+k*r, y, x+w, y+r-k*r, x+w, y+r)
	z.LineTo(x+w, y+h-r)
	z.CubeTo(x+w, y+h-r+k*r, x+w-r+k*r, y+h, x+w-r, y+h)
	z.LineTo(x+r, y+h)
	z.CubeTo(x+r-k*r, y+h, x, y+h-r+k*r, x, y+h-r)
	z.LineTo(x, y+r)
	z.CubeTo(x, y+r-k*r, x+r-k*r, y, x+r, y)
	z.ClosePath()
}

// zeichen is a black disc of radius r with the sign for pausing or playing on.
func (b *blatt) zeichen(tun string, x, y, r float32) {
	b.flaeche(color.Black, func(z *pfad) { kreis(z, x, y, r) })
	b.zeichenIn(color.White, tun, x, y, r)
}

func (b *blatt) zeichenIn(c color.Color, tun string, x, y, r float32) {
	b.flaeche(c, func(z *pfad) {
		if tun == Pause {
			kasten(z, x-0.36*r, y-0.42*r, 0.26*r, 0.84*r, 3)
			kasten(z, x+0.10*r, y-0.42*r, 0.26*r, 0.84*r, 3)
			return
		}
		vieleck(z, x-0.28*r, y-0.46*r, x+0.52*r, y, x-0.28*r, y+0.46*r)
	})
}

// pfeil turns the page; one that leads nowhere is not there.
func (b *blatt) pfeil(x, y float32, rechts, da bool) {
	if !da {
		return
	}
	d := map[bool]float32{true: 1, false: -1}[rechts]
	b.flaeche(color.Black, func(z *pfad) { vieleck(z, x-16*d, y-30, x+24*d, y, x-16*d, y+30) })
}

// sprung leads to the next or the earlier episode.
func (b *blatt) sprung(x, y float32, vor bool) {
	d := map[bool]float32{true: 1, false: -1}[vor]
	b.flaeche(color.Black, func(z *pfad) { vieleck(z, x-24*d, y-32, x+22*d, y, x-24*d, y+32) })
	b.flaeche(color.Black, func(z *pfad) { kasten(z, x+27*d-5, y-32, 10, 64, 3) })
}

func (b *blatt) punkt(x, y, r float32, voll bool) {
	b.flaeche(color.Black, func(z *pfad) { kreis(z, x, y, r) })
	if !voll {
		b.flaeche(color.White, func(z *pfad) { kreis(z, x, y, r-2.5) })
	}
}

func (b *blatt) stufe(r image.Rectangle, voll bool) {
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	b.flaeche(color.Black, func(z *pfad) { kasten(z, x, y, w, h, 5) })
	if !voll {
		b.flaeche(color.White, func(z *pfad) { kasten(z, x+3, y+3, w-6, h-6, 3) })
	}
}

// lautsprecher with wellen waves: none is quieter, two is louder.
func (b *blatt) lautsprecher(x, y float32, wellen int) {
	b.flaeche(color.Black, func(z *pfad) {
		vieleck(z, x-26, y-11, x-12, y-11, x+6, y-28, x+6, y+28, x-12, y+11, x-26, y+11)
	})
	for i := range wellen {
		r := float32(20 + 15*i)
		b.bogen(x+4, y, r)
	}
}

func (b *blatt) bogen(x, y, r float32) {
	const n, dick = 20, 6
	b.flaeche(color.Black, func(z *pfad) {
		for i := range 2 * n {
			k, rr := i, r
			if i >= n {
				k, rr = 2*n-1-i, r-dick
			}
			a := -0.85 + 1.7*float64(k)/(n-1)
			px, py := x+rr*float32(math.Cos(a)), y+rr*float32(math.Sin(a))
			if i == 0 {
				z.MoveTo(px, py)
			} else {
				z.LineTo(px, py)
			}
		}
		z.ClosePath()
	})
}

// haus leads back to all the covers.
func (b *blatt) haus(x, y float32) {
	b.flaeche(color.Black, func(z *pfad) {
		vieleck(z, x-34, y, x, y-32, x+34, y, x+24, y, x+24, y+30, x-24, y+30, x-24, y)
	})
	b.flaeche(color.White, func(z *pfad) { kasten(z, x-8, y+6, 16, 24, 2) })
}

// --- covers and words ---

// stapel is a series: its first cover with others behind it.
func (b *blatt) stapel(r image.Rectangle, d Ding) {
	x, y, w := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx())
	for i, grau := range []color.Gray{{0xaa}, {0x66}} {
		ein := float32(2-i) * 11
		b.flaeche(grau, func(z *pfad) { kasten(z, x+ein, y+22-ein, w-2*ein, w-22, 12) })
		b.flaeche(color.White, func(z *pfad) { kasten(z, x+ein, y+22-ein+7, w-2*ein, w-29, 12) })
	}
	b.cover(image.Rect(r.Min.X+11, r.Min.Y+22, r.Max.X-11, r.Max.Y), d)
}

func (b *blatt) cover(r image.Rectangle, d Ding) {
	x, y, w := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx())
	if d.Bild == nil {
		b.flaeche(color.Black, func(z *pfad) { kasten(z, x, y, w, w, 14) })
		zeilen := umbruch(d.Titel, 30, r.Dx()-32)
		for i, s := range zeilen[:min(4, len(zeilen))] {
			b.wort(s, 30, r.Min.X+(r.Dx()-breit(s, 30))/2, r.Min.Y+r.Dy()/2+i*36-(min(4, len(zeilen))-1)*18+10, color.White)
		}
		return
	}
	grau := image.NewGray(image.Rect(0, 0, r.Dx(), r.Dy()))
	xdraw.CatmullRom.Scale(grau, grau.Bounds(), d.Bild, mitteAus(d.Bild.Bounds()), xdraw.Src, nil)
	spreizen(grau)
	maske := image.NewAlpha(grau.Bounds())
	z := &pfad{}
	kasten(z, 0, 0, w, w, 14)
	z.malen(maske, image.Opaque)
	draw.DrawMask(b, r, grau, image.Point{}, maske, image.Point{}, draw.Over)
}

// mitteAus is the largest square in the middle of r.
func mitteAus(r image.Rectangle) image.Rectangle {
	n := min(r.Dx(), r.Dy())
	x, y := r.Min.X+(r.Dx()-n)/2, r.Min.Y+(r.Dy()-n)/2
	return image.Rect(x, y, x+n, y+n)
}

// spreizen uses the paper's whole range from black to white: covers are made
// for lit colours and look flat in sixteen greys.
func spreizen(g *image.Gray) {
	var n [256]int
	for _, p := range g.Pix {
		n[p]++
	}
	rand := len(g.Pix) / 50
	lo, hi := 0, 255
	for s := n[0]; s < rand && lo < 254; s += n[lo] {
		lo++
	}
	for s := n[255]; s < rand && hi > lo+1; s += n[hi] {
		hi--
	}
	for i, p := range g.Pix {
		g.Pix[i] = uint8(min(255, max(0, (int(p)-lo)*255/(hi-lo))))
	}
}

var schrift = func() *opentype.Font {
	f, err := opentype.Parse(gobold.TTF)
	if err != nil {
		panic(err) // compiled in
	}
	return f
}()

func satz(groesse float64) font.Face {
	f, _ := opentype.NewFace(schrift, &opentype.FaceOptions{Size: groesse, DPI: 72, Hinting: font.HintingFull})
	return f
}

func breit(s string, groesse float64) int { return font.MeasureString(satz(groesse), s).Ceil() }

func (b *blatt) wort(s string, groesse float64, x, y int, c color.Color) {
	(&font.Drawer{Dst: b, Src: image.NewUniform(c), Face: satz(groesse), Dot: fixed.P(x, y)}).DrawString(s)
}

// zeile is s in one line of at most w, cut with „…“.
func (b *blatt) zeile(s string, groesse float64, x, y, w int) {
	b.wort(kurz(s, groesse, w), groesse, x, y, color.Black)
}

func breitIn(f font.Face, s string) int { return font.MeasureString(f, s).Ceil() }

// mitteIn writes s with its middle at x.
func (b *blatt) mitteIn(groesse float64, fett bool, s string, x, y int) {
	f := leicht(groesse)
	if fett {
		f = satz(groesse)
	}
	w := breitIn(f, s)
	b.in(f, s, x-w/2, y, w, color.Black)
}

func (b *blatt) mitte(s string, groesse float64, y, w int) {
	s = kurz(s, groesse, w)
	b.wort(s, groesse, (Breite-breit(s, groesse))/2, y, color.Black)
}

func kurz(s string, groesse float64, w int) string { return kurzIn(satz(groesse), s, w) }

func kurzIn(f font.Face, s string, w int) string {
	breit := func(s string) int { return font.MeasureString(f, s).Ceil() }
	if breit(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && breit(string(r)+"…") > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}
