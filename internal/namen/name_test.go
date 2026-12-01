package namen

import (
	"encoding/json"
	"os"
	"testing"
)

// TestNameAufAndroid: every name row Android made in the measurement (kontaktantwort/testdata/
// android-split.json, measured on API 31, 34 and 35, never edited by hand) is shown as the plan
// says (Namen-Entwurf 2026-11-30, rule 2): a row whose parts do not make its display name, or have
// half a bracket, by its display name alone; else by its parts, the suffix (the owner's Zusatz) apart.
func TestNameAufAndroid(t *testing.T) {
	b, err := os.ReadFile("../kontaktantwort/testdata/android-split.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Formen map[string]struct {
			Staende []struct {
				Nach string `json:"nach"`
				Roh  []struct {
					Name *Name `json:"name"`
				} `json:"roh"`
			} `json:"staende"`
		} `json:"formen"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{ // the form's row as it was made → how Homes shows it
		"anzeige-geb-klammer":     "Björn Würfel (Geb. Siebrands)",
		"anzeige-klammer":         "Björn Würfel (Siebrands)",
		"anzeige-zusatz-klammer":  "Alex (Urlaub Kreta)",
		"anzeige-zusatz-strich":   "Tom / Kita",
		"anzeige-komma":           "Kraus, Tom",
		"anzeige-komma-bemerkung": "Alexander Block, Lasertag OS aber wann?",
		"anzeige-doppelname":      "Anna-Lena Berg-Schmidt",
		"anzeige-adel":            "Ursula von der Heide",
		"anzeige-zwei-vornamen":   "Hans Peter Meier",
		"anzeige-titel":           "Dr. Eva Roth",
		"anzeige-jr":              "Karl Weiß Jr.",
		"anzeige-geb":             "Maria Schmidt geb. Weber",
		"anzeige-nfd":             "Jürgen Öztürk",
		"anzeige-ein-wort":        "Oma",
		"anzeige-emoji":           "Papa ❤️",
		"anzeige-firma":           "Bäckerei Schmidt GmbH",
		"anzeige-leerzeichen":     "Anna Lena Berg",
		"teile-weitere":           "Hans Peter Meier",
		"teile-titel":             "Dr. Eva Roth",
		"teile-jr":                "Karl Weiß",
		"teile-zusatz":            "Thomas Müller",
		"teile-nfd":               "Björn Müller",
		"teile-leerzeichen":       "Anna Lena Berg",
		"teile-geb":               "Maria Schmidt geb. Weber",
		"teile-lautschrift":       "Jürgen Öztürk",
		"teile-und-anzeige":       "Björn Würfel (Geb. Siebrands)",
	}
	nur := map[string]bool{"anzeige-geb-klammer": true, "anzeige-zusatz-klammer": true, "anzeige-komma": true,
		"anzeige-komma-bemerkung": true, "anzeige-titel": true, "anzeige-jr": true, "teile-und-anzeige": true}
	for form, w := range want {
		f, ok := m.Formen[form]
		if !ok || len(f.Staende) == 0 || len(f.Staende[0].Roh) == 0 || f.Staende[0].Roh[0].Name == nil {
			t.Errorf("%s: not measured", form)
			continue
		}
		n := *f.Staende[0].Roh[0].Name
		if got := n.Text(); got != w {
			t.Errorf("%s: Text %q, want %q", form, got, w)
		}
		if got := n.NurAnzeige(); got != nur[form] {
			t.Errorf("%s: NurAnzeige %v, want %v", form, got, nur[form])
		}
	}
}

// TestNameGleich: five parts in Form; the display name, the phonetic parts and the row do not count.
func TestNameGleich(t *testing.T) {
	a := Name{Vorname: "Bj" + "örn", Nachname: " Würfel ", Anzeige: "x", Zeile: 3, Version: "1", PhonVorname: "B"}
	if !a.Gleich(Name{Vorname: "Björn", Nachname: "Würfel"}) {
		t.Error("NFC and spaces: one name")
	}
	for _, b := range []Name{{Vorname: "Björn", Nachname: "Würfel", Suffix: "Kita"}, {Vorname: "Björn", Weitere: "W.", Nachname: "Würfel"}, {Praefix: "Dr.", Vorname: "Björn", Nachname: "Würfel"}, {Vorname: "björn", Nachname: "Würfel"}} {
		if a.Gleich(b) {
			t.Errorf("%+v is another name", b)
		}
	}
	if !(Name{}).Leer() || (Name{Anzeige: "Oma"}).Leer() || !(Name{Anzeige: "Oma"}).OhneTeile() {
		t.Error("Leer, OhneTeile")
	}
	if got := (Name{Nachname: "N", Vorname: "V", Weitere: "W", Praefix: "P", Suffix: "S"}).Teile(); got != [5]string{"N", "V", "W", "P", "S"} {
		t.Errorf("Teile %q", got)
	}
}
