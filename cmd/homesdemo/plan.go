package main

import "github.com/mdopp/homes/internal/rundgang"

// The demo house's plans as the Rundgang stores them (owner 2026-12-21: one
// picture of the house), made up, in metres, x right, y up: the Keller with
// its stair (its label where the Rundgang writes it) and a room one cannot walk; the Erdgeschoss as Robert's map
// draws it (Küche, Wohnzimmer and Esszimmer open, Flur with the stair, Bad,
// the Garage outside), the devices on it, the Bad's window pushed aside
// from its place; the 1 OG with the Büro, whose map Robert drew alone.

// rechteck is an outline from x0, y0 to x1, y1.
func rechteck(x0, y0, x1, y1 float64) []rundgang.Punkt {
	return []rundgang.Punkt{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
}

// raum is a room of the plan, its name written at ex, ey.
func raum(art, name, area string, ex, ey float64, umriss []rundgang.Punkt) rundgang.ZRaum {
	return rundgang.ZRaum{Umriss: umriss, Art: art, Name: name, Area: area, Etikett: &rundgang.Punkt{ex, ey}}
}

// waende are wall pieces, each four numbers a to b, all d thick.
func waende(d float64, ps ...[4]float64) []rundgang.ZWand {
	var out []rundgang.ZWand
	for _, p := range ps {
		out = append(out, rundgang.ZWand{A: rundgang.Punkt{p[0], p[1]}, B: rundgang.Punkt{p[2], p[3]}, D: d})
	}
	return out
}

// flaechen are outlines, each four numbers a rectangle.
func flaechen(rs ...[4]float64) []rundgang.ZFlaeche {
	var out []rundgang.ZFlaeche
	for _, r := range rs {
		out = append(out, rundgang.ZFlaeche{Umriss: rechteck(r[0], r[1], r[2], r[3])})
	}
	return out
}

// geraet is a device's symbol at x, y, its place at ax, ay.
func geraet(entity, art string, x, y, ax, ay float64) rundgang.ZGeraet {
	return rundgang.ZGeraet{Entity: entity, Art: art, X: x, Y: y, AX: ax, AY: ay}
}

// aussen are a floor's outer walls around 0.8..11.2 × 0.8..7.2, the front door left open on the Erdgeschoss.
func aussen(haustuer bool) []rundgang.ZWand {
	unten := [][4]float64{{0.8, 0.8, 11.2, 0.8}}
	if haustuer {
		unten = [][4]float64{{0.8, 0.8, 6.0, 0.8}, {7.0, 0.8, 11.2, 0.8}}
	}
	return waende(0.24, append(unten, [4]float64{11.2, 0.8, 11.2, 7.2}, [4]float64{0.8, 7.2, 2.0, 7.2}, [4]float64{3.6, 7.2, 11.2, 7.2}, [4]float64{0.8, 0.8, 0.8, 7.2})...)
}

// demoZeichnungen are the three floors' plans, by HA floor.
func demoZeichnungen(robert string) map[string]*rundgang.Zeichnung {
	treppe := []rundgang.ZFlaeche{{Umriss: rechteck(5.0, 1.0, 6.4, 3.2), Etikett: &rundgang.Punkt{5.7, 2.1}}}
	return map[string]*rundgang.Zeichnung{
		"keller": {Etage: "keller", HAEtage: "keller", Name: "Keller", Rahmen: [4]float64{0.4, 0.4, 11.6, 7.6},
			Raeume: []rundgang.ZRaum{
				raum("raum", "Waschkeller", "waschkeller", 2.8, 4.6, rechteck(0.8, 3.4, 8.0, 7.2)),
				raum("raum", "Kellerflur", "", 8.0, 2.1, rechteck(4.8, 0.8, 11.2, 3.4)),
				raum("zu", "Heizung", "", 9.6, 5.3, rechteck(8.0, 3.4, 11.2, 7.2)),
				raum("raum", "Vorrat", "", 2.8, 2.1, rechteck(0.8, 0.8, 4.8, 3.4)),
			},
			Treppen: treppe,
			Waende:  append(aussen(false), waende(0.12, [4]float64{0.8, 3.4, 4.0, 3.4}, [4]float64{4.8, 3.4, 11.2, 3.4}, [4]float64{8.0, 3.4, 8.0, 7.2}, [4]float64{4.8, 0.8, 4.8, 2.6})...),
			Moebel:  flaechen([4]float64{0.9, 6.3, 2.4, 7.1}, [4]float64{9.0, 5.8, 10.6, 7.0}),
		},
		"eg": {Etage: "erdgeschoss", HAEtage: "eg", Name: "Erdgeschoss", Rahmen: [4]float64{0.4, -0.4, 14.8, 7.6},
			Raeume: []rundgang.ZRaum{
				raum("raum", "Küche", "kueche", 3.0, 3.6, rechteck(0.8, 0.8, 4.8, 7.2)),
				raum("raum", "Wohnzimmer", "wohnzimmer", 6.6, 5.2, rechteck(4.8, 3.4, 8.0, 7.2)),
				raum("raum", "Esszimmer", "esszimmer", 9.6, 4.0, rechteck(8.0, 3.4, 11.2, 7.2)),
				{Umriss: rechteck(4.8, 0.8, 8.0, 3.4), Art: "raum", Name: "Flur", Area: "flur"}, // too small for its name beside its devices
				raum("raum", "Bad", "", 9.0, 2.9, rechteck(8.0, 0.8, 11.2, 3.4)),
				raum("draussen", "Garage", "garage", 13.0, 3.5, rechteck(11.6, 0.8, 14.4, 4.0)),
			},
			Treppen: treppe,
			Waende: append(aussen(true), waende(0.12, [4]float64{4.8, 7.2, 4.8, 4.6}, [4]float64{4.8, 3.8, 4.8, 0.8}, [4]float64{4.8, 3.4, 7.0, 3.4},
				[4]float64{7.8, 3.4, 11.2, 3.4}, [4]float64{8.0, 3.4, 8.0, 2.4}, [4]float64{8.0, 1.6, 8.0, 0.8})...),
			Moebel: flaechen([4]float64{0.9, 3.0, 1.5, 7.1}, [4]float64{2.2, 1.8, 3.6, 3.0}, [4]float64{5.2, 6.3, 7.4, 7.0}, [4]float64{9.0, 4.6, 10.6, 5.8}, [4]float64{10.3, 0.9, 11.1, 2.6}),
			Geraete: []rundgang.ZGeraet{
				geraet("light.kueche", "licht", 2.8, 6.2, 2.8, 6.2), geraet("switch.kaffee", "schalter", 1.8, 4.9, 1.2, 4.9),
				geraet("cover.wohnzimmer", "rollo", 6.4, 6.5, 6.4, 7.2), geraet("media_player.wz", "lautsprecher", 5.6, 4.3, 5.6, 4.3),
				geraet("cover.esszimmer", "rollo", 9.6, 6.5, 9.6, 7.2), geraet("binary_sensor.bad_fenster", "sensor", 10.4, 2.0, 11.2, 2.0),
				geraet(robert, "sauger", 7.3, 2.5, 7.3, 2.5), geraet("light.flur", "licht", 7.3, 1.3, 7.3, 1.3),
				geraet("lock.haustuer", "sensor", 6.4, 0.1, 6.4, 0.8), geraet("cover.garage", "rollo", 13.0, 2.0, 13.0, 0.8),
			},
		},
		"og": {Etage: "1_og", HAEtage: "og", Name: "1 OG", Rahmen: [4]float64{0.4, 0.4, 11.6, 7.6},
			Raeume: []rundgang.ZRaum{
				raum("raum", "Büro", "buero", 2.4, 4.4, rechteck(0.8, 3.4, 5.6, 7.2)),
				raum("raum", "Schlafzimmer", "", 8.4, 5.3, rechteck(5.6, 3.4, 11.2, 7.2)),
				raum("raum", "Bad", "", 2.8, 2.1, rechteck(0.8, 0.8, 4.8, 3.4)),
				raum("raum", "Diele", "", 6.9, 2.2, rechteck(4.8, 0.8, 8.0, 3.4)),
				raum("raum", "Kinderzimmer", "", 9.6, 2.1, rechteck(8.0, 0.8, 11.2, 3.4)),
			},
			Treppen: treppe,
			Waende: append(aussen(false), waende(0.12, [4]float64{0.8, 3.4, 4.0, 3.4}, [4]float64{4.8, 3.4, 6.2, 3.4}, [4]float64{7.0, 3.4, 11.2, 3.4},
				[4]float64{5.6, 3.4, 5.6, 7.2}, [4]float64{4.8, 0.8, 4.8, 2.6}, [4]float64{8.0, 0.8, 8.0, 2.4})...),
			Moebel:  flaechen([4]float64{1.0, 6.3, 3.4, 7.0}, [4]float64{7.0, 4.4, 9.0, 6.6}),
			Geraete: []rundgang.ZGeraet{geraet("light.buero", "licht", 3.2, 5.4, 3.2, 5.4)},
		},
	}
}

// demoLage is how each map lies on its floor's plan: the Erdgeschoss' map (viewBox 0 0 120 80) 12 × 8 m from the
// plan's corner, the Büro's (0 0 60 40) on the Büro.
var demoLage = map[string]*[6]float64{"422199614": {12, 0, 0, 0, -8, 8}, "1059044456": {6, 0, 0.2, 0, -5.4286, 8.0143}}
