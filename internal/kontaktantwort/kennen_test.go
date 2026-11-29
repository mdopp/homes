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

// aufzuraeumen are the field bug's names (2026-11-29: surnames proposed as groups) beside the ones
// that do carry a Zusatz.
func aufzuraeumen() []caldav.Contact {
	return []caldav.Contact{
		{UID: "agnes", Name: "Agnes Büscher", Given: "Agnes", Family: "Büscher"},
		{UID: "bernd", Name: "Bernd Büscher", Given: "Bernd", Family: "Büscher"},
		{UID: "dora", Name: "Dora Maria Büscher", Given: "Dora Maria", Family: "Büscher"},
		{UID: "carl", Name: "Carl Büscher"},
		{UID: "block", Name: "Alexander Block", Given: "Alexander", Family: "Block"},
		{UID: "karl", Name: "Karl Heinz Block"},
		{UID: "roxlau", Name: "Alexander Roxlau", Given: "Alexander", Family: "Roxlau"},
		{UID: "erik", Name: "Erik Roxlau"},
		{UID: "alex", Name: "Alex (Griche Haren)", Given: "Alex (Griche Haren)"},
		{UID: "anna", Name: "Anna [Yoga]"},
		{UID: "berta", Name: "Berta Kurz (Yoga)", Given: "Berta", Family: "Kurz"},
		{UID: "thomas", Name: "Thomas - Kita", Given: "Thomas - Kita"},
		{UID: "uwe", Name: "Uwe / Sport"},
		{UID: "vera", Name: "Vera, Chor", Given: "Vera,", Family: "Chor"},
		{UID: "wim", Name: "Wim, Chor", Given: "Wim"},
		{UID: "hans", Name: "Müller, Hans"},
		{UID: "tm", Name: "Thomas Müller Kita", Given: "Thomas", Family: "Müller Kita"},
		{UID: "as", Name: "Anna Schmidt Kita"},
		{UID: "jan", Name: "Jan Kita"},
		{UID: "otto", Name: "Otto (Verein)"},
		{UID: "sven", Name: "Sven Schmidt", Given: "Sven", Family: "Schmidt", Categories: []string{"Verein"}},
		{UID: "lisa", Name: "Lisa (Kita)"},
		{UID: "maria", Name: "Maria (Kita)", Suffix: "Kita"},
		{UID: "f", Name: "Bäckerei (Kita)", Categories: []string{caldav.FirmCategory}},
	}
}

// A surname is never a Zusatz (N's family name, „Vorname Nachname“, however many share it); a
// parenthesis or bracket, a separator, a third word three contacts end in are; the group only when
// shared or a group already; never one with a Zusatz, in lassen or a firm's.
func TestAufraeumen(t *testing.T) {
	vs := Aufraeumen(aufzuraeumen(), map[string]bool{"lisa": true})
	got := map[string]Vorschlag{}
	for _, v := range vs {
		got[v.UID] = v
	}
	want := map[string][4]string{
		"alex": {"Alex", "", "Griche Haren", ""}, "anna": {"Anna", "", "Yoga", "Yoga"}, "berta": {"Berta", "Kurz", "Yoga", "Yoga"},
		"thomas": {"Thomas", "", "Kita", "Kita"}, "uwe": {"Uwe", "", "Sport", ""}, "wim": {"Wim", "", "Chor", ""},
		"tm": {"Thomas", "Müller", "Kita", "Kita"}, "as": {"Anna", "Schmidt", "Kita", "Kita"}, "otto": {"Otto", "", "Verein", "Verein"},
	}
	for uid, v := range got {
		if _, ok := want[uid]; !ok {
			t.Errorf("%s suggested: %+v", uid, v)
		}
	}
	for uid, w := range want {
		v, ok := got[uid]
		if !ok || [4]string{v.Vorname, v.Nachname, v.Zusatz, v.Gruppe} != w {
			t.Errorf("%s: %+v, want %v", uid, v, w)
		}
	}
	as := got["tm"].Aenderungen()
	kurz := func(a Aenderung) [3]string { return [3]string{a.Art, a.Vorher, a.Nachher} }
	if len(as) != 3 || kurz(as[0]) != [3]string{"nachname", "Müller Kita", "Müller"} || kurz(as[1]) != [3]string{ArtZusatz, "", "Kita"} || kurz(as[2]) != [3]string{ArtGruppe, "", "Kita"} {
		t.Fatalf("%+v", as)
	}
	if as := got["alex"].Aenderungen(); len(as) != 2 || kurz(as[0]) != [3]string{"vorname", "Alex (Griche Haren)", "Alex"} || kurz(as[1]) != [3]string{ArtZusatz, "", "Griche Haren"} {
		t.Fatalf("no group for a Zusatz nobody shares: %+v", as)
	}
	// the screenshot's own: a surname alone, or with an unshared parenthesis
	if vs := Aufraeumen(aufzuraeumen()[:9], nil); len(vs) != 1 || vs[0].UID != "alex" || vs[0].Gruppe != "" {
		t.Fatalf("%+v", vs)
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
