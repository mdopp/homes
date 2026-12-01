package kontaktantwort

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/namen"
)

// Field bug 2026-11-30, and why the tests before did not see it: every test of a name built the
// card, the change and the phone's answer from the same strings, so the name before always
// matched; the phone's answer was a fake, never a phone whose name row differed from Homes'
// mirror. These hold a name as one unit against the shapes names have in the field.

// goldenFall is one case of testdata/namen.json, the vectors homes-android pins a copy of. Its
// phone row is measured, not written here: Telefon names a shape of testdata/android-split.json
// (what Android's contacts provider stored, homes-android LiveE2ENamenMessung), "" none.
type goldenFall struct {
	Was         string       `json:"was"`
	Telefon     string       `json:"telefon"`
	zeile       *goldenZeile // the measured row Telefon names
	Vorher      GanzerName   `json:"vorher"`
	Nachher     GanzerName   `json:"nachher"`
	Erzwingen   bool         `json:"erzwingen"`
	Geschrieben bool         `json:"geschrieben"`
	Danach      *GanzerName  `json:"danach"`
	AmHandy     *GanzerName  `json:"am_handy"`
}

// goldenZeile is the phone's StructuredName row.
type goldenZeile struct {
	Vorname, Weitere, Nachname, Zusatz string
}

func golden(t *testing.T) []goldenFall {
	t.Helper()
	b, err := os.ReadFile("testdata/namen.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Faelle []goldenFall `json:"faelle"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Faelle) < 10 {
		t.Fatalf("only %d cases", len(doc.Faelle))
	}
	gemessen := androidSplit(t)
	for i, g := range doc.Faelle {
		if g.Telefon == "" {
			continue
		}
		doc.Faelle[i].zeile = gemessen.zeile(t, g.Was, g.Telefon)
	}
	return doc.Faelle
}

// gemessen is testdata/android-split.json: what Android stored for each shape of a name, measured.
type gemessen struct {
	Gemessen []struct {
		API    int    `json:"api"`
		Locale string `json:"locale"`
	} `json:"gemessen"`
	Formen map[string]struct {
		UeberallGleich bool         `json:"zeile_ueberall_gleich"`
		Zeile          *goldenZeile `json:"zeile"`
		Zeilen         []struct {
			Zeile          *goldenZeile `json:"zeile"`
			UeberallGleich bool         `json:"ueberall_gleich"`
		} `json:"zeilen"`
	} `json:"formen"`
}

// zeile is the measured row ref names ("<shape>", or "<shape>@<n>" after its n-th write), stored
// alike on every Android measured.
func (m gemessen) zeile(t *testing.T, was, ref string) *goldenZeile {
	t.Helper()
	form, nach, mitNach := strings.Cut(ref, "@")
	f, ok := m.Formen[form]
	z, gleich := f.Zeile, f.UeberallGleich
	if n, err := strconv.Atoi(nach); mitNach && err == nil && n < len(f.Zeilen) {
		z, gleich = f.Zeilen[n].Zeile, f.Zeilen[n].UeberallGleich
	} else if mitNach {
		z = nil
	}
	switch {
	case !ok || z == nil:
		t.Fatalf("%s: the phone row %q is not measured in testdata/android-split.json", was, ref)
	case !gleich:
		t.Fatalf("%s: %q was stored differently across the measurements; a vector must say which", was, ref)
	}
	return z
}

func androidSplit(t *testing.T) (doc gemessen) {
	t.Helper()
	b, err := os.ReadFile("testdata/android-split.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// The truth file is a measurement on more than one Android: API 31, 34 and 35 (Namen-Entwurf PR 0),
// and every phone row a name vector reads was stored the same on each of them.
func TestAndroidSplitGemessen(t *testing.T) {
	doc := androidSplit(t)
	apis := map[int]bool{}
	for _, m := range doc.Gemessen {
		apis[m.API] = true
	}
	for _, api := range []int{31, 34, 35} {
		if !apis[api] {
			t.Errorf("API %d not measured", api)
		}
	}
	if n := len(golden(t)); n == 0 { // each vector's row is checked as it is read: measured, and alike everywhere
		t.Fatal("no vectors")
	}
}

// The golden vectors through Homes' own writer of a whole name (a Haushalts-Kontakt, the phone's
// mirror): a card whose N is the phone's row, the change as Korrekturen makes it, the card after.
func TestNamenGolden(t *testing.T) {
	for _, g := range golden(t) {
		t.Run(g.Was, func(t *testing.T) {
			if g.zeile == nil {
				return // a new contact: only the phone makes one (the app's half of the vectors)
			}
			z := g.zeile
			anzeige := caldav.Namensteile{Vorname: z.Vorname + " " + z.Weitere, Nachname: z.Nachname, Zusatz: &z.Zusatz}.Anzeige("")
			n := strings.Join([]string{z.Nachname, z.Vorname, z.Weitere, "", z.Zusatz}, ";")
			card := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:x\r\nFN:" + anzeige + "\r\nN:" + n + "\r\nEND:VCARD\r\n"
			v, nn := g.Vorher, g.Nachher
			f := Frage{Vorher: Felder{Vorname: v.Vorname, Nachname: v.Nachname},
				Aenderungen: []Aenderung{{Art: ArtName, VorherName: &v, NachherName: &nn, Erzwingen: g.Erzwingen, Stand: Angenommen}}}
			ks, nr := Korrekturen(f)
			if len(ks) != 1 || ks[0].Prop != "N" || len(nr) != 1 {
				t.Fatalf("not one whole name: %+v", ks)
			}
			out, done := caldav.Corrected(card, "x", ks, "20261130T000000Z")
			if done[0] != g.Geschrieben {
				t.Fatalf("written %v, want %v:\n%s", done[0], g.Geschrieben, out)
			}
			got := nameAus(t, out)
			switch {
			case g.Geschrieben && (!gleicherName(got.mitAnzeige(), *g.Danach) || !strings.Contains(out, "FN:"+g.Danach.Anzeige+"\r\n")):
				t.Errorf("after: %+v, want %+v:\n%s", got, *g.Danach, out)
			case !g.Geschrieben && out != card:
				t.Errorf("a name not written changed the card:\n%s", out)
			case !g.Geschrieben && !gleicherName(got.mitAnzeige(), *g.AmHandy):
				t.Errorf("what the phone has: %+v, want %+v", got.mitAnzeige(), *g.AmHandy)
			}
		})
	}
}

// gleicherName says whether a and b are the same name, part by part, the Zusatz by its value.
func gleicherName(a, b GanzerName) bool {
	deref := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	return a.Vorname == b.Vorname && a.Nachname == b.Nachname && deref(a.Zusatz) == deref(b.Zusatz) && a.Anzeige == b.Anzeige
}

// nameAus is the N of the card text as a whole name, its additional names folded into the first.
func nameAus(t *testing.T, card string) GanzerName {
	t.Helper()
	for _, l := range strings.Split(card, "\r\n") {
		if v, ok := strings.CutPrefix(l, "N:"); ok {
			p := caldav.NamensteileVon(v)
			return GanzerName{Vorname: p.Vorname, Nachname: p.Nachname, Zusatz: p.Zusatz}
		}
	}
	t.Fatalf("no N in\n%s", card)
	return GanzerName{}
}

// Real-world shapes through the whole of Homes' path (Namen-Entwurf 2026-11-30): the card as the
// phone's backup left it, the fields the link shows (FelderVon: its real parts, or empty for a name
// known by its display name alone), the answer (Vergleich: one change of the name 1:1), written into
// that card (Korrekturen) or not at all — never half of it, never folded.
func TestNameAlsGanzesDurchHomes(t *testing.T) {
	for _, c := range []struct {
		was, karte                          string
		vorname, weitere, nachname          string
		wantFelder                          [3]string // the fields as the form fills them: vorname, weitere, nachname
		wantN, wantFN, wantVorher, wantNach string
	}{
		{was: "the field bug's card: known by its display name alone", karte: "FN:Björn Würfel (Siebrands)\r\nN:Siebrands);Björn Würfel;;;", vorname: "Björn", nachname: "Würfel geb. Siebrands",
			wantN: "N:Würfel geb. Siebrands;Björn;;;", wantFN: "Björn Würfel geb. Siebrands", wantVorher: "Björn Würfel (Siebrands)", wantNach: "Björn Würfel geb. Siebrands"},
		{was: "only a display name, nobody splits it", karte: "FN:Björn Würfel (Siebrands)", vorname: "Björn", nachname: "Würfel geb. Siebrands",
			wantN: "N:Würfel geb. Siebrands;Björn;;;", wantFN: "Björn Würfel geb. Siebrands", wantVorher: "Björn Würfel (Siebrands)", wantNach: "Björn Würfel geb. Siebrands"},
		{was: "umlauts decomposed on the card", karte: "FN:Bjo\u0308rn Mu\u0308ller\r\nN:Mu\u0308ller;Bjo\u0308rn;;;", vorname: "Björn", nachname: "Müller-Lüdenscheidt",
			wantFelder: [3]string{"Bjo\u0308rn", "", "Mu\u0308ller"}, wantN: "N:Müller-Lüdenscheidt;Björn;;;", wantFN: "Björn Müller-Lüdenscheidt", wantVorher: "Björn Müller", wantNach: "Björn Müller-Lüdenscheidt"},
		{was: "a middle name in its own part, its own field", karte: "FN:Hans Peter Meier\r\nN:Meier;Hans;Peter;;", vorname: "Hans-Peter", nachname: "Meier",
			wantFelder: [3]string{"Hans", "Peter", "Meier"}, wantN: "N:Meier;Hans-Peter;;;", wantFN: "Hans-Peter Meier", wantVorher: "Hans Peter Meier", wantNach: "Hans-Peter Meier"},
		{was: "the middle name kept", karte: "FN:Hans Peter Meier\r\nN:Meier;Hans;Peter;;", vorname: "Hans", weitere: "Peter", nachname: "Meyer",
			wantFelder: [3]string{"Hans", "Peter", "Meier"}, wantN: "N:Meyer;Hans;Peter;;", wantFN: "Hans Peter Meyer", wantVorher: "Hans Peter Meier", wantNach: "Hans Peter Meyer"},
		{was: "geb. in the last name", karte: "FN:Maria Schmidt geb. Weber\r\nN:Schmidt geb. Weber;Maria;;;", vorname: "Maria", nachname: "Weber",
			wantFelder: [3]string{"Maria", "", "Schmidt geb. Weber"}, wantN: "N:Weber;Maria;;;", wantFN: "Maria Weber", wantVorher: "Maria Schmidt geb. Weber", wantNach: "Maria Weber"},
		{was: "a Zusatz stays, never on the form", karte: "FN:Thomas Müller (Kita)\r\nN:Müller;Thomas;;;Kita", vorname: "Tom", nachname: "Müller",
			wantFelder: [3]string{"Thomas", "", "Müller"}, wantN: "N:Müller;Tom;;;Kita", wantFN: "Tom Müller (Kita)", wantVorher: "Thomas Müller", wantNach: "Tom Müller"},
		{was: "Android's „, Jr.“ is a clean name", karte: "FN:Karl Weiß\\, Jr.\r\nN:Weiß;Karl;;;Jr.", vorname: "Karl", nachname: "Weiss",
			wantFelder: [3]string{"Karl", "", "Weiß"}, wantN: "N:Weiss;Karl;;;Jr.", wantFN: "Karl Weiss (Jr.)", wantVorher: "Karl Weiß", wantNach: "Karl Weiss"},
	} {
		t.Run(c.was, func(t *testing.T) {
			card := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:x\r\n" + c.karte + "\r\nEND:VCARD\r\n"
			cts := caldav.Contacts(mustParse(t, card))
			vorher := FelderVon(cts[0])
			if got := [3]string{vorher.Vorname, vorher.Weitere, vorher.Nachname}; got != c.wantFelder {
				t.Errorf("the form's fields %q, want %q", got, c.wantFelder)
			}
			nachher := vorher
			nachher.Vorname, nachher.Weitere, nachher.Nachname = c.vorname, c.weitere, c.nachname
			as := Vergleich(vorher, nachher)
			if len(as) != 1 || as[0].Art != ArtName || as[0].VorherTeile == nil || as[0].NachherTeile == nil || as[0].Vorher != namen.Form(c.wantVorher) || as[0].Nachher != c.wantNach {
				t.Fatalf("one change of the whole name: %+v", as)
			}
			as[0].Stand = Angenommen
			f := Frage{Vorher: vorher, Aenderungen: as}
			ks, _ := Korrekturen(f)
			out, done := caldav.Corrected(card, "x", ks, "20261130T000000Z")
			if !done[0] || !strings.Contains(out, c.wantN+"\r\n") || !strings.Contains(out, "FN:"+caldav.EscapeText(c.wantFN)+"\r\n") {
				t.Fatalf("written %v:\n%s", done, out)
			}
			// the same change against a card whose name changed meanwhile: nothing
			anders := strings.Replace(card, "\r\nN:", "\r\nN:X", 1)
			if !strings.Contains(card, "\r\nN:") {
				anders = strings.Replace(card, "\r\nEND:VCARD", "\r\nN:X;;;;\r\nEND:VCARD", 1)
			}
			if out, done := caldav.Corrected(anders, "x", ks, "20261130T000000Z"); done[0] || out != anders {
				t.Errorf("written over another name:\n%s", out)
			}
		})
	}
}

func mustParse(t *testing.T, card string) *caldav.Component {
	t.Helper()
	c, err := caldav.Parse(card)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Namen-Entwurf 2026-11-30, decision 5: a name in the old form — field by field, folded, or a Zusatz
// on its own — still waiting is never sent any more: it comes back to its owner, who sees what the
// phone has and what it would write and decides once: „eintragen“ sends it 1:1 against what the
// phone has now, „lassen“ ends it. The rest of the answer goes on as before.
func TestAltesFormatKommtZurueck(t *testing.T) {
	now := time.Date(2026, 11, 30, 18, 0, 0, 0, time.UTC)
	s := store(t, &now)
	ct := caldav.Contact{UID: "k1", Given: "Björn Würfel", Family: "Siebrands)"}
	as := []Aenderung{{Art: "vorname", Vorher: "Björn Würfel", Nachher: "Björn"}, {Art: "telefon", Nachher: "0171 1"}, {Art: "nachname", Vorher: "Siebrands)", Nachher: "Würfel geb. Siebrands"}}
	for _, ende := range []string{"eintragen", "lassen"} {
		f, err := s.FuersTelefon("anna", ct, as)
		if err != nil {
			t.Fatal(err)
		}
		if !f.Gehalten(0) || f.Gehalten(1) || !f.Gehalten(2) || !slices.Equal(f.Konflikt(), []int{0, 2}) {
			t.Fatalf("%s: the old form is held for its owner: %v", ende, f.Konflikt())
		}
		f, _ = s.VomHandy(f.ID, "anna", []int{1}, nil) // the number written, the names left as they are
		if f.Aenderungen[0].Stand != Angenommen || f.Aenderungen[1].Stand != Uebernommen || len(s.Konflikte("anna", "k1")) != 1 || len(s.Konflikte("ben", "k1")) != 0 {
			t.Fatalf("%s: after the report: %+v", ende, f.Aenderungen)
		}
		jetzt := namen.Name{Vorname: "Björn", Weitere: "Würfel", Nachname: "(Siebrands)", Anzeige: "Björn Würfel (Siebrands)", Zeile: 7, Version: "2"}
		v, n, ok := f.KonfliktNamen(jetzt)
		if !ok || v != jetzt || n != (namen.Name{Vorname: "Björn", Nachname: "Würfel geb. Siebrands"}) {
			t.Fatalf("%s: both names: %+v → %+v", ende, v, n)
		}
		if ende == "lassen" {
			f, _ = s.NameLassen(f.ID, "anna")
			if f.Aenderungen[0].Stand != Abgelehnt || f.Aenderungen[2].Stand != Abgelehnt || len(f.Konflikt()) != 0 || f.WartetAufsHandy() {
				t.Fatalf("lassen: %+v", f.Aenderungen)
			}
			continue
		}
		if _, err := s.NameNochmal(f.ID, "ben", jetzt); err != ErrWeg {
			t.Errorf("ben decides anna's: %v", err)
		}
		f, _ = s.NameNochmal(f.ID, "anna", jetzt)
		neu := f.Aenderungen[len(f.Aenderungen)-1]
		if len(f.Konflikt()) != 0 || !f.WartetAufsHandy() || neu.Art != ArtName || *neu.VorherTeile != jetzt || neu.NachherTeile.Nachname != "Würfel geb. Siebrands" || neu.Stand != Angenommen {
			t.Fatalf("eintragen: %+v", f.Aenderungen)
		}
	}
}

// The field bug's own answer, decided before names went whole: the first name written, the last
// not. What is not written is the whole name as it should be, with the first name the phone has.
func TestNameDesFeldfehlers(t *testing.T) {
	f := Frage{Buch: Privat, UID: "k1", Vorher: Felder{Vorname: "Björn Würfel", Nachname: "Siebrands)"}, Aenderungen: []Aenderung{
		{Art: "vorname", Vorher: "Björn Würfel", Nachher: "Björn", Stand: Uebernommen},
		{Art: "nachname", Vorher: "Siebrands)", Nachher: "Würfel geb. Siebrands", Stand: Uebersprungen},
	}}
	a, teile, ok := f.Namensaenderung(Uebersprungen)
	if !ok || !slices.Equal(teile, []int{1}) || a.VorherName.Text() != "Björn Siebrands)" || a.NachherName.Text() != "Björn Würfel geb. Siebrands" {
		t.Fatalf("%+v %v", a, teile)
	}
}
