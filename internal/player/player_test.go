package player

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/buecher/buecherfake"
)

const minute = 60_000

func dienst(t *testing.T) (*Service, string, time.Time) {
	t.Helper()
	regal := t.TempDir()
	for i, sek := range []float64{600, 300} {
		if err := buecherfake.Lege(regal, fmt.Sprintf("H. M./Der Wal/0%d.mp3", i+1), buecherfake.MP3(sek, "")); err != nil {
			t.Fatal(err)
		}
	}
	s := Open(buecher.Open(regal, t.TempDir()), t.TempDir())
	jetzt := time.UnixMilli(1_800_000_000_000)
	s.Now = func() time.Time { return jetzt }
	return s, regal, jetzt
}

func folge(am int64, sekunden float64) Stelle {
	return Stelle{Feed: "https://f.example/rss", Folge: "g1", Titel: "Eins", Sekunden: sekunden, Dauer: 1800, Am: am}
}

// The later position stands, whichever phone reports last; a clock ahead
// counts as now, so it does not win for good; nobody sees another's.
func TestDieSpaetereStelleGilt(t *testing.T) {
	s, _, jetzt := dienst(t)
	am := jetzt.UnixMilli()
	for _, c := range []struct {
		n    Stelle
		want float64
	}{{folge(am-10*minute, 100), 100}, {folge(am-20*minute, 50), 100}, {folge(am-5*minute, 30), 30}, {folge(am+99*minute, 40), 40}} {
		got, err := s.Merken("anna", c.n)
		if err != nil || got.Sekunden != c.want || got.Am > am {
			t.Fatalf("%+v → %+v %v, want %v", c.n, got, err, c.want)
		}
	}
	if fs, _ := s.Folgen("anna"); len(fs) != 1 || fs[0].Sekunden != 40 {
		t.Errorf("anna: %+v", fs)
	}
	if fs, _ := s.Folgen("ben"); len(fs) != 0 {
		t.Errorf("ben sees %+v", fs)
	}
}

func TestWasKeineStelleIst(t *testing.T) {
	s, _, jetzt := dienst(t)
	am := jetzt.UnixMilli()
	gut := folge(am, 1)
	for name, f := range map[string]func(*Stelle){
		"no episode": func(x *Stelle) { x.Folge = "" }, "both": func(x *Stelle) { x.Buch = "b1" }, "before the start": func(x *Stelle) { x.Sekunden = -1 },
		"no time": func(x *Stelle) { x.Am = 0 }, "a novel for a title": func(x *Stelle) { x.Titel = strings.Repeat("x", langText+1) }, "a year long": func(x *Stelle) { x.Dauer = 3e7 },
	} {
		x := gut
		f(&x)
		if _, err := s.Merken("anna", x); !errors.Is(err, ErrStelle) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := s.Merken("", gut); !errors.Is(err, ErrStelle) {
		t.Errorf("nobody: %v", err)
	}
}

func TestDieAeltestenGehenZuerst(t *testing.T) {
	s, _, jetzt := dienst(t)
	var alle []string
	for i := range hoechstens {
		alle = append(alle, fmt.Sprintf(`{"feed":"f","folge":"%d","am_ms":%d}`, i, i+1))
	}
	if err := os.WriteFile(s.path, []byte(`{"anna":[`+strings.Join(alle, ",")+`]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Merken("anna", folge(jetzt.UnixMilli(), 7)); err != nil {
		t.Fatal(err)
	}
	fs, _ := s.Folgen("anna")
	if len(fs) != hoechstens || fs[0].Folge != "g1" || fs[len(fs)-1].Folge != "1" {
		t.Errorf("%d, first %+v, last %+v", len(fs), fs[0], fs[len(fs)-1])
	}
}

func buch(t *testing.T, s *Service, person string) Buch {
	t.Helper()
	bs, err := s.Buecher(person)
	if err != nil || len(bs) != 1 || bs[0].Titel != "Der Wal" || bs[0].Dauer < 899 || bs[0].Dauer > 901 {
		t.Fatalf("%+v %v", bs, err)
	}
	return bs[0]
}

// A place in a book is each person's own (owner 2026-12-29: „pro user“), on
// every phone of theirs; the last ones heard come first.
func TestEinBuchJePerson(t *testing.T) {
	s, regal, jetzt := dienst(t)
	b := buch(t, s, "anna")
	if b.Stelle != nil {
		t.Fatalf("not begun: %+v", b.Stelle)
	}
	n := Stelle{Buch: b.ID, Sekunden: 300, Dauer: 900, Am: jetzt.UnixMilli()}
	if _, err := s.Merken("anna", n); err != nil {
		t.Fatal(err)
	}
	if st := buch(t, s, "anna").Stelle; st == nil || st.Sekunden != 300 {
		t.Errorf("anna: %+v", st)
	}
	if st := buch(t, s, "ben").Stelle; st != nil {
		t.Errorf("ben has anna's place: %+v", st)
	}
	if g, err := s.Gehoerte("anna", 5); err != nil || len(g) != 1 || g[0].ID != b.ID {
		t.Errorf("heard: %+v %v", g, err)
	}
	if g, err := s.Gehoerte("ben", 5); err != nil || len(g) != 0 {
		t.Errorf("ben heard: %+v %v", g, err)
	}
	n.Buch = "weg"
	if _, err := s.Merken("ben", n); !errors.Is(err, buecher.ErrKeinBuch) {
		t.Errorf("a book there is not: %v", err)
	}
	// the folder away: the place is kept, and the list does not say „no books“
	spaeter := time.Now().Add(time.Hour)
	s.Regal.Now = func() time.Time { return spaeter }
	if err := os.Rename(regal, regal+"-weg"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Merken("ben", Stelle{Buch: b.ID, Sekunden: 5, Dauer: 900, Am: jetzt.UnixMilli()}); err != nil || got.Sekunden != 5 {
		t.Errorf("%+v %v", got, err)
	}
	if _, err := s.Buecher("anna"); !errors.Is(err, buecher.ErrRegal) {
		t.Errorf("the list came from nowhere: %v", err)
	}
}
