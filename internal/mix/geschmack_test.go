package mix

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
)

// Offered first is what the person hears, then the collection, no
// collector's name; a tap turns a band on and brings those near it right
// after, asked for once; what is typed is found here or in MusicBrainz.
func TestGeschmack(t *testing.T) {
	ctx, now := context.Background(), time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	s, f := service(t, &now)
	f.alle = []jellyfin.Kuenstler{{ID: "v", Name: "Various Artists"}}
	for i := range 40 {
		f.alle = append(f.alle, jellyfin.Kuenstler{ID: fmt.Sprintf("K%d", i), Name: fmt.Sprintf("K%d", i)})
	}
	if err := s.Anbieten(ctx, "anna"); err != nil {
		t.Fatal(err)
	}
	st, _ := s.Von("anna")
	gehoert := 0
	for _, b := range st.Bands {
		if sammler(b.Name) || b.Mag {
			t.Errorf("offered %+v", b)
		}
		var n int
		if fmt.Sscanf(b.Name, "K%d", &n); n < 20 {
			gehoert++
		}
	}
	if len(st.Bands) != jeSeite || gehoert < jeSeite*2/3 || len(f.fragen) != 0 {
		t.Fatalf("%d bands, %d heard, asked %v", len(st.Bands), gehoert, f.fragen)
	}
	erste := st.Bands[0].Name
	for range 3 { // on, off, on
		if err := s.Tippen(ctx, "anna", erste); err != nil {
			t.Fatal(err)
		}
	}
	st, _ = s.Von("anna")
	if m := st.Mag(); len(m) != 1 || m[0] != erste || st.Bands[1].Name != "Nah" || st.Bands[2].Name != "Fern" || len(st.Bands) != jeSeite+2 {
		t.Errorf("after the tap: %+v", st.Bands)
	}
	if want := []string{erste, "id-" + erste}; !slices.Equal(f.fragen, want) {
		t.Errorf("asked %v, want %v", f.fragen, want)
	}
	if n, err := s.Suchen(ctx, "anna", " k7 "); err != nil || n != "K7" {
		t.Errorf("K7: %q %v", n, err)
	}
	if _, err := s.Suchen(ctx, "anna", "Gibtsnicht"); !errors.Is(err, ErrUnbekannt) {
		t.Errorf("unknown: %v", err)
	}
	if st, _ := s.Von("ben"); len(st.Bands) != 0 {
		t.Error("ben has anna's bands")
	}
}

// Who has heard nothing gets a mix from the bands they tapped and those
// near them, as far as the collection has them.
func TestMixAusBands(t *testing.T) {
	ctx, now := context.Background(), time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	s, f := service(t, &now)
	for _, n := range []string{"A", "B", "C", "Nah", "Fremd"} {
		f.alle = append(f.alle, jellyfin.Kuenstler{ID: n, Name: n, MBID: "id-" + n})
	}
	for _, n := range []string{"A", "B", "C"} {
		if _, err := s.Suchen(ctx, "ben", n); err != nil {
			t.Fatal(err)
		}
	}
	st, err := s.Mischen(ctx, "ben")
	if err != nil || !st.Gefragt || len(st.Mix.Lieder) != 4*jeKuenstler {
		t.Fatalf("%d songs, %v", len(st.Mix.Lieder), err)
	}
	for _, l := range st.Mix.Lieder {
		if l.Kuenstler == "Fremd" {
			t.Error("a band neither tapped nor near")
		}
	}
}
