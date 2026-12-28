package zertifikat

import (
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

func neu(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	uhr := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	s.jetzt = func() time.Time { return uhr }
	return s, &uhr
}

func TestADeviceGetsItsFileOnceAndIsKnownUntilLocked(t *testing.T) {
	s, _ := neu(t)
	token, wort, err := s.Neu("anna", "  PC   von Kim ")
	if err != nil {
		t.Fatal(err)
	}
	if g, err := s.Zum(token); err != nil || g.Name != "PC von Kim" {
		t.Fatalf("looking uses nothing up: %+v %v", g, err)
	}
	g, err := s.Holen(token)
	if err != nil {
		t.Fatal(err)
	}
	key, cert, err := pkcs12.Decode(g.P12, wort)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := pkcs12.Decode(g.P12, "falsch"); err == nil {
		t.Error("the file opens with a wrong password")
	}
	f := sha256.Sum256(cert.Raw)
	if hex.EncodeToString(f[:]) != g.Finger || !key.(*rsa.PrivateKey).PublicKey.Equal(cert.PublicKey) || cert.ExtKeyUsage[0] != x509.ExtKeyUsageClientAuth {
		t.Error("the file is not the device's certificate")
	}
	if _, err := s.Holen(token); !errors.Is(err, ErrWeg) {
		t.Errorf("fetched twice: %v", err)
	}
	b, _ := os.ReadFile(filepath.Join(filepath.Dir(s.pfad), Datei))
	if strings.Contains(string(b), wort) || strings.Contains(string(b), token) || strings.Contains(string(b), "p12") {
		t.Error("password, link or key stayed on the disk")
	}
	wieder, err := Open(filepath.Dir(s.pfad))
	if err != nil || !wieder.Erlaubt(strings.ToUpper(g.Finger)) {
		t.Errorf("not known after a restart: %v", err)
	}
	leer := sha256.Sum256(nil) // what Caddy says for a device without a certificate
	for _, fremd := range []string{"", "x", hex.EncodeToString(leer[:]), g.Finger[1:]} {
		if s.Erlaubt(fremd) {
			t.Errorf("%q came in", fremd)
		}
	}
	if err := s.Sperren(g.ID); err != nil || s.Erlaubt(g.Finger) {
		t.Errorf("still in after being locked out: %v", err)
	}
	if err := s.Sperren(g.ID); !errors.Is(err, ErrWeg) {
		t.Errorf("locked twice: %v", err)
	}
}

func TestLinkAndCertificateRunOut(t *testing.T) {
	s, uhr := neu(t)
	token, _, err := s.Neu("anna", "Handy")
	if err != nil {
		t.Fatal(err)
	}
	finger := s.l[0].Finger
	*uhr = uhr.Add(Abholfrist)
	if _, err := s.Holen(token); !errors.Is(err, ErrWeg) {
		t.Errorf("fetched after a day: %v", err)
	}
	if a := s.Alle(); len(a) != 1 || a[0].Abholen != "" || s.l[0].P12 != nil {
		t.Error("the unfetched key stayed")
	}
	if !s.Erlaubt(finger) || s.l[0].Gesehen != *uhr {
		t.Error("the certificate itself is good, and its visit noted")
	}
	*uhr = uhr.Add(Gilt)
	if s.Erlaubt(finger) {
		t.Error("a certificate that ran out came in")
	}
}

func TestNameAndNumber(t *testing.T) {
	s, _ := neu(t)
	for _, n := range []string{"", "  ", strings.Repeat("x", nameLang+1)} {
		if _, _, err := s.Neu("anna", n); !errors.Is(err, ErrName) {
			t.Errorf("%q: %v", n, err)
		}
	}
	s.l = make([]Geraet, meiste)
	if _, _, err := s.Neu("anna", "Eins zu viel"); !errors.Is(err, ErrVoll) {
		t.Errorf("one too many: %v", err)
	}
	if err := os.WriteFile(s.pfad, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(filepath.Dir(s.pfad)); err == nil {
		t.Error("a broken list opened as an empty one")
	}
}
