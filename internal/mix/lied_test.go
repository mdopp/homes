package mix

import (
	"context"
	"slices"
	"strconv"
	"testing"

	"github.com/mdopp/homes/internal/jellyfin"
)

// Around one song: itself first, its band only a few times, the genre beside
// it, never a stranger's genre nor what the person said no to.
func TestAusLied(t *testing.T) {
	s := &Service{path: t.TempDir() + "/" + datei}
	var alle []jellyfin.Stueck
	for i := range 30 {
		n := strconv.Itoa(i)
		alle = append(alle, jellyfin.Stueck{ID: "a" + n, Band: "Various Artists", Genre: "Pop"}, jellyfin.Stueck{ID: "p" + n, Band: "Band " + n, Genre: "Pop"}, jellyfin.Stueck{ID: "k" + n, Band: "Chor", Genre: "Klassik"})
	}
	if err := s.aendern("anna", func(st *Stand) { st.Nein, st.NeinLieder = []string{"band 3"}, []string{"p4"} }); err != nil {
		t.Fatal(err)
	}
	ids, err := s.AusLied(context.Background(), "anna", alle[0], alle)
	if err != nil || ids[0] != "a0" {
		t.Fatal(ids, err)
	}
	je := 0
	for _, id := range ids {
		if id[0] == 'a' {
			je++
		}
		if id[0] == 'k' || id == "p3" || id == "p4" {
			t.Errorf("%s is in it", id)
		}
	}
	if slices.Sort(ids); je != jeKuenstler || len(ids) != jeKuenstler+28 || len(slices.Compact(ids)) != jeKuenstler+28 {
		t.Errorf("%d songs, %d of its own band: %v", len(ids), je, ids)
	}
}
