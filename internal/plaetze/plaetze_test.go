package plaetze

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

const karte = "image.robert_karte"

// A device placed once is where it was put, on its map; moved, it moves;
// taken away, it is gone; another map's devices are not this one's.
func TestPlaceMoveTakeAway(t *testing.T) {
	s := Open(t.TempDir())
	if ps, err := s.Auf(karte, "", true); err != nil || len(ps) != 0 {
		t.Fatalf("no file: %v %v", ps, err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(s.Setze("light.kueche", Platz{X: 0.123456, Y: 0.5, Karte: karte}))
	must(s.Setze("cover.wohnzimmer", Platz{X: 1, Y: 0, Karte: karte}))
	must(s.Setze("light.og", Platz{X: 0.5, Y: 0.5, Karte: "image.oben_karte"}))
	must(s.Setze("light.kueche", Platz{X: 0.2, Y: 0.3, Karte: karte}))
	ps, err := s.Auf(karte, "", true)
	must(err)
	want := map[string]Platz{"light.kueche": {0.2, 0.3, karte, ""}, "cover.wohnzimmer": {1, 0, karte, ""}}
	if !reflect.DeepEqual(ps, want) {
		t.Fatalf("got %v, want %v", ps, want)
	}
	must(s.Weg("light.kueche"))
	must(s.Weg("light.nie"))
	if ps, _ := s.Auf(karte, "", true); len(ps) != 1 {
		t.Errorf("after taking away: %v", ps)
	}
	if ps, _ := s.Auf("image.oben_karte", "", true); len(ps) != 1 {
		t.Errorf("the other floor: %v", ps)
	}
}

// A spot off the map, a name that is no entity, a map that is none: refused, the file as it was.
func TestOffTheMapIsRefused(t *testing.T) {
	s := Open(t.TempDir())
	for _, c := range []struct {
		id string
		p  Platz
	}{
		{"light.kueche", Platz{X: 1.2, Y: 0.5, Karte: karte}},
		{"light.kueche", Platz{X: 0.5, Y: -0.1, Karte: karte}},
		{"light.kueche", Platz{X: 0.5, Y: 0.5, Karte: ""}},
		{"Licht Küche", Platz{X: 0.5, Y: 0.5, Karte: karte}},
	} {
		if err := s.Setze(c.id, c.p); !errors.Is(err, ErrNotOnMap) {
			t.Errorf("%v: %v", c, err)
		}
	}
	if _, err := os.Stat(filepath.Join(s.path)); !os.IsNotExist(err) {
		t.Errorf("a refused place wrote the file: %v", err)
	}
}

// Past Max a new device is refused; one already placed still moves.
func TestFull(t *testing.T) {
	s := Open(t.TempDir())
	all := map[string]Platz{}
	for i := range Max {
		all["light.l"+string(rune('a'+i%26))+string(rune('a'+i/26))] = Platz{X: 0.5, Y: 0.5, Karte: karte}
	}
	b := []byte("{")
	first := true
	for id := range all {
		if !first {
			b = append(b, ',')
		}
		first = false
		b = append(b, []byte(`"`+id+`":{"x":0.5,"y":0.5,"karte":"`+karte+`"}`)...)
	}
	b = append(b, '}')
	if err := os.WriteFile(s.path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.Setze("light.neu", Platz{X: 0.1, Y: 0.1, Karte: karte}); !errors.Is(err, ErrFull) {
		t.Errorf("past max: %v", err)
	}
	if err := s.Setze("light.laa", Platz{X: 0.1, Y: 0.1, Karte: karte}); err != nil {
		t.Errorf("moving one placed: %v", err)
	}
}

// A file that does not read is an error, never „none“, and is not written over.
func TestBrokenFile(t *testing.T) {
	s := Open(t.TempDir())
	if err := os.WriteFile(s.path, []byte("{kaputt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Auf(karte, "", true); err == nil {
		t.Error("a broken file read as none")
	}
	if err := s.Setze("light.kueche", Platz{X: 0.5, Y: 0.5, Karte: karte}); err == nil {
		t.Error("a broken file was written over")
	}
	if b, _ := os.ReadFile(s.path); string(b) != "{kaputt" {
		t.Errorf("file now %q", b)
	}
}

// A map drawn anew (owner 2026-12-16): every device on it is taken off,
// another map's stay; an empty map or no file changes nothing; a file
// that does not read is an error and stays as it was.
func TestLeeren(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	if err := s.Leeren(karte, "", true); err != nil {
		t.Fatalf("no file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, File)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("no file and nothing to take off wrote one: %v", err)
	}
	for id, k := range map[string]string{"light.kueche": karte, "cover.wohnzimmer": karte, "light.og": "image.oben_karte"} {
		if err := s.Setze(id, Platz{X: 0.5, Y: 0.5, Karte: k}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Leeren(karte, "", true); err != nil {
		t.Fatal(err)
	}
	if ps, _ := s.Auf(karte, "", true); len(ps) != 0 {
		t.Errorf("left on the map: %v", ps)
	}
	if ps, _ := s.Auf("image.oben_karte", "", true); len(ps) != 1 {
		t.Errorf("the other map lost its devices: %v", ps)
	}
	os.WriteFile(filepath.Join(dir, File), []byte("{kaputt"), 0o600)
	if err := s.Leeren("image.oben_karte", "", true); err == nil {
		t.Error("a broken file was emptied")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, File)); string(b) != "{kaputt" {
		t.Errorf("a broken file was changed: %q", b)
	}
}

// Floors (owner 2026-12-16): one robot's image shows the map of the floor
// it is on, so a place names its floor. A floor's places are its own; the
// robot's own floor also has the places that name none (placed before
// floors); emptying one floor leaves the others.
func TestPlaetzeJeEtage(t *testing.T) {
	s := Open(t.TempDir())
	for id, e := range map[string]string{"light.alt": "", "light.eg": "eg", "light.og": "og"} {
		if err := s.Setze(id, Platz{X: 0.5, Y: 0.5, Karte: karte, Etage: e}); err != nil {
			t.Fatal(err)
		}
	}
	ids := func(etage string, eigene bool) string {
		ps, err := s.Auf(karte, etage, eigene)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(slices.Sorted(maps.Keys(ps)))
	}
	if got := ids("eg", true); got != "[light.alt light.eg]" {
		t.Errorf("the robot's own floor: %s", got)
	}
	if got := ids("og", false); got != "[light.og]" {
		t.Errorf("another floor: %s", got)
	}
	if got := ids("", true); got != "[light.alt]" {
		t.Errorf("no floors: %s", got)
	}
	if err := s.Leeren(karte, "og", false); err != nil {
		t.Fatal(err)
	}
	if got, other := ids("og", false), ids("eg", true); got != "[]" || other != "[light.alt light.eg]" {
		t.Errorf("after emptying og: og %s, eg %s", got, other)
	}
}

// Which floor each of a robot's maps is on: set, moved, taken back to the
// robot's own floor; another robot's are its own; nonsense refused and the
// file kept; a broken file is an error.
func TestEtagen(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	if m, err := s.Etagen("vacuum.robert"); err != nil || len(m) != 0 {
		t.Fatalf("no file: %v %v", m, err)
	}
	for _, c := range [][3]string{{"vacuum.robert", "422199614", "eg"}, {"vacuum.robert", "Keller", "keller"}, {"vacuum.robert", "422199614", "og"}, {"vacuum.rudi", "1", "eg"}} {
		if err := s.SetzeEtage(c[0], c[1], c[2]); err != nil {
			t.Fatal(err)
		}
	}
	if m, _ := s.Etagen("vacuum.robert"); fmt.Sprint(m) != "map[422199614:og Keller:keller]" {
		t.Errorf("robert's: %v", m)
	}
	if err := s.SetzeEtage("vacuum.robert", "Keller", ""); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.Etagen("vacuum.robert"); fmt.Sprint(m) != "map[422199614:og]" {
		t.Errorf("Keller back on his own floor: %v", m)
	}
	for _, c := range [][3]string{{"Robert", "1", "eg"}, {"vacuum.robert", "", "eg"}} {
		if err := s.SetzeEtage(c[0], c[1], c[2]); !errors.Is(err, ErrNotOnMap) {
			t.Errorf("%v: %v", c, err)
		}
	}
	for i := range maxKarten {
		s.SetzeEtage("vacuum.voll", fmt.Sprint(i), "eg")
	}
	if err := s.SetzeEtage("vacuum.voll", "noch eine", "eg"); !errors.Is(err, ErrFull) {
		t.Errorf("past the most maps: %v", err)
	}
	os.WriteFile(filepath.Join(dir, EtagenFile), []byte("{kaputt"), 0o600)
	if _, err := s.Etagen("vacuum.robert"); err == nil {
		t.Error("a broken file read as none")
	}
	if err := s.SetzeEtage("vacuum.robert", "1", "eg"); err == nil {
		t.Error("a broken file was written over")
	}
}
