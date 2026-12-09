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
		// a page is one area's, but for the app's way into Homes
		if p, ok := pfade[b.Pfad]; ok && b.Pfad != "" && b.ID != "homes" {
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
// bleiben“): exactly the tiles it showed before the catalog, in its order,
// Sprechen, the one tile the owner gave it from the web, and Energie, the
// tile it had until 2026-11-28 (owner 2026-12-06: „Die Energie Kachel
// gerne zurück.“), and Apps, Laib's list of the box's pages (owner
// 2026-12-09: „damit niemand Links merken muss“), there while the box has one.
func TestTheAppsTilesStayAsTheyWere(t *testing.T) {
	var got []string
	for _, b := range Katalog {
		if b.App {
			got = append(got, b.ID)
		}
	}
	want := []string{"rezepte", "dokumente", "musik", "energie", "standort", "sprechen", "ausloeser", "auftraege", "austausch", "archiv", "apps", "homes"}
	if !slices.Equal(got, want) {
		t.Errorf("the app's tiles: %v, want %v", got, want)
	}
}

// TestStartIsTheAppsOrder: Start's sections, the web's and /napi/start's,
// in the app's order (owner 2026-12-06): Jetzt, Deine Geräte, Deine
// Aufgaben, Alles auf einen Blick, Gibt es hier noch nicht.
func TestStartIsTheAppsOrder(t *testing.T) {
	if want := []string{"jetzt", "geraete", "aufgaben", "bereiche", "spuren"}; !slices.Equal(Start, want) {
		t.Errorf("Start: %v, want %v", Start, want)
	}
}

// TestTheWebsTilesHaveAPage: every web tile opens a page in Homes, and the
// sections that lead somewhere themselves (Geräte's „Alle →“, Deine
// Aufgaben's line) are no tile beside them.
func TestTheWebsTilesHaveAPage(t *testing.T) {
	for _, b := range Katalog {
		if b.Ort == Kachel && b.Pfad == "" {
			t.Errorf("%s: a web tile without a page", b.ID)
		}
	}
	for _, id := range []string{"start", "geraete", "aufgaben"} {
		if mustBereich(t, id).Ort != Nirgends {
			t.Errorf("%s: a tile, but Start leads there itself", id)
		}
	}
}
