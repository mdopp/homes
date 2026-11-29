package kontaktantwort

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
)

func eigene() []caldav.Contact {
	return []caldav.Contact{
		{UID: "b", Name: "Björn Beispiel", Given: "Björn", Family: "Beispiel"},
		{UID: "t", Name: "Thomas Kita", Given: "Thomas", Family: "Kita", Ueber: "björn beispiel"},
		{UID: "l", Name: "Lisa Kita", Given: "Lisa", Family: "Kita"},
		{UID: "a", Name: "Anna (Yoga)", Given: "Anna (Yoga)"},
		{UID: "p", Name: "Peter Müller Firma X", Given: "Peter", Family: "Müller Firma X", Ueber: "Niemand Bekanntes"},
		{UID: "m", Name: "Maria Kita", Given: "Maria", Family: "Kita", Suffix: "Kita"},
		{UID: "s", Name: "Sven Schmidt", Given: "Sven", Family: "Schmidt", Categories: []string{"Verein"}},
		{UID: "f", Name: "Bäckerei Kita", Categories: []string{caldav.FirmCategory}},
		{UID: "o", Name: "Otto Verein", Given: "Otto", Family: "Verein"},
	}
}

// Über resolves to one's own contact by its name, case and accents aside; that contact knows whom one met through it.
func TestUeberUndZurueck(t *testing.T) {
	all := eigene()
	if u := UeberVon(all[1], all); u == nil || u.UID != "b" {
		t.Fatalf("UeberVon %+v", u)
	}
	if UeberVon(all[4], all) != nil || UeberVon(all[0], all) != nil {
		t.Error("a name of no contact resolved")
	}
	if ks := KenntUeber(all[0], all); len(ks) != 1 || ks[0].UID != "t" {
		t.Fatalf("KenntUeber %+v", ks)
	}
	if z := Zusatzvorschlag(all[6]); z != "Verein" {
		t.Errorf("first group: %q", z)
	}
	if z := Zusatzvorschlag(all[1]); z != "über björn" {
		t.Errorf("über: %q", z)
	}
	if Zusatzform("Kita") != true || Zusatzform("<b>") || Zusatzform("a\nb") || Zusatzform("12345678901234567890123456789012345678901") {
		t.Error("Zusatzform")
	}
}

// A trailing parenthesis, a place word, a last word several share or that is a group; never one with a Zusatz, a firm's or a single word.
func TestAufraeumen(t *testing.T) {
	vs := Aufraeumen(eigene(), map[string]bool{"l": true})
	got := map[string]Vorschlag{}
	for _, v := range vs {
		got[v.UID] = v
	}
	want := map[string][3]string{"t": {"Thomas", "", "Kita"}, "a": {"Anna", "", "Yoga"}, "p": {"Peter", "Müller", "Firma X"}, "o": {"Otto", "", "Verein"}}
	if len(got) != len(want) {
		t.Fatalf("%+v", vs)
	}
	for uid, w := range want {
		v := got[uid]
		if v.Vorname != w[0] || v.Nachname != w[1] || v.Zusatz != w[2] || v.Gruppe != w[2] {
			t.Errorf("%s: %+v, want %v", uid, v, w)
		}
	}
	as := got["t"].Aenderungen()
	kurz := func(a Aenderung) [3]string { return [3]string{a.Art, a.Vorher, a.Nachher} }
	if len(as) != 3 || kurz(as[0]) != [3]string{"nachname", "Kita", ""} || kurz(as[1]) != [3]string{ArtZusatz, "", "Kita"} || kurz(as[2]) != [3]string{ArtGruppe, "", "Kita"} {
		t.Fatalf("%+v", as)
	}
	if as := got["a"].Aenderungen(); kurz(as[0]) != [3]string{"vorname", "Anna (Yoga)", "Anna"} {
		t.Fatalf("%+v", as)
	}
}

// Decided changes wait for the phone, Angenommen; „So lassen“ is kept per person.
func TestFuersTelefonUndLassen(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	s := &Store{Path: filepath.Join(t.TempDir(), Datei), Now: func() time.Time { return now }}
	if _, err := s.FuersTelefon("anna", caldav.Contact{}, []Aenderung{{Art: ArtZusatz, Nachher: "x"}}); err != ErrWeg {
		t.Errorf("no contact: %v", err)
	}
	f, err := s.FuersTelefon("anna", eigene()[1], []Aenderung{{Art: ArtUeber, Vorher: "björn beispiel", Nachher: "Lisa Kita"}})
	if err != nil || f.Aenderungen[0].Stand != Angenommen || f.Name() != "Thomas Kita" {
		t.Fatalf("%+v %v", f, err)
	}
	if ws := s.FuersHandy("anna"); len(ws) != 1 || ws[0].UID != "t" || len(s.FuersHandy("ben")) != 0 {
		t.Fatalf("%+v", ws)
	}
	if err := s.Lassen("anna", "t"); err != nil {
		t.Fatal(err)
	}
	s.Lassen("anna", "t")
	if g := s.Gelassen("anna"); !g["t"] || len(g) != 1 || len(s.Gelassen("ben")) != 0 {
		t.Fatalf("%v", g)
	}
}
