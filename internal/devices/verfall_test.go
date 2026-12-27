package devices

import (
	"testing"
	"time"
)

// A phone in use stays; one away for 90 days, or never used since it was
// paired, is none any more and is forgotten.
func TestAPhoneLongAwayLapses(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	s, _ := Open(t.TempDir())
	s.Now = func() time.Time { return now }
	in, inTok, _ := s.Mint("in use", "anna")
	_, awayTok, _ := s.Mint("away", "anna")
	for range 5 {
		now = now.Add(80 * 24 * time.Hour)
		if _, ok := s.Lookup(inTok); !ok {
			t.Fatal("a phone in use lapsed")
		}
	}
	if _, ok := s.Lookup(awayTok); ok {
		t.Error("a phone away for a year still gets in")
	}
	var weg []string
	s.Weg = func(d Device) { weg = append(weg, d.Name) }
	s.Aufraeumen()
	if l := s.List(); len(l) != 1 || l[0].ID != in.ID || len(weg) != 1 || weg[0] != "away" {
		t.Errorf("after the tidy-up: %+v, told of %v", l, weg)
	}
}

// Someone no longer in the household: refused at once, forgotten at the
// second look, so one wrong list costs nobody the pairing; and a new person
// of the same name does not inherit the phone.
func TestThePhoneOfSomeoneGone(t *testing.T) {
	s, _ := Open(t.TempDir())
	fort := map[string]bool{}
	s.Fort = func(uid string) bool { return fort[uid] }
	_, tok, _ := s.Mint("Pixel", "ben")
	s.Mint("Pixel", "anna")
	fort["ben"] = true
	if _, ok := s.Lookup(tok); ok {
		t.Error("the phone of someone gone gets in")
	}
	s.Aufraeumen()
	fort["ben"] = false // the list was wrong once
	if _, ok := s.Lookup(tok); !ok {
		t.Error("one wrong list cost the pairing")
	}
	s.Aufraeumen()
	fort["ben"] = true
	s.Aufraeumen()
	if len(s.List()) != 2 {
		t.Error("forgotten at the first look")
	}
	s.Aufraeumen()
	fort["ben"] = false
	if _, ok := s.Lookup(tok); ok || len(s.List()) != 1 {
		t.Errorf("not forgotten: %+v", s.List())
	}
}

// Somebody just invited is not yet on the list read every five minutes: their
// phone is served all the same, for a quarter of an hour and no longer, and
// only when it came with an invitation's code.
func TestEingeladenVorDerListe(t *testing.T) {
	s, _ := Open(t.TempDir())
	jetzt := time.Now()
	s.Now = func() time.Time { return jetzt }
	s.Fort = func(string) bool { return true } // on no list
	_, tok, err := s.Einloesen(s.Einladen("Handy von Mia", "mia"), "")
	if err != nil {
		t.Fatal(err)
	}
	if d, ok := s.Lookup(tok); !ok || d.UID != "mia" {
		t.Fatalf("the invited phone is refused: %v %v", d, ok)
	}
	s.Aufraeumen()
	s.Aufraeumen()
	if _, ok := s.Lookup(tok); !ok {
		t.Error("the tidying took it")
	}
	_, alt, _ := s.Einloesen(s.Anbieten("Handy", "ben", ""), "")
	if _, ok := s.Lookup(alt); ok {
		t.Error("an ordinary code gets no grace")
	}
	jetzt = jetzt.Add(NeuGilt)
	if _, ok := s.Lookup(tok); ok {
		t.Error("still served after the grace, on no list")
	}
}
