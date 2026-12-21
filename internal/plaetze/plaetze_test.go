package plaetze

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

const karte = "image.robert_karte"

// karteLegen keeps a picture of vacuum's map name as Homes kept them before the Rundgang did, drawn at stand.
func karteLegen(t *testing.T, dir, vacuum, name, ext string, b []byte, stand time.Time) {
	t.Helper()
	rel := filepath.Join("karten", vacuum, hex.EncodeToString([]byte(name))+ext)
	legen(t, dir, map[string]string{rel: string(b)})
	if err := os.Chtimes(filepath.Join(dir, rel), stand, stand); err != nil {
		t.Fatal(err)
	}
}

// Every place as it was kept, on whichever map and floor; an entry that is
// no entity id or off its map left out; no file is none.
func TestAlle(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	if ps, err := s.Alle(); err != nil || len(ps) != 0 {
		t.Fatalf("no file: %v %v", ps, err)
	}
	legen(t, dir, map[string]string{File: `{"light.kueche":{"x":0.2,"y":0.3,"karte":"` + karte + `"},"light.og":{"x":0.5,"y":0.5,"karte":"` + karte + `","etage":"og"},` +
		`"kein id":{"x":0.5,"y":0.5,"karte":"` + karte + `"},"light.weg":{"x":1.5,"y":0.5,"karte":"` + karte + `"},"light.ohne":{"x":0.5,"y":0.5,"karte":""}}`})
	ps, err := s.Alle()
	want := map[string]Platz{"light.kueche": {0.2, 0.3, karte, ""}, "light.og": {0.5, 0.5, karte, "og"}}
	if err != nil || !reflect.DeepEqual(ps, want) {
		t.Errorf("got %v %v, want %v", ps, err, want)
	}
}

// A file that does not read is an error, never „none“: the door says so
// and deletes nothing.
func TestBrokenFile(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	legen(t, dir, map[string]string{File: "{kaputt"})
	if _, err := s.Alle(); err == nil {
		t.Error("a broken file read as none")
	}
	if _, _, err := s.HausmodellAlt(); err == nil {
		t.Error("the door read a broken file as none")
	}
	if _, _, err := s.HausmodellWeg(); err == nil {
		t.Error("a broken file was deleted unread")
	}
	if b, _ := os.ReadFile(s.path); string(b) != "{kaputt" {
		t.Errorf("file now %q", b)
	}
}

// The door's list: nothing there is none; each file as it is, {} for one
// that is not there; each kept picture with its robot, its map's name, its
// type and time, a file being written, another type or a name that is no
// map left out. Deleting takes all of it, and then there is none.
func TestHausmodellAltUndWeg(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	if a, da, err := s.HausmodellAlt(); err != nil || da || len(a.Karten) != 0 {
		t.Fatalf("none: %+v %v %v", a, da, err)
	}
	stand := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	legen(t, dir, map[string]string{EtagenFile: `{"vacuum.robert":{"Büro":"og"}}`, File: `{"light.kueche":{"x":0.2,"y":0.3,"karte":"` + karte + `"},"light.flur":{"x":0.4,"y":0.3,"karte":"` + karte + `"}}`,
		"karten/vacuum.robert/.halb.svg-1": "x", "karten/vacuum.robert/zz.svg": "x", "karten/vacuum.robert/" + hex.EncodeToString([]byte("Büro")) + ".jpg": "x", "karten/kein-sauger/" + hex.EncodeToString([]byte("EG")) + ".png": "x"})
	karteLegen(t, dir, "vacuum.robert", "Büro", ".png", []byte("png"), stand)
	karteLegen(t, dir, "vacuum.robert", "422199614", ".svg", []byte("<svg/>"), stand.Add(time.Hour))
	a, da, err := s.HausmodellAlt()
	if err != nil || !da {
		t.Fatal(da, err)
	}
	b, _ := json.Marshal(a)
	want := `{"etagen":{"vacuum.robert":{"Büro":"og"}},"kartenstand":{},"plaetze":{"light.kueche":{"x":0.2,"y":0.3,"karte":"image.robert_karte"},"light.flur":{"x":0.4,"y":0.3,"karte":"image.robert_karte"}},` +
		`"karten":[{"sauger":"vacuum.robert","karte":"422199614","typ":"image/svg+xml","stand":"2026-12-18T10:00:00Z"},{"sauger":"vacuum.robert","karte":"Büro","typ":"image/png","stand":"2026-12-18T09:00:00Z"}]}`
	if string(b) != want {
		t.Errorf("got  %s\nwant %s", b, want)
	}
	if kb, ok := s.KarteAlt("vacuum.robert", hex.EncodeToString([]byte("Büro"))); !ok || kb.Typ != "image/png" {
		t.Errorf("picture: %+v %v", kb, ok)
	}
	for _, c := range [][2]string{{"vacuum.robert", "zz"}, {"vacuum.robert", "4255524F"}, {"../x", hex.EncodeToString([]byte("Büro"))}, {"vacuum.rosa", hex.EncodeToString([]byte("Büro"))}} {
		if _, ok := s.KarteAlt(c[0], c[1]); ok {
			t.Errorf("%v served", c)
		}
	}
	ps, ks, err := s.HausmodellWeg()
	if err != nil || ps != 2 || ks != 2 {
		t.Errorf("deleted %d places, %d pictures: %v", ps, ks, err)
	}
	for _, p := range []string{EtagenFile, File, "karten"} {
		if _, err := os.Stat(filepath.Join(dir, p)); !os.IsNotExist(err) {
			t.Errorf("%s still there: %v", p, err)
		}
	}
	if _, da, err := s.HausmodellAlt(); da || err != nil {
		t.Errorf("after: %v %v", da, err)
	}
	// only a picture is something to hand over, too
	karteLegen(t, dir, "vacuum.robert", "Büro", ".png", []byte("png"), stand)
	if a, da, _ := s.HausmodellAlt(); !da || string(a.Plaetze) != "{}" {
		t.Errorf("a picture alone: %v %s", da, a.Plaetze)
	}
}
