package einkauf

import (
	"reflect"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
)

func TestASentenceTakenApartWithoutAModel(t *testing.T) {
	for satz, will := range map[string][]string{
		"Wir brauchen zwei Liter Milch, Hefe und dann noch Zitronen.": {"2 Liter Milch", "Hefe", "Zitronen"},
		"1,5 l Wasser und milch": {"1,5 l Wasser", "Milch"},
		"Milch, Milch":           {"Milch"},
		" ... ":                  {},
	} {
		if got := Zerlegen(satz); !reflect.DeepEqual(got, will) {
			t.Errorf("%q: %q, want %q", satz, got, will)
		}
	}
}

// What the model makes up never lands on the list; the household's own name for what was said does.
func TestOnlyWhatWasSaid(t *testing.T) {
	got := Gesagt([]string{"2 l Hafermilch Barista", "Zitrone", "Kaviar", "zitrone"}, "zwei Liter Milch und Zitronen")
	if want := []string{"2 l Hafermilch Barista", "Zitrone"}; !reflect.DeepEqual(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// What was ticked off is remembered without its amount, per list, the most bought first, over a restart too.
func TestWhatWasBoughtBefore(t *testing.T) {
	dir := t.TempDir()
	l := Open(nil)
	l.Merken(dir)
	now := time.Unix(1_800_000_000, 0)
	l.frueher.merken(l.Ref, "1 Hefe", now)
	l.frueher.merken(l.Ref, "2 l Hafermilch, Barista", now)
	l.frueher.merken(l.Ref, "1 l Hafermilch, Barista", now)
	l.frueher.merken(caldav.ListRef{Person: "anna", Slug: "x"}, "Geheim", now)
	n := Open(nil)
	n.Merken(dir)
	if got, want := n.Frueher(9), []string{"Hafermilch, Barista", "Hefe"}; !reflect.DeepEqual(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	if got := n.Frueher(1); len(got) != 1 {
		t.Errorf("at most one: %q", got)
	}
}
