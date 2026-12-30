package main

import (
	"image"
	"image/color"
	"image/draw"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// The few pages the Kobo draws itself: until it knows the network and Homes,
// and when one of them is away. All else is Homes' picture.

// feld is where a finger does something.
type feld struct {
	Wo  image.Rectangle
	Tun string
}

type seite struct {
	Bild   *image.Gray
	Felder []feld
}

func (s seite) tun(p punkt) string {
	for _, f := range s.Felder {
		if image.Pt(p.X, p.Y).In(f.Wo) {
			return f.Tun
		}
	}
	return ""
}

func schrift(ttf []byte, px float64) font.Face {
	f, err := opentype.Parse(ttf)
	if err != nil {
		return nil // the font is compiled in
	}
	g, _ := opentype.NewFace(f, &opentype.FaceOptions{Size: px, DPI: 72, Hinting: font.HintingFull})
	return g
}

var (
	titelSchrift = schrift(gobold.TTF, 42)
	textSchrift  = schrift(goregular.TTF, 27)
	knopfSchrift = schrift(gobold.TTF, 29)
	zahlSchrift  = schrift(gobold.TTF, 46)
	leerSchrift  = schrift(gobold.TTF, 72)
)

const rand = 48

func leer() *image.Gray {
	b := image.NewGray(image.Rect(0, 0, Breite, Hoehe))
	draw.Draw(b, b.Bounds(), image.White, image.Point{}, draw.Src)
	return b
}

func schreiben(b draw.Image, f font.Face, x, y int, s string, c color.Color) {
	d := font.Drawer{Dst: b, Src: image.NewUniform(c), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

func breit(f font.Face, s string) int { return font.MeasureString(f, s).Ceil() }

// umbrechen breaks s at its spaces to lines no wider than px; \n stays one.
func umbrechen(f font.Face, s string, px int) (out []string) {
	for _, absatz := range strings.Split(s, "\n") {
		zeile := ""
		for _, w := range strings.Fields(absatz) {
			if neu := strings.TrimSpace(zeile + " " + w); breit(f, neu) <= px {
				zeile = neu
				continue
			}
			out, zeile = append(out, zeile), w
		}
		out = append(out, zeile)
	}
	return out
}

// text writes s from y down and says where it ended.
func text(b draw.Image, f font.Face, y, hoch int, s string) int {
	for _, l := range umbrechen(f, s, Breite-2*rand) {
		schreiben(b, f, rand, y, l, color.Black)
		y += hoch
	}
	return y
}

func rahmen(b *image.Gray, r image.Rectangle, dick int) {
	draw.Draw(b, r, image.Black, image.Point{}, draw.Src)
	draw.Draw(b, r.Inset(dick), image.White, image.Point{}, draw.Src)
}

func (s *seite) knopf(r image.Rectangle, f font.Face, wort, tun string) {
	rahmen(s.Bild, r, 3)
	schreiben(s.Bild, f, r.Min.X+(r.Dx()-breit(f, wort))/2, r.Min.Y+r.Dy()/2+f.Metrics().CapHeight.Ceil()/2, wort, color.Black)
	s.Felder = append(s.Felder, feld{r, tun})
}

type knopf struct{ Wort, Tun string }

// satz is a page that says something, with its buttons at the bottom.
func satz(titel, worte string, knoepfe ...knopf) seite {
	s := seite{Bild: leer()}
	y := text(s.Bild, titelSchrift, 150, 54, titel)
	text(s.Bild, textSchrift, y+16, 40, worte)
	for i, k := range knoepfe {
		oben := Hoehe - rand - (len(knoepfe)-i)*96 + 16
		s.knopf(image.Rect(rand, oben, Breite-rand, oben+80), knopfSchrift, k.Wort, k.Tun)
	}
	return s
}

// leerSeite stays on the panel when the Kobo has no more power: large, for
// nothing works then (owner 2026-12-30: „bei 0% ändert sich das Bild nicht“).
func leerSeite() seite {
	b := leer()
	rahmen(b, image.Rect(120, 170, 450, 350), 12)
	draw.Draw(b, image.Rect(450, 225, 478, 295), image.Black, image.Point{}, draw.Src)
	draw.Draw(b, image.Rect(144, 194, 168, 326), image.Black, image.Point{}, draw.Src)
	mittig := func(f font.Face, y int, s string) { schreiben(b, f, (Breite-breit(f, s))/2, y, s, color.Black) }
	mittig(leerSchrift, 480, saysLeer)
	mittig(knopfSchrift, 560, "Häng mich ans Ladekabel.")
	mittig(textSchrift, 606, "Dann schieb den Schalter oben.")
	return seite{Bild: b}
}

const (
	zahlLang = 6
	loeschen = "loeschen"
)

// zahlSeite asks for the six digits the phone shows; getippt are there already.
func zahlSeite(getippt, hinweis string) seite {
	s := seite{Bild: leer()}
	y := text(s.Bild, titelSchrift, 84, 50, "Mit Homes verbinden")
	if hinweis == "" {
		hinweis = "Am Handy in Homes: Gäste & Displays, Plus, Ein alter E-Reader. Die Zahl hier eintippen."
	}
	text(s.Bild, textSchrift, y+4, 36, hinweis)
	const platz = 72
	links := (Breite - zahlLang*platz) / 2
	for i := range zahlLang {
		x := links + i*platz
		draw.Draw(s.Bild, image.Rect(x+8, 318, x+platz-8, 322), image.Black, image.Point{}, draw.Src)
		if i < len(getippt) {
			z := getippt[i : i+1]
			schreiben(s.Bild, zahlSchrift, x+(platz-breit(zahlSchrift, z))/2, 306, z, color.Black)
		}
	}
	const w, h, luecke = 156, 92, 12
	x0 := (Breite - 3*w - 2*luecke) / 2
	for i, t := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "", "0", loeschen} {
		if t == "" {
			continue
		}
		x, y := x0+(i%3)*(w+luecke), 356+(i/3)*(h+luecke)
		wort, f := t, zahlSchrift
		if t == loeschen {
			wort, f = "Zurück", textSchrift
		}
		s.knopf(image.Rect(x, y, x+w, y+h), f, wort, t)
	}
	return s
}

// umgekehrt has black and white of r the other way round: the key was pressed.
func umgekehrt(b *image.Gray, r image.Rectangle) *image.Gray {
	c := image.NewGray(b.Bounds())
	copy(c.Pix, b.Pix)
	r = r.Intersect(c.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c.SetGray(x, y, color.Gray{Y: 255 - c.GrayAt(x, y).Y})
		}
	}
	return c
}

// druck marks where the finger was, at once: the answer takes a moment.
func druck(b *image.Gray, p punkt) *image.Gray {
	c := image.NewGray(b.Bounds())
	copy(c.Pix, b.Pix)
	for y := -22; y <= 22; y++ {
		for x := -22; x <= 22; x++ {
			if d := x*x + y*y; d <= 22*22 {
				g := uint8(0)
				if d < 12*12 {
					g = 255
				}
				if q := image.Pt(p.X+x, p.Y+y); q.In(c.Bounds()) {
					c.SetGray(q.X, q.Y, color.Gray{Y: g})
				}
			}
		}
	}
	return c
}

// wachWird says in r that it wakes up: joining the network takes seconds.
func wachWird(b *image.Gray, r image.Rectangle) {
	draw.Draw(b, r, image.White, image.Point{}, draw.Src)
	zeilen := umbrechen(textSchrift, saysWach, r.Dx()-40)
	for i, l := range zeilen {
		schreiben(b, textSchrift, r.Min.X+(r.Dx()-breit(textSchrift, l))/2, r.Min.Y+r.Dy()/2+10+(2*i-len(zeilen)+1)*17, l, color.Black)
	}
}
