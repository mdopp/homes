package player

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abs"
	"github.com/mdopp/homes/internal/abs/absfake"
)

const minute = 60_000

func dienst(t *testing.T) (*Service, *absfake.Server, time.Time) {
	t.Helper()
	fake := absfake.New("k")
	t.Cleanup(fake.Close)
	fake.Hoerbuch("b1", "Der Wal", "H. M.", []byte("0123456789"), []byte("abcde"))
	s := Open(&abs.Client{URL: fake.URL, Token: "k"}, t.TempDir())
	jetzt := time.UnixMilli(1_800_000_000_000)
	s.Now = func() time.Time { return jetzt }
	return s, fake, jetzt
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
		got, err := s.Merken(t.Context(), "anna", c.n)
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
		if _, err := s.Merken(t.Context(), "anna", x); !errors.Is(err, ErrStelle) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := s.Merken(t.Context(), "", gut); !errors.Is(err, ErrStelle) {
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
	if _, err := s.Merken(t.Context(), "anna", folge(jetzt.UnixMilli(), 7)); err != nil {
		t.Fatal(err)
	}
	fs, _ := s.Folgen("anna")
	if len(fs) != hoechstens || fs[0].Folge != "g1" || fs[len(fs)-1].Folge != "1" {
		t.Errorf("%d, first %+v, last %+v", len(fs), fs[0], fs[len(fs)-1])
	}
}

func buchStelle(t *testing.T, s *Service, person string) *Stelle {
	t.Helper()
	bs, err := s.Buecher(t.Context(), person)
	if err != nil || len(bs) != 1 || bs[0].Titel != "Der Wal" || bs[0].Dauer != 900 || bs[0].Groesse != 15 {
		t.Fatalf("%+v %v", bs, err)
	}
	return bs[0].Stelle
}

// A book's position is the one in the person's Audiobookshelf account: what
// stands there goes on here, what is heard here goes there, the later wins.
func TestEinBuchImKontoDerPerson(t *testing.T) {
	s, fake, jetzt := dienst(t)
	am := jetzt.UnixMilli()
	fake.Konto("anna")
	if st := buchStelle(t, s, "anna"); st != nil {
		t.Fatalf("not begun: %+v", st)
	}
	keys := fake.Schluessel()
	if len(keys) != 1 {
		t.Fatalf("keys %v", keys)
	}
	n := Stelle{Buch: "b1", Sekunden: 300, Dauer: 900, Am: am - 30*minute}
	if got, err := s.Merken(t.Context(), "anna", n); err != nil || got.Sekunden != 300 {
		t.Fatalf("%+v %v", got, err)
	}
	// heard on in Audiobookshelf itself, later
	var ihr *abs.Client
	for k := range keys {
		ihr = &abs.Client{URL: fake.URL, Token: k}
	}
	if st, da, err := ihr.Stand(t.Context(), "b1"); err != nil || !da || st.Sekunden != 300 || st.Am.UnixMilli() != n.Am {
		t.Fatalf("in the account: %+v %v %v", st, da, err)
	}
	if err := ihr.SetzeStand(t.Context(), "b1", abs.Stand{Sekunden: 600, Dauer: 900, Am: jetzt.Add(-10 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if st := buchStelle(t, s, "anna"); st == nil || st.Sekunden != 600 {
		t.Errorf("the account's later one: %+v", st)
	}
	n.Sekunden, n.Am = 310, am-20*minute
	if got, _ := s.Merken(t.Context(), "anna", n); got.Sekunden != 600 {
		t.Errorf("an earlier one answered %+v", got)
	}
	// the key went (ABS restarted, somebody deleted it): made anew
	fake.Sperren()
	n.Sekunden, n.Fertig, n.Am = 900, true, am
	if got, err := s.Merken(t.Context(), "anna", n); err != nil || !got.Fertig {
		t.Errorf("%+v %v", got, err)
	}
	if st := buchStelle(t, s, "anna"); st == nil || !st.Fertig {
		t.Errorf("finished: %+v", st)
	}
	b, _ := os.ReadFile(filepath.Join(filepath.Dir(s.path), File))
	for k := range fake.Schluessel() {
		if strings.Contains(string(b), k) {
			t.Error("a key is in the store")
		}
	}
}

// Who never signed in to Audiobookshelf hears too; Homes alone keeps where.
func TestOhneKonto(t *testing.T) {
	s, fake, jetzt := dienst(t)
	n := Stelle{Buch: "b1", Sekunden: 120, Dauer: 900, Am: jetzt.UnixMilli()}
	if _, err := s.Merken(t.Context(), "ben", n); err != nil {
		t.Fatal(err)
	}
	if st := buchStelle(t, s, "ben"); st == nil || st.Sekunden != 120 {
		t.Errorf("%+v", st)
	}
	if len(fake.Schluessel()) != 0 {
		t.Error("a key for nobody")
	}
	n.Buch = "weg"
	if _, err := s.Merken(t.Context(), "ben", n); !errors.Is(err, abs.ErrKeinBuch) {
		t.Errorf("a book there is not: %v", err)
	}
}

// Audiobookshelf's own root account gives no key: it hears as one without.
func TestDasRootKonto(t *testing.T) {
	s, fake, jetzt := dienst(t)
	fake.Konto("root")
	if _, err := s.Merken(t.Context(), "root", Stelle{Buch: "b1", Sekunden: 120, Dauer: 900, Am: jetzt.UnixMilli()}); err != nil {
		t.Fatal(err)
	}
	if st := buchStelle(t, s, "root"); st == nil || st.Sekunden != 120 {
		t.Errorf("%+v", st)
	}
}

// Audiobookshelf silent: the position is kept, and the list says so honestly.
func TestAudiobookshelfSchweigt(t *testing.T) {
	s, fake, jetzt := dienst(t)
	fake.Close()
	if got, err := s.Merken(t.Context(), "anna", Stelle{Buch: "b1", Sekunden: 5, Dauer: 9, Am: jetzt.UnixMilli()}); err != nil || got.Sekunden != 5 {
		t.Errorf("%+v %v", got, err)
	}
	if _, err := s.Buecher(t.Context(), "anna"); err == nil {
		t.Error("the list came from nowhere")
	}
	if fs, _ := s.stellen("anna"); len(fs) != 1 {
		t.Errorf("%+v", fs)
	}
}

// A key is used for its hour, then replaced: never two of one person.
func TestEinSchluesselJePerson(t *testing.T) {
	s, fake, jetzt := dienst(t)
	fake.Konto("anna")
	k := s.Konten
	k.Now = func() time.Time { return jetzt }
	erste := fmt.Sprint(schluesselVon(t, s, fake))
	if zweite := fmt.Sprint(schluesselVon(t, s, fake)); zweite != erste {
		t.Error("a new key within the hour")
	}
	jetzt = jetzt.Add(time.Hour)
	if dritte := schluesselVon(t, s, fake); fmt.Sprint(dritte) == erste || len(dritte) != 1 {
		t.Errorf("after an hour: %v", dritte)
	}
}

func schluesselVon(t *testing.T, s *Service, fake *absfake.Server) map[string]string {
	t.Helper()
	if _, err := s.Buecher(t.Context(), "anna"); err != nil {
		t.Fatal(err)
	}
	return fake.Schluessel()
}
