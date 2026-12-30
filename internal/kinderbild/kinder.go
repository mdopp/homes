package kinderbild

import (
	"image"
	"image/color"
	"math"
	"strconv"
)

// The child's own pages beside the covers (owner 2026-12-30: „medien/raum/
// wecker tabs … mit etwas mehr icons“): the room's things, the alarm clock
// with its hands, and the chapters of what plays.

// What a field does there.
const (
	Reiter    = "reiter"  // to the page ID: KindMedien, KindRaum, KindUhr
	Folgen    = "folgen"  // its chapters
	Andere    = "andere"  // what else is in its series
	Zeit      = "zeit"    // to that place in what plays: ID is how far, 0 to 1 (Bei)
	WeckAn    = "weckan"  // the alarm on or off
	WeckZeit  = "weckum"  // ID minutes later, or earlier
	WeckTag   = "wecktag" // the day ID, 0 a Sunday, on or off
	WeckSeite = "weckstellen"
	WeckGilt  = "weckfertig" // what was set there holds from now on
	Wach      = "wach"
	Schlummer = "schlummer"
)

// The pages behind the signs at the top.
const (
	KindMedien = "medien"
	KindRaum   = "zimmer"
	KindUhr    = "uhr"
)

// JeListe is how many chapters stand on one page.
const JeListe = 5

// --- signs ---

func (b *blatt) bk(c color.Color, x, y, w, h, r float32) {
	b.flaeche(c, func(z *pfad) { kasten(z, x, y, w, h, r) })
}

func (b *blatt) linie(c color.Color, x0, y0, x1, y1, d float32) {
	l := float32(math.Hypot(float64(x1-x0), float64(y1-y0)))
	nx, ny := (y1-y0)/l*d/2, -(x1-x0)/l*d/2
	b.flaeche(c, func(z *pfad) { vieleck(z, x0+nx, y0+ny, x1+nx, y1+ny, x1-nx, y1-ny, x0-nx, y0-ny) })
	b.scheibe(c, x0, y0, d/2)
	b.scheibe(c, x1, y1, d/2)
}

func (b *blatt) buch(c, g color.Color, x, y float32) {
	for _, d := range []float32{-1, 1} {
		b.flaeche(c, func(z *pfad) { vieleck(z, x+2*d, y-20, x+34*d, y-28, x+34*d, y+20, x+2*d, y+28) })
		for i := range 3 {
			dy := float32(i*12) - 8
			b.linie(g, x+27*d, y+dy-5, x+9*d, y+dy, 3)
		}
	}
}

func (b *blatt) stehlampe(c color.Color, x, y float32) {
	b.flaeche(c, func(z *pfad) { vieleck(z, x-14, y-30, x+14, y-30, x+30, y+2, x-30, y+2) })
	b.bk(c, x-3, y+2, 6, 24, 1)
	b.bk(c, x-18, y+24, 36, 7, 3)
}

// wecker is an alarm clock m times 60 pixels high.
func (b *blatt) wecker(c, g color.Color, x, y, m float32) {
	for _, d := range []float32{-m, m} {
		b.linie(c, x+26*d, y-16*m, x+15*d, y-27*m, 9*m)
		b.linie(c, x+14*d, y+20*m, x+21*d, y+29*m, 6*m)
	}
	b.scheibe(c, x, y+2*m, 25*m)
	b.scheibe(g, x, y+2*m, 18*m)
	b.linie(c, x, y+2*m, x, y-9*m, 4*m)
	b.linie(c, x, y+2*m, x+8*m, y+6*m, 4*m)
}

func (b *blatt) haken(c color.Color, x, y float32) {
	b.linie(c, x-18, y, x-6, y+13, 9)
	b.linie(c, x-6, y+13, x+18, y-14, 9)
}

// The kinds of a room's thing, as they are drawn.
const (
	Deckenlicht = "licht"
	Nachtlicht  = "nacht"
	Sterne      = "sterne"
	Rollo       = "rollo"
	Dose        = "dose"
)

func (b *blatt) ding(art string, c, g color.Color, x, y float32) {
	switch art {
	case Nachtlicht:
		b.scheibe(c, x, y, 44)
		b.scheibe(g, x+20, y-14, 38)
	case Sterne:
		for _, p := range [][3]float32{{0, 0, 40}, {52, -34, 17}, {-50, 26, 14}} {
			var e []float32
			for k := range 10 {
				l := p[2] * []float32{1, 0.42}[k%2]
				s, o := math.Sincos(float64(k) * math.Pi / 5)
				e = append(e, x+p[0]+l*float32(s), y+p[1]-l*float32(o))
			}
			b.flaeche(c, func(z *pfad) { vieleck(z, e...) })
		}
	case Rollo:
		for k := range 5 {
			b.bk(c, x-48, y-46+float32(k)*19, 96, 13, 3)
		}
	case Dose:
		b.bk(c, x-42, y-42, 84, 84, 20)
		b.scheibe(g, x, y, 30)
		b.scheibe(c, x-12, y, 6)
		b.scheibe(c, x+12, y, 6)
	default:
		b.linie(c, x, y-50, x, y-20, 6)
		b.flaeche(c, func(z *pfad) { vieleck(z, x-16, y-22, x+16, y-22, x+52, y+22, x-52, y+22) })
		b.scheibe(c, x, y+26, 14)
	}
}

// --- the parts ---

// Every sign at the top has a place of its own, kept free where it is not shown
// (owner 2026-12-30: „möglichst immer an der gleichen Position … Auch wenn sie
// mal nicht angezeigt werden“): the house, book, lamp, clock, and the battery.
const (
	platzHaus  = 60
	platzTabs  = 186 // the middle one stands in the middle of the page
	platzJe    = 114
	platzHoehe = 56
)

// oben are the three signs, an the one that is open.
func (b *blatt) oben(an string) {
	for i, id := range []string{KindMedien, KindRaum, KindUhr} {
		x := float32(platzTabs + i*platzJe)
		c, g := color.Color(color.Black), color.Color(color.White)
		if id == an {
			b.bk(color.Black, x-52, 14, 104, 84, 18)
			c, g = g, c
		} else {
			b.feld(image.Rect(platzTabs+i*platzJe-57, 0, platzTabs+i*platzJe+57, 108), Reiter, id)
		}
		switch id {
		case KindMedien:
			b.buch(c, g, x, platzHoehe)
		case KindRaum:
			b.stehlampe(c, x, platzHoehe)
		case KindUhr:
			b.wecker(c, g, x, platzHoehe, 1)
		}
	}
}

func (b *blatt) heim() {
	b.haus(platzHaus, platzHoehe)
	b.feld(image.Rect(0, 0, platzTabs-57, 108), Regal, "")
}

// kindKopf is the top of every page behind a sign: the house, always there and
// always the way back, and where one is.
func (b *blatt) kindKopf(titel string) {
	b.heim()
	b.zeile(titel, 34, 130, 68, Breite-rand-130)
}

// Bei is the field f where a finger at x met it: on the bar that says how far
// it is, the finger says how far it shall be.
func (f Feld) Bei(x int) Feld {
	if f.Tun == Zeit {
		f.ID = strconv.FormatFloat(min(1, max(0, float64(x-rand)/float64(Breite-2*rand))), 'f', 4, 64)
	}
	return f
}

const teileMeiste = 14 // more chapters than these are no parts any more, only dust

// weit is how far it is: a part for each chapter, filled up to now.
func (b *blatt) weit(s Stueck, x, y, w, h float32) {
	if s.Dauer <= 0 {
		return
	}
	ab := []float64{0}
	if n := len(s.Kapitel); n > 1 && n <= teileMeiste {
		ab = s.Kapitel
	}
	an := func(sek float64) float32 { return w * float32(min(1, max(0, sek/s.Dauer))) }
	for i, von := range ab {
		bis, luecke := s.Dauer, float32(0)
		if i+1 < len(ab) {
			bis, luecke = ab[i+1], 5
		}
		l := max(h, an(bis)-an(von)-luecke)
		b.bk(color.Black, x+an(von), y, l, h, h/2)
		if s.Stelle < bis {
			b.bk(color.White, x+an(von)+3, y+3, l-6, h-6, h/2-3)
			if s.Stelle > von {
				b.bk(color.Black, x+an(von), y, min(l, max(h, an(s.Stelle)-an(von))), h, h/2)
			}
		}
	}
}

// unten is what plays, below every page: its cover, pause, and how far it is.
func (b *blatt) unten(s *Stueck) {
	if s == nil || s.Dauer <= 0 {
		b.bk(color.Black, rand, leiste, Breite-2*rand, 3, 1)
	} else {
		b.weit(*s, rand, leiste-7, Breite-2*rand, 16)
	}
	if s == nil {
		return
	}
	b.cover(image.Rect(rand, leiste+24, rand+112, leiste+136), s.Ding)
	tun := map[bool]string{true: Pause, false: Weiter}[s.Spielt]
	b.zeichen(tun, 210, leiste+80, 44)
	b.feld(image.Rect(0, leiste, 156, Hoehe), Spieler, "")
	b.feld(image.Rect(156, leiste, 280, Hoehe), tun, "")
}

// weiterblaettern are the arrows on the right of the bar, and between them
// where one is: the page of how many, and a bar with the part that is seen.
func (b *blatt) weiterblaettern(seite, seiten int) {
	if seiten < 2 {
		return
	}
	b.pfeil(336, leiste+80, false, seite > 0)
	b.pfeil(554, leiste+80, true, seite < seiten-1)
	const x, w = 391, 108
	s := zahl(seite+1) + "/" + zahl(seiten)
	b.wort(s, 30, x+(w-breit(s, 30))/2, leiste+78, color.Black)
	b.bk(color.Gray{0xaa}, x, leiste+96, w, 10, 5)
	l := max(16, w/float32(seiten))
	b.bk(color.Black, x+(w-l)*float32(seite)/float32(seiten-1), leiste+96, l, 10, 5)
	if seite > 0 {
		b.feld(image.Rect(284, leiste, 388, Hoehe), Seite, zahl(seite-1))
	}
	if seite < seiten-1 {
		b.feld(image.Rect(500, leiste, Breite, Hoehe), Seite, zahl(seite+1))
	}
}

// --- the pages ---

// KinderRaum draws the things of the child's room, four a page; satz says why there are none.
func KinderRaum(dinge []RaumDing, satz string, seite int, laeuft *Stueck) (*image.Gray, []Feld) {
	b := neu()
	b.oben(KindRaum)
	if len(dinge) == 0 {
		for i, z := range umbruch(satz, 28, Breite-2*rand) {
			b.mitte(z, 28, 340+i*40, Breite-2*rand)
		}
	}
	seiten := max(1, (len(dinge)+JeSeite-1)/JeSeite)
	seite = min(max(seite, 0), seiten-1)
	for i, d := range ausschnitt(dinge, seite, JeSeite) {
		const w, h = 268, 244
		x, y := rand+(i%2)*(w+16), 116+(i/2)*(h+16)
		c, g := color.Color(color.Black), color.Color(color.White)
		b.bk(color.Black, float32(x), float32(y), w, h, 20)
		if d.An {
			c, g = g, c
		} else {
			b.bk(color.White, float32(x+3), float32(y+3), w-6, h-6, 17)
		}
		b.ding(d.Art, c, g, float32(x+w/2), float32(y+88))
		for _, z := range []struct {
			s    string
			g, y int
		}{{d.Name, 28, 182}, {d.Wort, 24, 216}} {
			s := kurz(z.s, float64(z.g), w-24)
			b.wort(s, float64(z.g), x+(w-breit(s, float64(z.g)))/2, y+z.y, c)
		}
		b.feld(image.Rect(x, y, x+w, y+h), Schalten, d.ID)
	}
	b.unten(laeuft)
	b.weiterblaettern(seite, seiten)
	return b.Gray, b.felder
}

// Weck is the alarm as it stands.
type Weck struct {
	An             bool
	Stunde, Minute int
	Tage           [7]bool // Sunday first
	Wann           string  // „morgen, Dienstag“; "": off
}

func (w Weck) um() string { return uhrzeit(w.Stunde, w.Minute) }

func uhrzeit(h, m int) string {
	return strconv.Itoa(h) + ":" + string(rune('0'+m/10)) + string(rune('0'+m%10))
}

// uhr is a clock with hands.
func (b *blatt) uhr(x, y, r float32, h, m int, ziffern float64) {
	b.scheibe(color.Black, x, y, r)
	b.scheibe(color.White, x, y, r*0.965)
	an := func(t, l float64) (float32, float32) {
		s, c := math.Sincos(t * 2 * math.Pi)
		return x + float32(float64(r)*l*s), y - float32(float64(r)*l*c)
	}
	for i := range 60 {
		d := r * 0.012
		if i%5 == 0 {
			d = r * 0.032
		} else if ziffern == 0 {
			continue
		}
		x0, y0 := an(float64(i)/60, 0.93)
		x1, y1 := an(float64(i)/60, 0.89)
		b.linie(color.Black, x0, y0, x1, y1, d)
	}
	if ziffern > 0 {
		for i := 1; i <= 12; i++ {
			px, py := an(float64(i)/12, 0.765)
			b.wort(zahl(i), ziffern, int(px)-breit(zahl(i), ziffern)/2, int(py)+int(ziffern*0.35), color.Black)
		}
	}
	hx, hy := an((float64(h)+float64(m)/60)/12, 0.48)
	b.linie(color.Black, x, y, hx, hy, r*0.068)
	mx, my := an(float64(m)/60, 0.74)
	b.linie(color.Black, x, y, mx, my, r*0.036)
	b.scheibe(color.Black, x, y, r*0.06)
}

// Uhr draws the clock at h:m, in digits small beside it, and the next alarm below.
func Uhr(h, m int, w Weck) (*image.Gray, []Feld) {
	b := neu()
	b.oben(KindUhr)
	s := uhrzeit(h, m)
	b.wort(s, 38, Breite-rand-breit(s, 38), 70, color.Black)
	b.uhr(Breite/2, 376, 252, h, m, 40)
	b.bk(color.Black, rand, leiste, Breite-2*rand, 3, 1)
	// on the left: a second tap on „Fertig“, which is on the right, does nothing here
	b.bk(color.Black, rand, leiste+24, 176, 108, 20)
	b.wort("Stellen", 32, rand+(176-breit("Stellen", 32))/2, leiste+90, color.White)
	b.feld(image.Rect(0, leiste, 212, Hoehe), WeckSeite, "")
	if !w.An {
		b.wort("Kein Wecker", 34, 236, leiste+90, color.Black)
		return b.Gray, b.felder
	}
	b.wecker(color.Black, color.White, 272, leiste+76, 1.3)
	b.wort(w.um(), 60, 330, leiste+78, color.Black)
	b.wort(kurz(w.Wann, 24, Breite-rand-330), 24, 330, leiste+116, color.Black)
	return b.Gray, b.felder
}

func (b *blatt) schalter(an bool, x, y float32, c, g color.Color) {
	b.bk(c, x, y, 96, 52, 26)
	if !an {
		b.bk(g, x+4, y+4, 88, 44, 22)
		b.scheibe(c, x+26, y+26, 16)
		return
	}
	b.scheibe(g, x+70, y+26, 18)
}

// WeckStellen is where a child sets the alarm: hours, minutes, days. Nothing
// holds before „Fertig“, so a finger that slipped in changes nothing.
func WeckStellen(w Weck) (*image.Gray, []Feld) {
	b := neu()
	b.kindKopf("Wecker stellen")
	b.uhr(Breite/2, 246, 74, w.Stunde, w.Minute, 0)
	for i, wert := range []string{strconv.Itoa(w.Stunde), uhrzeit(0, w.Minute)[2:]} {
		x, schritt := 118+i*364, []int{60, 5}[i]
		for _, d := range []int{1, -1} {
			y := float32(246 - 104*d)
			b.flaeche(color.Black, func(z *pfad) {
				vieleck(z, float32(x-42), y+float32(18*d), float32(x+42), y+float32(18*d), float32(x), y-float32(26*d))
			})
			b.feld(image.Rect(x-118, 204-96*d, x+118, 300-96*d), WeckZeit, strconv.Itoa(d*schritt))
		}
		b.wort(wert, 100, x-breit(wert, 100)/2, 282, color.Black)
	}
	for i := range 7 {
		tag, x := (i+1)%7, rand+i*80
		c := color.Color(color.Black)
		b.bk(color.Black, float32(x), 424, 72, 92, 16)
		if w.Tage[tag] {
			c = color.White
		} else {
			b.bk(color.White, float32(x+3), 427, 66, 86, 13)
		}
		s := []string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"}[tag]
		b.wort(s, 30, x+(72-breit(s, 30))/2, 481, c)
		b.feld(image.Rect(x-4, 416, x+76, 524), WeckTag, zahl(tag))
	}
	wann := "Der Wecker bleibt aus."
	if w.Wann != "" {
		wann = "Klingelt " + w.Wann + "."
	}
	b.mitte(wann, 26, 564, Breite-2*rand)
	b.mitte("Tippe auf „Fertig“, dann gilt es.", 24, 602, Breite-2*rand)
	wort := "Aus"
	if w.An {
		wort = "An"
	}
	b.wecker(color.Black, color.White, 74, 703, 1.3)
	b.schalter(w.An, 136, 677, color.Black, color.White)
	b.wort(wort, 32, 250, 714, color.Black)
	b.feld(image.Rect(0, 630, 330, Hoehe), WeckAn, "")
	b.bk(color.Black, 356, 636, 220, 136, 24)
	b.haken(color.White, 466, 686)
	b.wort("Fertig", 32, 466-breit("Fertig", 32)/2, 748, color.White)
	b.feld(image.Rect(346, 630, Breite, Hoehe), WeckGilt, "")
	return b.Gray, b.felder
}

// Klingelt draws the alarm while it goes.
func Klingelt(gruss string, h, m int) (*image.Gray, []Feld) {
	b := neu()
	s := uhrzeit(h, m)
	b.wort(s, 38, Breite-rand-breit(s, 38), 70, color.Black)
	b.wecker(color.Black, color.White, Breite/2, 230, 4.6)
	b.mitte(gruss, 46, 450, Breite-2*rand)
	b.bk(color.Black, rand, 500, Breite-2*rand, 150, 24)
	b.wort("Ich bin wach", 44, (Breite-breit("Ich bin wach", 44))/2, 590, color.White)
	b.feld(image.Rect(0, 490, Breite, 660), Wach, "")
	b.knopf(image.Rect(rand, 676, Breite-rand, 780), "Noch 5 Minuten", Schlummer, "")
	return b.Gray, b.felder
}

// Zeile is a chapter.
type Zeile struct {
	ID, Text string
	Gehoert  bool
}

// Liste draws the chapters of s, an the one that plays; seite below 0 is its page.
func Liste(s Stueck, zs []Zeile, an, seite int) (*image.Gray, []Feld) {
	b := neu()
	b.kindKopf(s.Titel)
	if seite < 0 {
		seite = an / JeListe
	}
	seiten := max(1, (len(zs)+JeListe-1)/JeListe)
	seite = min(seite, seiten-1)
	tun := map[bool]string{true: Pause, false: Weiter}[s.Spielt]
	for i, z := range ausschnitt(zs, seite, JeListe) {
		n, y, c := seite*JeListe+i, 130+i*102, color.Color(color.Black)
		r, x := image.Rect(rand, y, Breite-rand, y+92), 50
		if n == an {
			c = color.White
			b.bk(color.Black, rand, float32(y), Breite-2*rand, 92, 16)
			b.zeichenIn(color.White, tun, 536, float32(y+46), 34)
			b.feld(r, tun, "")
		} else {
			b.feld(r, Springen, z.ID)
			if z.Gehoert {
				b.haken(c, 536, float32(y+46))
			}
		}
		b.wort(zahl(n+1), 40, x, y+60, c)
		x += 22 + max(40, breit(zahl(n+1), 40))
		teile := umbruch(z.Text, 26, 500-x)
		if len(teile) > 2 {
			teile = []string{teile[0], kurz(teile[1]+" "+teile[2], 26, 500-x)}
		}
		for k, t := range teile {
			b.wort(kurz(t, 26, 500-x), 26, x, y+55+k*32-(len(teile)-1)*16, c)
		}
	}
	b.unten(&s)
	b.weiterblaettern(seite, seiten)
	return b.Gray, b.felder
}

// Ruht draws on a finished page that the reader sleeps, and says where: there
// it writes itself that it wakes up. The page fades behind a white chequerboard
// (owner 2026-12-30: „fast alles erkennbar, aber definitiv ein anderes bild“),
// of single dots: with larger squares small text frays. Over it lies the moon,
// large: nothing can be done here now but wake it.
func Ruht(m *image.Gray) image.Rectangle {
	for y := range Hoehe {
		for x := range Breite {
			if (x+y)%2 == 0 {
				m.SetGray(x, y, color.Gray{Y: 255})
			}
		}
	}
	const x, y = Breite / 2, Hoehe / 2
	b := &blatt{Gray: m}
	b.scheibe(color.White, x, y, 288)
	b.scheibe(color.Black, x, y, 276)
	b.scheibe(color.White, x, y, 268)
	b.scheibe(color.Black, x-14, y-70, 136)
	b.scheibe(color.White, x+50, y-112, 116)
	b.mitteIn(44, true, "Ich schlafe", x, y+132)
	b.mitteIn(26, false, "Der Schalter oben weckt mich", x, y+176)
	return image.Rect(x-184, y+84, x+184, y+190)
}
