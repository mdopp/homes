package kinderbild

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func kindSeiten() map[string]func() (*image.Gray, []Feld) {
	ds := []Ding{{ID: "a", Titel: "Die Waldbande zum Hören", Mehrere: true}, {ID: "b", Titel: "Drachenfreunde", Mehrere: true}, {ID: "c", Titel: "Rakete Rosa", Weit: 0.6}, {ID: "d", Titel: "Sternenfunk", Weit: 1}}
	viele := append(append([]Ding{}, ds...), ds...)
	buch := Stueck{Ding: Ding{Titel: "Das Baumhaus"}, Folge: "Der alte Turm", Spielt: true, Laut: 3, Vor: true, Zurueck: true, Stelle: 1100, Dauer: 2460, Kapitel: []float64{0, 480, 880, 1500, 1950}, Liste: true, Andere: true}
	pod := Stueck{Ding: Ding{Titel: "Sternenfunk"}, Folge: "Warum ist der Mond so hell?", Laut: 2, Vor: true, Stelle: 300, Dauer: 900, Andere: true}
	dinge := []RaumDing{{"1", "Deckenlicht", "Aus", false, Deckenlicht}, {"2", "Nachtlicht", "An · 20 %", true, Nachtlicht}, {"3", "Sterne", "Aus", false, Sterne}, {"4", "Rollo", "Offen", true, Rollo}, {"5", "Steckdose am Bett", "Aus", false, Dose}}
	kapitel := []Zeile{{"0", "Los geht es", true}, {"1", "Im Regen", true}, {"2", "Der alte Turm", false}, {"3", "Wer ist da, und warum klopft er so spät noch an die Tür vom Baumhaus?", false}, {"4", "Wieder zu Hause", false}}
	folgen := make([]Ding, 145)
	for i := range folgen {
		folgen[i] = Ding{ID: strconv.Itoa(i), Titel: []string{"Warum ist der Mond so hell?", "Wie schlafen eigentlich die Fische im großen Meer?", "Woher kommt der Wind", "Der Regenwurm"}[i%4], Weit: []float64{1, 0.4, 0, 0}[i%4]}
	}
	schule := [7]bool{1: true, 2: true, 3: true, 4: true, 5: true}
	an, aus := Weck{true, 6, 45, schule, "morgen, Dienstag"}, Weck{false, 7, 0, schule, ""}
	return map[string]func() (*image.Gray, []Feld){
		"alle":            func() (*image.Gray, []Feld) { return Covers(ds, 0, &buch, "") },
		"alle-viele":      func() (*image.Gray, []Feld) { return Covers(viele, 1, &pod, "") },
		"reihe":           func() (*image.Gray, []Feld) { return Covers(viele, 0, &buch, "Die Waldbande") },
		"spieler":         func() (*image.Gray, []Feld) { return Spielt(buch) },
		"spieler-podcast": func() (*image.Gray, []Feld) { return Spielt(pod) },
		"kapitel":         func() (*image.Gray, []Feld) { return Liste(buch, kapitel, 2, -1) },
		"folgen":          func() (*image.Gray, []Feld) { return Covers(folgen, 14, &pod, "Sternenfunk") },
		"raum":            func() (*image.Gray, []Feld) { return KinderRaum(dinge, "", 0, &buch) },
		"raum-leer":       func() (*image.Gray, []Feld) { return KinderRaum(nil, "Hier gibt es nichts zu schalten.", 0, nil) },
		"uhr":             func() (*image.Gray, []Feld) { return Uhr(19, 24, an) },
		"uhr-aus":         func() (*image.Gray, []Feld) { return Uhr(10, 10, aus) },
		"stellen":         func() (*image.Gray, []Feld) { return WeckStellen(an) },
		"stellen-aus":     func() (*image.Gray, []Feld) { return WeckStellen(aus) },
		"klingelt":        func() (*image.Gray, []Feld) { return Klingelt("Guten Morgen!", 6, 45) },
	}
}

// Ein Finger auf dem Balken sagt, wie weit es sein soll; am Rand Anfang und Ende.
func TestZeitleiste(t *testing.T) {
	_, fs := kindSeiten()["spieler"]()
	for x, will := range map[int]string{2: "0.0000", 24: "0.0000", 300: "0.5000", 576: "1.0000", 598: "1.0000"} {
		if f, ok := Wo(fs, x, 431); !ok || f.Tun != Zeit || f.Bei(x).ID != will {
			t.Errorf("%d: %+v", x, f.Bei(x))
		}
	}
	if f, _ := Wo(fs, 300, 590); f.Bei(300) != f {
		t.Errorf("another field: %+v", f.Bei(300))
	}
}

// Schläft der Kobo, liegt der Mond groß über allem, und die Seite dahinter ist
// blass, aber noch zu erkennen.
func TestDerMondLiegtUeberAllem(t *testing.T) {
	pause := Stueck{Ding: Ding{ID: "b", Titel: "Das Baumhaus"}, Dauer: 3000, Stelle: 1300}
	m, fs := Covers([]Ding{{ID: "1", Titel: "Die Waldbande", Mehrere: true}, {ID: "2", Titel: "Drachenfreunde", Mehrere: true}, {ID: "3", Titel: "Rakete Rosa", Weit: 0.6}, {ID: "4", Titel: "Sternenfunk", Weit: 1}}, 0, &pause, "")
	Akku(m, fs, 14)
	vorher := append([]uint8{}, m.Pix...)
	wo := Ruht(m)
	mond, dunkel, blieb := 0, 0, 0
	for i := range vorher {
		dx, dy := i%m.Stride-Breite/2, i/m.Stride-Hoehe/2
		switch weit := dx*dx + dy*dy; {
		case weit < 260*260:
			if m.Pix[i] == 0 {
				mond++
			}
		case weit < 290*290: // its edge
		case m.Pix[i] != vorher[i] && m.Pix[i] != 255:
			t.Fatalf("something new at %d %d", i%m.Stride, i/m.Stride)
		case vorher[i] < 128:
			dunkel++
			if m.Pix[i] == vorher[i] {
				blieb++
			}
		}
	}
	if a := float64(mond) / (Breite * Hoehe); a < 0.05 {
		t.Errorf("the moon is small: %.2f of the page", a)
	}
	if a := float64(blieb) / float64(dunkel); a < 0.45 || a > 0.55 {
		t.Errorf("%.2f of what is dark stayed", a)
	}
	if c := (image.Rectangle{Max: image.Pt(Breite, Hoehe)}); !wo.In(c) || wo.Dx() < 300 || wo.Dy() < 80 {
		t.Errorf("no room to say that it wakes up: %v", wo)
	}
	if dir := os.Getenv("SEITEN"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "kind-schlaeft.png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, m)
		f.Close()
	}
}

// Auf jeder Seite des Kindes liegt jedes Feld auf dem Schirm, ist groß genug
// für einen Kinderfinger und liegt auf keinem anderen. Mit SEITEN=<Ordner>
// legt der Test die Seiten als Bilder dorthin.
func TestSeitenDesKindes(t *testing.T) {
	for name, malen := range kindSeiten() {
		m, fs := malen()
		ohne := append([]uint8{}, m.Pix...)
		Akku(m, fs, 63)
		if tabs := slices.ContainsFunc(fs, func(f Feld) bool { return f.Tun == Reiter }); tabs == slices.Equal(ohne, m.Pix) {
			t.Errorf("%s: the battery stands where the tabs are, and only there", name)
		}
		for i, alt := range ohne {
			if alt < 255 && m.Pix[i] != alt {
				t.Fatalf("%s: the battery lies over something at %d %d", name, i%m.Stride, i/m.Stride)
			}
		}
		if dir := os.Getenv("SEITEN"); dir != "" {
			f, err := os.Create(filepath.Join(dir, "kind-"+name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, m)
			f.Close()
		}
		if len(fs) == 0 {
			t.Errorf("%s: nothing to touch", name)
		}
		for i, a := range fs {
			if !a.Wo.In(m.Bounds()) || min(a.Wo.Dx(), a.Wo.Dy()) < 80 {
				t.Errorf("%s: %s %s is no place for a child's finger: %v", name, a.Tun, a.ID, a.Wo)
			}
			for _, b := range fs[i+1:] {
				if a.Wo.Overlaps(b.Wo) {
					t.Errorf("%s: %s %s and %s %s overlap", name, a.Tun, a.ID, b.Tun, b.ID)
				}
			}
		}
	}
}

// Jedes Zeichen oben hat seinen eigenen Platz, auf allen Seiten denselben, auch
// wo es gerade fehlt: Wo eben das Buch war, ist nie das Haus.
func TestJedesZeichenHatSeinenPlatz(t *testing.T) {
	platz := map[string]image.Rectangle{"akku": image.Rect(518, 0, Breite, 110)}
	wer := map[string]string{}
	for name, malen := range kindSeiten() {
		_, fs := malen()
		for _, f := range fs {
			was := f.Tun + f.ID
			if f.Wo.Min.Y >= 110 || (f.Tun != Reiter && f.Tun != Regal && f.Tun != Folgen) {
				continue
			}
			if alt, da := platz[was]; da && alt != f.Wo {
				t.Errorf("%s: %s is at %v, on %s at %v", name, was, f.Wo, wer[was], alt)
			}
			platz[was], wer[was] = f.Wo, name
		}
	}
	if len(platz) != 5 {
		t.Errorf("house, three signs and the battery: %v", platz)
	}
	for a, x := range platz {
		for b, y := range platz {
			if a != b && x.Overlaps(y) {
				t.Errorf("%s and %s share a place: %v %v", a, b, x, y)
			}
		}
	}
}
