package kinderbild

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"
)

func kueche() RaumBild {
	return RaumBild{Uhr: "17:42", Tag: "Dienstag, 29.12.",
		Timer:   []RaumTimer{{ID: "a", Name: "Nudeln", Um: true}, {ID: "b", Name: "Kuchen", Rest: "24 min"}},
		Heute:   []RaumZeile{{Wann: "18:30", Text: "Elternabend in der Schule"}, {Wann: "20:00", Text: "Spieleabend"}},
		Morgen:  []RaumZeile{{Wann: "ganztags", Text: "Müll rausstellen"}},
		Einkauf: []RaumZeile{{ID: "1", Text: "Milch"}, {ID: "2", Text: "Eier"}, {ID: "3", Text: "Brot"}, {ID: "4", Text: "Äpfel"}, {ID: "5", Text: "Butter"}, {ID: "6", Text: "Reis"}},
		Himmel:  "pouring", Draussen: "8°", Drinnen: "20°", WetterHeute: "3 bis 9°, starker Regen", WetterMorgen: "−2 bis 4°, bewölkt",
		Haus: []string{"Sonne 0,0 kW · Haus 0,6 kW · Akku 80 %", "Dieses Display: 63 % geladen"}, Akku: 63}
}

func probe() image.Image {
	b := neu()
	b.scheibe(color.Black, 300, 300, 600)
	b.scheibe(color.White, 280, 320, 190)
	b.scheibe(color.Black, 370, 260, 160)
	return b.Gray.SubImage(image.Rect(0, 0, 600, 600))
}

// Jede Seite des Raums: kein Feld liegt auf einem anderen, jedes trifft ein
// Finger, und jedes tut, was man an seiner Stelle sieht. SEITEN=<Ordner> legt
// die Bilder zum Ansehen ab.
func TestRaumseiten(t *testing.T) {
	leer := RaumBild{Uhr: "8:05", Tag: "Mittwoch, 30.12.", Liste: "Nichts zu besorgen", Kalender: "Der Kalender antwortet gerade nicht."}
	frei := RaumBild{Uhr: "8:05", Tag: "Donnerstag, 31.12.", Liste: "Nichts zu besorgen", Himmel: "partlycloudy", Draussen: "−12°", Drinnen: "21°", WetterHeute: "−12 bis −3°, Schneeregen", Akku: 100}
	voll := kueche()
	voll.Timer = append(voll.Timer, RaumTimer{ID: "c", Rest: "24 min"})
	voll.Heute = append(voll.Heute, RaumZeile{Wann: "21:00", Text: "Anruf"}, RaumZeile{Wann: "22:00", Text: "Noch einer"})
	voll.Morgen = append(voll.Morgen, RaumZeile{Wann: "8:00", Text: "Zahnarzt"})
	var viel []RaumZeile
	for i, w := range []string{"Milch", "Eier", "Brot", "Äpfel", "Butter", "Reis", "Tomaten", "Kaffee", "Nudeln", "Salz", "Zucker"} {
		viel = append(viel, RaumZeile{ID: zahl(i + 1), Text: w})
	}
	voll.Musik = &RaumMusik{Titel: "Ein Lied mit einem wirklich sehr langen Namen, das nicht passt", Von: "Die Glasperlen", Vor: true, Laut: true, Stufe: 80}
	ruhig, liste := kueche(), RaumBild{Uhr: "9:30", Tag: "Mittwoch, 30.12.", Einkauf: viel}
	ruhig.Timer = nil
	ruhig.Musik = &RaumMusik{Titel: "Mondlied", Von: "Glasperlen", Sender: "Welle Nord", Bild: probe(), Spielt: true, Laut: true, Stufe: 35}
	radio := RaumBild{Uhr: "9:30", Tag: "Mittwoch, 30.12.", Liste: "Nichts zu besorgen", Musik: &RaumMusik{Titel: "Welle Nord", Spielt: true}}
	startet := radio
	startet.Musik = &RaumMusik{Titel: "Sommerfest", Von: "Startet …", Spielt: true, Wartet: true}
	hoeren, voll2 := kueche(), voll
	hoeren.Timer = nil
	hoeren.Auswahl = RaumAuswahl{Box: "Küche"}
	for i, w := range []string{"Welle Nord", "Radio Glasperle", "Klassik am Abend", "Hafenradio", "Jazz bis Mitternacht", "Nachrichten rund um die Uhr", "Rock am Deich", "Kinderfunk", "Tanzmusik"} {
		hoeren.Auswahl.Zeilen = append(hoeren.Auswahl.Zeilen, RaumZeile{ID: zahl(i + 1), Text: w})
	}
	voll2.Auswahl = hoeren.Auswahl
	frei.Auswahl = RaumAuswahl{Leer: "In diesem Raum steht kein Lautsprecher."}
	schritte := []string{"Den Ofen auf 180 Grad vorheizen und die Form einfetten.", strings.Repeat("Alles gut verrühren und eine Weile ziehen lassen. ", 12), "Backen."}
	person, film := hoeren, ruhig
	person.Auswahl.Listen = []RaumZeile{{ID: Playlists, Text: "Playlists"}, {ID: Buecher, Text: "Hörbücher"}, {ID: Podcasts, Text: "Podcasts"}, {ID: Sender, Text: "Radio"}}
	person.Auswahl.An, person.Auswahl.Mehrere, person.Auswahl.Box = Buecher, true, "Wohnzimmer"
	person.Auswahl.Zeilen = []RaumZeile{{ID: "1", Text: "Die Insel im Nebel"}, {ID: "2", Text: "Der kleine Wal"}, {ID: "3", Text: "Nachts im Leuchtturm"}}
	film.Musik = &RaumMusik{Titel: "Der Nachbar", Box: "Fernseher", Spielt: true, Film: true}
	einer, zwei, steht, stopp, langes := kueche(), kueche(), kueche(), kueche(), ruhig
	einer.Timer = []RaumTimer{{ID: "n", Name: "Nudeln", Rest: "12 min"}}
	zwei.Timer = append(einer.Timer, RaumTimer{ID: "b", Name: "Kuchen", Rest: "124 min"})
	zweiMusik := zwei
	zweiMusik.Musik = ruhig.Musik
	steht.Timer = []RaumTimer{{ID: "n", Rest: "Pause"}}
	stopp.Timer = []RaumTimer{{ID: "n", Name: "Kartoffelauflauf mit Käse", Um: true, Klingelt: true}}
	lied := *voll.Musik
	langes.Musik = &lied
	langes.Musik.Spielt = true
	zimmer := kueche()
	zimmer.Timer = nil
	for i, w := range []string{"Decke", "Esstisch", "Herdlicht unter der Haube", "Leselampe", "Rollladen links", "Rollladen rechts", "Kaffeemaschine"} {
		zimmer.Dinge = append(zimmer.Dinge, RaumDing{ID: zahl(i + 1), Name: w, Wort: map[bool]string{true: "An · 40 %", false: "Aus"}[i%3 == 0], An: i%3 == 0})
	}
	zimmerTimer := zweiMusik
	zimmerTimer.Dinge = zimmer.Dinge
	sender := hoeren
	sender.Musik = ruhig.Musik
	sender.Auswahl.Mehrere, sender.Auswahl.Box = true, "Soundbar"
	// a reader with a key: the lamps are off, unless said otherwise
	taste := func(r RaumBild) RaumBild {
		r.Taste = true
		if r.Licht == "" {
			r.Licht = LichtAus
		}
		return r
	}
	steht2, hell, dunkel := sender, frei, frei
	stumm := *sender.Musik
	stumm.Spielt = false
	steht2.Musik, hell.Licht, dunkel.Taste = &stumm, LichtAn, true
	buch, listeLaeuft := hoeren, hoeren
	buch.Musik = &RaumMusik{Titel: "Die Insel im Nebel", Von: "Kapitel 6: Das Boot", Spielt: true, Vor: true, Laut: true, Stufe: 45}
	buch.Folge = RaumFolge{Kopf: "Kapitel", An: 5}
	for i, w := range []string{"Der Aufbruch", "Am Hafen", "Eine Nachricht, die niemand erwartet hatte", "Der Sturm", "Stille", "Das Boot", "Ein Licht", "Die Höhle", "Spuren im Sand", "Der alte Turm", "Zurück", "Zu Hause"} {
		buch.Folge.Zeilen = append(buch.Folge.Zeilen, RaumZeile{ID: zahl(i), Wann: "12 min", Text: zahl(i+1) + "  " + w})
	}
	buchTimer, plakat := buch, film
	buchTimer.Timer = einer.Timer
	listeLaeuft.Musik = langes.Musik
	listeLaeuft.Folge = RaumFolge{Kopf: "Lieder", Zeilen: []RaumZeile{{ID: "a", Text: "Mondlied · Glasperlen"}, {ID: "b", Text: "Sommer · Die Zwei"}, {ID: "c", Text: "Regen · Ada"}}}
	poster := *film.Musik
	poster.Bild, poster.Laut, poster.Stufe = probe(), true, 60
	plakat.Musik = &poster
	wetter := kueche()
	wetter.Timer = nil
	wetter.Ausblick = RaumWetter{
		Heute:  []RaumStunde{{"18", "rainy", "7°", "2 mm"}, {"20", "rainy", "6°", "1 mm"}, {"22", "cloudy", "5°", ""}, {"0", "clear-night", "3°", ""}},
		Morgen: []RaumStunde{{"6", "fog", "1°", ""}, {"9", "partlycloudy", "2°", ""}, {"12", "sunny", "5°", ""}, {"15", "partlycloudy", "6°", ""}, {"18", "cloudy", "4°", ""}, {"21", "snowy", "−1°", "3 mm"}},
		Tage:   []RaumTag{{"Donnerstag", "snowy", -4, 1}, {"Freitag", "cloudy", -2, 3}, {"Samstag", "rainy", 1, 6}, {"Sonntag", "lightning", 4, 9}},
	}
	wetterTimer, wetterLeer := wetter, frei
	wetterTimer.Timer = einer.Timer
	wetterLeer.Ausblick.Leer = "Die Vorhersage antwortet gerade nicht."
	type seite struct {
		bild   *image.Gray
		felder []Feld
	}
	s := func(b *image.Gray, f []Feld) seite { return seite{b, f} }
	raeume := []RaumZeile{{ID: "Bad", Text: "Bad"}, {ID: "Büro", Text: "Büro"}, {ID: "Flur", Text: "Flur"}, {ID: "Küche", Text: "Küche"}}
	for name, x := range map[string]struct {
		seite
		tun string
	}{
		"kueche":        {s(Raum(kueche(), "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue weg:a"},
		"voll":          {s(Raum(voll, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue weg:a"},
		"musik":         {s(Raum(ruhig, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue pause:"},
		"musik-termine": {s(Raum(ruhig, Termine, 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue pause:"},
		"musik-eng":     {s(Raum(voll, Hoeren, 0)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue weg:a naechste: weiter: vorige: leiser: lauter:"},
		"radio":         {s(Raum(radio, "", 0)), "gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue pause:"},
		"startet":       {s(Raum(startet, "", 0)), "gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue"},
		"hoeren":        {s(Raum(hoeren, Hoeren, 0)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue spielen:1 spielen:2 spielen:3 spielen:4 spielen:5 spielen:6 spielen:7 spielen:8 spielen:9"},
		"radio-lied":    {s(Raum(sender, Hoeren, 0)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue pause: leiser: lauter: gehe:boxen seite:1 spielen:1 spielen:2 spielen:3 spielen:4"},
		"hoeren-2":      {s(Raum(hoeren, Sender, 1)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue spielen:1 spielen:2 spielen:3 spielen:4 spielen:5 spielen:6 spielen:7 spielen:8 spielen:9"},
		"hoeren-eng":    {s(Raum(voll2, Sender, 0)), "gehe:wetter gehe:hoeren gehe:termine gehe:einkauf gehe:zimmer gehe:menue weg:a naechste: weiter: vorige: leiser: lauter: seite:1 spielen:1 spielen:2 spielen:3 spielen:4"},
		"hoeren-leer":   {s(Raum(frei, Hoeren, 0)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue"},
		"person":        {s(Raum(person, Buecher, 0)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue gehe:playlists gehe:podcasts gehe:sender gehe:boxen spielen:1 spielen:2 spielen:3"},
		"film":          {s(Raum(film, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue pause:"},
		"boxen":         {s(Auswahl("Worauf soll es spielen?", []RaumZeile{{ID: "w", Text: "Wohnzimmer"}, {ID: "s", Text: "Soundbar"}, {ID: "f", Text: "Fernseher"}}, "", Box, 0, Hoeren)), "box:w box:s box:f gehe:hoeren"},
		"menue":         {s(Raum(frei, Menue, 0)), "gehe:wetter gehe:hoeren gehe:termine gehe:einkauf gehe:zimmer gehe:rezepte gehe:timers"},
		"einkauf":       {s(Raum(liste, Einkauf, 0)), "gehe:hoeren gehe:termine gehe:zimmer gehe:menue haken:1 haken:2 haken:3 haken:4 haken:5 haken:6 haken:7 haken:8 haken:9 gehe:hinzu seite:1"},
		"einkauf-2":     {s(Raum(liste, Einkauf, 1)), "gehe:hoeren gehe:termine gehe:zimmer gehe:menue haken:10 haken:11 gehe:hinzu seite:0"},
		"einkauf-leer":  {s(Raum(frei, Einkauf, 0)), "gehe:wetter gehe:hoeren gehe:termine gehe:zimmer gehe:menue gehe:hinzu"},
		"laenger":       {s(LaengerSeite(RaumTimer{ID: "b", Name: "Kuchen", Rest: "24 min"})), "mehr:1 mehr:2 mehr:3 mehr:4 mehr:5 mehr:7 mehr:10 mehr:15 mehr:20 mehr:30 mehr:45 mehr:60 gehe:"},
		"flur":          {s(Raum(leer, "", 0)), "gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue"},
		"frei":          {s(Raum(frei, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue"},
		"ohne-dienst":   {s(Raum(RaumBild{Uhr: "8:05", Tag: "Mittwoch, 30.12.", Liste: "Nichts zu besorgen", Draussen: "6°"}, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue"},
		"timer":         {s(TimerSeite(Menue)), "timer:1 timer:3 timer:5 timer:7 timer:10 timer:12 timer:15 timer:20 timer:25 timer:30 timer:45 timer:60 gehe:menue"},
		"raeume":        {s(Auswahl("Wo steht dieses Display?", raeume, "", Raumist, 0, "")), "raum:Bad raum:Büro raum:Flur raum:Küche"},
		"rezepte-leer":  {s(Auswahl("Rezepte", nil, "Noch kein Rezept da.", Gehe, 0, Menue)), "gehe:menue"},
		"rezept":        {s(Rezept("Apfelkuchen", []string{"200 g Mehl", "4 Äpfel"}, schritte, 0, RezeptTaste{})), "seite:1 gehe:rezepte"},
		"rezept-2":      {s(Rezept("Apfelkuchen", []string{"200 g Mehl", "4 Äpfel"}, schritte, 1, RezeptTaste{})), "seite:0 seite:2 gehe:rezepte"},
		"buch":          {s(Raum(buch, Hoeren, 0)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue pause: naechste: vorige: leiser: lauter: seite:1 seite:3 springen:3 springen:4 gehe:sender"},
		"buch-3":        {s(Raum(buch, Hoeren, 3)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue pause: naechste: vorige: leiser: lauter: seite:2 seite:4 springen:6 springen:7 springen:8 gehe:sender"},
		"buch-timer":    {s(Raum(buchTimer, Hoeren, 0)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue gehe:timers gehe:laenger:n naechste: pause: vorige: leiser: lauter: seite:1 seite:3 springen:3 springen:4 gehe:sender"},
		"playlist":      {s(Raum(listeLaeuft, Hoeren, 0)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue pause: naechste: vorige: leiser: lauter: springen:b springen:c gehe:sender"},
		"plakat":        {s(Raum(plakat, Hoeren, 0)), "gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue pause: leiser: lauter:"},
		"wetter":        {s(Raum(taste(wetter), Wetter, 0)), "licht:an gehe:wetter gehe:hoeren gehe:termine gehe:einkauf gehe:zimmer gehe:menue"},
		"wetter-timer":  {s(Raum(wetterTimer, Wetter, 0)), "gehe:wetter gehe:hoeren gehe:termine gehe:einkauf gehe:zimmer gehe:menue gehe:timers gehe:laenger:n"},
		"wetter-leer":   {s(Raum(wetterLeer, Wetter, 0)), "gehe:wetter gehe:hoeren gehe:termine gehe:einkauf gehe:zimmer gehe:menue"},
		"taste-weg":     {s(Raum(taste(kueche()), "", 0)), "weg:a gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue weg:a"},
		"taste-stopp":   {s(Raum(taste(stopp), "", 0)), "weg:n gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue weg:n"},
		"taste-minute":  {s(Raum(taste(zweiMusik), "", 0)), "minute:n gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue gehe:timers gehe:laenger:n"},
		"taste-pause":   {s(Raum(taste(ruhig), "", 0)), "pause: gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue pause:"},
		"taste-weiter":  {s(Raum(taste(steht2), Hoeren, 0)), "weiter: gehe:wetter gehe:termine gehe:einkauf gehe:zimmer gehe:menue weiter: leiser: lauter: gehe:boxen seite:1 spielen:1 spielen:2 spielen:3 spielen:4"},
		"taste-licht":   {s(Raum(taste(hell), "", 0)), "licht:aus gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue"},
		"taste-kauf":    {s(Raum(taste(liste), Einkauf, 0)), "licht:an gehe:hoeren gehe:termine gehe:zimmer gehe:menue haken:1 haken:2 haken:3 haken:4 haken:5 haken:6 haken:7 haken:8 haken:9 gehe:hinzu seite:1"},
		"taste-nichts":  {s(Raum(dunkel, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue"},
		"taste-rezept":  {s(Rezept("Apfelkuchen", []string{"200 g Mehl", "4 Äpfel"}, schritte, 1, RezeptTaste{Da: true})), "seite:2 seite:0 seite:2 gehe:rezepte"},
		"taste-lang":    {s(Rezept("Apfelkuchen", []string{"200 g Mehl", "4 Äpfel"}, schritte, 2, RezeptTaste{Da: true})), "seite:3 seite:1 seite:3 gehe:rezepte"},
		"taste-ende":    {s(Rezept("Apfelkuchen", []string{"200 g Mehl", "4 Äpfel"}, schritte, 9, RezeptTaste{Da: true})), "gehe: seite:3 gehe:rezepte"},
		"taste-um":      {s(Rezept("Apfelkuchen", nil, schritte, 0, RezeptTaste{Da: true, Um: &RaumTimer{ID: "n", Name: "Nudeln", Um: true}})), "weg:n seite:1 gehe:rezepte"},
		"laeuft":        {s(Raum(einer, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue gehe:timers gehe:laenger:n"},
		"zwei":          {s(Raum(zwei, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue gehe:timers gehe:laenger:n"},
		"zwei-musik":    {s(Raum(zweiMusik, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue gehe:timers gehe:laenger:n"},
		"pause":         {s(Raum(steht, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue gehe:timers gehe:laenger:n"},
		"stopp":         {s(Raum(stopp, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue weg:n"},
		"langes-lied":   {s(Raum(langes, "", 0)), "gehe:wetter gehe:hoeren gehe:einkauf gehe:zimmer gehe:menue pause:"},
		"zimmer":        {s(Raum(zimmer, Zimmer, 0)), "gehe:wetter gehe:hoeren gehe:termine gehe:einkauf gehe:menue schalten:1 schalten:2 schalten:3 schalten:4 schalten:5 schalten:6 schalten:7"},
		"zimmer-timer":  {s(Raum(zimmerTimer, Zimmer, 0)), "gehe:wetter gehe:hoeren gehe:termine gehe:einkauf gehe:menue gehe:timers gehe:laenger:n schalten:1 schalten:2 schalten:3 schalten:4 schalten:5 schalten:6 seite:1"},
		"zimmer-2":      {s(Raum(zimmerTimer, Zimmer, 1)), "gehe:wetter gehe:hoeren gehe:termine gehe:einkauf gehe:menue gehe:timers gehe:laenger:n schalten:7 seite:0"},
		"zimmer-leer":   {s(Raum(RaumBild{Uhr: "8:05", Tag: "Mittwoch, 30.12.", Geraete: "In diesem Raum gibt es nichts zu schalten."}, Zimmer, 0)), "gehe:hoeren gehe:termine gehe:einkauf gehe:menue"},
		"laufende":      {s(LaufendeSeite(voll.Timer, 0)), "weg:a gehe:laenger:b weg:b gehe:laenger:c weg:c gehe:neutimer gehe:"},
		"menue-haus":    {s(Raum(kueche(), Menue, 0)), "gehe:wetter gehe:hoeren gehe:termine gehe:einkauf gehe:zimmer weg:a gehe:rezepte gehe:timers"},
	} {
		var tun []string
		for i, a := range x.felder {
			tun = append(tun, a.Tun+":"+a.ID)
			if !a.Wo.In(image.Rect(0, 0, Breite, Hoehe)) || a.Wo.Dx() < 80 || a.Wo.Dy() < 50 {
				t.Errorf("%s: %s is no place for a finger: %v", name, a.Tun, a.Wo)
			}
			for _, b := range x.felder[i+1:] {
				if a.Schild.Empty() && a.Wo.Overlaps(b.Wo) { // the sign hangs over what stands at the bottom
					t.Errorf("%s: %s and %s overlap", name, a.Tun, b.Tun)
				}
			}
		}
		if got := strings.Join(tun, " "); got != x.tun {
			t.Errorf("%s:\n got %s\nwant %s", name, got, x.tun)
		}
		if dir := os.Getenv("SEITEN"); dir != "" {
			f, err := os.Create(dir + "/raum-" + name + ".png")
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, x.bild)
			f.Close()
		}
	}
}

// Der Finger auf dem Schild und die Taste darunter tun dasselbe; ohne Taste hängt keins.
func TestSchildUndTaste(t *testing.T) {
	r := kueche()
	r.Timer = []RaumTimer{{ID: "n", Name: "Nudeln", Rest: "12 min"}}
	if _, fs := Raum(r, "", 0); len(fs) == 0 {
		t.Fatal("no fields")
	} else if f, ok := Taste(fs); ok {
		t.Errorf("a sign without a key: %+v", f)
	}
	r.Taste = true
	b, fs := Raum(r, "", 0)
	f, ok := Taste(fs)
	if !ok || f.Tun != Minute || f.ID != "n" || f.Schild.Max.Y != Hoehe || f.Schild.Min.X+f.Schild.Max.X != Breite {
		t.Fatalf("%+v", f)
	}
	if g, _ := Wo(fs, Breite/2, Hoehe-10); g != f {
		t.Errorf("a finger on the sign does %+v", g)
	}
	if b.GrayAt(f.Schild.Min.X+6, Hoehe-3).Y != 255 {
		t.Error("the sign is not light on the black strip")
	}
}

// Jedes Wetter, das Home Assistant kennt, hat sein eigenes Zeichen; „exceptional“ sagt nur das Wort.
func TestHimmel(t *testing.T) {
	arten := []string{"sunny", "clear-night", "partlycloudy", "cloudy", "fog", "rainy", "snowy", "lightning", "windy"}
	alle := neu()
	gesehen := map[string]string{}
	for i, art := range arten {
		b := neu()
		if !b.himmel(art, 100, 100) {
			t.Errorf("%s has no sign", art)
		}
		if a := gesehen[string(b.Pix)]; a != "" {
			t.Errorf("%s looks like %s", art, a)
		}
		gesehen[string(b.Pix)] = art
		alle.himmel(art, float32(80+i%4*130), float32(80+i/4*110))
	}
	if neu().himmel("exceptional", 100, 100) {
		t.Error("a sign for what has none")
	}
	if dir := os.Getenv("SEITEN"); dir != "" {
		f, _ := os.Create(dir + "/himmel.png")
		png.Encode(f, alle.Gray)
		f.Close()
	}
}
