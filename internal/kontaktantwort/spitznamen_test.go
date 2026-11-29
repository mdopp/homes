package kontaktantwort

import (
	"slices"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
)

// Nicknames and tags are sets: the same in another case is no change, one gone a removal, one more new.
func TestSpitznamenVergleich(t *testing.T) {
	vorher := Felder{Spitznamen: []string{"Anni", "Alt"}, Profile: []Profil{{"Steam", "anni_88"}, {"Xbox", "weg"}}}
	nachher := Sauber(Felder{Spitznamen: []string{"anni", " Neu ", "neu", ""}, Profile: []Profil{{"steam", "ANNI_88"}, {"discord", "anna.b"}, {"Twitch", ""}}})
	if !slices.Equal(nachher.Spitznamen, []string{"anni", "Neu"}) || !slices.Equal(nachher.Profile, []Profil{{"Steam", "ANNI_88"}, {"Discord", "anna.b"}}) {
		t.Fatalf("Sauber %+v", nachher)
	}
	as := Vergleich(vorher, nachher)
	want := []Aenderung{{Art: "spitzname", Vorher: "Alt"}, {Art: "spitzname", Nachher: "Neu"}, {Art: "profil", Vorher: "weg", VorherArt: "Xbox"}, {Art: "profil", Nachher: "anna.b", NachherArt: "Discord"}}
	if len(as) != len(want) {
		t.Fatalf("%+v", as)
	}
	for i := range want {
		if as[i].Art != want[i].Art || as[i].Vorher != want[i].Vorher || as[i].Nachher != want[i].Nachher || as[i].VorherArt != want[i].VorherArt || as[i].NachherArt != want[i].NachherArt {
			t.Fatalf("%d: %+v, want %+v", i, as[i], want[i])
		}
	}
	if !as[0].Entfernen() || !as[2].NurAngekreuzt() || as[1].NurAngekreuzt() {
		t.Error("a removal must be ticked, a new one not")
	}
	for i := range as {
		as[i].Stand = Angenommen
	}
	ks, _ := Korrekturen(Frage{Aenderungen: as})
	if ks[0].Prop != "NICKNAME" || ks[2].Prop != "X-SOCIALPROFILE" || ks[2].Art != "Xbox" || ks[2].Alt != "weg" || ks[3].Art != "Discord" {
		t.Fatalf("%+v", ks)
	}
}

// A tag's dots, underscores, # and digits are its own; markup, a control character and more than 40 are not.
func TestSpitznamenForm(t *testing.T) {
	ok := Felder{Spitznamen: []string{"Mrs. B_99#1", "Der (Lange)", "Ölauge’s"}, Profile: []Profil{{"Battle.net", "Tom#1234"}, {"Mein Server", "t.o.m_"}, {"", "ohne"}}}
	if e := Formfehler(Felder{}, ok, "49"); len(e) != 0 {
		t.Fatalf("%v", e)
	}
	falsch := Felder{Spitznamen: []string{"<b>x</b>", "12345678901234567890123456789012345678901"}, Profile: []Profil{{"<i>", "x"}, {"Steam", "a\"b"}}}
	e := Formfehler(Felder{}, falsch, "49")
	for _, k := range []string{"spitz.0", "spitz.1", "profil-plattform.0", "profil.1"} {
		if e[k] == "" {
			t.Errorf("%s not refused: %v", k, e)
		}
	}
	if e := Formfehler(Felder{Spitznamen: []string{"<alt>"}}, Felder{Spitznamen: []string{"<alt>"}}, "49"); len(e) != 0 {
		t.Errorf("the card's own refused: %v", e)
	}
}

// A new person's nicknames and tags arrive, and find the card that has one of them.
func TestSpitznamenNeuePerson(t *testing.T) {
	f := Frage{Neu: true, Aenderungen: []Aenderung{{Art: "vorname", Nachher: "Tom"}, {Art: "spitzname", Nachher: "Der Lange"}, {Art: "profil", Nachher: "tom_88", NachherArt: "Steam"}}}
	a := f.Ankunft()
	if len(a.Felder) != 2 || a.Felder[0] != (AnkunftFeld{"spitzname", "Der Lange"}) || a.Felder[1] != (AnkunftFeld{"profil", "Steam: tom_88"}) {
		t.Fatalf("%+v", a.Felder)
	}
	cards := []caldav.Contact{{UID: "a", Name: "Thomas Groß", Nicknames: []string{"der lange"}}, {UID: "b", Name: "Bert", Profile: []caldav.Profil{{Plattform: "Steam", Name: "TOM_88"}}}, {UID: "c", Name: "Carl"}}
	ks := Kandidaten(cards, f, "49")
	if len(ks) != 2 || !slices.Contains(ks[0].Gruende, GleicherSpitzname) || !slices.Contains(ks[1].Gruende, GleicherSpitzname) {
		t.Fatalf("%+v", ks)
	}
	as := Ergaenzung(f, cards[0])
	if !slices.ContainsFunc(as, func(a Aenderung) bool { return a.Art == "profil" && a.Nachher == "tom_88" }) ||
		slices.ContainsFunc(as, func(a Aenderung) bool { return a.Art == "spitzname" }) {
		t.Fatalf("Ergaenzung %+v", as)
	}
}
