package uebernahme

import (
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/protokoll/protokollfake"
)

// The tests of the way names go to the phone run with it lifted; the pause's own tests
// (namenPause) switch it on (Schutz 2026-11-30).
func TestMain(m *testing.M) {
	kontaktantwort.NamenAnsTelefon = true
	protokollfake.Main(m)
}

// namenPause runs t with names held from the phone, as the box runs by default.
func namenPause(t *testing.T) {
	t.Helper()
	kontaktantwort.NamenAnsTelefon = false
	t.Cleanup(func() { kontaktantwort.NamenAnsTelefon = true })
}

// Schutz 2026-11-30: while names do not go to the phone, the archive's changed Zusatz is not kept
// (fehler, so it comes again once they do); the Über and the group of the same card go.
func TestTelefonbuchZusatzWhileNamesWait(t *testing.T) {
	namenPause(t)
	tt := neuesTelefonbuch(t)
	if _, st := tt.post(t, "anna-geheim", tt.paket("anna", zeile("l1", "ueber", "", "Thomas Müller"), zeile("l1", "gruppe", "", "Kita"), zeile("l1", "zusatz", "", "Kita"))); strings.Join(st, " ") != "angenommen angenommen fehler" {
		t.Fatalf("lena: %v", st)
	}
	if fs := tt.an.FuersHandy("anna"); len(fs) != 1 || len(fs[0].Aenderungen) != 2 {
		t.Fatalf("kept: %+v", fs)
	}
}
