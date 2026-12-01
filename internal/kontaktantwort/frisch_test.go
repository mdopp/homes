package kontaktantwort

import (
	"slices"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/namen"
)

// Owner 2026-12-01 (frisch vor dem Schreiben): before the phone writes, each change is checked
// against the card it has now. Still right — its before is there, or its after already — it goes;
// else it is not written and waits for its owner with what the phone has instead, never silently
// dropped. Only anna's answer, and only one that waits.
func TestFrischPrueftJedeAenderung(t *testing.T) {
	now := NamenModellSeit.Add(time.Hour)
	s := store(t, &now)
	v := namen.Name{Vorname: "Hans", Nachname: "Meier", Anzeige: "Hans Meier", Zeile: 7, Version: "3"}
	n := namen.Name{Vorname: "Hans", Nachname: "Meyer"}
	alt := caldav.Contact{UID: "k1", Name: "Hans Meier", Teile: v, Company: "Bäckerei Berg", Phones: []string{"0171 1"}, Birthday: "1980-01-02"}
	as := []Aenderung{
		{Art: ArtName, Vorher: v.Text(), Nachher: n.Text(), VorherTeile: &v, NachherTeile: &n},
		{Art: "firma", Vorher: "Bäckerei Berg", Nachher: "Bäckerei Berg & Sohn"},
		{Art: "telefon", Vorher: "0171 1", Nachher: "0171 2", VorherArt: Andere, NachherArt: "mobil"},
		{Art: "geburtstag", Vorher: "1980-01-02", Nachher: "1980-02-01"},
		{Art: "mail", Nachher: "hans@example.org", NachherArt: "privat"},
		{Art: "notiz", Nachher: "Hallo"},
	}
	f, err := s.FuersTelefon("anna", alt, as)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Frisch(f.ID, "ben", alt); err != ErrWeg {
		t.Errorf("ben checks anna's: %v", err)
	}
	// the phone now: the name another (Maier, a new version), the company changed, the number as it was,
	// the birthday already the new one
	jetzt := namen.Name{Vorname: "Hans", Nachname: "Maier", Anzeige: "Hans Maier", Zeile: 7, Version: "4"}
	neu := caldav.Contact{UID: "k1", Name: "Hans Maier", Teile: jetzt, Company: "Bäckerei Krause", Phones: []string{"+49 171 1"}, Birthday: "1980-02-01"}
	f, err = s.Frisch(f.ID, "anna", neu)
	if err != nil {
		t.Fatal(err)
	}
	stand := func(i int) string { return f.Aenderungen[i].Stand }
	if stand(0) != Uebersprungen || *f.Aenderungen[0].AmHandyTeile != jetzt || stand(1) != Uebersprungen || f.WertJetzt(1) != "Bäckerei Krause" {
		t.Fatalf("the name and the company: %+v", f.Aenderungen[:2])
	}
	for i := 2; i < len(as); i++ {
		if stand(i) != Angenommen {
			t.Errorf("change %d (%s) still right, not sent: %s", i, as[i].Art, stand(i))
		}
	}
	if !f.WartetAufsHandy() || f.Handy != nil || !slices.Equal(f.Konflikt(), []int{0, 1}) || !slices.Equal(f.WertKonflikte(), []int{1}) {
		t.Fatalf("the rest waits, two conflicts: %v %v", f.Konflikt(), f.WertKonflikte())
	}
	if a, b, ok := f.KonfliktNamen(namen.Name{}); !ok || a != jetzt || b != n {
		t.Errorf("both names: %+v %+v", a, b)
	}

	// the company: „B eintragen“ makes it again over what the phone has; ben cannot
	if _, err := s.WertNochmal(f.ID, "ben", 1); err != ErrWeg {
		t.Errorf("ben decides anna's: %v", err)
	}
	if _, err := s.WertNochmal(f.ID, "anna", 2); err != ErrWeg {
		t.Errorf("no conflict at 2: %v", err)
	}
	f, err = s.WertNochmal(f.ID, "anna", 1)
	if err != nil {
		t.Fatal(err)
	}
	nochmal := f.Aenderungen[len(f.Aenderungen)-1]
	if stand(1) != Abgelehnt || nochmal.Art != "firma" || nochmal.Vorher != "Bäckerei Krause" || nochmal.Nachher != "Bäckerei Berg & Sohn" || nochmal.Stand != Angenommen {
		t.Fatalf("eintragen: %+v", nochmal)
	}
	if ok, _ := Passt(nochmal, neu); !ok {
		t.Error("made against the phone's company: right now")
	}
	// the name: „A lassen“
	f, _ = s.NameLassen(f.ID, "anna")
	if stand(0) != Abgelehnt || len(f.Konflikt()) != 0 {
		t.Fatalf("lassen: %+v", f.Aenderungen[0])
	}
	if f, _ = s.Frisch(f.ID, "anna", neu); len(f.Konflikt()) != 0 || !f.WartetAufsHandy() {
		t.Errorf("checked again, nothing new: %v", f.Konflikt())
	}
}

// Every change no longer right: nothing waits for the phone, and the answer says the phone has spoken.
func TestFrischNichtsMehrZuSchreiben(t *testing.T) {
	now := NamenModellSeit.Add(time.Hour)
	s := store(t, &now)
	ct := caldav.Contact{UID: "k1", Name: "Eva", Title: "Ärztin"}
	f, _ := s.FuersTelefon("anna", ct, []Aenderung{{Art: "position", Vorher: "Ärztin", Nachher: "Oberärztin"}})
	f, err := s.Frisch(f.ID, "anna", caldav.Contact{UID: "k1", Name: "Eva", Title: "Chefärztin"})
	if err != nil || f.WartetAufsHandy() || f.Handy == nil || f.WertJetzt(0) != "Chefärztin" {
		t.Fatalf("%+v %v", f, err)
	}
	if _, err := s.Frisch(f.ID, "anna", ct); err != ErrWeg {
		t.Errorf("nothing waits: %v", err)
	}
}

// A list's value: its before gone and its after not there is a conflict; a new one, or one taken
// away already, never.
func TestPasstListen(t *testing.T) {
	ct := caldav.Contact{UID: "k1", Phones: []string{"0171 3"}, Emails: []string{"A@example.org"}, Nicknames: []string{"Tommy"},
		Postal: []caldav.Address{{Street: "Gartenstraße 7", Code: "70173", Locality: "Stuttgart"}}}
	adr := &Adresse{Strasse: "Gartenstraße", Hausnummer: "7", PLZ: "70173", Ort: "Stuttgart"}
	weg := &Adresse{Strasse: "Weg", Hausnummer: "1", PLZ: "1", Ort: "X"}
	for _, c := range []struct {
		a  Aenderung
		ok bool
	}{
		{Aenderung{Art: "telefon", Vorher: "0171 1", Nachher: "0171 2"}, false},
		{Aenderung{Art: "telefon", Vorher: "0171 1", Nachher: "0171 3"}, true},
		{Aenderung{Art: "telefon", Nachher: "0171 9"}, true},
		{Aenderung{Art: "telefon", Vorher: "0171 1"}, true},
		{Aenderung{Art: "mail", Vorher: "a@example.org", Nachher: "b@example.org"}, true},
		{Aenderung{Art: "spitzname", Vorher: "Tom", Nachher: "Thomas"}, false},
		{Aenderung{Art: "adresse", VorherAdresse: adr, NachherAdresse: weg}, true},
		{Aenderung{Art: "adresse", VorherAdresse: &Adresse{Strasse: "Alt", PLZ: "2"}, NachherAdresse: &Adresse{Strasse: "Neu", PLZ: "3"}}, false},
		{Aenderung{Art: "foto", Bild: []byte{1}}, true},
	} {
		if ok, jetzt := Passt(c.a, ct); ok != c.ok {
			t.Errorf("%+v: %v (%q)", c.a, ok, jetzt)
		}
	}
}

// A contact's page asks the phone for its card once, waits KarteWarten for it, then says how old it is;
// a card that came is fresh for KarteFrisch. Only the viewer's own phone is asked.
func TestKarteHolen(t *testing.T) {
	now := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	s := store(t, &now)
	var gerufen []string
	online := map[string]bool{"anna": true}
	s.Rufen(func(wer, uid string) bool { gerufen = append(gerufen, wer+"/"+uid); return online[wer] })
	var gehoert []string
	s.KartenBeobachten(func(wer, uid string) { gehoert = append(gehoert, wer+"/"+uid) })
	if st := s.KarteHolen("ben", "k1"); st.Gefragt || !st.Am.IsZero() || st.Frisch {
		t.Errorf("ben offline: %+v", st)
	}
	s.Gespiegelt("anna", "")
	backup := now
	now = now.Add(time.Hour)
	if st := s.KarteHolen("anna", "k1"); !st.Gefragt || !st.Am.Equal(backup) {
		t.Errorf("anna online: %+v", st)
	}
	now = now.Add(5 * time.Second)
	if st := s.KarteHolen("anna", "k1"); !st.Gefragt || len(gerufen) != 2 {
		t.Errorf("asked once while it waits: %+v %v", st, gerufen)
	}
	now = now.Add(KarteWarten)
	if st := s.KarteHolen("anna", "k1"); st.Gefragt || len(gerufen) != 2 {
		t.Errorf("nothing came: the page says how old, and does not ask again yet: %+v %v", st, gerufen)
	}
	s.Gespiegelt("anna", "k1")
	if st := s.KarteHolen("anna", "k1"); !st.Frisch || st.Gefragt || !st.Am.Equal(now) || len(gehoert) != 1 || gehoert[0] != "anna/k1" {
		t.Errorf("came: %+v %v", st, gehoert)
	}
	now = now.Add(KarteFrisch)
	if st := s.KarteHolen("anna", "k1"); st.Frisch || !st.Gefragt {
		t.Errorf("a minute later: asked again: %+v", st)
	}
	if a, b := KarteLive("anna", "k1"), KarteLive("ben", "k1"); a == b || len(a) != len("homes.karte.")+16 {
		t.Errorf("live ids: %s %s", a, b)
	}
}

// The pause lifted (owner 2026-12-01): a name held during it is not sent by itself; it comes back to
// its owner as a conflict, and „eintragen“ sends it.
func TestGehalteneNamenKommenZurueck(t *testing.T) {
	now := NamenModellSeit.Add(time.Hour)
	s := store(t, &now)
	v := namen.Name{Vorname: "Karl", Nachname: "Weiß", Anzeige: "Karl Weiß"}
	vorher := Felder{Vorname: "Karl", Nachname: "Weiß", Teile: &v}
	token, f, err := s.Neu("anna", "", Privat, "k1", vorher)
	if err != nil {
		t.Fatal(err)
	}
	s.Beantworten(token, Antwort{Aenderungen: Vergleich(vorher, Felder{Vorname: "Karl", Nachname: "Weiss", Firma: "Bäckerei"})})
	NamenAnsTelefon = false
	f, _ = s.Eine(f.ID, "anna")
	_, err = s.Entscheiden(f.ID, "anna", Stand(f, true, nil))
	NamenAnsTelefon = true
	if err != nil {
		t.Fatal(err)
	}
	f, _ = s.Eine(f.ID, "anna")
	if f.Aenderungen[0].Stand != Angehalten {
		t.Fatalf("held: %+v", f.Aenderungen[0])
	}
	if !f.Gehalten(0) || f.Gehalten(1) || !slices.Equal(f.Konflikt(), []int{0}) {
		t.Fatalf("not sent, a conflict: %v", f.Konflikt())
	}
	if ws := s.FuersHandy("anna"); len(ws) != 1 {
		t.Fatal("the company still goes")
	}
	f, _ = s.NameNochmal(f.ID, "anna", v)
	if last := f.Aenderungen[len(f.Aenderungen)-1]; last.Stand != Angenommen || f.Gehalten(len(f.Aenderungen)-1) || len(f.Konflikt()) != 0 {
		t.Fatalf("eintragen: %+v", last)
	}
}
