package anzeige

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func neu(t *testing.T) (*Store, *time.Time, string) {
	t.Helper()
	dir, now := t.TempDir(), time.Date(2026, 12, 28, 17, 0, 0, 0, time.UTC)
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.Now, s.seit = func() time.Time { return now }, now
	return s, &now, dir
}

// A code lets one display in, once and for ten minutes; its key is never in the file.
func TestEinCodeEineAnzeige(t *testing.T) {
	s, now, dir := neu(t)
	code, _, err := s.Anbieten("anna")
	if err != nil {
		t.Fatal(err)
	}
	a, key, err := s.Einloesen(code)
	if err != nil || a.Von != "anna" || !strings.HasPrefix(key, Vorsatz) {
		t.Fatalf("%+v %v", a, err)
	}
	if _, _, err := s.Einloesen(code); !errors.Is(err, ErrCode) {
		t.Errorf("a used code: %v", err)
	}
	spaet, _, _ := s.Anbieten("anna")
	*now = now.Add(CodeGilt + time.Second)
	if _, _, err := s.Einloesen(spaet); !errors.Is(err, ErrCode) {
		t.Errorf("an old code: %v", err)
	}
	if err := s.Stellen(a.ID, "Küche"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, Datei)); strings.Contains(string(b), key) {
		t.Error("the key is in the file")
	}
	wieder, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if b, ok := wieder.Wer(key); !ok || b.Raum != "Küche" {
		t.Errorf("after a restart: %+v %v", b, ok)
	}
	if err := wieder.Entfernen(a.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := wieder.Wer(key); ok {
		t.Error("sent away, and still let in")
	}
}

// A timer runs, stands, gets a minute more and rings; it is its room's only.
func TestTimer(t *testing.T) {
	s, now, _ := neu(t)
	if err := s.Starten("Küche", "  Nudeln ", 9*time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := s.Starten("Küche", "Ei", 5*time.Minute); err != nil {
		t.Fatal(err)
	}
	ts := s.Timer("Küche")
	if len(ts) != 2 || ts[0].Name != "Ei" || ts[1].Name != "Nudeln" {
		t.Fatalf("the next to ring first: %+v", ts)
	}
	if len(s.Timer("Büro")) != 0 {
		t.Error("the office sees the kitchen's")
	}
	ei := ts[0].ID
	if err := s.Stellt("Büro", ei, "weg", 0); !errors.Is(err, ErrWeg) {
		t.Errorf("another room's: %v", err)
	}
	mach := func(was string, um time.Duration) {
		t.Helper()
		if err := s.Stellt("Küche", ei, was, um); err != nil {
			t.Fatal(was, err)
		}
	}
	bleibt := func() time.Duration {
		for _, x := range s.Timer("Küche") {
			if x.ID == ei {
				return x.Bleibt(*now)
			}
		}
		return -1
	}
	*now = now.Add(2 * time.Minute)
	mach("pause", 0)
	*now = now.Add(time.Hour)
	if b := bleibt(); b != 3*time.Minute {
		t.Errorf("paused: %v", b)
	}
	mach("mehr", time.Minute)
	mach("weiter", 0)
	*now = now.Add(5 * time.Minute)
	if b := bleibt(); b != -time.Minute {
		t.Errorf("rang a minute ago: %v", b)
	}
	mach("mehr", time.Minute)
	if b := bleibt(); b != time.Minute {
		t.Errorf("a minute more after it rang: %v", b)
	}
	mach("weg", 0)
	if n := len(s.Timer("Küche")); n != 0 { // the noodles rang over an hour ago
		t.Errorf("%d left", n)
	}
	for _, d := range []time.Duration{0, -time.Minute, 25 * time.Hour} {
		if err := s.Starten("Küche", "", d); !errors.Is(err, ErrDauer) {
			t.Errorf("%v: %v", d, err)
		}
	}
}

// A display without a camera is let in by six digits: once, by the same
// admin's word, and never by trying numbers.
func TestTheNumberDoesWhatTheCodeDoes(t *testing.T) {
	s, _ := Open(t.TempDir())
	code, zahl, err := s.Anbieten("anna")
	if err != nil || len(zahl) != 6 {
		t.Fatalf("%q %v", zahl, err)
	}
	a, key, err := s.Einloesen(zahl)
	if err != nil || a.Von != "anna" || key == "" {
		t.Fatalf("%+v %v", a, err)
	}
	for _, w := range []string{zahl, code} {
		if _, _, err := s.Einloesen(w); !errors.Is(err, ErrCode) {
			t.Errorf("a second time: %v", err)
		}
	}
	code, zahl, _ = s.Anbieten("anna")
	falsch := "000000"
	if zahl == falsch {
		falsch = "000001"
	}
	for range falscheZahlen {
		s.Einloesen(falsch)
	}
	if _, _, err := s.Einloesen(zahl); !errors.Is(err, ErrCode) {
		t.Errorf("after %d wrong ones the right one still counts: %v", falscheZahlen, err)
	}
	if _, _, err := s.Einloesen(code); err != nil {
		t.Errorf("the code itself cannot be guessed and stays good: %v", err)
	}
	_, zahl, _ = s.Anbieten("anna")
	if _, _, err := s.Einloesen(zahl); err != nil {
		t.Errorf("a new number after the wrong ones: %v", err)
	}
	_, zahl, _ = s.Anbieten("anna")
	s.Now = func() time.Time { return time.Now().Add(CodeGilt + time.Minute) }
	if _, _, err := s.Einloesen(zahl); !errors.Is(err, ErrCode) {
		t.Errorf("a number too old: %v", err)
	}
}
