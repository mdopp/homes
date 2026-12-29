package kinderbild

import (
	"image"
	"image/color"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/vector"
)

// The bottom of the room's page says the one thing that counts now, large
// enough for two metres (owner 2026-12-29: „der nächste timer ist immer sehr
// klein, obwohl er doch gerade sehr wichtig ist“; gestaltung ADR 0002 rule 30):
// the next timer, else what plays, else the weather.

const (
	jetztY  = 612 // the black strip's top; the timer never stands higher or lower
	duennH  = 46  // what plays, a thin line above the timer
	wetterY = 684
	bis     = 658 // where the part above the weather ends
)

// jetztArt is which of the three it is; what is open above is not said again.
func jetztArt(r RaumBild, an string) string {
	switch {
	case len(r.Timer) > 0:
		return "timer"
	case r.spielt() && !istHoeren(an):
		return "spielt"
	}
	return "wetter"
}

func (r RaumBild) spielt() bool { return r.Musik != nil && (r.Musik.Spielt || r.Musik.Wartet) }

// jetzt draws it and says where the part above ends.
func (b *blatt) jetzt(r RaumBild, an string) int {
	switch jetztArt(r, an) {
	case "timer":
		oben := jetztY
		if r.spielt() && !istHoeren(an) {
			oben -= duennH
		}
		b.streifen(oben)
		if oben < jetztY { // to be read, not to be touched
			b.flaeche(color.White, func(z *vector.Rasterizer) {
				vieleck(z, rand, float32(oben+13), rand+17, float32(oben)+22.5, rand, float32(oben+32))
			})
			wort := r.Musik.Titel
			if u := unterTitel(*r.Musik); u != "" {
				wort += " · " + u
			}
			b.in(leicht(27), wort, rand+30, oben+32, Breite-2*rand-30, color.White)
			b.flaeche(color.Gray{Y: 120}, func(z *vector.Rasterizer) { kasten(z, rand, jetztY, Breite-2*rand, 2, 0) })
		}
		b.gross(r.Timer)
		return oben - 12
	case "spielt":
		b.streifen(jetztY)
		w := Breite - 2*rand
		if !r.Musik.Wartet {
			w -= 124
			tun := Weiter
			if r.Musik.Spielt {
				tun = Pause
			}
			b.ring(image.Rect(Breite-rand-104, jetztY+42, Breite-rand, jetztY+146))
			b.zeichenIn(color.White, tun, Breite-rand-52, jetztY+94, 34)
			b.feld(image.Rect(Breite-rand-124, jetztY, Breite, Hoehe), tun, "")
		}
		zs := umbruch(r.Musik.Titel, 44, w)
		y := jetztY + 82
		if len(zs) > 1 && r.Musik.Von == "" {
			b.wort(zs[0], 44, rand, y, color.White)
			zs, y = zs[1:], y+52
		}
		b.wort(kurz(strings.Join(zs, " "), 44, w), 44, rand, y, color.White)
		b.in(leicht(30), unterTitel(*r.Musik), rand, y+46, w, color.White)
		return jetztY - 12
	}
	b.wetter(r)
	return bis - b.hub
}

func (b *blatt) streifen(oben int) {
	b.flaeche(color.Black, func(z *vector.Rasterizer) { kasten(z, 0, float32(oben), Breite, float32(Hoehe-oben), 0) })
}

// ring is a button's outline on the strip.
func (b *blatt) ring(r image.Rectangle) {
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	b.flaeche(color.White, func(z *vector.Rasterizer) { kasten(z, x, y, w, h, 18) })
	b.flaeche(color.Black, func(z *vector.Rasterizer) { kasten(z, x+4, y+4, w-8, h-8, 14) })
}

// gross is the next timer, the others in the line below it.
func (b *blatt) gross(ts []RaumTimer) {
	t := ts[0]
	if t.Um { // the reader cannot ring: it says so as large as it can
		name, w := t.Name+"!", Breite-2*rand
		if t.Name == "" {
			name = "Fertig!"
		}
		g := passt(name, w, 88, 64, 44)
		name = kurz(name, g, w)
		b.wort(name, g, (Breite-breit(name, g))/2, jetztY+90, color.White)
		if b.hub > 0 { // the sign over the key says „Weg“
			if s := "Und sag „Stop“"; t.Klingelt {
				b.in(leicht(27), s, (Breite-font.MeasureString(leicht(27), s).Ceil())/2, jetztY+138, Breite, color.White)
			}
			b.feld(image.Rect(0, jetztY, Breite, Hoehe), Weg, t.ID)
			return
		}
		x := (Breite - 220) / 2
		if t.Klingelt { // this device hears only a word, or its own button
			x = rand
			b.in(leicht(29), "Und sag „Stop“", rand+240, jetztY+154, Breite-2*rand-240, color.White)
		}
		b.ring(image.Rect(x, jetztY+112, x+220, jetztY+176))
		b.wort(wortWeg, 32, x+(220-breit(wortWeg, 32))/2, jetztY+155, color.White)
		b.feld(image.Rect(0, jetztY, Breite, Hoehe), Weg, t.ID)
		return
	}
	const w = 420
	b.wort(t.Rest, passt(t.Rest, w, 108, 84, 64, 48), rand, jetztY+106, color.White)
	unter := t.Name
	if unter == "" {
		unter = "Timer"
	}
	if len(ts) > 1 {
		unter += " · danach: "
		if n := ts[1].Name; n != "" {
			unter += n + ", "
		}
		unter += ts[1].Rest
	}
	b.in(leicht(28), unter, rand, jetztY+158-b.hub/2, Breite-2*rand, color.White)
	b.laenger(color.White, color.Black, 506, jetztY+72, 2.4)
	b.feld(image.Rect(0, jetztY, 440, Hoehe), Gehe, Timers)
	b.feld(image.Rect(440, jetztY, Breite, Hoehe), Gehe, Laenger+t.ID)
}

// passt is the largest of the sizes in which s fits into w, else the last.
func passt(s string, w int, groessen ...float64) float64 {
	for _, g := range groessen {
		if breit(s, g) <= w {
			return g
		}
	}
	return groessen[len(groessen)-1]
}

func (b *blatt) wetter(r RaumBild) {
	if r.Draussen == "" && r.Wort == "" {
		return
	}
	wetterY := wetterY - b.hub
	b.strich(wetterY-14, 2)
	x := rand
	if b.himmel(r.Himmel, rand+36, float32(wetterY+56)) {
		x = rand + 100
	}
	if r.Draussen != "" {
		b.wort(r.Draussen, 76, x, wetterY+82, color.Black)
		x += breit(r.Draussen, 76) + 24
	}
	wort := r.Wort
	if wort == "" {
		wort = "draußen"
	}
	b.in(leicht(38), wort, x, wetterY+78, Breite-rand-x, color.Black)
}

// geraete are the room's own things (owner 2026-12-29): black is on, a tap switches.
func (b *blatt) geraete(r RaumBild, seite, y, ende int) {
	if r.Geraete != "" {
		for i, z := range umbruch(r.Geraete, 27, Breite-2*rand) {
			b.in(leicht(27), z, rand, y+32+i*38, Breite-2*rand, color.Black)
		}
		return
	}
	const w, h, luft = 268, 92, 12
	je := 2 * max(1, (ende-y+luft)/(h+luft))
	if len(r.Dinge) > je {
		je = 2 * max(1, (ende-54-y+luft)/(h+luft))
	}
	for i, d := range ausschnitt(r.Dinge, seite, je) {
		x0, y0 := rand+i%2*(w+16), y+i/2*(h+luft)
		wo, vorn := image.Rect(x0, y0, x0+w, y0+h), color.Color(color.Black)
		if d.An {
			vorn = color.White
			b.flaeche(color.Black, func(z *vector.Rasterizer) { kasten(z, float32(x0), float32(y0), w, h, 16) })
			b.feld(wo, Schalten, d.ID)
		} else {
			b.knopf(wo, "", Schalten, d.ID)
		}
		b.wort(kurz(d.Name, 27, w-32), 27, x0+16, y0+40, vorn)
		b.in(leicht(25), d.Wort, x0+16, y0+72, w-32, vorn)
	}
	b.blaettern(seite, (len(r.Dinge)+je-1)/je, ende-27)
}

// unterTitel is the line below what plays: by whom, and the station.
func unterTitel(m RaumMusik) string {
	if m.Von != "" && m.Sender != "" {
		return m.Von + " · " + m.Sender
	}
	return m.Von + m.Sender
}
