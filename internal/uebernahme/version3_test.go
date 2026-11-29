package uebernahme

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/netz"
)

// zeileFuers is a phone's relation change as the app reads it: the card, its other, the kind, the word.
func zeileFuers(ks []kontaktantwort.Frage) (out []string) {
	for _, k := range ks {
		a := k.Aenderungen[0]
		out = append(out, k.UID+": "+a.Nachher+"="+a.NachherArt+"|"+a.NachherLabel)
	}
	return out
}

// The owner's examples (2026-11-29), as the archive sends them in version
// 3: „Frau meines Cousins Thomas“ is Sandra partner of Thomas, and to her
// phone card also her relation to the person (decision 9); „Ex-Frau meines
// Onkels Peter, Mutter meiner Cousine Lisa“ is two lines, the household
// cards with the TYPE and Homes' word (decision 11); a pair may have two
// roles (decision 1), a parent a step one.
func TestVersion3Beispiele(t *testing.T) {
	et := neuerEmpfang(t)
	sandra := Ende{Name: "Sandra Roth", Handy: "k-sandra"}
	thomas := Ende{Name: "Thomas Roth", Handy: "k-thomas"}
	anna := Ende{Name: "Anna Berg"} // the person: no phone card of her own
	zeilen := []Zeile{
		{X: sandra, Y: thomas, Rolle: netz.Rolle{Art: "partner"}},
		{X: sandra, Y: anna, Rolle: netz.Rolle{Art: Andere}, Label: "Partner/in von Thomas (Cousin/e)"},
	}
	if rec := et.post("anna-geheim", paket("anna", et.jetzt, et.nonce(), zeilen...)); rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	want := []string{"k-thomas: Sandra Roth=partner|", "k-sandra: Thomas Roth=partner|", "k-sandra: Anna Berg=andere|Partner/in von Thomas (Cousin/e)"}
	if got := zeileFuers(et.an.FuersHandy("anna")); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("the phone:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	petra, peter := Ende{Name: "Carla Wolf", Haushalt: "c"}, Ende{Name: "Anna Berg", Haushalt: "a"} // the household's two cards
	for _, c := range []struct {
		z      Zeile
		yx, xy string // on Y's card, on X's
	}{
		{Zeile{X: petra, Y: peter, Rolle: netz.Rolle{Art: "partner", Ex: true}}, `TYPE=acquaintance;X-HOMES-LABEL="Ex-Partner/in"`, `TYPE=acquaintance;X-HOMES-LABEL="Ex-Partner/in"`},
		{Zeile{X: petra, Y: peter, Rolle: netz.Rolle{Art: "eltern"}, Auch: []netz.Rolle{{Art: "pate"}}}, `TYPE=parent;X-HOMES-LABEL="Mutter/Vater · Pate/Patin"`, `TYPE=child;X-HOMES-LABEL="Kind · Patenkind"`},
		{Zeile{X: petra, Y: peter, Rolle: netz.Rolle{Art: "eltern", Stief: true}}, `TYPE=parent;X-HOMES-LABEL="Stiefmutter/-vater"`, `TYPE=child;X-HOMES-LABEL="Stiefkind"`},
		{Zeile{X: petra, Y: peter, Rolle: netz.Rolle{Art: "geschwister", Halb: true}}, `TYPE=sibling;X-HOMES-LABEL="Halbgeschwister"`, `TYPE=sibling;X-HOMES-LABEL="Halbgeschwister"`},
		{Zeile{X: petra, Y: peter, Rolle: netz.Rolle{Art: "onkel"}}, `TYPE=kin;X-HOMES-LABEL="Onkel/Tante"`, `TYPE=kin;X-HOMES-LABEL="Neffe/Nichte"`},
	} {
		if rec := et.post("anna-geheim", paket("anna", et.jetzt, et.nonce(), c.z)); rec.Code != http.StatusOK {
			t.Fatalf("%+v: %d %s", c.z, rec.Code, rec.Body)
		}
		text := et.karten(t)
		if !strings.Contains(text["a"], "RELATED;"+c.yx+":urn:uuid:c\r\n") || !strings.Contains(text["c"], "RELATED;"+c.xy+":urn:uuid:a\r\n") || strings.Count(text["a"], "RELATED") != 1 {
			t.Errorf("%+v: the cards:\n%s\n%s", c.z.Rolle, text["a"], text["c"])
		}
	}
}

// The person's own words (decision 2) never reach the household book:
// a line of art andere goes to her phone even when both ends have a
// household card, and without a phone card nowhere; Homes takes no label
// on a kind, no markup, no line break, nothing too long, and no modifier
// where it does not fit.
func TestVersion3NurAufsHandy(t *testing.T) {
	et := neuerEmpfang(t)
	beide := Zeile{X: Ende{Name: "Carla Wolf", Haushalt: "c", Handy: "k-carla"}, Y: Ende{Name: "Anna Berg", Haushalt: "a"}, Rolle: netz.Rolle{Art: Andere}, Label: "aus dem Chor"}
	if rec := et.post("anna-geheim", paket("anna", et.jetzt, et.nonce(), beide)); rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	text := et.karten(t)
	if strings.Contains(text["a"]+text["c"], "Chor") || strings.Contains(text["c"], "RELATED") {
		t.Fatalf("the person's words in the household book:\n%s\n%s", text["a"], text["c"])
	}
	if got := zeileFuers(et.an.FuersHandy("anna")); len(got) != 1 || got[0] != "k-carla: Anna Berg=andere|aus dem Chor" {
		t.Fatalf("the phone: %v", got)
	}
	nurHaushalt := beide
	nurHaushalt.X.Handy = ""
	for name, z := range map[string]Zeile{
		"words, no phone card": nurHaushalt,
		"a label on a kind":    {X: beide.X, Y: beide.Y, Rolle: netz.Rolle{Art: "freund"}, Label: "Trauzeugin"},
		"andere without words": {X: beide.X, Y: beide.Y, Rolle: netz.Rolle{Art: Andere}},
		"markup":               {X: beide.X, Y: beide.Y, Rolle: netz.Rolle{Art: Andere}, Label: "<b>Chor</b>"},
		"a line break":         {X: beide.X, Y: beide.Y, Rolle: netz.Rolle{Art: Andere}, Label: "Chor\nSopran"},
		"too long":             {X: beide.X, Y: beide.Y, Rolle: netz.Rolle{Art: Andere}, Label: strings.Repeat("x", GrenzeLabel+1)},
		"half a parent":        {X: beide.X, Y: beide.Y, Rolle: netz.Rolle{Art: "eltern", Halb: true}},
		"a former friend":      {X: beide.X, Y: beide.Y, Rolle: netz.Rolle{Art: "freund", Ex: true}},
		"two modifiers":        {X: beide.X, Y: beide.Y, Rolle: netz.Rolle{Art: "geschwister", Halb: true, Stief: true}},
		"a bad further role":   {X: beide.X, Y: beide.Y, Rolle: netz.Rolle{Art: "cousin"}, Auch: []netz.Rolle{{Art: "andere"}}},
	} {
		if d, s := Signieren("anna-geheim", paket("anna", et.jetzt, et.nonce(), z)); func() error { _, err := Lesen(d, s, geheim, et.jetzt); return err }() != ErrUngueltig {
			t.Errorf("%s: taken", name)
		}
	}
}

// A former partner reaches an app before version 3 as expartner (its own
// Ex-Partner/in row), a step parent as a parent; a new app writes the word.
func TestRolleHandy(t *testing.T) {
	for _, c := range []struct {
		r          netz.Rolle
		art, label string
	}{
		{netz.Rolle{Art: "partner"}, "partner", ""},
		{netz.Rolle{Art: "partner", Ex: true}, "expartner", "Ex-Partner/in"},
		{netz.Rolle{Art: "eltern", Stief: true}, "eltern", "Stiefmutter/-vater"},
		{netz.Rolle{Art: "cousin"}, "cousin", "Cousin/e"},
		{netz.Rolle{Art: "patenkind"}, "patenkind", "Patenkind"},
	} {
		if art, label := c.r.Handy(); art != c.art || label != c.label {
			t.Errorf("%+v: %q %q", c.r, art, label)
		}
	}
}
