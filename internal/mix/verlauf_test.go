package mix

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
)

func TestEintragLied(t *testing.T) {
	for _, c := range []struct{ titel, kanal, k, t string }{
		{"Licht angesehen", "Moos - Topic", "Moos", "Licht"},
		{"Watched Light - Live", "Moos - Topic", "Moos", "Light - Live"},
		{"Moos - Licht (Official Video) angesehen", "Irgendwer", "Moos", "Licht"},
		{"Licht [Lyrics]", "Moos", "Moos", "Licht"},
		{"Kapitel 12: Der Wald", "Moos - Topic", "", ""},
		{"Licht", "Various Artists - Topic", "", ""},
		{"https://www.youtube.com/watch?v=x angesehen", "Moos", "", ""},
	} {
		l, ok := Eintrag{Titel: c.titel, Kanal: c.kanal, Mal: 1}.lied()
		if ok != (c.k != "") || ok && (l.Kuenstler != c.k || l.Titel != c.t) {
			t.Errorf("%s | %s: %+v %v", c.titel, c.kanal, l, ok)
		}
	}
}

// A history taps its most heard bands, leads the mix with songs of the
// collection only it knows, is each person's own, and is forgotten whole.
func TestVerlauf(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	s, f := service(t, &now)
	ctx := context.Background()
	f.gehoert["anna"] = nil
	f.alle = []jellyfin.Kuenstler{{ID: "M", Name: "Moos", MBID: "id-Moos"}}
	f.titel = "Licht (Remastered)"
	if err := s.Uebernehmen(ctx, "anna", []Eintrag{{"Video", "x", 0, now}}); !errors.Is(err, ErrKeinVerlauf) {
		t.Fatalf("no song: %v", err)
	}
	es := []Eintrag{{"Licht angesehen", "MOOS - Topic", 5, now}, {"MOOS - Licht (Official Video)", "wer", 2, now.Add(-time.Hour)}, {"Weit", "Fremd - Topic", 9, now}}
	if err := s.Uebernehmen(ctx, "anna", es); err != nil {
		t.Fatal(err)
	}
	st, _ := s.Von("anna")
	if len(st.Bands) != 2 || st.Bands[0].Name != "Fremd" || !st.Bands[1].Mag || st.Bands[1] != (Band{"Moos", "id-Moos", true}) {
		t.Errorf("bands %+v", st.Bands)
	}
	ls, _ := s.Verlauf("anna")
	if l, b := Verlaufen(ls); l != 2 || b != 2 || ls[1].Mal != 7 || !ls[1].Zuletzt.Equal(now) {
		t.Errorf("history %+v", ls)
	}
	if ben, _ := s.Verlauf("ben"); len(ben) != 0 {
		t.Errorf("ben sees %+v", ben)
	}
	alle, ordner, _ := s.sammlung(ctx)
	mag := map[string]float64{}
	got, err := s.mitVerlauf(ctx, "anna", ordner, nil, alle, mag, now)
	if err != nil || len(got) != 1 || got[0].Mal != 7 || mag["moos"] != 0.7 {
		t.Errorf("%+v %v %v", got, mag, err)
	}
	if err := s.VerlaufSetzen("anna", nil); err != nil {
		t.Fatal(err)
	}
	if ls, _ := s.Verlauf("anna"); len(ls) != 0 {
		t.Errorf("still %+v", ls)
	}
	if err := s.Anbieten(ctx, "anna"); err != nil {
		t.Error(err)
	}
}

// Bands of the history that the collection lacks are offered too.
func TestAnbietenVerlauf(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	s, _ := service(t, &now)
	// a badly named file's „Band - Song“ is no band, and one offered before goes
	if err := s.aendern("ben", func(st *Stand) { st.Bands = []Band{{Name: "Wer - Lied (Remix)"}} }); err != nil {
		t.Fatal(err)
	}
	if err := s.VerlaufSetzen("ben", []Eintrag{{"Weit", "Fremd - Topic", 9, now}, {"Nah", "Noch - Eins - Topic", 9, now}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Anbieten(context.Background(), "ben"); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.Von("ben"); len(st.Bands) != 1 || st.Bands[0].Name != "Fremd" || st.Bands[0].Mag {
		t.Errorf("%+v", st.Bands)
	}
}
