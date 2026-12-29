package kinderbild

import (
	"image"
	"image/color"
	"slices"

	"golang.org/x/image/vector"
)

// A reader with a key below its screen (owner 2026-12-29: „was können wir damit
// sinnvolles machen?“): a small sign right above the key says what it does now,
// always at the same place. The key does what a finger on the sign does.

const (
	schildH = 30 // read seldom, so small
	hub     = 28 // how far what stands at the bottom makes room for it
)

// schild hangs it over the key; hell on a black strip.
func (b *blatt) schild(wort, tun, id string, hell bool) {
	const schrift, innen, spitze = 20, 16, 14
	hinten, vorn := color.Color(color.Black), color.Color(color.White)
	if hell {
		hinten, vorn = vorn, hinten
	}
	wort = kurz(wort, schrift, 300)
	w := breit(wort, schrift) + 2*innen + 8 + spitze
	r := image.Rect((Breite-w)/2, Hoehe-schildH, (Breite+w)/2, Hoehe)
	b.flaeche(hinten, func(z *vector.Rasterizer) {
		kasten(z, float32(r.Min.X), float32(r.Min.Y), float32(w), schildH+20, 12)
	})
	b.wort(wort, schrift, r.Min.X+innen, r.Min.Y+22, vorn)
	x, y := float32(r.Max.X-innen-spitze), float32(r.Min.Y+11)
	b.flaeche(vorn, func(z *vector.Rasterizer) { vieleck(z, x, y, x+spitze, y, x+spitze/2, y+10) })
	halb := max(w/2, 60)
	b.felder = slices.Insert(b.felder, 0, Feld{Wo: image.Rect(Breite/2-halb, Hoehe-50, Breite/2+halb, Hoehe), Tun: tun, ID: id, Schild: r})
}

// Taste is what the key does on a page; ok false where no sign hangs.
func Taste(fs []Feld) (Feld, bool) {
	i := slices.IndexFunc(fs, func(f Feld) bool { return !f.Schild.Empty() })
	if i < 0 {
		return Feld{}, false
	}
	return fs[i], true
}

// raumSchild is what counts most now: what rings, what runs, what plays, else the lamps.
func (b *blatt) raumSchild(r RaumBild, an string) {
	hell := jetztArt(r, an) != "wetter"
	m := r.Musik
	switch {
	case len(r.Timer) > 0 && r.Timer[0].Um:
		b.schild(wortWeg, Weg, r.Timer[0].ID, hell)
	case len(r.Timer) > 0:
		b.schild("1 min mehr", Minute, r.Timer[0].ID, hell)
	case m != nil && !m.Wartet && m.Spielt:
		b.schild("Pause", Pause, "", hell)
	case m != nil && !m.Wartet && istHoeren(an):
		b.schild("Weiter", Weiter, "", hell)
	case r.Licht == LichtAn:
		b.schild("Licht aus", Licht, LichtAus, hell)
	case r.Licht == LichtAus:
		b.schild("Licht an", Licht, LichtAn, hell)
	}
}
