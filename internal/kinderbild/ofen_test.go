package kinderbild

import (
	"image/png"
	"os"
	"testing"
)

// The bottom with an oven: a timer goes before it, music behind it but where one listens; nothing of it can be touched.
func TestOfenUnten(t *testing.T) {
	r := kueche()
	r.Timer, r.Ofen = nil, &RaumOfen{"noch 12 Min.", "Backofen · 180 °C"}
	lied := &RaumMusik{Titel: "Mondlied", Von: "Die Laterne", Spielt: true}
	mit := func(f func(*RaumBild)) RaumBild { x := r; f(&x); return x }
	allein := mit(func(x *RaumBild) { x.Musik = nil })
	musik := mit(func(x *RaumBild) { x.Musik = lied })
	timer := mit(func(x *RaumBild) { x.Musik, x.Timer = lied, []RaumTimer{{ID: "a", Name: "Nudeln", Rest: "4 min"}} })
	fertig := mit(func(x *RaumBild) { x.Musik, x.Ofen = nil, &RaumOfen{"Backofen ist fertig", "seit 1 Min."} })
	for _, x := range []struct {
		name, an, art, daneben string
		r                      RaumBild
	}{
		{"ofen", Termine, "ofen", "", allein},
		{"ofen-fertig", Termine, "ofen", "", fertig},
		{"ofen-musik", Termine, "ofen", "Mondlied · Die Laterne", musik},
		{"ofen-hoeren", Hoeren, "spielt", "noch 12 Min. · Backofen · 180 °C", musik},
		{"ofen-timer", Termine, "timer", "noch 12 Min. · Backofen · 180 °C", timer},
	} {
		art := jetztArt(x.r, x.an)
		if wort, _ := x.r.daneben(art, x.an); art != x.art || wort != x.daneben {
			t.Errorf("%s: %q beside %q", x.name, art, wort)
		}
		bild, felder := Raum(x.r, x.an, 0)
		if f, ok := Wo(felder, 200, Hoehe-60); ok && x.art == "ofen" {
			t.Errorf("%s: a finger on it does %+v", x.name, f)
		}
		if dir := os.Getenv("SEITEN"); dir != "" {
			f, _ := os.Create(dir + "/raum-" + x.name + ".png")
			png.Encode(f, bild)
			f.Close()
		}
	}
}
