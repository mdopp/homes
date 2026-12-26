package gast

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/favoriten"
)

// What a guest pinned goes with them, an emptied list too; who only waits or
// names another invitation pins nothing; at most as many as a person's.
func TestFavoritenGehenMitDemGast(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	b := buch(t, &now)
	_, e, _ := b.Neu("anna", "Fest", []string{"Küche"}, nil, Musik{}, now.Add(48*time.Hour))
	_, p, _ := b.Anmelden(e.ID, "Paul")
	if err := b.FavoritSetzen(e.ID, p.ID, "light.a", true, nil); !errors.Is(err, ErrWeg) {
		t.Fatalf("one who waits: %v", err)
	}
	if _, err := b.Herein(e.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	if err := b.FavoritSetzen("fremd", p.ID, "light.a", true, nil); !errors.Is(err, ErrWeg) {
		t.Fatalf("another invitation: %v", err)
	}
	if _, eigen, err := b.Favoriten(p.ID); eigen || err != nil {
		t.Fatalf("own before any change: %v %v", eigen, err)
	}
	if err := b.FavoritSetzen(e.ID, p.ID, "light.a", false, []string{"light.a"}); err != nil {
		t.Fatal(err)
	}
	if err := b.Aufraeumen(); err != nil {
		t.Fatal(err)
	}
	if ids, eigen, _ := b.Favoriten(p.ID); !eigen || len(ids) != 0 {
		t.Fatalf("an emptied start: %v %v", ids, eigen)
	}
	for i := range favoriten.MaxPerPerson {
		if err := b.FavoritSetzen(e.ID, p.ID, fmt.Sprintf("light.l%d", i), true, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.FavoritSetzen(e.ID, p.ID, "light.mehr", true, nil); !errors.Is(err, favoriten.ErrFull) {
		t.Fatalf("one too many: %v", err)
	}
	now = now.Add(49 * time.Hour)
	if err := b.Aufraeumen(); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(b.favoritenPfad()); strings.Contains(string(raw), p.ID) {
		t.Fatalf("still there: %s", raw)
	}
}
