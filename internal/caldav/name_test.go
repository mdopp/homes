package caldav

import (
	"context"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/namen"
)

// karte is a card as the app sends it (Namen-Entwurf 2026-11-30): N and FN of one name row, the
// phonetic parts, the row.
const namenKarte = "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:k1\r\nFN:Dr. Hans Peter Meier\\, Jr.\r\nN:Meier;Hans;Peter;Dr.;Jr.\r\n" +
	"X-PHONETIC-FIRST-NAME:Hans\r\nX-PHONETIC-LAST-NAME:Majer\r\nX-HOMES-NAMENSZEILE:4711;3\r\nTEL:+49 171 1\r\nEND:VCARD\r\n"

// TestContactsReadTheNameOneToOne: N's five parts as they are (the additional names no longer
// folded into the first), FN, the phonetic parts and the phone's row.
func TestContactsReadTheNameOneToOne(t *testing.T) {
	root, err := Parse(namenKarte)
	if err != nil {
		t.Fatal(err)
	}
	ct := Contacts(root)[0]
	want := namen.Name{Praefix: "Dr.", Vorname: "Hans", Weitere: "Peter", Nachname: "Meier", Suffix: "Jr.", Anzeige: "Dr. Hans Peter Meier, Jr.",
		PhonVorname: "Hans", PhonNachname: "Majer", Zeile: 4711, Version: "3"}
	if ct.Teile != want {
		t.Fatalf("Teile %+v\nwant  %+v", ct.Teile, want)
	}
	if ct.Given != "Hans" || ct.Family != "Meier" || ct.Suffix != "Jr." {
		t.Errorf("Given %q Family %q Suffix %q", ct.Given, ct.Family, ct.Suffix)
	}
	if ct.Teile.Text() != "Dr. Hans Peter Meier" {
		t.Errorf("Text %q", ct.Teile.Text())
	}
}

// TestCorrectedWritesTheNameOneToOne: N's five parts as the name after has them, FN its display
// name (made of the parts, the Zusatz in brackets, when the change leaves it to the phone), the
// phonetic parts it carries — only where the card still has the name before, or always (Immer).
func TestCorrectedWritesTheNameOneToOne(t *testing.T) {
	alt := namen.Name{Praefix: "Dr.", Vorname: "Hans", Weitere: "Peter", Nachname: "Meier", Suffix: "Jr."}
	neu := namen.Name{Praefix: "Dr.", Vorname: "Hans", Weitere: "Peter", Nachname: "Meyer", Suffix: "Jr."}
	text, done := Corrected(namenKarte, "k1", []Korrektur{{Prop: "N", AltTeile: &alt, NeuTeile: &neu}}, "20261130T000000Z")
	if !done[0] || !strings.Contains(text, "\r\nN:Meyer;Hans;Peter;Dr.;Jr.\r\n") || !strings.Contains(text, "\r\nFN:Dr. Hans Peter Meyer (Jr.)\r\n") ||
		!strings.Contains(text, "X-PHONETIC-LAST-NAME:Majer\r\n") || !strings.Contains(text, "X-HOMES-NAMENSZEILE:4711;3\r\n") {
		t.Fatalf("written %v:\n%s", done, text)
	}
	anders := namen.Name{Vorname: "Hans", Nachname: "Maier"}
	if _, done := Corrected(namenKarte, "k1", []Korrektur{{Prop: "N", AltTeile: &anders, NeuTeile: &neu}}, "x"); done[0] {
		t.Error("written over a name the change was not made against")
	}
	neu.Anzeige, neu.PhonNachname = "Hans Meyer", "Maier"
	text, done = Corrected(namenKarte, "k1", []Korrektur{{Prop: "N", AltTeile: &anders, NeuTeile: &neu, Immer: true}}, "x")
	if !done[0] || !strings.Contains(text, "\r\nFN:Hans Meyer\r\n") || !strings.Contains(text, "X-PHONETIC-LAST-NAME:Maier\r\n") || strings.Count(text, "X-PHONETIC-LAST-NAME") != 1 {
		t.Fatalf("Immer:\n%s", text)
	}
	ohneN := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:k2\r\nFN:Oma\r\nEND:VCARD\r\n"
	oma := namen.Name{Vorname: "Erna"}
	text, done = Corrected(ohneN, "k2", []Korrektur{{Prop: "N", AltTeile: &namen.Name{}, NeuTeile: &oma}}, "x")
	if !done[0] || !strings.Contains(text, "\r\nN:;Erna;;;\r\n") || !strings.Contains(text, "\r\nFN:Erna\r\n") {
		t.Fatalf("a card without N:\n%s", text)
	}
}

// TestMirrorCardIsTheNextBackup: the card the phone sends after it wrote goes into the mirror as
// the backup would put it, so the next backup of the same text writes nothing.
func TestMirrorCardIsTheNextBackup(t *testing.T) {
	fake, c := schreibFake(t)
	ctx := context.Background()
	alt, err := SplitCards(strings.Replace(namenKarte, "Majer", "Mayer", 1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Mirror(ctx, "/anna/handy-kontakte/", "Handy-Kontakte", alt); err != nil {
		t.Fatal(err)
	}
	neu, _ := SplitCards(namenKarte)
	if err := c.MirrorCard(ctx, "/anna/handy-kontakte/", neu[0]); err != nil {
		t.Fatal(err)
	}
	if st := fake.Objects()["/anna/handy-kontakte/"+CardHref("k1")]; !strings.Contains(st, "Majer") {
		t.Fatalf("stored:\n%s", st)
	}
	if m, err := c.Mirror(ctx, "/anna/handy-kontakte/", "Handy-Kontakte", neu); err != nil || m.Neu+m.Geaendert+m.Entfernt != 0 {
		t.Fatalf("the next backup: %+v %v", m, err)
	}
	if err := c.MirrorCard(ctx, "/anna/handy-kontakte/", neu[0]); err != nil {
		t.Fatalf("the same card again: %v", err)
	}
}
