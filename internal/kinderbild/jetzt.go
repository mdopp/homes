package kinderbild

import (
	"image"
	"image/color"
	"strings"

	"golang.org/x/image/font"
)

// The bottom of the room's page says the one thing that counts now, large
// enough for two metres (owner 2026-12-29: „der nächste timer ist immer sehr
// klein, obwohl er doch gerade sehr wichtig ist“; gestaltung ADR 0002 rule 30):
// the next timer, else the oven, else what plays. Else it is free: the weather stands beside
// the clock (owner 2026-12-29).

const (
	jetztY = 612        // the black strip's top; the timer never stands higher or lower
	duennH = 46         // what plays, a thin line above the timer
	bis    = Hoehe - 16 // where the part above ends when nothing counts
)

// jetztArt is which of them it is, or "". Where one listens, what plays keeps its button before the oven.
func jetztArt(r RaumBild, an string) string {
	hoert := r.spielt() || r.Musik != nil && istHoeren(an) // there also what is paused
	switch {
	case len(r.Timer) > 0:
		return "timer"
	case r.Ofen != nil && !(hoert && istHoeren(an)):
		return "ofen"
	case hoert:
		return "spielt"
	}
	return ""
}

func (r RaumBild) spielt() bool { return r.Musik != nil && (r.Musik.Spielt || r.Musik.Wartet) }

// daneben is the thin line above it: the oven, else what plays (lied).
func (r RaumBild) daneben(art, an string) (wort string, lied bool) {
	switch {
	case art == "":
	case art != "ofen" && r.Ofen != nil:
		return strings.TrimSuffix(r.Ofen.Gross+" · "+r.Ofen.Klein, " · "), false
	case art != "spielt" && (r.spielt() || r.Musik != nil && istHoeren(an)):
		wort = r.Musik.Titel
		if u := unterTitel(*r.Musik); u != "" {
			wort += " · " + u
		}
		return wort, true
	}
	return "", false
}

// jetzt draws it and says where the part above ends.
func (b *blatt) jetzt(r RaumBild, an string) int {
	art := jetztArt(r, an)
	if art == "" {
		if b.hub > 0 {
			return Hoehe - schildH - 12
		}
		return bis
	}
	oben := jetztY
	duenn, lied := r.daneben(art, an)
	if duenn != "" {
		oben -= duennH
	}
	b.streifen(oben)
	if duenn != "" { // to be read, not to be touched
		x := rand
		if lied {
			b.flaeche(color.White, func(z *pfad) {
				vieleck(z, rand, float32(oben+13), rand+17, float32(oben)+22.5, rand, float32(oben+32))
			})
			x += 30
		}
		b.in(leicht(27), duenn, x, oben+32, Breite-rand-x, color.White)
		b.flaeche(color.Gray{Y: 120}, func(z *pfad) { kasten(z, rand, jetztY, Breite-2*rand, 2, 0) })
	}
	switch art {
	case "timer":
		b.gross(r.Timer)
	case "ofen":
		const w = Breite - 2*rand
		g := passt(r.Ofen.Gross, w, 84, 64, 48, 40)
		b.wort(kurz(r.Ofen.Gross, g, w), g, rand, jetztY+98, color.White)
		b.in(leicht(30), r.Ofen.Klein, rand, jetztY+150-b.hub/2, w, color.White)
	case "spielt":
		b.lied(*r.Musik)
	}
	return oben - 12
}

// lied is what plays, with its button.
func (b *blatt) lied(m RaumMusik) {
	w := Breite - 2*rand
	if !m.Wartet {
		w -= 124
		tun := Weiter
		if m.Spielt {
			tun = Pause
		}
		b.ring(image.Rect(Breite-rand-104, jetztY+42, Breite-rand, jetztY+146))
		b.zeichenIn(color.White, tun, Breite-rand-52, jetztY+94, 34)
		b.feld(image.Rect(Breite-rand-124, jetztY, Breite, Hoehe), tun, "")
	}
	zs := umbruch(m.Titel, 44, w)
	y := jetztY + 82
	if len(zs) > 1 && m.Von == "" {
		b.wort(zs[0], 44, rand, y, color.White)
		zs, y = zs[1:], y+52
	}
	b.wort(kurz(strings.Join(zs, " "), 44, w), 44, rand, y, color.White)
	b.in(leicht(30), unterTitel(m), rand, y+46, w, color.White)
}

func (b *blatt) streifen(oben int) {
	b.flaeche(color.Black, func(z *pfad) { kasten(z, 0, float32(oben), Breite, float32(Hoehe-oben), 0) })
}

// ring is a button's outline on the strip.
func (b *blatt) ring(r image.Rectangle) {
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	b.flaeche(color.White, func(z *pfad) { kasten(z, x, y, w, h, 18) })
	b.flaeche(color.Black, func(z *pfad) { kasten(z, x+4, y+4, w-8, h-8, 14) })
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
			b.flaeche(color.Black, func(z *pfad) { kasten(z, float32(x0), float32(y0), w, h, 16) })
			b.feld(wo, Schalten, d.ID)
		} else {
			b.knopf(wo, "", Schalten, d.ID)
		}
		b.wort(kurz(d.Name, 27, w-32), 27, x0+16, y0+40, vorn)
		b.in(leicht(25), d.Wort, x0+16, y0+72, w-32, vorn)
	}
	b.blaettern(seite, (len(r.Dinge)+je-1)/je, ende-27)
}

// unterTitel is the line below what plays: by whom, the station, and a film's speaker.
func unterTitel(m RaumMusik) string {
	var teile []string
	for _, s := range []string{m.Von, m.Sender} {
		if s != "" {
			teile = append(teile, s)
		}
	}
	if m.Box != "" && !m.Wartet {
		teile = append(teile, "auf "+m.Box)
	}
	return strings.Join(teile, " · ")
}
