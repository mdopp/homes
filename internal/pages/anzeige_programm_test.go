package pages

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/anzeige"
)

// Ein Kobo sagt, welches Programm er hat, und erfährt mit jedem Bild, welches
// Homes hat; holen kann es nur, wer als Display angemeldet ist.
func TestDerKoboErfaehrtVomNeuenProgramm(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	var err error
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	_, zahl, _ := cfg.Anzeigen.Anbieten("anna")
	_, key, err := cfg.Anzeigen.Einloesen(zahl)
	if err != nil {
		t.Fatal(err)
	}
	datei := filepath.Join(t.TempDir(), "kobo.gz")
	if KoboProgramm(datei, "") != nil {
		t.Error("a program out of nothing")
	}
	var gz bytes.Buffer
	z := gzip.NewWriter(&gz)
	z.Write([]byte("programm"))
	z.Close()
	os.WriteFile(datei, gz.Bytes(), 0o600)
	h := sha256.Sum256([]byte("programm"))
	summe := hex.EncodeToString(h[:])
	frage := func(pfad, key, hat string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", pfad, nil)
		r.Header.Set("X-Forwarded-For", "192.168.178.40")
		r.Header.Set("Authorization", "Bearer "+key)
		if hat != "" {
			r.Header.Set(programmKopf, hat)
		}
		rec := httptest.NewRecorder()
		Anzeige(cfg)(rec, r)
		return rec
	}
	if rec := frage(programmPfad, key, "alt"); rec.Code != 404 {
		t.Errorf("without one: %d", rec.Code)
	}
	cfg.Programm = KoboProgramm(datei, "")
	if rec := frage(kinderBildPfad, key, "alt123"); rec.Code != 200 || rec.Header().Get(programmKopf) != summe {
		t.Errorf("with the picture: %d %v", rec.Code, rec.Header())
	}
	if rec := frage(kinderBildPfad, key, ""); rec.Header().Get(programmKopf) != "" {
		t.Error("told to a display that has none of its own")
	}
	if rec := frage(programmPfad, key, summe); rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), gz.Bytes()) {
		t.Errorf("the program: %d", rec.Code)
	}
	if rec := frage(programmPfad, "homes_display_fremd", summe); rec.Code != 401 {
		t.Errorf("a stranger: %d", rec.Code)
	}
	r := httptest.NewRequest("GET", "/", nil)
	for hat, will := range map[string]string{"": "", summe: "Software " + summe[:6] + ", aktuell", "abcdef99": "Software abcdef, eine neue kommt von selbst"} {
		r.Header.Set(programmKopf, hat)
		if s := cfg.Programm.stand(r); s != will {
			t.Errorf("%q: %q", hat, s)
		}
	}
	r.Header.Set(programmKopf, summe)
	r.Header.Set(programmVomKopf, "2026-12-30")
	if s := cfg.Programm.stand(r); s != "Software "+summe[:6]+" vom 30.12.2026, aktuell" {
		t.Error(s)
	}
}

// Nur Zahlen kommen ins Protokoll, und sie stehen dort lesbar.
func TestWachSagen(t *testing.T) {
	var b bytes.Buffer
	log.SetOutput(&b)
	defer log.SetOutput(os.Stderr)
	for s, will := range map[string]string{"412 530 900 1": "radio 412 ms, network 530 ms, address 900 ms, tries 1, address kept 0", "412 530 90 1 1": "address 90 ms, tries 1, address kept 1", "": "", "412 530": "", "1 2 3 4\nx": "", "a b c d": "", "1 2 3 -4": "", "1 2 3 4 5 6": ""} {
		b.Reset()
		r := httptest.NewRequest("GET", kinderBildPfad, nil)
		r.Header.Set(wachKopf, s)
		wachSagen(r, "a1")
		if got := b.String(); (will == "") != (got == "") || !strings.Contains(got, will) {
			t.Errorf("%q: %q", s, got)
		}
	}
}
