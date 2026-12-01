package kontaktantwort

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/texte"
)

// The tests of the way names go to the phone run with it lifted; the pause's own tests
// (namenPause) switch it on (Schutz 2026-11-30).
func TestMain(m *testing.M) {
	NamenAnsTelefon = true
	os.Exit(m.Run())
}

// namenPause runs t with names held from the phone, as the box runs by default.
func namenPause(t *testing.T) {
	t.Helper()
	NamenAnsTelefon = false
	t.Cleanup(func() { NamenAnsTelefon = true })
}

// Schutz 2026-11-30 (owner „Ja, alle“): while names do not go to the phone, a review of one's own
// contact keeps its name Angehalten and the rest for the phone; one of the household's goes on
// as before; Homes' own changes keep no name (a name alone: ErrNamen, nothing kept), a new
// contact keeps its name; the held name is its contact's page's to say, its owner's only.
func TestNamenPauseKeepsNoNameForThePhone(t *testing.T) {
	namenPause(t)
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	s := store(t, &now)
	vorher := Felder{Vorname: "Björn Würfel (Geb.", Nachname: "Siebrands)", Telefone: []Telefon{{"+49 151 1", "mobil", false}}}
	nachher := Felder{Vorname: "Björn", Nachname: "Würfel", Telefone: []Telefon{{"+49 151 1", "mobil", false}, {"+49 151 2", "privat", false}}}
	token, f, _ := s.Neu("anna", "Anna", Privat, "k1", vorher)
	s.Beantworten(token, Antwort{Aenderungen: Vergleich(vorher, nachher)})
	f, _ = s.Eine(f.ID, "anna")
	stand := make([]string, len(f.Aenderungen))
	for i := range stand {
		stand[i] = Angenommen
	}
	done, err := s.Entscheiden(f.ID, "anna", stand)
	if err != nil {
		t.Fatal(err)
	}
	n := map[string][]string{}
	for _, a := range done.Aenderungen {
		n[a.Stand] = append(n[a.Stand], a.Art)
	}
	if fmt.Sprint(n) != "map[angehalten:[vorname nachname] angenommen:[telefon]]" || !done.WartetAufsHandy() {
		t.Fatalf("decided: %v", n)
	}
	if g, ok := done.NameGehalten(); !ok || g.Felder() != "Björn / Würfel" {
		t.Fatalf("held: %+v %v", g, ok)
	}
	if g, ok := s.NameGehalten("anna", "k1"); !ok || NamenPause(texte.Sprache("de"), g) != "Namen ändert Homes gerade nicht auf deinem Telefon. Bitte im Telefon selbst ändern: Björn / Würfel" {
		t.Fatalf("the line: %+v %v", g, ok)
	}
	for _, o := range [][2]string{{"ben", "k1"}, {"anna", "k2"}, {"anna", ""}} {
		if _, ok := s.NameGehalten(o[0], o[1]); ok {
			t.Errorf("%s sees %q's name", o[0], o[1])
		}
	}
	token, h, _ := s.Neu("anna", "Anna", Haushalt, "h1", vorher) // the household's: written by Homes, as before
	s.Beantworten(token, Antwort{Aenderungen: Vergleich(vorher, nachher)})
	if h, _ = s.Entscheiden(h.ID, "anna", stand); h.Aenderungen[0].Stand != Angenommen {
		t.Fatalf("household: %+v", h.Aenderungen[0])
	}

	ct := caldav.Contact{UID: "k2", Name: "Thomas - Kita", Given: "Thomas", Family: "- Kita"}
	if _, err := s.FuersTelefon("anna", ct, []Aenderung{{Art: "nachname", Vorher: "- Kita", Nachher: ""}, {Art: ArtZusatz, Nachher: "Kita"}}); !errors.Is(err, ErrNamen) {
		t.Fatalf("a name only: %v", err)
	}
	g, err := s.FuersTelefon("anna", ct, []Aenderung{{Art: "vorname", Vorher: "Thomas", Nachher: "Tom"}, {Art: ArtZusatz}, {Art: ArtGruppe, Nachher: "Kita"}})
	if err != nil || len(g.Aenderungen) != 2 || g.Aenderungen[0].Art != ArtZusatz || g.Aenderungen[1].Art != ArtGruppe {
		t.Fatalf("a name and a group: %+v %v", g.Aenderungen, err)
	}
	if _, err := s.NameFuersTelefon("anna", "k2", NameVon(ct), GanzerName{Vorname: "Thomas"}, true); !errors.Is(err, ErrNamen) {
		t.Fatalf("Name reparieren: %v", err)
	}
	vorFotos := len(s.FuersHandy("anna"))
	s.Handy("anna", gesichter.HandyAenderung{UID: "k3", AltVorname: "Juli", Vorname: "Julia", Nachname: "Huesmann"}) // Immich's rename: nothing
	if fh := s.FuersHandy("anna"); len(fh) != vorFotos {
		t.Fatalf("Immich's rename kept: %+v", fh[len(fh)-1])
	}
	s.Handy("anna", gesichter.HandyAenderung{UID: "k3", AltVorname: "Juli", Vorname: "Julia", Bild: []byte{0xff}})
	s.Handy("anna", gesichter.HandyAenderung{Vorname: "Yvonne", Nachname: "Huber"}) // a new contact: its name
	fh := s.FuersHandy("anna")
	if len(fh) != vorFotos+2 || len(fh[vorFotos].Aenderungen) != 1 || fh[vorFotos].Aenderungen[0].Art != "foto" || fh[vorFotos+1].Aenderungen[0].Art != ArtName {
		t.Fatalf("a face and a new contact: %+v", fh[vorFotos:])
	}
}

// A name taken for the phone before the pause is held: still kept, never served as waiting,
// left as it is by the phone's report while the rest of it is written; lifted, it goes.
func TestNamenPauseHoldsWhatWaits(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	s := store(t, &now)
	ct := caldav.Contact{UID: "k1", Name: "Thomas - Kita", Given: "Thomas", Family: "- Kita"}
	nurName, _ := s.FuersTelefon("anna", ct, []Aenderung{{Art: "nachname", Vorher: "- Kita", Nachher: ""}})
	mit, _ := s.FuersTelefon("anna", ct, []Aenderung{{Art: "nachname", Vorher: "- Kita", Nachher: ""}, {Art: ArtZusatz, Nachher: "Kita"}, {Art: ArtGruppe, Nachher: "Kita"}})
	namenPause(t)
	if fh := s.FuersHandy("anna"); len(fh) != 1 || fh[0].ID != mit.ID || !fh[0].Gehalten(0) || !fh[0].Gehalten(1) || fh[0].Gehalten(2) {
		t.Fatalf("waiting: %+v", fh)
	}
	if _, err := s.VomHandy(mit.ID, "anna", []int{2}, nil); err != nil {
		t.Fatal(err)
	}
	f, err := s.Eine(mit.ID, "anna")
	if err != nil || f.Aenderungen[0].Stand != Angenommen || f.Aenderungen[1].Stand != Angenommen || f.Aenderungen[2].Stand != Uebernommen {
		t.Fatalf("after the report: %+v %v", f.Aenderungen, err)
	}
	if g, ok := s.NameGehalten("anna", "k1"); !ok || g.Felder() != "Thomas / – (Kita)" {
		t.Fatalf("held: %q %v", g.Felder(), ok)
	}
	if _, err := s.Eine(nurName.ID, "anna"); err != nil {
		t.Fatalf("the name alone was deleted: %v", err)
	}
	NamenAnsTelefon = true
	if fh := s.FuersHandy("anna"); len(fh) != 1 || fh[0].ID != nurName.ID {
		t.Fatalf("lifted: %+v", fh)
	}
}

// The guest form's prefill (Namen-Entwurf 2026-11-30): a card's name as it is (Teile), its fields
// its real parts — empty for a name known by its display name alone, never a split of it.
func TestFelderVonTeile(t *testing.T) {
	for _, c := range []struct {
		teile           namen.Name
		vor, nach, weit string
	}{
		{namen.Name{Vorname: "Erika", Nachname: "Muster", Anzeige: "Erika Muster"}, "Erika", "Muster", ""},
		{namen.Name{Vorname: "Björn Würfel", Weitere: "(Geb.", Nachname: "Siebrands)", Anzeige: "Björn Würfel (Geb. Siebrands)"}, "", "", ""},
		{namen.Name{Vorname: "Hans", Weitere: "Peter", Nachname: "Meier", Anzeige: "Hans Peter Meier"}, "Hans", "Meier", "Peter"},
		{namen.Name{Vorname: "Tom", Nachname: "Kraus", Anzeige: "Kraus, Tom"}, "", "", ""},
		{namen.Name{Anzeige: "Oma Hilde"}, "", "", ""},
		{namen.Name{Vorname: "Anna", Anzeige: "Anna"}, "Anna", "", ""},
	} {
		f := FelderVon(caldav.Contact{Name: c.teile.Anzeige, Teile: c.teile})
		if f.Vorname != c.vor || f.Nachname != c.nach || f.Weitere != c.weit || f.Teile == nil || *f.Teile != c.teile {
			t.Errorf("%+v: %q %q %q %+v", c.teile, f.Vorname, f.Nachname, f.Weitere, f.Teile)
		}
	}
}
