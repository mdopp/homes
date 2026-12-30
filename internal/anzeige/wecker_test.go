package anzeige

import (
	"testing"
	"time"
)

// Der Wecker klingelt an seinen Tagen je einmal, ohne Tage nur das nächste
// Mal; eine umgestellte Uhr ändert nichts, und was Homes verschlafen hat, holt
// es nur kurz nach.
func TestWecker(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	am := func(tag, h, m int) time.Time { return time.Date(2027, 3, tag, h, m, 0, 0, berlin) } // the 26th is a Friday, on the 28th summer begins
	schule := (Anzeige{}).Uhr()
	if _, an := schule.Naechstes(am(26, 6, 0)); an || schule.Stunde != 7 {
		t.Errorf("it begins off, at seven: %+v", schule)
	}
	schule.An = true
	einmal := Wecker{An: true, Stunde: 6, Minute: 45}
	for name, x := range map[string]struct {
		w        Wecker
		ab, will time.Time
	}{"the same day": {schule, am(26, 6, 0), am(26, 7, 0)}, "not again at once": {schule, am(26, 7, 0), am(29, 7, 0)},
		"once": {einmal, am(27, 7, 0), am(28, 6, 45)}} {
		if um, _ := x.w.Naechstes(x.ab); !um.Equal(x.will) {
			t.Errorf("%s: %v", name, um)
		}
	}
	schule.Schieben(-7*60 - 5)
	if schule.Stunde != 23 || schule.Minute != 55 {
		t.Errorf("before midnight: %+v", schule)
	}

	now := am(26, 6, 0)
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.Now = func() time.Time { return now }
	code, _, _ := s.Anbieten("anna")
	a, _, err := s.Einloesen(code)
	if err != nil {
		t.Fatal(err)
	}
	klingelt := func(um time.Time) bool {
		t.Helper()
		now = um
		as, err := s.Klingeln(now)
		if err != nil {
			t.Fatal(err)
		}
		return len(as) == 1
	}
	if klingelt(am(26, 7, 0)) {
		t.Error("nobody set it")
	}
	now = am(26, 6, 0)
	s.Weckt(a.ID, func(w *Wecker) { w.Schieben(15) })
	for i, x := range []struct {
		um   time.Time
		will bool
	}{{am(26, 7, 14), false}, {am(26, 7, 15), true}, {am(26, 7, 15), false}, {am(29, 7, 20), true}, {am(30, 9, 0), false}, {am(31, 7, 15), true}} {
		if klingelt(x.um) != x.will {
			t.Errorf("%d: at %v: not %v", i, x.um, x.will)
		}
	}
	s.Weckt(a.ID, func(w *Wecker) { w.Tage = [7]bool{} })
	if !klingelt(time.Date(2027, 4, 1, 7, 15, 0, 0, berlin)) || s.Alle()[0].Uhr().An {
		t.Error("once, and then it is off")
	}
}
