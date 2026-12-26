package mix

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
)

// Jellyfin took a band for a namesake: the id goes, the namesake's
// neighbours go unless tapped, the band is asked for by its name, and its
// album shows it. An alias is no namesake; nobody is asked for twice.
func TestRichten(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	s, f := service(t, &now)
	ctx := context.Background()
	f.alle = []jellyfin.Kuenstler{{ID: "m", Name: "Mira", MBID: "id-Mira Holt", Bild: "foto", Cover: "album"}, {ID: "a", Name: "P!per", MBID: "id-Piper", Bild: "p", Cover: "q"}}
	if _, err := s.Suchen(ctx, "anna", "Mira"); err != nil { // as before: the id is believed
		t.Fatal(err)
	}
	if err := s.aendern("anna", func(st *Stand) {
		st.Bands = append(st.Bands, Band{Name: "P!per", MBID: "id-Piper", Mag: true})
		st.Bands[slices.IndexFunc(st.Bands, gleich("Fern"))].Mag = true
	}); err != nil {
		t.Fatal(err)
	}
	if got := s.Bilder(ctx)("Mira"); got != "foto" {
		t.Errorf("before: %q", got)
	}
	f.heissen = map[string][]string{"id-Mira Holt": {"Mira Holt", "Holt, Mira"}, "id-Piper": {"Piper", "P!per"}, "id-Fern": {"Fern"}}
	if err := os.Remove(s.namenPfad()); err != nil {
		t.Fatal(err)
	}
	f.fragen = nil
	s.Richten(ctx, "anna")
	s.Richten(ctx, "anna")
	if len(f.fragen) != 1 {
		t.Errorf("asked %q", f.fragen)
	}
	st, _ := s.Von("anna")
	if !slices.Equal(st.Bands, []Band{{Name: "Mira", Mag: true}, {Name: "Fern", MBID: "id-Fern", Mag: true}, {Name: "P!per", MBID: "id-Piper", Mag: true}}) {
		t.Errorf("%+v", st.Bands)
	}
	if b := s.Bilder(ctx); b("Mira") != "album" || b("P!per") != "p" {
		t.Errorf("%q %q", b("Mira"), b("P!per"))
	}
	if b, err := s.Bild(ctx, "album"); err != nil || string(b) != "bild album" {
		t.Errorf("%q %v", b, err)
	}
	if _, err := s.Mischen(ctx, "anna"); err != nil {
		t.Fatal(err)
	}
	st, _ = s.Von("anna")
	if st.Bands[0].MBID != "id-Mira" {
		t.Errorf("not looked up by its name: %+v", st.Bands[0])
	}
}
