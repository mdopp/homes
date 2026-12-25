package mix

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
)

// Suggested is what others hear along with the tapped bands, with the
// reason, apart by whether the house has it; „Nicht meins“ is gone from
// everything, „Mehr davon“ is tapped; a song's title once, asked for once;
// a picture only of a band of the house.
func TestVorschlaege(t *testing.T) {
	ctx, now := context.Background(), time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	s, f := service(t, &now)
	for _, n := range []string{"A", "B", "Nah"} {
		f.alle = append(f.alle, jellyfin.Kuenstler{ID: n, Name: n, MBID: "id-" + n, Bild: "b" + n})
	}
	for _, n := range []string{"A", "B"} {
		if _, err := s.Suchen(ctx, "anna", n); err != nil {
			t.Fatal(err)
		}
	}
	sagt := func() string {
		st, _ := s.Von("anna")
		da, neu, err := s.Vorschlaege(ctx, st)
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		for _, v := range append(da, neu...) {
			out += fmt.Sprintf("%s %v %v; ", v.Name, v.Da, v.Weil)
		}
		return out
	}
	gefragt := len(f.fragen)
	if got := sagt(); got != "Nah true [B A]; Fern false [B A]; " || len(f.fragen) != gefragt {
		t.Fatalf("%s, asked %v", got, f.fragen[gefragt:])
	}
	st, _ := s.Von("anna")
	nah, ok := s.Einer(ctx, st, "id-Nah")
	if _, fremd := s.Einer(ctx, st, "id-X"); !ok || !nah.Da || fremd {
		t.Fatalf("%+v %v %v", nah, ok, fremd)
	}
	for range 2 {
		if ls, err := s.Lieder(ctx, "id-Nah"); err != nil || !slices.Equal(ls, []string{"Eins", "Drei"}) {
			t.Errorf("%v %v", ls, err)
		}
	}
	if len(f.fragen) != gefragt+1 {
		t.Errorf("asked %v", f.fragen[gefragt:])
	}
	if err := s.Urteil(ctx, "anna", nah, false); err != nil || sagt() != "Fern false [B A]; " {
		t.Errorf("not theirs: %s %v", sagt(), err)
	}
	f.gehoert["anna"] = append(f.gehoert["anna"], jellyfin.Lied{ID: "n", Kuenstler: "Nah", KuenstlerID: "Nah", Mal: 900, Zuletzt: now})
	st, err := s.Mischen(ctx, "anna")
	if err != nil || slices.ContainsFunc(st.Mix.Lieder, func(l Lied) bool { return l.Kuenstler == "Nah" }) {
		t.Errorf("in the mix all the same (%v)", err)
	}
	if err := s.Urteil(ctx, "anna", nah, true); err != nil {
		t.Fatal(err)
	}
	if st, _ = s.Von("anna"); !slices.Contains(st.Mag(), "Nah") || len(st.Nein) != 0 {
		t.Errorf("after all: %v, no: %v", st.Mag(), st.Nein)
	}
	if b, _ := s.Bild(ctx, "bA"); string(b) != "bild bA" {
		t.Errorf("picture %q", b)
	}
	if b, _ := s.Bild(ctx, "fremd"); b != nil {
		t.Errorf("a picture of no band: %q", b)
	}
}
