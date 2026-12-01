package kontaktantwort

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/namen"
)

// Homes' own changes for the phone (owner 2026-11-09, „App erweitern“):
// decided already, served to the owner's phone only, never on a review
// page; a rename of the same contact replaces the one still waiting; a
// new contact (UID "") carries its name and face; the phone's report
// ends each, as a correction's does.
func TestHandyAenderungen(t *testing.T) {
	now := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	s := store(t, &now)
	if err := s.Handy("anna", gesichter.HandyAenderung{UID: "k1", AltVorname: "Juli", Vorname: "Juliane", Nachname: "Huesmann"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Handy("anna", gesichter.HandyAenderung{UID: "k1", AltVorname: "Juli", Vorname: "Julia", Nachname: "Huesmann"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Handy("anna", gesichter.HandyAenderung{Vorname: "Yvonne", Nachname: "Huber", Bild: []byte{0xff, 0xd8}}); err != nil {
		t.Fatal(err)
	}
	fh := s.FuersHandy("anna")
	if len(fh) != 2 || len(s.FuersHandy("ben")) != 0 || len(s.ZuPruefen("anna")) != 0 {
		t.Fatalf("for the phone: %+v", fh)
	}
	um, neu := fh[0], fh[1]
	// one name 1:1, never a first and a last name apart (field bug 2026-11-30; Namen-Entwurf 2026-11-30)
	if a := um.Aenderungen; um.UID != "k1" || um.Name() != "Juli" || len(a) != 1 || a[0].Art != ArtName || a[0].Vorher != "Juli" || a[0].Nachher != "Julia Huesmann" ||
		*a[0].VorherTeile != (namen.Name{Vorname: "Juli"}) || *a[0].NachherTeile != (namen.Name{Vorname: "Julia", Nachname: "Huesmann"}) || a[0].NachherName != nil {
		t.Fatalf("rename: %+v", um)
	}
	if neu.UID != "" || neu.Name() != "Yvonne Huber" || len(neu.Aenderungen) != 2 || neu.Aenderungen[0].NachherTeile.Text() != "Yvonne Huber" || neu.Aenderungen[1].Art != "foto" || len(neu.Aenderungen[1].Bild) != 2 {
		t.Fatalf("new: %+v", neu)
	}
	if _, err := s.VomHandy(neu.ID, "anna", []int{0, 1}, nil); err != nil {
		t.Fatal(err)
	}
	if fh := s.FuersHandy("anna"); len(fh) != 1 || fh[0].UID != "k1" {
		t.Fatalf("after the report: %+v", fh)
	}
}

// Field bug 2026-11-29: each change of a correction's way to the phone is
// told (the phone's live frame, the page's push): decided, Homes' own for
// the phone, the phone's report; nothing that failed. AmHandy is the
// owner's newest one that went to the phone, for a day after the report;
// another person's never.
func TestBeobachtenUndAmHandy(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	s := store(t, &now)
	var gesagt []string
	s.Beobachten(func(f Frage) { gesagt = append(gesagt, fmt.Sprint(f.ID, " ", f.WartetAufsHandy())) })
	vorher := Felder{Vorname: "Oma", Nachname: "Hilde", Teile: &namen.Name{Vorname: "Oma", Nachname: "Hilde", Anzeige: "Oma Hilde"}}
	token, f, _ := s.Neu("anna", "Anna", Privat, "k1", vorher)
	s.Beantworten(token, Antwort{Aenderungen: Vergleich(vorher, Felder{Vorname: "Oma", Nachname: "Hilde-Maria"})})
	if _, ok := s.AmHandy("anna", "k1"); ok || len(gesagt) != 0 {
		t.Fatalf("undecided: %v", gesagt)
	}
	if _, err := s.Entscheiden(f.ID, "anna", []string{Angenommen}); err != nil {
		t.Fatal(err)
	}
	s.Entscheiden(f.ID, "anna", []string{Angenommen}) // decided already: ErrWeg, nothing told
	if a, ok := s.AmHandy("anna", "k1"); !ok || a.ID != f.ID || !a.WartetAufsHandy() {
		t.Fatalf("waiting: %+v %v", a, ok)
	}
	for _, o := range [][2]string{{"ben", "k1"}, {"anna", "k2"}, {"anna", ""}} {
		if _, ok := s.AmHandy(o[0], o[1]); ok {
			t.Errorf("%s sees %q", o[0], o[1])
		}
	}
	s.VomHandy(f.ID, "anna", []int{0}, nil)
	s.VomHandy(f.ID, "anna", []int{0}, nil) // nothing waits any more
	if a, ok := s.AmHandy("anna", "k1"); !ok || a.Aenderungen[0].Stand != Uebernommen {
		t.Fatalf("reported: %+v %v", a, ok)
	}
	s.Handy("anna", gesichter.HandyAenderung{UID: "k1", AltVorname: "Oma", Vorname: "Omi"})
	if want := []string{f.ID + " true", f.ID + " false"}; len(gesagt) != 3 || gesagt[0] != want[0] || gesagt[1] != want[1] || !strings.HasSuffix(gesagt[2], " true") {
		t.Fatalf("told: %v", gesagt)
	}
	if a, _ := s.AmHandy("anna", "k1"); a.ID != f.ID {
		t.Errorf("Homes' own change is no answer to show: %+v", a)
	}
	now = now.Add(25 * time.Hour)
	if _, ok := s.AmHandy("anna", "k1"); ok {
		t.Error("a report of yesterday is still said")
	}
}
