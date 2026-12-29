package kinderbild

import (
	"image"
	"image/color"
	"image/draw"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// The room's page for a reader that only shows pictures (owner 2026-12-29:
// „die räume sollten mit dem kobo genau so klar kommen wie mit einem handy wie
// mit einem tablet“): what the tablet there shows, on paper.

// What a field of the room's page does, besides Seite.
const (
	Haken    = "haken"    // the thing ID is bought
	Mehr     = "mehr"     // ID minutes more for the timer whose page it is
	Weg      = "weg"      // the timer ID is over
	Stellen  = "timer"    // a new one of ID minutes
	Gehe     = "gehe"     // to the page ID: "", Menue, Timers, Rezepte, or a recipe's number
	Raumist  = "raum"     // it stands in the room ID
	Menue    = "menue"    // what is not needed all the time (owner 2026-12-29: „hinter menu verstecken wie auf dem tablet“)
	Hoeren   = "hoeren"   // what plays in the room, else what could
	Termine  = "termine"  // the dates
	Laenger  = "laenger:" // and a timer's ID: by how much?
	Einkauf  = "einkauf"  // the shopping list
	Hinzu    = "hinzu"    // what is often bought, to put on it
	Drauf    = "drauf"    // the thing named ID goes on the list
	Timers   = "timers"   // the page to set one
	Rezepte  = "rezepte"  // the recipes' page
	Zimmer   = "zimmer"   // the room's own lamps, blinds and plugs
	Schalten = "schalten" // the thing ID goes on or off, up or down
	NeuTimer = "neutimer" // the page to set one, while others run
	Spielen  = "spielen"  // the thing ID begins on the room's speaker
	Minute   = "minute"   // one minute more for the timer ID
	Licht    = "licht"    // the room's lamps, all of them, LichtAn or LichtAus
	LichtAn  = "an"
	LichtAus = "aus"

	// The lists of what there is to hear.
	Playlists = "playlists" // of whom the display belongs to, with the next two
	Buecher   = "buecher"
	Podcasts  = "podcasts"
	Sender    = "sender"
	Boxen     = "boxen" // the room's speakers
	Box       = "box"   // one of them
)

// RaumMusik is what plays in the room; Vor: there is a next song and one before; Laut: it can be louder.
type RaumMusik struct {
	Titel, Von        string
	Sender, Box       string      // whose song it is, and the speaker
	Stufe             int         // how loud, 0 to 100, where Laut
	Bild              image.Image // nil: none
	Spielt, Vor, Laut bool
	Film              bool // from the television or another app, and no music
	Wartet            bool // it was only just asked for, or did not begin: Von says which, and there is nothing to steer
}

// RaumAuswahl is what there is to hear: the household's stations. A display in
// a shared room is nobody's (owner 2026-12-29), so nobody's playlists, and no
// audiobook, whose place would be somebody's.
type RaumAuswahl struct {
	Zeilen  []RaumZeile
	Leer    string      // instead of an empty list
	Box     string      // where it plays
	Mehrere bool        // there is a choice of speakers
	Listen  []RaumZeile // the kinds there are, where the display belongs to a person; none: only stations
	An      string      // the one that is open
}

// RaumBild is what is known of the room now.
type RaumBild struct {
	Uhr, Tag, Name            string
	Musik                     *RaumMusik
	Auswahl                   RaumAuswahl // where no music is shown
	Timer                     []RaumTimer
	Heute, Morgen             []RaumZeile
	Kalender                  string // instead of both, when it does not answer
	Einkauf                   []RaumZeile
	Liste                     string   // instead of the list, when there is nothing or no answer
	Haus                      []string // the power, and what plays elsewhere: behind the menu
	Dinge                     []RaumDing
	Geraete                   string // instead of the things, when there is none or no answer
	Himmel, Draussen, Wort    string // Home Assistant's condition, „8°“ and „Regen“, or nothing
	Drinnen                   string // „21°“ where the room has a thermometer
	WetterHeute, WetterMorgen string
	Taste                     bool   // the reader has a key: say what it does
	Licht                     string // LichtAn: a lamp of the room is on; "": it has none
}

// RaumDing is a lamp, a blind or a plug of the room; Wort says how it is.
type RaumDing struct {
	ID, Name, Wort string
	An             bool
}

// RaumTimer is one with what is left in words; Um: it rang. Klingelt: a voice device in the room rings, which only listens to a word.
type RaumTimer struct {
	ID, Name, Rest string
	Um, Klingelt   bool
}

// RaumZeile is a date with its time, or a thing with its ID.
type RaumZeile struct{ ID, Wann, Text string }

var duenn = func() *opentype.Font {
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		panic(err) // compiled in
	}
	return f
}()

func leicht(groesse float64) font.Face {
	f, _ := opentype.NewFace(duenn, &opentype.FaceOptions{Size: groesse, DPI: 72, Hinting: font.HintingFull})
	return f
}

// in writes s with f from x on, cut to w.
func (b *blatt) in(f font.Face, s string, x, y, w int, c color.Color) {
	(&font.Drawer{Dst: b, Src: image.NewUniform(c), Face: f, Dot: fixed.P(x, y)}).DrawString(kurzIn(f, s, w))
}

func (b *blatt) rechts(f font.Face, s string, y, w int) {
	s = kurzIn(f, s, w)
	b.in(f, s, Breite-rand-font.MeasureString(f, s).Ceil(), y, w, color.Black)
}

func (b *blatt) strich(y, dick int) {
	draw.Draw(b, image.Rect(rand, y, Breite-rand, y+dick), image.Black, image.Point{}, draw.Src)
}

func (b *blatt) knopf(r image.Rectangle, wort string, tun, id string) {
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	b.flaeche(color.Black, func(z *vector.Rasterizer) { kasten(z, x, y, w, h, 14) })
	b.flaeche(color.White, func(z *vector.Rasterizer) { kasten(z, x+3, y+3, w-6, h-6, 11) })
	b.wort(wort, 28, r.Min.X+(r.Dx()-breit(wort, 28))/2, r.Min.Y+r.Dy()/2+10, color.Black)
	b.feld(r, tun, id)
}

const (
	unten   = 704 // where the buttons at the bottom begin
	zeile   = 50  // a row a finger hits
	wannW   = 138 // the column of the times
	tagKopf = 46  // a day's heading with the room below it
	tagHoch = 36  // a date
)

// Raum draws the room's page with the part an: Hoeren or one of its lists,
// Termine, Einkauf, Menue; "": what plays there, else the dates. Everything that
// is not needed all the time is a part (owner 2026-12-29: „Menü würde ich auch
// als Tab machen, das gibt sofort mehr Platz“), and the timers stand below, so
// that the parts stay where they are. seite turns a list.
func Raum(r RaumBild, an string, seite int) (*image.Gray, []Feld) {
	b := neu()
	b.wort(r.Uhr, 96, rand-4, 98, color.Black)
	b.rechts(leicht(27), r.Tag, 58, 290)
	b.rechts(leicht(27), strings.TrimSpace(r.Name+" "+r.Drinnen), 96, 290)
	b.strich(124, 3)
	if an == "" {
		an = Termine
	}
	if r.Taste {
		b.hub = hub
	}
	y, ende := b.reiter(r, an, 134), b.jetzt(r, an)
	switch {
	case istHoeren(an):
		if r.Musik != nil {
			y = b.musik(*r.Musik, y)
		}
		if r.Musik == nil || !r.Musik.Film { // nobody looks for a station beside a film (owner 2026-12-29)
			b.auswahl(r.Auswahl, seite, y, ende)
		}
	case an == Zimmer:
		b.geraete(r, seite, y, ende)
	case an == Einkauf:
		b.liste(r, seite, y, ende)
	case an == Menue:
		for _, z := range menueTeile {
			b.in(leicht(30), z.Text, rand, y+44, Breite-2*rand, color.Black)
			b.feld(image.Rect(0, y, Breite, y+68), Gehe, z.ID)
			y += 68
			b.strich(y-1, 1)
		}
		for i, z := range r.Haus {
			b.in(leicht(27), z, rand, y+44+i*40, Breite-2*rand, color.Black)
		}
	case r.Kalender != "":
		b.in(leicht(26), r.Kalender, rand, y+28, Breite-2*rand, color.Black)
	default:
		frei := (ende - y - 2*tagKopf) / tagHoch
		heute := min(max(1, len(r.Heute)), frei-1) // tomorrow keeps a line
		y = b.tag("Heute", r.WetterHeute, r.Heute, y, heute)
		b.tag("Morgen", r.WetterMorgen, r.Morgen, y, frei-heute)
	}
	if r.Taste {
		b.raumSchild(r, an)
	}
	return b.Gray, b.felder
}

// The words and their order are gestaltung's (ADR 0002 rule 29): the tablet has the same.
var (
	reiterTeile = []RaumZeile{{ID: Hoeren, Text: "Medien"}, {ID: Termine, Text: "Termine"}, {ID: Einkauf, Text: "Einkaufen"}, {ID: Zimmer, Text: "Raum"}, {ID: Menue, Text: "Menü"}}
	menueTeile  = []RaumZeile{{ID: Rezepte, Text: "Rezepte"}, {ID: Timers, Text: "Timer"}}
)

const wortDrauf, wortWeg = "Hinzufügen", "Weg"

func istHoeren(an string) bool {
	return slices.Contains([]string{Hoeren, Playlists, Buecher, Podcasts, Sender}, an)
}

// reiter are the parts, always all and always there; the one that is on bold and underlined.
func (b *blatt) reiter(r RaumBild, an string, y int) int {
	teile := slices.Clone(reiterTeile)
	if n := len(r.Einkauf); n > 0 {
		teile[2].Text += " " + zahl(n)
	}
	const schrift, finger = 26, 84
	const strich = 34 // the menu is a sign (gestaltung's displays.json): three lines
	weite := func(t RaumZeile) int {
		if t.ID == Menue {
			return strich
		}
		return breit(t.Text, schrift)
	}
	platz := Breite - 2*rand
	for _, t := range teile {
		platz -= weite(t)
	}
	luft, x := min(56, platz/(len(teile)-1)), rand
	for _, t := range teile {
		w, f, hier := weite(t), leicht(schrift), t.ID == an || t.ID == Hoeren && istHoeren(an)
		if hier {
			f = satz(schrift)
			draw.Draw(b, image.Rect(x, y+40, x+w, y+45), image.Black, image.Point{}, draw.Src)
		}
		if !hier || t.ID != an && r.Musik != nil { // from its lists back to what plays
			links, rechts := max(0, x-luft/2), min(Breite-finger, x+w+luft/2)
			if t.ID == Menue {
				links, rechts = Breite-finger, Breite
			}
			b.feld(image.Rect(links, y, rechts, y+54), Gehe, t.ID)
		}
		if t.ID == Menue {
			for i := range 3 {
				draw.Draw(b, image.Rect(x, y+9+i*9, x+w, y+13+i*9), image.Black, image.Point{}, draw.Src)
			}
		} else {
			b.in(f, t.Text, x, y+30, w+luft, color.Black)
		}
		x += w + luft
	}
	return y + 62
}

// musik is what plays with its buttons, the lists below it; it says where they begin.
func (b *blatt) musik(m RaumMusik, y int) int {
	const g, tasten = 124, 84
	b.cover(image.Rect(rand, y, rand+g, y+g), Ding{Bild: m.Bild})
	if m.Bild == nil {
		b.zeichenIn(color.White, Weiter, rand+g/2, float32(y+g/2), 44)
	}
	x := rand + g + 20
	w, unter := Breite-rand-x, 0
	zs := umbruch(m.Titel, 30, w)
	b.wort(zs[0], 30, x, y+28, color.Black)
	if len(zs) > 1 {
		b.wort(kurz(strings.Join(zs[1:], " "), 30, w), 30, x, y+62, color.Black)
		unter = 34
	}
	unter += y + 62
	for _, s := range []string{m.Von, m.woher()} { // what, by whom, and from where it comes and goes (owner 2026-12-29)
		if s != "" {
			b.in(leicht(26), s, x, unter, w, color.Black)
			unter += 34
		}
	}
	y += g + 8
	if m.Wartet {
		return y
	}
	mitte := y + tasten/2
	taste := func(tun string, x, w int) { b.feld(image.Rect(x-w, y, x+w, y+tasten), tun, "") }
	tun := Weiter
	if m.Spielt {
		tun = Pause
	}
	b.zeichen(tun, 300, float32(mitte), 40)
	taste(tun, 300, 58)
	if m.Vor {
		b.sprung(178, float32(mitte), false)
		taste(Vorige, 178, 58)
		b.sprung(422, float32(mitte), true)
		taste(Naechste, 422, 58)
	}
	if m.Laut {
		b.lautsprecher(52, float32(mitte), 0)
		taste(Leiser, 58, 58)
		b.lautsprecher(534, float32(mitte), 2)
		taste(Lauter, 541, 58)
		b.wieLaut(m.Stufe, y+tasten+3)
		y += 14
	}
	return y + tasten + 6
}

// woher is the station and the speaker in one line.
func (m RaumMusik) woher() string {
	switch {
	case m.Wartet || m.Box == "":
		return m.Sender
	case m.Sender == "":
		return "auf " + m.Box
	}
	return m.Sender + " · auf " + m.Box
}

// wieLaut is how loud it is, from the quiet sign to the loud one: 0 to 100.
func (b *blatt) wieLaut(prozent, y int) {
	const h = 10
	w := float32(Breite - 2*rand)
	b.flaeche(color.Gray{Y: 190}, func(z *vector.Rasterizer) { kasten(z, rand, float32(y), w, h, h/2) })
	if voll := w * float32(min(max(prozent, 0), 100)) / 100; voll >= h {
		b.flaeche(color.Black, func(z *vector.Rasterizer) { kasten(z, rand, float32(y), voll, h, h/2) })
	}
}

// arten are the kinds beside each other, the open one black.
func (b *blatt) arten(a RaumAuswahl, y int) int {
	const hoch, luft = 52, 10
	platz := Breite - 2*rand - luft*(len(a.Listen)-1)
	for _, z := range a.Listen {
		platz -= breit(z.Text, 25)
	}
	x, innen := rand, min(24, platz/(2*len(a.Listen)))
	for _, z := range a.Listen {
		r := image.Rect(x, y, x+breit(z.Text, 25)+2*innen, y+hoch)
		x = r.Max.X + luft
		f, tinte := leicht(25), color.Black
		b.flaeche(color.Black, func(v *vector.Rasterizer) { kasten(v, float32(r.Min.X), float32(y), float32(r.Dx()), hoch, 14) })
		if z.ID == a.An {
			f, tinte = satz(25), color.White
		} else {
			b.flaeche(color.White, func(v *vector.Rasterizer) { kasten(v, float32(r.Min.X+3), float32(y+3), float32(r.Dx()-6), hoch-6, 11) })
			b.feld(r, Gehe, z.ID)
		}
		b.in(f, z.Text, r.Min.X+innen, y+35, r.Dx(), tinte)
	}
	return y + hoch + 12
}

// auswahl is what there is to hear, and its things.
func (b *blatt) auswahl(a RaumAuswahl, seite, y, ende int) {
	if len(a.Listen) > 1 {
		y = b.arten(a, y)
	}
	if len(a.Zeilen) == 0 {
		for i, z := range umbruch(a.Leer, 27, Breite-2*rand) {
			b.in(leicht(27), z, rand, y+32+i*38, Breite-2*rand, color.Black)
		}
		return
	}
	const hoch = 56
	fuss := ende - 54
	je := max(1, (fuss-y)/hoch)
	for _, z := range ausschnitt(a.Zeilen, seite, je) {
		b.in(leicht(30), z.Text, rand, y+38, Breite-2*rand, color.Black)
		b.feld(image.Rect(0, y, Breite, y+hoch), Spielen, z.ID)
		y += hoch
		b.strich(y-1, 1)
	}
	if a.Mehrere { // a list opens (owner 2026-12-29)
		wo := kurzIn(leicht(25), "Spielt auf: "+a.Box, 290)
		b.in(leicht(25), wo, rand, fuss+36, 290, color.Black)
		x, y := float32(rand+font.MeasureString(leicht(25), wo).Ceil()+12), float32(fuss+22)
		b.flaeche(color.Black, func(z *vector.Rasterizer) {
			z.MoveTo(x, y)
			z.LineTo(x+20, y)
			z.LineTo(x+10, y+13)
			z.ClosePath()
		})
		b.feld(image.Rect(0, fuss, 366, fuss+54), Gehe, Boxen)
	}
	b.blaettern(seite, (len(a.Zeilen)+je-1)/je, fuss+27)
}

// liste is what is to buy, with what is often bought behind „Hinzufügen“.
func (b *blatt) liste(r RaumBild, seite, y, ende int) {
	if r.Liste != "" {
		b.in(leicht(27), r.Liste, rand, y+32, Breite-2*rand, color.Black)
	}
	const hoch = 55
	knopf := ende - 60
	je := max(1, (knopf-4-y)/hoch)
	for _, z := range ausschnitt(r.Einkauf, seite, je) {
		b.punkt(rand+16, float32(y+hoch/2), 15, false)
		b.in(leicht(30), z.Text, rand+50, y+hoch/2+11, Breite-2*rand-50, color.Black)
		b.feld(image.Rect(0, y, Breite, y+hoch), Haken, z.ID)
		y += hoch
	}
	b.knopf(image.Rect(rand, knopf, 264, ende), wortDrauf, Gehe, Hinzu)
	b.blaettern(seite, (len(r.Einkauf)+je-1)/je, knopf+30)
}

func (b *blatt) timer(t RaumTimer, y int) {
	name := t.Name
	if name == "" {
		name = "Timer"
	}
	if t.Um { // the reader cannot ring: it is black instead
		r := image.Rect(rand, y, Breite-rand, y+60)
		b.flaeche(color.Black, func(z *vector.Rasterizer) { kasten(z, rand, float32(y), Breite-2*rand, 60, 14) })
		w := Breite - 2*rand - 40
		if t.Klingelt {
			w -= 170
			b.in(leicht(25), "Sag „Stop“", rand+w+40, y+39, 150, color.White)
		}
		b.in(satz(30), "Fertig: "+name, rand+20, y+41, w, color.White)
		b.feld(r, Weg, t.ID)
		return
	}
	b.in(satz(28), name, rand, y+41, 170, color.Black)
	b.in(leicht(28), t.Rest, 206, y+41, 180, color.Black)
	b.knopf(image.Rect(392, y, 480, y+58), "", Gehe, Laenger+t.ID)
	b.laenger(color.Black, color.White, 436, float32(y+29), 1)
	b.knopf(image.Rect(488, y, Breite-rand, y+58), wortWeg, Weg, t.ID)
}

func (b *blatt) tag(kopf, wetter string, zs []RaumZeile, y, hoechstens int) int {
	b.wort(kopf, 26, rand, y+28, color.Black)
	if len(zs) == 0 && wetter == "" {
		b.in(leicht(26), "nichts", rand+wannW, y+28, 300, color.Black)
		return y + 44
	}
	if len(zs) == 0 {
		zs = []RaumZeile{{Text: "Kein Termin"}}
	}
	n, w := len(zs)-hoechstens, Breite-2*rand-wannW
	if n > 0 {
		w -= 170
	}
	b.in(leicht(26), wetter, rand+wannW, y+28, w, color.Black)
	if n > 0 {
		b.rechts(leicht(24), "und "+zahl(n)+" mehr", y+28, 200)
	}
	y += 36
	for _, z := range zs[:min(hoechstens, len(zs))] {
		b.in(leicht(24), z.Wann, rand, y+26, wannW-10, color.Black)
		b.in(leicht(27), z.Text, rand+wannW, y+26, Breite-2*rand-wannW, color.Black)
		y += 36
	}
	return y + 10
}

// Vorrat is a thing often bought; Drauf: it is on the list.
type Vorrat struct {
	Text  string
	Drauf bool
}

// HinzuSeite is what is often bought: a tap puts it on the list, and it stays where it is, with its circle full.
func HinzuSeite(vs []Vorrat, seite int) (*image.Gray, []Feld) {
	b := neu()
	b.wort("Was fehlt?", 34, rand, 66, color.Black)
	if len(vs) == 0 {
		b.in(leicht(27), "Hier steht bald, was ihr oft kauft.", rand, 144, Breite-2*rand, color.Black)
	}
	const hoch, je = 64, 18
	for i, v := range ausschnitt(vs, seite, je) {
		x, y := (i/9)*Breite/2, 106+i%9*hoch
		b.punkt(float32(x+rand+18), float32(y+hoch/2), 16, v.Drauf)
		b.in(leicht(28), v.Text, x+rand+48, y+hoch/2+10, Breite/2-rand-54, color.Black)
		if !v.Drauf {
			b.feld(image.Rect(x, y, x+Breite/2, y+hoch), Drauf, v.Text)
		}
	}
	b.blaettern(seite, (len(vs)+je-1)/je, unten+40)
	b.zurueck(Einkauf)
	return b.Gray, b.felder
}

func ausschnitt[T any](alle []T, seite, je int) []T {
	n := len(alle)
	seite = min(max(seite, 0), max(0, (n-1)/je))
	return alle[min(seite*je, n):min((seite+1)*je, n)]
}

// blaettern draws the two arrows at the right, y their middle, where there are pages.
func (b *blatt) blaettern(seite, seiten, y int) {
	if seiten < 2 {
		return
	}
	seite = min(max(seite, 0), seiten-1)
	s := zahl(seite+1) + "/" + zahl(seiten)
	b.in(leicht(23), s, 480-font.MeasureString(leicht(23), s).Ceil()/2, y+8, 80, color.Black)
	b.pfeile(seite, seiten, y)
}

func (b *blatt) pfeile(seite, seiten, y int) {
	b.pfeil(420, float32(y), false, seite > 0)
	b.pfeil(540, float32(y), true, seite < seiten-1)
	if seite > 0 {
		b.feld(image.Rect(370, y-26, 450, y+27), Seite, zahl(seite-1))
	}
	if seite < seiten-1 {
		b.feld(image.Rect(510, y-26, Breite, y+27), Seite, zahl(seite+1))
	}
}

// Minuten are the timers one can set with a finger, Dazu by how much one can make them longer.
var (
	Minuten = []int{1, 3, 5, 7, 10, 12, 15, 20, 25, 30, 45, 60}
	Dazu    = []int{1, 2, 3, 4, 5, 7, 10, 15, 20, 30, 45, 60}
)

// TimerSeite asks how long.
func TimerSeite(zurueck string) (*image.Gray, []Feld) {
	return minuten("Timer: wie viele Minuten?", "", Minuten, Stellen, zurueck)
}

// LaufendeSeite are the timers that run, each with more time or away.
func LaufendeSeite(ts []RaumTimer, seite int) (*image.Gray, []Feld) {
	const je = 6
	b := neu()
	b.zeile("Timer", 34, rand, 66, Breite-2*rand)
	b.strich(88, 3)
	for i, t := range ausschnitt(ts, seite, je) {
		b.timer(t, 108+i*78)
	}
	b.knopf(image.Rect(rand, unten-76, Breite/2-8, unten-12), "Neuer Timer", Gehe, NeuTimer)
	b.blaettern(seite, (len(ts)+je-1)/je, unten+40)
	b.zurueck("")
	return b.Gray, b.felder
}

// LaengerSeite asks by how much t gets longer.
func LaengerSeite(t RaumTimer) (*image.Gray, []Feld) {
	name := t.Name
	if name == "" {
		name = "Timer"
	}
	return minuten(name+" verlängern", t.Rest+" · wie viele Minuten dazu?", Dazu, Mehr, "")
}

func minuten(kopf, satz string, ms []int, tun, zurueck string) (*image.Gray, []Feld) {
	b := neu()
	b.zeile(kopf, 34, rand, 60, Breite-2*rand)
	b.in(leicht(26), satz, rand, 98, Breite-2*rand, color.Black)
	const w, h = 174, 126
	for i, m := range ms {
		x, y := rand+(i%3)*(w+15), 122+(i/3)*(h+15)
		wort := strconv.Itoa(m)
		if tun == Mehr {
			wort = "+" + wort
		}
		b.knopf(image.Rect(x, y, x+w, y+h), wort, tun, strconv.Itoa(m))
	}
	b.zurueck(zurueck)
	return b.Gray, b.felder
}

func (b *blatt) zurueck(wohin string) {
	b.knopf(image.Rect(rand, unten, Breite/2-8, Hoehe-16), "Zurück", Gehe, wohin)
}

// Auswahl is a list to choose from: every row does tun, with its ID; from the question for the room no way leads back.
func Auswahl(kopf string, zs []RaumZeile, leer, tun string, seite int, zurueck string) (*image.Gray, []Feld) {
	b := neu()
	b.zeile(kopf, 34, rand, 74, Breite-2*rand)
	const hoch, je = 70, 8
	y := 104
	if len(zs) == 0 {
		for i, z := range umbruch(leer, 27, Breite-2*rand) {
			b.in(leicht(27), z, rand, y+40+i*38, Breite-2*rand, color.Black)
		}
	}
	for _, z := range ausschnitt(zs, seite, je) {
		b.in(leicht(30), z.Text, rand, y+45, Breite-2*rand, color.Black)
		b.feld(image.Rect(0, y, Breite, y+hoch), tun, z.ID)
		y += hoch
		b.strich(y-1, 1)
	}
	b.blaettern(seite, (len(zs)+je-1)/je, unten+40)
	if tun != Raumist {
		b.zurueck(zurueck)
	}
	return b.Gray, b.felder
}

// RezeptTaste is what a reader's key has to say on a recipe: Um is a timer that rang meanwhile.
type RezeptTaste struct {
	Da bool
	Um *RaumTimer
}

// Rezept draws page seite of a recipe: what goes in, then one step a page, as
// large as it fits (owner 2026-12-29), so that a key or a finger goes on.
func Rezept(titel string, zutaten, schritte []string, seite int, taste RezeptTaste) (*image.Gray, []Feld) {
	b := neu()
	if taste.Da {
		b.hub = hub
	}
	b.zeile(titel, 34, rand, 66, Breite-2*rand)
	b.strich(88, 3)
	fuss := unten - b.hub
	var seiten []rezeptSeite
	if len(zutaten) > 0 {
		var zs []string
		for _, z := range zutaten {
			for i, t := range umbruch(z, 30, Breite-2*rand-30) {
				zs = append(zs, map[bool]string{true: "–  ", false: "    "}[i == 0]+t)
			}
		}
		seiten = teilen("Zutaten", zs, 30, fuss)
	}
	for i, s := range schritte {
		kopf := "Schritt " + zahl(i+1) + " von " + zahl(len(schritte))
		g := 28.0
		for _, x := range []float64{46, 40, 34} {
			if len(umbruch(s, x, Breite-2*rand)) <= jeRezept(x, fuss) {
				g = x
				break
			}
		}
		seiten = append(seiten, teilen(kopf, umbruch(s, g, Breite-2*rand), g, fuss)...)
	}
	seite = min(max(seite, 0), max(0, len(seiten)-1))
	if len(seiten) > 0 {
		s := seiten[seite]
		b.wort(s.kopf, 26, rand, 128, color.Black)
		for i, z := range s.zeilen {
			b.in(leicht(s.schrift), z, rand, rezeptOben+int(s.schrift)+i*rezeptHoch(s.schrift), Breite-2*rand, color.Black)
		}
	}
	b.pfeile(seite, len(seiten), fuss+40) // without „2/5“: the heading says which step
	b.knopf(image.Rect(rand, fuss, Breite/2-8, fuss+Hoehe-16-unten), "Zurück", Gehe, Rezepte)
	switch {
	case !taste.Da:
	case taste.Um != nil:
		b.schild(strings.TrimSpace(taste.Um.Name+" fertig")+": "+wortWeg, Weg, taste.Um.ID, false)
	case seite < len(seiten)-1:
		b.schild("nächster Schritt", Seite, zahl(seite+1), false)
	default:
		b.schild("Fertig", Gehe, "", false)
	}
	return b.Gray, b.felder
}

const rezeptOben = 146

type rezeptSeite struct {
	kopf    string
	zeilen  []string
	schrift float64
}

func rezeptHoch(schrift float64) int { return int(schrift * 1.34) }

// jeRezept is how many lines of that size a page holds.
func jeRezept(schrift float64, fuss int) int { return (fuss - 16 - rezeptOben) / rezeptHoch(schrift) }

func teilen(kopf string, zeilen []string, schrift float64, fuss int) (out []rezeptSeite) {
	for z := range slices.Chunk(zeilen, jeRezept(schrift, fuss)) {
		out = append(out, rezeptSeite{kopf, z, schrift})
	}
	return out
}
