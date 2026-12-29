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
	Haken   = "haken"    // the thing ID is bought
	Mehr    = "mehr"     // ID minutes more for the timer whose page it is
	Weg     = "weg"      // the timer ID is over
	Stellen = "timer"    // a new one of ID minutes
	Gehe    = "gehe"     // to the page ID: "", Menue, Timers, Rezepte, or a recipe's number
	Raumist = "raum"     // it stands in the room ID
	Menue   = "menue"    // what is not needed all the time (owner 2026-12-29: „hinter menu verstecken wie auf dem tablet“)
	Laenger = "laenger:" // and a timer's ID: by how much?
	Einkauf = "einkauf"  // the shopping list
	Hinzu   = "hinzu"    // what is often bought, to put on it
	Drauf   = "drauf"    // the thing named ID goes on the list
	Timers  = "timers"   // the page to set one
	Rezepte = "rezepte"  // the recipes' page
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
	tagKopf = 46 // a day's heading with the room below it
	tagHoch = 36 // a date
	wetterY = 572
)

// Raum draws the room's page. The list is behind its button (owner 2026-12-29: „das muss nicht immer da stehen, wenn der screen so klein ist“).
func Raum(r RaumBild) (*image.Gray, []Feld) {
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
	} else {
		frei := (wetterY - 12 - y - 2*tagKopf) / tagHoch
		heute := min(max(1, len(r.Heute)), frei-1) // tomorrow keeps a line
		y = b.tag("Heute", r.WetterHeute, r.Heute, y, heute)
		b.tag("Morgen", r.WetterMorgen, r.Morgen, y, frei-heute)
	}
	b.wetter(r)
	if r.Unten != "" {
		b.in(leicht(23), r.Unten, rand, unten-14, Breite-2*rand, color.Black)
	}
	b.knopf(image.Rect(rand, unten, 204, Hoehe-16), "Menü", Gehe, Menue)
	liste := "Einkaufen"
	if n := len(r.Einkauf); n > 0 {
		liste += " · " + zahl(n)
	}
	b.knopf(image.Rect(220, unten, Breite-rand, Hoehe-16), liste, Gehe, Einkauf)
	return b.Gray, b.felder
}

func (b *blatt) wetter(r RaumBild) {
	if r.Draussen == "" && r.Drinnen == "" && r.Wort == "" {
		return
	}
	b.strich(wetterY-8, 2)
	x := rand
	if b.himmel(r.Himmel, rand+36, wetterY+42) {
		x = rand + 88
	}
	wort := r.Wort
	if wort == "" {
		wort = "draußen"
	}
	if r.Draussen != "" || r.Wort != "" {
		b.wort(r.Draussen, 50, x, wetterY+42, color.Black)
		b.in(leicht(25), wort, x, wetterY+74, 400-x, color.Black)
	}
	if r.Drinnen != "" {
		b.wort(r.Drinnen, 50, 430, wetterY+42, color.Black)
		b.in(leicht(25), "drinnen", 430, wetterY+74, Breite-rand-430, color.Black)
	}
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
	b.knopf(image.Rect(392, y, 480, y+58), "", Gehe, Laenger+t.ID)
	b.laenger(436, float32(y+29))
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

// EinkaufSeite is the shopping list; leer stands there instead when there is nothing or no answer.
func EinkaufSeite(zs []RaumZeile, leer string, seite int) (*image.Gray, []Feld) {
	b := neu()
	b.wort("Einkaufen", 34, rand, 66, color.Black)
	b.knopf(image.Rect(346, 24, Breite-rand, 88), "Hinzufügen", Gehe, Hinzu)
	if leer != "" {
		b.in(leicht(27), leer, rand, 144, Breite-2*rand, color.Black)
	}
	const hoch, je = 64, 9
	y := 106
	for _, z := range ausschnitt(zs, seite, je) {
		b.punkt(rand+18, float32(y+hoch/2), 16, false)
		b.in(leicht(31), z.Text, rand+54, y+hoch/2+11, Breite-2*rand-54, color.Black)
		b.feld(image.Rect(0, y, Breite, y+hoch), Haken, z.ID)
		y += hoch
	}
	b.blaettern(seite, (len(zs)+je-1)/je, unten+40)
	b.zurueck("")
	return b.Gray, b.felder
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

// Minuten are the timers one can set with a finger, Dazu by how much one can make them longer.
var (
	Minuten = []int{1, 3, 5, 7, 10, 12, 15, 20, 25, 30, 45, 60}
	Dazu    = []int{1, 2, 3, 4, 5, 7, 10, 15, 20, 30, 45, 60}
)

// TimerSeite asks how long.
func TimerSeite() (*image.Gray, []Feld) {
	return minuten("Timer: wie viele Minuten?", "", Minuten, Stellen, Menue)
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
