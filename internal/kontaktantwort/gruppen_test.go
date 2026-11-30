package kontaktantwort

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
)

// gruppenKarten: Renegades {ali, ben, cem}, TFC {ben, dora}, tfc ORGA {ben}, Lasertag {dora};
// eve in none, a card without a UID in Renegades, and the phone's own „My Contacts“ everywhere.
func gruppenKarten() []caldav.Contact {
	return []caldav.Contact{
		{UID: "ali", Name: "Ali", Categories: []string{"Renegades", "My Contacts"}},
		{UID: "ben", Name: "Ben", Categories: []string{"Renegades", "TFC", "tfc ORGA", "My Contacts"}},
		{UID: "cem", Name: "Cem", Categories: []string{"renegades"}},
		{UID: "dora", Name: "Dora", Categories: []string{"TFC", "Lasertag"}},
		{UID: "eve", Name: "Eve", Categories: []string{"My Contacts"}},
		{Name: "Ohne UID", Categories: []string{"Renegades"}},
	}
}

// wie is ks as uid: art vorher>nachher, …; one card per line.
func wie(ks []Umgruppiert) string {
	var out []string
	for _, k := range ks {
		var as []string
		for _, a := range k.Aenderungen {
			as = append(as, a.Vorher+">"+a.Nachher)
		}
		out = append(out, k.Contact.UID+": "+strings.Join(as, ", "))
	}
	return strings.Join(out, "\n")
}

// The list: largest first, the phone's own never, a card without a UID in none.
func TestGruppenliste(t *testing.T) {
	var got []string
	for _, g := range Gruppenliste(gruppenKarten()) {
		var ws []string
		for _, m := range g.Mitglieder {
			ws = append(ws, m.UID)
		}
		got = append(got, g.Name+"="+strings.Join(ws, ","))
	}
	if strings.Join(got, " ") != "Renegades=ali,ben,cem TFC=ben,dora Lasertag=dora tfc ORGA=ben" {
		t.Fatal(got)
	}
}

// Merge (owner 2026-11-30): everyone in any of them ends up in the merged group once; a card in
// several loses only the others; one in it in another spelling gets the name as picked.
func TestZusammenlegen(t *testing.T) {
	all, gs := gruppenKarten(), []string{"Renegades", "TFC", "tfc ORGA"}
	if p, d := Zusammen(all, gs); p != 4 || d != 1 {
		t.Fatalf("personen %d, doppelt %d", p, d)
	}
	got := wie(Umgruppieren(all, InEiner(gs), gs, "Renegades"))
	if got != "ben: TFC>, tfc ORGA>\ncem: renegades>, >Renegades\ndora: TFC>, >Renegades" {
		t.Fatalf("\n%s", got)
	}
	// into a new name: every one of them out of each, into it, once
	got = wie(Umgruppieren(all, InEiner(gs[1:]), gs[1:], "Kicker"))
	if got != "ben: TFC>, tfc ORGA>, >Kicker\ndora: TFC>, >Kicker" {
		t.Fatalf("\n%s", got)
	}
	// applied, as the page shows it while the phone writes: nobody twice
	f := Frage{UID: "ben", Buch: Privat, Aenderungen: []Aenderung{{Art: ArtGruppe, Vorher: "TFC", Stand: Angenommen}, {Art: ArtGruppe, Vorher: "tfc ORGA", Stand: Angenommen},
		{Art: ArtGruppe, Nachher: "Renegades", Stand: Angenommen}, {Art: ArtGruppe, Nachher: "Abgelehnt", Stand: Abgelehnt}}}
	nach := MitWartenden(all, []Frage{f})
	if strings.Join(nach[1].Categories, ",") != "Renegades,My Contacts" || strings.Join(all[1].Categories, ",") != "Renegades,TFC,tfc ORGA,My Contacts" {
		t.Fatalf("%v / the mirror's own: %v", nach[1].Categories, all[1].Categories)
	}
}

// Rename: the group's new name on each card; one only in spelling too. Delete: out of it, nothing else.
func TestUmbenennenLoeschen(t *testing.T) {
	all := gruppenKarten()
	if got := wie(Umgruppieren(all, InEiner([]string{"Renegades"}), []string{"Renegades"}, "Die Renegades")); got != "ali: Renegades>, >Die Renegades\nben: Renegades>, >Die Renegades\ncem: renegades>, >Die Renegades" {
		t.Fatalf("\n%s", got)
	}
	if got := wie(Umgruppieren(all, InEiner([]string{"renegades"}), []string{"renegades"}, "Renegades")); got != "cem: renegades>, >Renegades" {
		t.Fatalf("spelling:\n%s", got)
	}
	if got := wie(Umgruppieren(all, InEiner([]string{"TFC"}), []string{"TFC"}, "")); got != "ben: TFC>\ndora: TFC>" {
		t.Fatalf("delete:\n%s", got)
	}
}

// Split: the ticked into another group, out of this one or (raus off) kept in both.
func TestAufteilen(t *testing.T) {
	all := gruppenKarten()
	tick := func(ct caldav.Contact) bool { return ct.UID == "ben" || ct.UID == "cem" || ct.UID == "dora" }
	in := func(ct caldav.Contact) bool { return tick(ct) && InEiner([]string{"Renegades"})(ct) }
	if got := wie(Umgruppieren(all, in, []string{"Renegades"}, "Kicker")); got != "ben: Renegades>, >Kicker\ncem: renegades>, >Kicker" {
		t.Fatalf("\n%s", got)
	}
	if got := wie(Umgruppieren(all, in, nil, "TFC")); got != "cem: >TFC" {
		t.Fatalf("kept in both:\n%s", got)
	}
}

// One Auftrag: one answer per card, decided, waiting for the phone, wer's alone; the phone's
// report says what it wrote, Nochmal what is still to do of the rest.
func TestAuftrag(t *testing.T) {
	s := &Store{Path: filepath.Join(t.TempDir(), Datei)}
	all := gruppenKarten()
	ks := Umgruppieren(all, InEiner([]string{"TFC"}), []string{"TFC"}, "Kicker")
	id, err := s.Auftrag("anna", ks)
	if err != nil {
		t.Fatal(err)
	}
	fs := s.ImAuftrag("anna", id)
	if len(fs) != 2 || len(s.ImAuftrag("ben", id)) != 0 || len(s.ImAuftrag("anna", "")) != 0 || len(s.FuersHandy("anna")) != 2 {
		t.Fatalf("%d", len(fs))
	}
	for _, f := range fs {
		if !f.WartetAufsHandy() || f.Auftrag != id {
			t.Fatalf("%+v", f)
		}
	}
	if _, err := s.Auftrag("anna", nil); err != ErrWeg {
		t.Fatal(err)
	}
	if _, err := s.VomHandy(fs[0].ID, "anna", []int{0, 1}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.VomHandy(fs[1].ID, "anna", []int{0}, nil); err != nil { // dora: out of TFC, not into Kicker
		t.Fatal(err)
	}
	all[3].Categories = []string{"Lasertag"}
	if got := wie(Nochmal(all, s.ImAuftrag("anna", id))); got != "dora: >Kicker" {
		t.Fatalf("\n%s", got)
	}
	if got := Nochmal(all[:3], s.ImAuftrag("anna", id)); len(got) != 0 { // dora gone: none
		t.Fatal(wie(got))
	}
}
