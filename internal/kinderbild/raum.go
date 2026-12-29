package kinderbild

import (
	"image"
	"image/color"
	"image/draw"
	"strconv"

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
	Haken   = "haken"   // the thing ID is bought
	Mehr    = "mehr"    // a minute more for the timer ID
	Weg     = "weg"     // the timer ID is over
	Stellen = "timer"   // a new one of ID minutes
	Gehe    = "gehe"    // to the page ID: "", Menue, Timers, Rezepte, or a recipe's number
	Raumist = "raum"    // it stands in the room ID
	Menue   = "menue"   // what is not needed all the time (owner 2026-12-29: „hinter menu verstecken wie auf dem tablet“)
	Timers  = "timers"  // the page to set one
	Rezepte = "rezepte" // the recipes' page
)

// RaumBild is what is known of the room now.
type RaumBild struct {
	Uhr, Tag, Name            string
	Timer                     []RaumTimer
	Heute, Morgen             []RaumZeile
	Kalender                  string // instead of both, when it does not answer
	Einkauf                   []RaumZeile
	Liste                     string // instead of the list, when there is nothing or no answer
	Unten                     string // what plays, the power
	Himmel, Draussen, Wort    string // Home Assistant's condition, „8°“ and „Regen“, or nothing
	Drinnen                   string // „21°“ where the room has a thermometer
	WetterHeute, WetterMorgen string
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
	meTimer = 3
	meHeute = 3
	meMorg  = 2
)

// Raum draws the room's page; seite turns the shopping list.
func Raum(r RaumBild, seite int) (*image.Gray, []Feld) {
	b := neu()
	b.wort(r.Uhr, 96, rand-4, 98, color.Black)
	b.rechts(leicht(27), r.Tag, 58, 290)
	b.rechts(leicht(27), r.Name, 96, 290)
	b.strich(124, 3)
	y := 134
	for _, t := range r.Timer[:min(meTimer, len(r.Timer))] {
		b.timer(t, y)
		y += 66
	}
	y += 6
	if r.Kalender != "" {
		b.in(leicht(26), r.Kalender, rand, y+28, Breite-2*rand, color.Black)
		y += 50
	} else {
		y = b.tag("Heute", r.WetterHeute, r.Heute, y, meHeute)
		y = b.tag("Morgen", r.WetterMorgen, r.Morgen, y, meMorg)
	}
	b.strich(y, 2)
	b.liste(r, seite, y+8)
	if r.Unten != "" {
		b.in(leicht(23), r.Unten, rand, unten-16, Breite-2*rand, color.Black)
	}
	b.knopf(image.Rect(rand, unten, 164, Hoehe-16), "Menü", Gehe, Menue)
	x := 190
	if b.himmel(r.Himmel, 226, 744) {
		x = 276
	}
	if r.Draussen != "" {
		b.wort(r.Draussen, 46, x, 742, color.Black)
	}
	wort := r.Wort
	if wort == "" && r.Draussen != "" {
		wort = "draußen"
	}
	b.in(leicht(23), wort, x, 774, 446-x, color.Black)
	if r.Drinnen != "" {
		b.wort(r.Drinnen, 46, 470, 742, color.Black)
		b.in(leicht(23), "drinnen", 470, 774, Breite-rand-470, color.Black)
	}
	return b.Gray, b.felder
}

// MenueSeite is what is behind „Menü“.
func MenueSeite() (*image.Gray, []Feld) {
	return Auswahl("Menü", []RaumZeile{{ID: Rezepte, Text: "Rezepte"}, {ID: Timers, Text: "Timer"}}, "", Gehe, 0, "")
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
	b.knopf(image.Rect(392, y, 480, y+58), "+1", Mehr, t.ID)
	b.knopf(image.Rect(488, y, Breite-rand, y+58), "Weg", Weg, t.ID)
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

func (b *blatt) liste(r RaumBild, seite, y int) {
	b.wort("Einkaufen", 26, rand, y+30, color.Black)
	if r.Liste != "" {
		b.in(leicht(26), r.Liste, rand+wannW+10, y+30, Breite-2*rand-wannW-10, color.Black)
		return
	}
	je := max(1, (unten-40-y-54)/zeile)
	b.blaettern(seite, (len(r.Einkauf)+je-1)/je, y+27)
	y += 54
	for _, z := range ausschnitt(r.Einkauf, seite, je) {
		b.punkt(rand+16, float32(y+zeile/2), 14, false)
		b.in(leicht(29), z.Text, rand+48, y+zeile/2+10, Breite-2*rand-48, color.Black)
		b.feld(image.Rect(0, y, Breite, y+zeile), Haken, z.ID)
		y += zeile
	}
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
	b.pfeil(420, float32(y), false, seite > 0)
	b.pfeil(540, float32(y), true, seite < seiten-1)
	s := zahl(seite+1) + "/" + zahl(seiten)
	b.in(leicht(23), s, 480-font.MeasureString(leicht(23), s).Ceil()/2, y+8, 80, color.Black)
	if seite > 0 {
		b.feld(image.Rect(370, y-26, 450, y+27), Seite, zahl(seite-1))
	}
	if seite < seiten-1 {
		b.feld(image.Rect(510, y-26, Breite, y+27), Seite, zahl(seite+1))
	}
}

// Minuten are the timers one can set with a finger.
var Minuten = []int{1, 3, 5, 7, 10, 12, 15, 20, 25, 30, 45, 60}

// TimerSeite asks how long.
func TimerSeite() (*image.Gray, []Feld) {
	b := neu()
	b.wort("Timer: wie viele Minuten?", 34, rand, 74, color.Black)
	const w, h = 174, 126
	for i, m := range Minuten {
		x, y := rand+(i%3)*(w+15), 116+(i/3)*(h+15)
		b.knopf(image.Rect(x, y, x+w, y+h), strconv.Itoa(m), Stellen, strconv.Itoa(m))
	}
	b.zurueck(Menue)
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

// Rezept draws page seite of a recipe: what goes in, then the steps.
func Rezept(titel string, zutaten, schritte []string, seite int) (*image.Gray, []Feld) {
	b := neu()
	b.zeile(titel, 34, rand, 66, Breite-2*rand)
	b.strich(88, 3)
	type satzZeile struct {
		s         string
		x         int
		fett, vor bool // vor: a little room before it
	}
	var zs []satzZeile
	absatz := func(marke, s string) {
		for i, t := range umbruch(s, 28, Breite-2*rand-40) {
			if i == 0 {
				zs = append(zs, satzZeile{marke, rand, true, true})
			}
			zs = append(zs, satzZeile{t, rand + 40, false, false})
		}
	}
	for _, s := range zutaten {
		absatz("–", s)
	}
	for i, s := range schritte {
		absatz(zahl(i+1), s)
	}
	const hoch, vor, oben = 38, 10, 104
	s, y := 0, oben
	for i := 0; i < len(zs); i++ {
		z := zs[i]
		if z.vor {
			y += vor
		}
		if y+hoch > unten-14 {
			s, y = s+1, oben
		}
		if s == seite {
			f := leicht(28)
			if z.fett {
				f = satz(26)
			}
			b.in(f, z.s, z.x, y+30, Breite-rand-z.x, color.Black)
		}
		if !z.fett { // a mark stands on its paragraph's first line
			y += hoch
		}
	}
	b.blaettern(seite, s+1, unten+40)
	b.zurueck(Rezepte)
	return b.Gray, b.felder
}
