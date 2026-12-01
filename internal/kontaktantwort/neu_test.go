package kontaktantwort

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
)

// neuAntwort is a new person's link of mdopp's, answered with nachher.
func neuAntwort(t *testing.T, s *Store, nachher Felder) Frage {
	t.Helper()
	link, _, err := s.Einladen("mdopp", "Michael", "https://kontakt.example.org")
	if err != nil {
		t.Fatal(err)
	}
	f, err := s.Beantworten(strings.TrimPrefix(link, "https://kontakt.example.org/"), Antwort{Aenderungen: Vergleich(Felder{}, nachher)})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// haushaltsAntwort is neuAntwort as a link made before 2026-11-28's change was: for the household's book.
func haushaltsAntwort(t *testing.T, s *Store, nachher Felder) Frage {
	t.Helper()
	token, _, err := s.neu(Frage{Wer: "mdopp", Von: "Michael", Buch: Haushalt, Neu: true}, FristNeu)
	if err != nil {
		t.Fatal(err)
	}
	f, err := s.Beantworten(token, Antwort{Aenderungen: Vergleich(Felder{}, nachher)})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// owner 2026-11-28: a new person's link is the review's link for an empty card, 7 days, once;
// several may be open at once; its answer is for the sender's own Handy-Kontakte („Warum ins
// Haushalt-Telefonbuch und nicht meins?“).
func TestEinladen(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	s := &Store{Path: filepath.Join(t.TempDir(), Datei), Now: func() time.Time { return now }}
	link, f, err := s.Einladen("mdopp", "Michael", "https://kontakt.example.org/")
	if err != nil || !f.Neu || f.UID != "" || f.Buch != Privat || f.Von != "Michael" || !f.Bis.Equal(now.Add(7*24*time.Hour)) || f.Vorher.Name() != "" {
		t.Fatalf("%q %+v %v", link, f, err)
	}
	token := strings.TrimPrefix(link, "https://kontakt.example.org/")
	_, g, _ := s.Einladen("mdopp", "", "https://kontakt.example.org")
	if g.Von != "Michael" {
		t.Errorf("the app's link: von %q", g.Von)
	}
	if got, err := s.Zum(token); err != nil || got.ID != f.ID {
		t.Fatalf("the first link stopped working with the second: %v", err)
	}
	now = now.Add(7*24*time.Hour + time.Second)
	if _, err := s.Zum(token); err != ErrWeg {
		t.Errorf("after 7 days: %v", err)
	}
}

// What the answer holds, which household cards may be that person — the same mobile number, another
// same number, the same e-mail address, a similar name, the strongest first, five at most, each
// with its reasons — and the answer as changes of such a card.
func TestKandidatenUndErgaenzung(t *testing.T) {
	s := &Store{Path: filepath.Join(t.TempDir(), Datei)}
	f := neuAntwort(t, s, Felder{Vorname: "Erika", Nachname: "Muster", Telefone: []Telefon{{"0151 2345 6789", "mobil", false}, {"0711 445566", "privat", false}},
		Mails: []Mail{{"erika@example.org", "privat", false}}, Geburtstag: "--04-12"})
	if n := f.Eingetragen(); n.Name() != "Erika Muster" || len(n.Telefone) != 2 || n.Mails[0].Adresse != "erika@example.org" || n.Geburtstag != "--04-12" {
		t.Fatalf("Eingetragen: %+v", n)
	}
	all := []caldav.Contact{
		{UID: "b", Name: "Muster, Erika"},
		{UID: "c", Name: "Ben", Emails: []string{"ERIKA@example.org"}},
		{UID: "a", Name: "Erika Beispiel", Phones: []string{"+49 151 23456789"}},
		{UID: "d", Name: "Oma", Phones: []string{"+49 711 445566"}},
		{UID: "e", Name: "Erika Mustermann"},
		{Name: "Erika Muster", Phones: []string{"+49 151 23456789"}}, // no UID: nothing to write to
		{UID: "f", Given: "Erika", Family: "Müster", Name: "E. M.", Emails: []string{"erika@example.org"}},
	}
	got := Kandidaten(all, f, "49")
	var ks []string
	for _, k := range got {
		ks = append(ks, k.UID+":"+strings.Join(k.Gruende, "+"))
	}
	if s := strings.Join(ks, " "); s != "a:mobil f:mail+name c:mail d:telefon b:name" {
		t.Errorf("Kandidaten: %s", s)
	}
	for i := range 9 {
		all = append(all, caldav.Contact{UID: strconv.Itoa(i), Name: "Erika Muster"})
	}
	if got := Kandidaten(all, f, "49"); len(got) != KandidatenHoechstens || got[0].UID != "a" {
		t.Errorf("at most five, the strongest kept: %v", got)
	}
	if got := Kandidaten(all[4:5], f, "49"); got != nil {
		t.Errorf("another name: %v", got)
	}
	as := Ergaenzung(f, all[2])
	var arten []string
	for _, a := range as {
		arten = append(arten, a.Art+":"+a.Vorher+">"+a.Nachher)
	}
	if got := strings.Join(arten, " "); got != "name:Erika Beispiel>Erika Muster telefon:>0711 445566 mail:>erika@example.org geburtstag:>--04-12" { // the name 1:1 (Namen-Entwurf 2026-11-30)
		t.Errorf("the changes of Erika Beispiel: %s", got)
	}
}

// „Als neuen Kontakt anlegen“: a new card with the name always and what was ticked, nothing else;
// „… damit ergänzen“ writes the ticked into the matching card.
func TestNeuAnlegenUndErgaenzen(t *testing.T) {
	fake := davfake.New("homes", "pw")
	t.Cleanup(fake.Close)
	fake.AddAddressBook("/homes/haushalt-kontakte/", "Haushalt")
	fake.Put("/homes/haushalt-kontakte/a.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:a\r\nFN:Erika Beispiel\r\nN:Beispiel;Erika;;;\r\nTEL:+49 151 23456789\r\nEND:VCARD\r\n")
	dav := &caldav.Client{URL: fake.URL, User: "homes", Password: "pw"}
	s := &Store{Path: filepath.Join(t.TempDir(), Datei)}
	f := haushaltsAntwort(t, s, Felder{Vorname: "Maria", Nachname: "von Bergen", Telefone: []Telefon{{"0151 2345 6789", "mobil", false}}, Mails: []Mail{{"maria@example.org", "privat", false}}})
	// vorname, nachname, telefon, mail: only the number ticked
	uid, stand, err := NeuAnlegen(context.Background(), dav, f, Stand(f, false, []int{2}), "49")
	if err != nil || uid == "" || strings.Join(stand, ",") != "uebernommen,uebernommen,uebernommen,abgelehnt" {
		t.Fatalf("%q %v %v", uid, stand, err)
	}
	card := ""
	for p, v := range fake.Objects() {
		if strings.Contains(p, strings.TrimPrefix(uid, "urn:uuid:")) {
			card = v
		}
	}
	for _, want := range []string{"FN:Maria von Bergen", "N:von Bergen;Maria;", "TEL", "151"} {
		if !strings.Contains(card, want) {
			t.Errorf("the new card lacks %q:\n%s", want, card)
		}
	}
	if strings.Contains(card, "maria@example.org") {
		t.Errorf("an unticked e-mail written:\n%s", card)
	}
	if _, err := s.EntscheidenNeu(f.ID, "mdopp", uid, Felder{}, f.Aenderungen, stand); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Eine(f.ID, "mdopp"); got.Name() != "Maria von Bergen" || got.UID != uid || got.ZuPruefen() || got.Aenderungen[0].Stand != Uebernommen {
		t.Errorf("kept: %+v", got)
	}
	if _, err := s.EntscheidenNeu(f.ID, "mdopp", uid, Felder{}, f.Aenderungen, stand); err != ErrWeg {
		t.Errorf("decided twice: %v", err)
	}

	g := haushaltsAntwort(t, s, Felder{Vorname: "Erika", Nachname: "Beispiel", Telefone: []Telefon{{"0151 2345 6789", "mobil", false}}, Mails: []Mail{{"erika@example.org", "privat", false}}})
	ct := Kandidaten([]caldav.Contact{{UID: "a", Name: "Erika Beispiel", Given: "Erika", Family: "Beispiel", Phones: []string{"+49 151 23456789"}}}, g, "49")[0].Contact
	as, stand, err := Ergaenzen(context.Background(), dav, g, ct, []int{0}, "49")
	if err != nil || len(as) != 1 || as[0].Art != "mail" || stand[0] != Uebernommen {
		t.Fatalf("%+v %v %v", as, stand, err)
	}
	if card := fake.Objects()["/homes/haushalt-kontakte/a.vcf"]; !strings.Contains(card, "erika@example.org") || strings.Count(card, "TEL") != 1 {
		t.Errorf("Erika's card:\n%s", card)
	}
	if _, err := s.EntscheidenNeu(g.ID, "petra", "a", FelderVon(ct), as, stand); err != ErrWeg {
		t.Errorf("another person's review: %v", err)
	}
	if _, err := s.EntscheidenNeu(g.ID, "mdopp", "a", FelderVon(ct), as, stand); err != nil {
		t.Fatal(err)
	}
}

// One's own answer (owner 2026-11-28): matched against one's own cards (the phone's mirror), and
// taken for the phone to write — as a new contact with its name always, or into the card picked,
// only what that card lacks; nothing is written to Radicale, and it is decided once.
func TestInsHandy(t *testing.T) {
	fake := davfake.New("homes", "pw")
	t.Cleanup(fake.Close)
	fake.AddAddressBook("/mdopp/handy-kontakte/", "Handy-Kontakte")
	fake.Put("/mdopp/handy-kontakte/a.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:0r1-ABC\r\nFN:Erika Beispiel\r\nN:Beispiel;Erika;;;\r\nTEL:+49 151 23456789\r\nEND:VCARD\r\n")
	dav := &caldav.Client{URL: fake.URL, User: "homes", Password: "pw"}
	eigene, err := Eigene(context.Background(), dav, "mdopp")
	if err != nil || len(eigene) != 1 || eigene[0].UID != "0r1-ABC" {
		t.Fatalf("Eigene: %+v %v", eigene, err)
	}
	if none, err := Eigene(context.Background(), dav, "petra"); len(none) != 0 || err != nil {
		t.Errorf("no book: %+v %v", none, err)
	}
	vorher := len(fake.Objects())
	s := &Store{Path: filepath.Join(t.TempDir(), Datei)}

	f := neuAntwort(t, s, Felder{Vorname: "Maria", Nachname: "von Bergen", Telefone: []Telefon{{"0151 999 8877", "mobil", false}}, Nachricht: "Hallo!"})
	done, err := s.InsHandy(f, nil, true, nil)
	if err != nil || done.UID != "" || !done.WartetAufsHandy() {
		t.Fatalf("as new: %+v %v", done, err)
	}
	var st []string
	for _, a := range done.Aenderungen {
		st = append(st, a.Art+"="+a.Stand)
	}
	if got := strings.Join(st, " "); got != "name=angenommen telefon=angenommen notiz=abgelehnt" { // a new contact's name 1:1, from nothing (Namen-Entwurf 2026-11-30)
		t.Errorf("as new: %s", got)
	}
	if len(s.FuersHandy("mdopp")) != 1 || len(s.FuersHandy("petra")) != 0 {
		t.Errorf("for the phone: %+v", s.FuersHandy("mdopp"))
	}
	if _, err := s.InsHandy(done, nil, true, nil); err != ErrWeg {
		t.Errorf("decided twice: %v", err)
	}

	g := neuAntwort(t, s, Felder{Vorname: "Erika", Nachname: "Beispiel", Telefone: []Telefon{{"0151 2345 6789", "mobil", false}}, Mails: []Mail{{"erika@example.org", "privat", false}}})
	ks := Kandidaten(eigene, g, "49")
	if len(ks) != 1 || ks[0].UID != "0r1-ABC" {
		t.Fatalf("Kandidaten: %+v", ks)
	}
	done, err = s.InsHandy(g, &ks[0].Contact, true, nil)
	if err != nil || done.UID != "0r1-ABC" || len(done.Aenderungen) != 1 || done.Aenderungen[0].Art != "mail" || done.Aenderungen[0].Stand != Angenommen {
		t.Fatalf("into the card: %+v %v", done, err)
	}
	if len(fake.Objects()) != vorher {
		t.Errorf("Radicale written: %d objects, was %d", len(fake.Objects()), vorher)
	}
	h := haushaltsAntwort(t, s, Felder{Vorname: "Ben"})
	if _, err := s.InsHandy(h, nil, true, nil); err != ErrWeg {
		t.Errorf("a household answer taken for the phone: %v", err)
	}
}
