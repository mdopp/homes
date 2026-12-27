package mix

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/listenbrainz"
	"github.com/mdopp/homes/internal/musicbrainz"
)

type fake struct {
	gehoert map[string][]jellyfin.Lied
	listen  map[string][]string // person/name → songs
	err     error
	alle    []jellyfin.Kuenstler
	fragen  []string // what went out
	titel   string   // one more song, by the artist's name
	heissen map[string][]string
}

func (f *fake) AlleKuenstler(context.Context, string) ([]jellyfin.Kuenstler, error) {
	return f.alle, f.err
}

func (f *fake) Aehnlich(_ context.Context, mbid string) ([]listenbrainz.Band, error) {
	f.fragen = append(f.fragen, mbid)
	return []listenbrainz.Band{{MBID: "id-Nah", Name: "Nah", Naehe: 1}, {MBID: "id-Fern", Name: "Fern", Naehe: 0.2}, {Name: "Various Artists", Naehe: 1}}, nil
}

func (f *fake) MeistGehoert(_ context.Context, mbid string) ([]string, error) {
	f.fragen = append(f.fragen, "lieder "+mbid)
	return []string{"1", "2", "3"}, nil
}

func (f *fake) Titel(context.Context, []string) (map[string]string, error) {
	return map[string]string{"1": "Eins", "2": "EINS", "3": "Drei"}, nil
}

func (f *fake) Namen(_ context.Context, ids []string) (map[string][]string, error) {
	f.fragen = append(f.fragen, "wer "+strings.Join(ids, " "))
	return f.heissen, nil
}

func (f *fake) Bild(_ context.Context, id string) ([]byte, error) { return []byte("bild " + id), nil }

func (f *fake) Band(_ context.Context, name string) (string, string, error) {
	f.fragen = append(f.fragen, name)
	if name == "Gibtsnicht" {
		return "", "", musicbrainz.ErrNichts
	}
	return name, "id-" + name, nil
}

func (f *fake) Gehoert(_ context.Context, person, _ string, _ int) ([]jellyfin.Lied, error) {
	return f.gehoert[person], f.err
}

func (f *fake) LiederVon(_ context.Context, _, _, k string, _ int) (ls []jellyfin.Lied, _ error) {
	for i := range 10 {
		ls = append(ls, jellyfin.Lied{ID: fmt.Sprintf("neu-%s-%d", k, i), Kuenstler: k, KuenstlerID: k, Mal: i % 3})
	}
	if f.titel != "" {
		ls = append(ls, jellyfin.Lied{ID: "t", Titel: f.titel, Kuenstler: f.alle[0].Name, KuenstlerID: k})
	}
	return ls, nil
}

func (f *fake) Fuellen(_ context.Context, person, id, name string, ls []string) (string, error) {
	f.listen[person+"/"+name] = ls
	return "p-" + name, nil
}

func service(t *testing.T, now *time.Time) (*Service, *fake) {
	f := &fake{gehoert: map[string][]jellyfin.Lied{}, listen: map[string][]string{}}
	for i := range 60 { // 20 artists, three songs each; every third long ago
		l := jellyfin.Lied{ID: fmt.Sprintf("alt-%d", i), Kuenstler: fmt.Sprintf("K%d", i%20), KuenstlerID: fmt.Sprintf("K%d", i%20), Mal: 3 + i%7, Zuletzt: now.Add(-48 * time.Hour)}
		if i%3 == 0 {
			l.Zuletzt = now.Add(-300 * 24 * time.Hour)
		}
		f.gehoert["anna"] = append(f.gehoert["anna"], l)
	}
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	s := Open(f, func(context.Context) ([]string, error) { return []string{"m"}, nil }, f, f, t.TempDir(), loc)
	s.Now = func() time.Time { return *now }
	return s, f
}

// A mix is forty songs, none twice, at most three by an artist, often
// heard ones and hardly heard ones by the same artists, not two by one
// artist in a row; the next has none of the last; what was long not heard
// is the other list's.
func TestMischen(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	s, f := service(t, &now)
	st, err := s.Mischen(context.Background(), "anna")
	if err != nil || !st.An || !st.Am.Equal(now) || st.Mix.ID != "p-"+NameMix {
		t.Fatalf("%+v %v", st, err)
	}
	drin, je, alt := map[string]bool{}, map[string]int{}, 0
	for i, l := range st.Mix.Lieder {
		if drin[l.ID] {
			t.Errorf("%s twice", l.ID)
		}
		drin[l.ID] = true
		je[l.Kuenstler]++
		if strings.HasPrefix(l.ID, "alt-") {
			alt++
		}
		if i > 0 && i < 30 && st.Mix.Lieder[i-1].Kuenstler == l.Kuenstler {
			t.Errorf("%s twice in a row", l.Kuenstler)
		}
	}
	for k, n := range je {
		if n > jeKuenstler {
			t.Errorf("%s: %d songs", k, n)
		}
	}
	if len(drin) != anzahl || alt < vertraut || alt == anzahl || len(f.listen["anna/"+NameMix]) != anzahl {
		t.Errorf("%d songs, %d of them known", len(drin), alt)
	}
	if n := len(st.Lange.Lieder); n < 10 {
		t.Errorf("long not heard: %d", n)
	}
	for _, l := range st.Lange.Lieder {
		if drin[l.ID] {
			t.Errorf("%s in both", l.ID)
		}
	}
	nie := st.Mix.Lieder[0].ID // „Nicht mehr in meinen Mix“
	if err := s.NichtMehr("anna", nie); err != nil {
		t.Fatal(err)
	}
	defer func() {
		for range 3 {
			if st, _ := s.Mischen(context.Background(), "anna"); slices.ContainsFunc(st.Mix.Lieder, func(l Lied) bool { return l.ID == nie }) {
				t.Errorf("%s again", nie)
			}
		}
	}()
	zwei, err := s.Mischen(context.Background(), "anna")
	if err != nil {
		t.Fatal(err)
	}
	gleich := 0
	for _, l := range zwei.Mix.Lieder {
		if drin[l.ID] {
			gleich++
		}
	}
	if gleich > 5 {
		t.Errorf("%d songs again", gleich)
	}
}

// Who heard too little gets a word and no playlist; a failing Jellyfin
// leaves the last mix as it was.
func TestNichtsUndFehler(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	s, f := service(t, &now)
	if _, err := s.Mischen(context.Background(), "ben"); !errors.Is(err, ErrNichts) || len(f.listen) != 0 {
		t.Fatalf("ben: %v, wrote %v", err, f.listen)
	}
	vor, _ := s.Mischen(context.Background(), "anna")
	f.err = errors.New("weg")
	if _, err := s.Mischen(context.Background(), "anna"); err == nil {
		t.Fatal("no error")
	}
	if nach, _ := s.Von("anna"); len(nach.Mix.Lieder) != anzahl || !nach.Am.Equal(vor.Am) {
		t.Errorf("the last mix is lost: %+v", nach.Am)
	}
}

// Renewed once each Monday at four, only while on.
func TestErneuern(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC) // a Friday
	s, f := service(t, &now)
	if _, err := s.Mischen(context.Background(), "anna"); err != nil {
		t.Fatal(err)
	}
	if n := s.Naechster().Format("2006-01-02 15:04"); n != "2026-12-28 04:00" {
		t.Errorf("next %s", n)
	}
	neu := func(at time.Time) bool {
		now = at
		clear(f.listen)
		s.Erneuern(context.Background())
		return len(f.listen) > 0
	}
	mo := time.Date(2026, 12, 28, 3, 30, 0, 0, time.UTC) // 04:30 in Berlin
	for _, c := range []struct {
		at   time.Time
		want bool
	}{{mo.Add(-time.Hour), false}, {mo, true}, {mo.Add(time.Hour), false}, {mo.Add(6 * 24 * time.Hour), false}, {mo.Add(7 * 24 * time.Hour), true}} {
		if got := neu(c.at); got != c.want {
			t.Errorf("%s: renewed %v", c.at, got)
		}
	}
	if err := s.Aus("anna"); err != nil || neu(mo.Add(14*24*time.Hour)) {
		t.Errorf("off, but renewed (%v)", err)
	}
	if st, _ := s.Von("anna"); len(st.Mix.Lieder) == 0 {
		t.Error("off: the list is gone")
	}
}

func (*fake) Frisch(context.Context) ([]listenbrainz.Neu, error) { return nil, nil }
