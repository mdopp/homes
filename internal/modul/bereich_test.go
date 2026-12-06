package modul

import (
	"slices"
	"testing"
)

// TestKatalogHasEachAreaOnce: one id, one page, a name and a picture each;
// a phone's own area is in the app, and nothing the web lists lacks a page.
func TestKatalogHasEachAreaOnce(t *testing.T) {
	ids, pfade := map[string]bool{}, map[string]string{}
	for _, b := range Katalog {
		switch {
		case b.ID == "" || b.Wort == "" || b.Icon == "":
			t.Errorf("%+v: an area needs an id, a word and a picture", b)
		case ids[b.ID]:
			t.Errorf("%s: twice in the catalog", b.ID)
		case b.NurTelefon() && (!b.App || b.Ort != Nirgends):
			t.Errorf("%s: the phone's own, but not only in the app", b.ID)
		}
		ids[b.ID] = true
		// a page is one area's, but for the tab that opens another's (Haushalt its first pill) and the app's way into Homes
		if p, ok := pfade[b.Pfad]; ok && b.Pfad != "" && b.ID != "kalender" && b.ID != "homes" {
			t.Errorf("%s: %s is %s's page already", b.ID, b.Pfad, p)
		}
		pfade[b.Pfad] = b.ID
	}
	if Rang("start") >= Rang("geraete") || Rang("zusammen")+5 >= Rang("meine-daten") || Rang("gibtsnicht") != 0 {
		t.Errorf("Rang: start %d, geraete %d, zusammen %d, meine-daten %d", Rang("start"), Rang("geraete"), Rang("zusammen"), Rang("meine-daten"))
	}
}

// TestBereicheFollowModulesAndViewer: an off module's areas are gone, an
// admin's only for an admin, an area standing for an app key only while
// the answer carries it; the order is Katalog's.
func TestBereicheFollowModulesAndViewer(t *testing.T) {
	l, err := Bauen([]Modul{{Name: "geraete"}, {Name: "dokumente"}, {Name: "auftraege"},
		{Name: "musik", Warum: Fehlt, Grund: "Kein Eingang."}})
	if err != nil {
		t.Fatal(err)
	}
	ids := func(k Kann, admin bool) (out []string) {
		for _, b := range l.Bereiche(k, admin, func(w string) string { return "<" + w + ">" }) {
			if b.Name != "<"+mustBereich(t, b.ID).Wort+">" {
				t.Errorf("%s: name %q not said by its word", b.ID, b.Name)
			}
			out = append(out, b.ID)
		}
		return out
	}
	mehr := func(keys ...string) Kann { return Kann{App: Angebot{Mehr: keys}} }
	for _, c := range []struct {
		name      string
		k         Kann
		admin     bool
		has, lack []string
	}{
		{"a person", mehr("ausloeser"), false, []string{"geraete", "dokumente", "ausloeser", "meine-daten"}, []string{"musik", "platte", "box", "auftraege", "archiv", "kalender"}},
		{"an admin, not the owner", mehr("ausloeser", "auftraege"), true, []string{"box", "auftraege"}, []string{"archiv", "musik"}},
		{"the owner with her archive", mehr("archiv"), true, []string{"archiv", "box"}, []string{"ausloeser", "auftraege"}},
		{"an admin's key for a person", mehr("auftraege"), false, nil, []string{"auftraege", "box"}},
	} {
		got := ids(c.k, c.admin)
		for _, id := range c.has {
			if !slices.Contains(got, id) {
				t.Errorf("%s: %s missing from %v", c.name, id, got)
			}
		}
		for _, id := range c.lack {
			if slices.Contains(got, id) {
				t.Errorf("%s: %s in %v", c.name, id, got)
			}
		}
		if !slices.IsSortedFunc(got, func(a, b string) int { return Rang(a) - Rang(b) }) {
			t.Errorf("%s: not in the catalog's order: %v", c.name, got)
		}
	}
}

func mustBereich(t *testing.T, id string) Bereich {
	i := slices.IndexFunc(Katalog, func(b Bereich) bool { return b.ID == id })
	if i < 0 {
		t.Fatalf("%s: not in the catalog", id)
	}
	return Katalog[i]
}

// TestTheAppsTilesStayAsTheyWere: the app's overview is the reference
// (owner 2026-12-06: „das Aufräumen auf der App … muss genau so clean
// bleiben“): exactly the tiles it showed before the catalog, in its order.
func TestTheAppsTilesStayAsTheyWere(t *testing.T) {
	var got []string
	for _, b := range Katalog {
		if b.App {
			got = append(got, b.ID)
		}
	}
	want := []string{"rezepte", "dokumente", "musik", "standort", "ausloeser", "auftraege", "austausch", "archiv", "homes"}
	if !slices.Equal(got, want) {
		t.Errorf("the app's tiles: %v, want %v", got, want)
	}
}
