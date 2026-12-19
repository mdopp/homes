package erkennen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/judge"
)

// Welche Art Gerät ein erkanntes Ding sein kann, steht im letzten Teil seines Namens: Leuchten,
// Lampen, Spots, Strahler und Lichtleisten sind Licht, ein Rollo (auch „Fenster mit Rollo“), eine
// Jalousie, ein Rollladen ist ein Rollo, Fernseher, Lautsprecher, Soundbar und Radio sind Medien;
// ein Tisch, ein Fernsehschrank, eine Fußleiste sind nichts davon. Der Artikel folgt demselben Teil.
func TestGeraetArtUndArtikel(t *testing.T) {
	for name, want := range map[string]string{"Stehlampe": "licht", "Hängeleuchte über dem Esstisch": "licht", "Spots": "licht", "Deckenstrahler": "licht",
		"LED-Leiste": "licht", "Lichtleiste": "licht", "Tischlampe": "licht", "Kronleuchter": "licht", "Lampen": "licht", "Deckenlicht": "licht",
		"Fenster mit Rollo": "rollo", "Jalousie": "rollo", "Rollladen": "rollo", "Rollos": "rollo", "Fernseher": "medien", "TV": "medien", "Smart-TV": "medien",
		"Soundbar": "medien", "Lautsprecher": "medien", "Radio": "medien",
		"Esstisch": "", "Fernsehschrank": "", "TV-Board": "", "Fußleiste": "", "Lampenschirm": "", "Oberlicht": "", "Sofa": "", "": ""} {
		if got := GeraetArt(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
	for name, want := range map[string]string{"Stehlampe": "die", "Hängeleuchte über dem Esstisch": "die", "Fernseher": "der", "Kronleuchter": "der",
		"Rollo": "das", "Fenster mit Rollo": "das", "Radio": "das", "Jalousie": "die", "Spots": "die*", "Lampen": "die*", "Deckenstrahler": "der"} {
		a, mehr := Artikel(name)
		if got := a + map[bool]string{true: "*"}[mehr]; got != want {
			t.Errorf("Artikel %q: %q, want %q", name, got, want)
		}
	}
}

// verbunden is each thing as „Ding=Gerät“ (by the owner: „!“), „Ding?Gerät|Gerät“ (asked), „Ding-“ (not switchable).
func verbunden(vs []Verbindung) string {
	var out []string
	for _, v := range vs {
		switch {
		case v.Frage:
			var ids []string
			for _, k := range v.Wahl {
				ids = append(ids, k.ID)
			}
			out = append(out, v.Ding+"?"+strings.Join(ids, "|"))
		case v.Geraet != "":
			out = append(out, v.Ding+map[bool]string{true: "!", false: "="}[v.Hand]+v.Geraet)
		default:
			out = append(out, v.Ding+"-")
		}
	}
	return strings.Join(out, ", ")
}

func dinge(namen ...string) []Eintrag {
	var es []Eintrag
	for _, n := range namen {
		es = append(es, Eintrag{Name: n, Von: []string{"Inkling 2 Mini"}})
	}
	return es
}

// Ein Ding und ein Gerät seiner Art im Raum sind eins; Namen, die übereinstimmen, verbinden auch
// unter mehreren („Stehlampe“ und „Stehlampe Wohnzimmer“, „über dem Esstisch“ und „Esstisch“),
// und was danach eins zu eins bleibt, auch; zwei Lampen und zwei Lichter ohne passende Namen
// werden gefragt, mit den freien Geräten; ein Fernseher ohne Fernseher im Raum ist nicht schaltbar;
// was „stimmt nicht“ heißt, und was kein Gerät sein kann (das Sofa), kommt nicht vor; die Arten
// mischen sich nie, ein Garagentor ist kein Kandidat (das sortiert die Seite aus).
func TestVerbinden(t *testing.T) {
	licht := func(id, name string) Kandidat { return Kandidat{ID: id, Name: name, Art: "licht"} }
	for _, c := range []struct {
		name  string
		liste []Eintrag
		ks    []Kandidat
		want  string
	}{
		{"eins zu eins", dinge("Stehlampe", "Sofa"), []Kandidat{licht("light.a", "Deckenlicht")}, "Stehlampe=light.a"},
		{"nach Namen, dann eins zu eins", dinge("Hängeleuchte über dem Esstisch", "Stehlampe"),
			[]Kandidat{licht("light.decke", "Deckenlicht"), licht("light.steh", "Stehlampe Wohnzimmer")}, "Hängeleuchte über dem Esstisch=light.decke, Stehlampe=light.steh"},
		{"der Tisch im Namen", dinge("Pendelleuchte", "Hängeleuchte über dem Esstisch"),
			[]Kandidat{licht("light.ess", "Esstisch"), licht("light.b", "Licht hinten")}, "Pendelleuchte=light.b, Hängeleuchte über dem Esstisch=light.ess"},
		{"mehrdeutig", dinge("Pendelleuchte", "Hängeleuchte über dem Esstisch"), []Kandidat{licht("light.a", "Licht 1"), licht("light.b", "Licht 2")},
			"Pendelleuchte?light.a|light.b, Hängeleuchte über dem Esstisch?light.a|light.b"},
		{"zwei Dinge, ein Gerät", dinge("Lampe", "Stehlampe"), []Kandidat{licht("light.a", "Licht")}, "Lampe?light.a, Stehlampe?light.a"},
		{"kein Gerät", dinge("Fernseher", "Stehlampe"), []Kandidat{licht("light.a", "Licht")}, "Fernseher-, Stehlampe=light.a"},
		{"Arten getrennt", dinge("Rollo", "Fernseher"), []Kandidat{licht("light.a", "Licht"), {ID: "cover.r", Name: "Rollo", Art: "rollo"}},
			"Rollo=cover.r, Fernseher-"},
		{"stimmt nicht", append(dinge("Sofa"), Eintrag{Name: "Stehlampe", Urteil: "nein"}), []Kandidat{licht("light.a", "Licht")}, ""},
		{"das Wort des Besitzers", []Eintrag{{Name: "Stehlampe", Geraet: "light.b"}, {Name: "Lampe"}, {Name: "Spots", Geraet: Keine}},
			[]Kandidat{licht("light.a", "Stehlampe"), licht("light.b", "Licht")}, "Stehlampe!light.b, Lampe=light.a, Spots-"},
		{"das Gerät des Besitzers ist weg", []Eintrag{{Name: "Stehlampe", Geraet: "light.weg"}, {Name: "Lampe"}}, []Kandidat{licht("light.a", "Licht")},
			"Stehlampe?light.a, Lampe?light.a"},
	} {
		vs := Verbinden(c.liste, c.ks, "Wohnzimmer")
		if got := verbunden(vs); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
		for _, v := range vs {
			if v.Verloren != "" && (c.name != "das Gerät des Besitzers ist weg" || v.Verloren != "light.weg") {
				t.Errorf("%s: %s lost %q", c.name, v.Ding, v.Verloren)
			}
		}
	}
}

// Das Wort des Besitzers zu einem Gerät steht am Namen des Dings: es überdauert ein „stimmt“, einen
// neuen Lauf der Modelle (der seine Antworten ersetzt), und „Ausblenden“ ändert das Gerät nicht.
func TestVerbindenBleibt(t *testing.T) {
	dir := t.TempDir()
	modelle := []Antwort{{Modell: "inkling-2-mini", Dinge: []Ding{{Name: "Hängeleuchte"}, {Name: "Pendelleuchte"}, {Name: "Fernseher"}}}}
	b, _ := json.Marshal(map[string][]Antwort{"kueche": modelle})
	if err := os.WriteFile(filepath.Join(dir, "erkennen.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	p := Open(dir, &judge.Client{})
	if err := p.Verbinden("kueche", "Hängeleuchte", "light.ess", false); err != nil {
		t.Fatal(err)
	}
	if err := p.Verbinden("kueche", "Fernseher", "", true); err != nil {
		t.Fatal(err)
	}
	if err := p.Urteilen("kueche", "Hängeleuchte", "ja"); err != nil {
		t.Fatal(err)
	}
	if err := p.aendern(func(all map[string][]Antwort) error { // a new run: the models' answers anew, the owner's word kept, as lauf does
		all["kueche"] = append([]Antwort{{Modell: "qwen3.6-35b-a3b", Dinge: []Ding{{Name: "Hängeleuchten"}, {Name: "Pendelleuchte"}, {Name: "Fernseher"}}}}, all["kueche"][1:]...)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	all, _ := p.Alle()
	ks := []Kandidat{{ID: "light.ess", Name: "Esslicht", Art: "licht"}, {ID: "light.b", Name: "Licht", Art: "licht"}}
	vs := Verbinden(Liste(all["kueche"]), ks, "Küche")
	if got := verbunden(vs); got != "Hängeleuchten!light.ess, Pendelleuchte=light.b, Fernseher-" {
		t.Errorf("after a new run: %s", got)
	}
	if !vs[2].Still || vs[0].Still {
		t.Errorf("hidden: %+v", vs)
	}
	if e := Liste(all["kueche"])[0]; e.Urteil != "ja" {
		t.Errorf("stimmt lost: %+v", e)
	}
	if err := p.Verbinden("flur", "Lampe", "light.a", false); !os.IsNotExist(err) {
		t.Errorf("a room never looked at: %v", err)
	}
}
