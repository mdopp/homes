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
		case b.NurTelefon() && !b.App:
			t.Errorf("%s: the phone's own, but not in the app", b.ID)
		}
		ids[b.ID] = true
		// a page is one area's, but for the app's way into Homes
		if p, ok := pfade[b.Pfad]; ok && b.Pfad != "" && b.ID != "homes" {
			t.Errorf("%s: %s is %s's page already", b.ID, b.Pfad, p)
		}
		pfade[b.Pfad] = b.ID
	}
	if Rang("start") >= Rang("geraete") || Rang("kalender")+5 >= Rang("apps") || Rang("gibtsnicht") != 0 {
		t.Errorf("Rang: start %d, geraete %d, kalender %d, apps %d", Rang("start"), Rang("geraete"), Rang("kalender"), Rang("apps"))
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
		{"an admin, not the owner", mehr("ausloeser", "auftraege", "gaeste"), true, []string{"box", "auftraege", "gaeste"}, []string{"archiv", "musik"}},
		{"the owner with her archive", mehr("archiv"), true, []string{"archiv", "box"}, []string{"ausloeser", "auftraege"}},
		{"an admin's key for a person", mehr("auftraege", "gaeste"), false, nil, []string{"auftraege", "gaeste", "box"}},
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

// TestStartHasTwelveTiles (owner 2026-12-23: „radikal einfach“): the web
// and the app show the same tiles in the same order, and never a
// thirteenth: a new area moves into one of these. What is heard and
// watched is behind one tile, the seldom needed behind the gear.
func TestStartHasTwelveTiles(t *testing.T) {
	an := func(o Ort) (out []string) {
		for _, b := range Katalog {
			if b.Ort == o {
				out = append(out, b.ID)
			}
		}
		return out
	}
	for o, want := range map[Ort][]string{
		Kachel:      {"einkauf", "notizen", "kontakte", "dokumente", "netzlaufwerk", "hoeren", "gesehen", "energie", "archiv", "standort", "auftraege", "gaeste"},
		HoerenSehen: {"musik-fuer-dich", "musik", "podcasts"},
		Zahnrad:     {"meine-daten", "kalender", "apps", "box"},
	} {
		if got := an(o); !slices.Equal(got, want) {
			t.Errorf("ort %d: %v, want %v", o, got, want)
		}
	}
}

// TestHoerenSehenOnlyWithARow: the tile is there while one of its rows is.
func TestHoerenSehenOnlyWithARow(t *testing.T) {
	for _, c := range []struct {
		warum string
		want  bool
	}{{"", true}, {Fehlt, false}} {
		l, err := Bauen([]Modul{{Name: "podcasts", Warum: c.warum, Grund: map[string]string{Fehlt: "Kein Audiobookshelf."}[c.warum]}})
		if err != nil {
			t.Fatal(err)
		}
		bs := l.Bereiche(Kann{}, false, func(w string) string { return w })
		if got := slices.ContainsFunc(bs, func(b BereichJSON) bool { return b.ID == "hoeren" && b.Ort == "kachel" }); got != c.want {
			t.Errorf("podcasts %q: the tile is there %t, want %t", c.warum, got, c.want)
		}
	}
}

// TestStartIsTheAppsOrder: Start's sections, the web's and /napi/start's,
// in one order (owner 2026-12-23): Jetzt, Für dich while something waits,
// Deine Geräte, Alles auf einen Blick.
func TestStartIsTheAppsOrder(t *testing.T) {
	if want := []string{"jetzt", "aufgaben", "geraete", "bereiche"}; !slices.Equal(Start, want) {
		t.Errorf("Start: %v, want %v", Start, want)
	}
}

// TestTheWebsTilesHaveAPage: every web tile opens a page in Homes, and the
// sections that lead somewhere themselves (Geräte's „Alle →“, Deine
// Aufgaben's line) are no tile beside them.
func TestTheWebsTilesHaveAPage(t *testing.T) {
	for _, b := range Katalog {
		if b.Ort != Nirgends && b.Pfad == "" && !b.App {
			t.Errorf("%s: a web tile without a page", b.ID)
		}
	}
	for _, id := range []string{"start", "geraete", "aufgaben"} {
		if mustBereich(t, id).Ort != Nirgends {
			t.Errorf("%s: a tile, but Start leads there itself", id)
		}
	}
}
