package erkennen

import (
	"strings"
	"testing"
)

// Die Art eines Möbels steht im letzten Teil seines Namens (Esstisch ist
// ein Tisch, Schreibtischstuhl ein Stuhl); ihre übliche Höhe gilt, solange
// kein Modell eine Größe nennt, die sich lesen lässt.
func TestArtVon(t *testing.T) {
	for name, want := range map[string]string{"Esstisch": "tisch", "Schreibtischstuhl": "stuhl", "Schreibtisch": "schreibtisch", "Kleiderschrank": "schrank",
		"Ecksofa mit Kissen": "sofa", "Doppelbett": "bett", "Bücherregal": "regal", "Klavier": "ding", "TV": "fernseher"} {
		if got, _, _, _ := ArtVon(name); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
	if _, b, tt, h := ArtVon("Sofa"); b != 2.0 || tt != 0.9 || h != 0.8 {
		t.Errorf("sofa: %v %v %v", b, tt, h)
	}
	if _, _, _, h := ArtVon("Schrank"); h != 2.0 {
		t.Errorf("schrank: %v", h)
	}
	for g, ok := range map[string]bool{"1,2×0,6×0,8": true, "1.2 x 0.6 x 0.8 m": true, "1,2×0,6": false, "groß": false, "12×1×1": false, "": false} {
		if got := masse(g); (len(got) == 3) != ok {
			t.Errorf("%q: %v", g, got)
		}
	}
}

// Zwei Namen sind dasselbe Ding, Groß- und Kleinschreibung, Umlaute und Mehrzahl beiseite, auch eine
// der Möglichkeiten mit „/“; ähnlich, wenn das Hauptwort das andere enthält oder beide gleich enden;
// verschiedene Dinge bleiben verschieden.
func TestAehnlich(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"Sofa", "sofa", 3}, {"Stühle", "Stuhl", 3}, {"Bänke", "Bank", 3}, {"Lampen", "lampe", 3}, {"Sofa/Couch", "Couch", 3}, {"Kühlschrank", "Kuehlschrank", 3},
		{"Bank", "Holzbank", 2}, {"Bank aus Holz", "Holzbank", 2}, {"Lampe", "Stehlampe", 2}, {"Kaminofen", "Ofen", 2}, {"Weißes Regal", "Bücherregal an der Wand", 2},
		{"Holzbank", "Sitzbank", 1}, {"Kaminofen", "Kamin", 1}, {"Oberschränke", "Hochschränke", 1},
		{"Weißes Regal", "Regal an der Wand", 3}, {"Pendelleuchte", "Hängeleuchten (2 stück)", 3}, {"Radiator", "Heizkörper", 3}, {"Küchenmesserhalter", "Messerleiste", 3},
		{"Küchenschränke (oben)", "Oberschränke", 3}, {"Regal (offen, oben rechts)", "Offene Regale", 3}, {"Arbeitsplatte", "Küchenzeile/Arbeitsfläche", 3},
		{"Backofen", "Einbau-Backofen/Mikrowelle", 3}, {"Küchenzeile (unterschränke + arbeitsplatte)", "Küchenzeile", 3}, {"Sofa + Sessel", "Sessel", 3},
		{"Stuhl (blau)", "Stuhl mit blauer Jacke", 3}, {"Stuhl (grün)", "grüner Stuhl", 3}, {"Stühle (2)", "zwei Stühle", 3},
		{"Stuhl (blau)", "grüner Stuhl", 0}, {"Stuhl (blau)", "Stuhl (grün)", 0}, {"Oberschränke", "Unterschränke/Schubladen", 1}, {"Regal (offen)", "Schrank (offen)", 0},
		{"Sofa", "Tisch", 0}, {"Regal an der Wand", "Bild an der Wand", 0}, {"Stuhl", "Tisch", 0}, {"Fenster", "Kissen", 0}, {"", "Sofa", 0},
	} {
		if got, back := Aehnlich(c.a, c.b), Aehnlich(c.b, c.a); got != c.want || back != got {
			t.Errorf("%s ≈ %s: %d (back %d), want %d", c.a, c.b, got, back, c.want)
		}
	}
	if Schluessel("  Stühle ") != "stuhl" || Schluessel("Sofa/Couch") != "sofa/couch" || Schluessel(" - ") != "" {
		t.Errorf("Schluessel: %q %q", Schluessel("Stühle"), Schluessel("Sofa/Couch"))
	}
	// the same name: brackets' counts and places aside, the colour kept; a synonym is like, not the same
	for _, c := range [][3]string{{"Hängeleuchten (2 stück)", "hangeleucht"}, {"Stuhl (blau)", "stuhl·blau"}, {"Stuhl mit blauer Jacke", "stuhl·blau"},
		{"Pendelleuchte", "pendelleucht"}, {"Regal (offen, oben rechts)", "regal"}, {"Einbau-Backofen/Mikrowelle", "einbau backof/mikrowell"}} {
		if got := Schluessel(c[0]); got != c[1] {
			t.Errorf("Schluessel(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// zeilen are the list as „name sicher|vermutet|nein (von) auch“.
func zeilen(es []Eintrag) string {
	var out []string
	for _, e := range es {
		z := e.Name + " " + map[bool]string{true: "sicher", false: "vermutet"}[e.Sicher()]
		if e.Urteil == "nein" {
			z = e.Name + " nein"
		}
		z += " (" + strings.Join(e.Von, "+") + ")"
		if len(e.Auch) > 0 {
			z += " auch " + strings.Join(e.Auch, "+")
		}
		out = append(out, z)
	}
	return strings.Join(out, ", ")
}

func antwort(modell string, namen ...string) Antwort {
	a := Antwort{Modell: modell, Name: map[string]string{inkling: "Inkling", haushalt: "Qwen"}[modell]}
	for _, n := range namen {
		a.Dinge = append(a.Dinge, Ding{Name: n})
	}
	return a
}

// What both models name is sure, under Inkling's name with Qwen's beside it; what one names is
// vermutet; a model missing makes all of the other's vermutet; none answered is an empty list.
func TestListe(t *testing.T) {
	ink := antwort(inkling, "Sofa", "Holzbank", "Kaminofen", "Pendelleuchte", "Regal", "Esstisch", "Couchtisch")
	qwen := antwort(haushalt, "Sofas", "Sitzbank", "Kamin", "Hängeleuchte", "Treppe", "Couchtisch", "Tisch", "Kinderküche")
	for _, c := range []struct {
		name string
		as   []Antwort
		want string
	}{
		{"both", []Antwort{ink, qwen}, "Sofa sicher (Inkling+Qwen), Holzbank sicher (Inkling+Qwen) auch Sitzbank, Kaminofen sicher (Inkling+Qwen) auch Kamin, " +
			"Pendelleuchte sicher (Inkling+Qwen) auch Hängeleuchte, Regal vermutet (Inkling), Esstisch sicher (Inkling+Qwen) auch Tisch, Couchtisch sicher (Inkling+Qwen), " +
			"Treppe vermutet (Qwen), Kinderküche vermutet (Qwen)"},
		{"Qwen missing", []Antwort{antwort(inkling, "Sofa", "Regal"), {Modell: haushalt, Fehler: "kaputt", Grund: "schleife", Roh: "…"}}, "Sofa vermutet (Inkling), Regal vermutet (Inkling)"},
		{"Inkling missing", []Antwort{{Modell: inkling, Fehler: "zeit"}, antwort(haushalt, "Bett")}, "Bett vermutet (Qwen)"},
		{"none", []Antwort{{Modell: inkling, Fehler: "zeit"}, {Modell: haushalt, Fehler: "besetzt"}}, ""},
		{"a thing each, not alike", []Antwort{antwort(inkling, "Sofa"), antwort(haushalt, "Tisch")}, "Sofa vermutet (Inkling), Tisch vermutet (Qwen)"},
		{"each paired once", []Antwort{antwort(inkling, "Stehlampe", "Tischlampe"), antwort(haushalt, "Lampe", "Tischlampe", "Leselampe")},
			"Stehlampe sicher (Inkling+Qwen) auch Lampe, Tischlampe sicher (Inkling+Qwen), Leselampe vermutet (Qwen)"},
		{"the same name first", []Antwort{antwort(inkling, "Couch", "Couchtisch"), antwort(haushalt, "Couchtisch", "Couch")}, "Couch sicher (Inkling+Qwen), Couchtisch sicher (Inkling+Qwen)"},
		{"duplicates collapse", []Antwort{antwort(inkling, "Schrank", "schrank", "Schränke"), antwort(haushalt, "Schrank")}, "Schrank sicher (Inkling+Qwen)"},
	} {
		if got := zeilen(Liste(c.as)); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// The owner's word outweighs the models: „stimmt nicht“ on a sure thing, „stimmt“ on a guess, a
// thing added; it goes on the thing of that very name only; a word on a thing no model names any
// more stays only where he said it is there; an old tick on a model's thing counts too.
func TestListeBesitzer(t *testing.T) {
	hand := Antwort{Modell: Hand, Dinge: []Ding{{Name: "Sofa", Urteil: "nein"}, {Name: "regal", Urteil: "ja"}, {Name: "Teppich", Ergaenzt: true},
		{Name: "Lampe", Urteil: "nein"}, {Name: "Klavier", Urteil: "ja"}, {Name: "Vase", Urteil: "nein"}, {Name: "Bank", Ergaenzt: true, Urteil: "nein"}}}
	alt := antwort(haushalt, "Sofa", "Stehlampe", "Hocker")
	alt.Dinge[2].Urteil = "nein"
	as := []Antwort{hand, antwort(inkling, "Sofa", "Regal", "Stehlampe"), alt} // the owner's answer counts last wherever it is
	want := "Sofa nein (Inkling+Qwen), Regal sicher (Inkling), Stehlampe sicher (Inkling+Qwen), Hocker nein (Qwen), Teppich sicher (), Klavier sicher ()"
	if got := zeilen(Liste(as)); got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
	if es := Liste(as); es[1].Urteil != "ja" || !es[4].Ergaenzt {
		t.Errorf("Regal, Teppich: %+v %+v", es[1], es[4])
	}
}

// The Rundgang's furniture by the same rule: sure, vermutet, never „stimmt nicht“; the model's
// size where it reads, else the kind's.
func TestMoebelVon(t *testing.T) {
	ink := antwort(inkling, "Bett", "Regal", "Stuhl")
	ink.Dinge[0].Groesse = "kaputt"
	ink.Dinge[1].Groesse = "0,8×0,3×1,9"
	m := MoebelVon([]Antwort{ink, antwort(haushalt, "Betten", "Stühle"), {Modell: Hand, Dinge: []Ding{{Name: "Stuhl", Urteil: "nein"}}}})
	if len(m) != 2 || m[0].Name != "Bett" || m[0].Vermutet || m[0].Hoehe != 0.5 || m[1].Name != "Regal" || !m[1].Vermutet || m[1].Hoehe != 1.9 || m[1].Art != "regal" {
		t.Errorf("%+v", m)
	}
	if m := MoebelVon([]Antwort{antwort(inkling, "Bett"), {Modell: haushalt, Roh: "kein JSON"}}); len(m) != 1 || !m[0].Vermutet {
		t.Errorf("one model, the other raw: %+v", m)
	}
	if m := MoebelVon(nil); m == nil || len(m) != 0 {
		t.Errorf("no run: %#v", m)
	}
}
