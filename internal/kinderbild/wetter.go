package kinderbild

import (
	"image/color"

	"golang.org/x/image/vector"
)

// himmel is Home Assistant's condition as a sign on paper, about 70 wide with
// its middle at x, y; one without a sign draws nothing.
func (b *blatt) himmel(art string, x, y float32) bool {
	switch art {
	case "sunny":
		b.sonne(x, y, 15)
	case "clear-night":
		b.scheibe(color.Black, x-2, y, 25)
		b.scheibe(color.White, x+10, y-8, 21)
	case "partlycloudy":
		b.sonne(x-13, y-12, 11)
		b.wolke(x+5, y+8)
	case "cloudy":
		b.wolke(x, y+2)
	case "fog":
		for n := range 4 {
			i := float32(n)
			b.balken(x-30+6*float32(n%2), y-22+13*i, 54, 6)
		}
	case "rainy", "pouring":
		b.wolke(x, y-8)
		for n := range 3 {
			i := float32(n)
			b.tropfen(x-18+17*i, y+15, 18)
		}
	case "snowy", "snowy-rainy", "hail":
		b.wolke(x, y-8)
		for n := range 5 {
			i := float32(n)
			b.scheibe(color.Black, x-24+12*i, y+18+11*float32(n%2), 3.6)
		}
	case "lightning", "lightning-rainy":
		b.wolke(x, y-8)
		b.flaeche(color.Black, func(z *vector.Rasterizer) {
			vieleck(z, x+5, y+11, x-11, y+25, x-2, y+25, x-7, y+36, x+11, y+21, x+2, y+21)
		})
	case "windy", "windy-variant":
		b.balken(x-32, y-18, 44, 6)
		b.balken(x-32, y-3, 64, 6)
		b.balken(x-32, y+12, 34, 6)
	default:
		return false
	}
	return true
}

func (b *blatt) scheibe(c color.Color, x, y, r float32) {
	b.flaeche(c, func(z *vector.Rasterizer) { kreis(z, x, y, r) })
}

func (b *blatt) balken(x, y, w, h float32) {
	b.flaeche(color.Black, func(z *vector.Rasterizer) { kasten(z, x, y, w, h, min(w, h)/2) })
}

func (b *blatt) sonne(x, y, r float32) {
	b.scheibe(color.Black, x, y, r)
	for _, d := range [][2]float32{{0, 1}, {1, 0}, {0.707, 0.707}, {0.707, -0.707}} {
		for _, s := range []float32{-1, 1} {
			dx, dy := d[0]*s, d[1]*s
			i, a := r+5, r+13
			b.flaeche(color.Black, func(z *vector.Rasterizer) {
				vieleck(z, x+i*dx-2.5*dy, y+i*dy+2.5*dx, x+a*dx-2.5*dy, y+a*dy+2.5*dx, x+a*dx+2.5*dy, y+a*dy-2.5*dx, x+i*dx+2.5*dy, y+i*dy-2.5*dx)
			})
		}
	}
}

// wolke is an outline, so that the sun behind it is covered.
func (b *blatt) wolke(x, y float32) {
	for _, l := range []struct {
		c color.Color
		d float32
	}{{color.Black, 0}, {color.White, 4}} {
		b.scheibe(l.c, x-4, y-7, 18-l.d)
		b.scheibe(l.c, x+16, y+1, 13-l.d)
		b.scheibe(l.c, x-20, y+2, 12-l.d)
		b.flaeche(l.c, func(z *vector.Rasterizer) { kasten(z, x-32+l.d, y-2+l.d, 61-2*l.d, 16-2*l.d, 8-l.d) })
	}
}

func (b *blatt) tropfen(x, y, h float32) {
	b.flaeche(color.Black, func(z *vector.Rasterizer) { vieleck(z, x+2, y, x+7, y, x, y+h, x-5, y+h) })
}

// laenger is a clock with a plus: this timer gets more time.
func (b *blatt) laenger(vorn, grund color.Color, x, y, m float32) {
	b.scheibe(vorn, x-8*m, y, 18*m)
	b.scheibe(grund, x-8*m, y, 14.5*m)
	balken := func(dx, dy, w, h float32) {
		b.flaeche(vorn, func(z *vector.Rasterizer) { kasten(z, x+dx*m, y+dy*m, w*m, h*m, 0) })
	}
	balken(-9.5, -10, 3, 11.5)
	balken(-9.5, -1.5, 10, 3)
	balken(14, -1.75, 15, 3.5)
	balken(19.75, -7.5, 3.5, 15)
}
