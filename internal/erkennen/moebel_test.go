package erkennen

import "testing"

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
	m := MoebelVon([]Antwort{{Dinge: []Ding{{Name: "Bett", Groesse: "kaputt"}}}, {Roh: "kein JSON"}})
	if len(m) != 1 || m[0].Hoehe != 0.5 || !m[0].Vermutet {
		t.Errorf("one model, one bed, the other raw: %+v", m)
	}
	if m := MoebelVon(nil); m == nil || len(m) != 0 {
		t.Errorf("no probe: %#v", m)
	}
}
