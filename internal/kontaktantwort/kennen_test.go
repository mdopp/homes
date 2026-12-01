package kontaktantwort

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/namen"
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
	// one name 1:1, the Zusatz its suffix (Namen-Entwurf 2026-11-30), then the group
	if len(as) != 2 || kurz(as[0]) != [3]string{ArtName, "Thomas Müller Kita", "Thomas Müller"} || *as[0].NachherTeile != (namen.Name{Vorname: "Thomas", Nachname: "Müller", Suffix: "Kita"}) || kurz(as[1]) != [3]string{ArtGruppe, "", "Kita"} {
		t.Fatalf("%+v", as)
	}
	if as := got["alex"].Aenderungen(); len(as) != 1 || kurz(as[0]) != [3]string{ArtName, "Alex (Griche Haren)", "Alex"} || as[0].NachherTeile.Suffix != "Griche Haren" {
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

// Field bug 2026-11-30, the owner's two rows: a tail that reads like a remark is a note, the name
// cleaned; a Zusatz that is one of her groups already changes no group, and the phone's own groups
// („My Contacts“) are none of hers.
func TestAufraeumenBemerkungUndNurDieAenderung(t *testing.T) {
	block := caldav.Contact{UID: "block", Name: "Alexander Block, Lasertag OS aber wann?", Given: "Alexander", Family: "Block, Lasertag OS aber wann?"}
	ginten := caldav.Contact{UID: "ginten", Name: "Alexander Ginten, Renegades", Given: "Alexander", Family: "Ginten, Renegades",
		Categories: []string{"Renegades", "TFC OS Renegades ORGAGRUPPE", "TFC OS Renegades", "My Contacts"}}
	vs := Aufraeumen([]caldav.Contact{block, ginten}, nil)
	if len(vs) != 2 {
		t.Fatalf("%+v", vs)
	}
	b, g := vs[0], vs[1]
	if [5]string{b.Vorname, b.Nachname, b.Zusatz, b.Gruppe, b.Notiz} != [5]string{"Alexander", "Block", "", "", "Lasertag OS aber wann?"} {
		t.Errorf("a remark: %+v", b)
	}
	kurz := func(as []Aenderung) (out []string) {
		for _, a := range as {
			out = append(out, a.Art+":"+a.Vorher+">"+a.Nachher)
		}
		return out
	}
	if got := strings.Join(kurz(b.Aenderungen()), " | "); got != "name:Alexander Block, Lasertag OS aber wann?>Alexander Block | notiz:>Lasertag OS aber wann?" {
		t.Errorf("%s", got)
	}
	if g.Zusatz != "Renegades" || g.Notiz != "" || slices.Contains(g.GruppenNachher(), "My Contacts") {
		t.Errorf("Ginten: %+v %v", g, g.GruppenNachher())
	}
	if dazu, weg := g.GruppenAenderung(); len(dazu)+len(weg) != 0 {
		t.Errorf("no group changes: %v %v", dazu, weg)
	}
	if got := strings.Join(kurz(g.Aenderungen()), " | "); got != "name:Alexander Ginten, Renegades>Alexander Ginten" {
		t.Errorf("%s", got)
	}
	// Anpassen: all her groups after; one taken away, one added, never the phone's own
	g.Gruppen = []string{"renegades", "Kicker"}
	if got := strings.Join(kurz(g.Aenderungen()), " | "); got != "name:Alexander Ginten, Renegades>Alexander Ginten | gruppe:TFC OS Renegades ORGAGRUPPE> | gruppe:TFC OS Renegades> | gruppe:>Kicker" {
		t.Errorf("%s", got)
	}
	if (Vorschlag{Contact: g.Contact, Vorname: "Alexander", Nachname: "Ginten, Renegades"}).Aendert() {
		t.Error("the card as it is changes nothing")
	}
	for s, want := range map[string]bool{"Kita": false, "Griche Haren": false, "Lasertag OS aber wann?": true, "Kennt sie vom Sport": true, "Achtung!": true, "Tennisverein Blau-Weiß Haren e.V.": true} {
		if Bemerkung(s) != want {
			t.Errorf("Bemerkung(%q) = %v", s, !want)
		}
	}
}

// „So lassen“ can be undone (owner 2026-11-30: „Doch anpassen“), per person.
func TestOeffnen(t *testing.T) {
	s := &Store{Path: filepath.Join(t.TempDir(), Datei)}
	s.Lassen("anna", "t")
	s.Lassen("anna", "u")
	s.Lassen("ben", "t")
	if err := s.Oeffnen("anna", "t"); err != nil {
		t.Fatal(err)
	}
	if g := s.Gelassen("anna"); g["t"] || !g["u"] || !s.Gelassen("ben")["t"] {
		t.Fatalf("%v %v", g, s.Gelassen("ben"))
	}
	if err := s.Oeffnen("carla", "t"); err != nil {
		t.Fatal(err)
	}
}
