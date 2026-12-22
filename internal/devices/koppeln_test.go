package devices

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const annasGeheimnis, bensGeheimnis = "anna-0123456789-0123456789-0123456789-01234", "ben-0123456789-0123456789-0123456789-012345"

// The code from the link gets the token once, with its app's secret, within
// its minutes, for the person who confirmed; anything else gets nothing.
func TestACodeAloneIsWorthNothing(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	s, _ := Open(dir)
	s.Now = func() time.Time { return now }
	nichts := func(what, code, geheimnis string) {
		t.Helper()
		if d, tok, err := s.Einloesen(code, geheimnis); !errors.Is(err, ErrCode) || tok != "" || d.ID != "" {
			t.Errorf("%s: got %q, %v", what, d.ID, err)
		}
	}
	code := s.Anbieten("Pixel", "anna", Pruefsumme(annasGeheimnis))
	if len(s.List()) != 0 {
		t.Error("a confirmed pairing is a device before its phone fetched it")
	}
	nichts("an unknown code", code+"x", annasGeheimnis)
	nichts("no code", "", annasGeheimnis)
	nichts("the code without a secret", code, "")
	nichts("another app's secret", code, bensGeheimnis)
	d, tok, err := s.Einloesen(code, annasGeheimnis)
	if err != nil || d.UID != "anna" || d.Name != "Pixel" {
		t.Fatalf("the app's own secret: %+v %v", d, err)
	}
	if g, ok := s.Lookup(tok); !ok || g.ID != d.ID {
		t.Error("the token is not the device's")
	}
	nichts("the code a second time", code, annasGeheimnis)

	// another person's pairing is theirs, whoever's secret is shown for it
	bens := s.Anbieten("", "ben", Pruefsumme(bensGeheimnis))
	nichts("anna's secret for ben's code", bens, annasGeheimnis)
	if d, _, err := s.Einloesen(bens, bensGeheimnis); err != nil || d.UID != "ben" {
		t.Errorf("ben's own: %+v %v", d, err)
	}

	spaet := s.Anbieten("", "anna", Pruefsumme(annasGeheimnis))
	now = now.Add(CodeGilt + time.Second)
	nichts("a code too old", spaet, annasGeheimnis)

	geraten := s.Anbieten("", "anna", Pruefsumme(annasGeheimnis))
	for range codeVersuche {
		nichts("a wrong secret", geraten, bensGeheimnis)
	}
	nichts("the right secret after too many wrong ones", geraten, annasGeheimnis)

	if n := len(s.List()); n != 2 {
		t.Errorf("%d devices, want anna's and ben's", n)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "devices.json"))
	if strings.Contains(string(b), code) || strings.Contains(string(b), tok) {
		t.Error("a code or a token is in the file")
	}
}

// A QR code is made before any phone is known: no secret is bound to it, but
// it is as short-lived and good for one phone only (ADR 0011 §4).
func TestAQRCodesCodeIsForOnePhone(t *testing.T) {
	s, _ := Open(t.TempDir())
	code := s.Anbieten("Tablet", "anna", "")
	if d, _, err := s.Einloesen(code, ""); err != nil || d.UID != "anna" {
		t.Fatalf("%+v %v", d, err)
	}
	if _, _, err := s.Einloesen(code, ""); !errors.Is(err, ErrCode) {
		t.Errorf("a second phone: %v", err)
	}
}

// One person's open codes are few: the oldest makes room, nobody else's.
func TestOpenCodesAreFew(t *testing.T) {
	now := time.Now()
	s, _ := Open(t.TempDir())
	s.Now = func() time.Time { return now }
	bens := s.Anbieten("", "ben", "")
	var codes []string
	for range codeOffen + 1 {
		now = now.Add(time.Second)
		codes = append(codes, s.Anbieten("", "anna", ""))
	}
	if _, _, err := s.Einloesen(codes[0], ""); !errors.Is(err, ErrCode) {
		t.Errorf("the oldest is still open: %v", err)
	}
	for _, c := range []string{bens, codes[1], codes[codeOffen]} {
		if _, _, err := s.Einloesen(c, ""); err != nil {
			t.Errorf("an open one is gone: %v", err)
		}
	}
}

func TestIstPruefsumme(t *testing.T) {
	// RFC 7636, appendix B: the app and Homes compute the same
	if got := Pruefsumme("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"); got != "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM" || !IstPruefsumme(got) {
		t.Errorf("Pruefsumme: %q", got)
	}
	for _, s := range []string{"", "x", strings.Repeat("a", 44), strings.Repeat("=", 43), strings.Repeat("A", 42) + "\n", `"><script>`} {
		if IstPruefsumme(s) {
			t.Errorf("%q is one", s)
		}
	}
}
