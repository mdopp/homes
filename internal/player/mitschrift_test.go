package player

import (
	"testing"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// Wer am Abend auf dem Lautsprecher hört, macht am Morgen anderswo dort weiter:
// der Lautsprecher beginnt an der Stelle der Person, sagt laufend, wie weit er
// ist, und was andere dort spielen, ist nicht ihre Stelle.
func TestDieStelleGehtMitDemMenschen(t *testing.T) {
	l, f := boxen(t)
	s, _, _ := dienst(t)
	s.Now = time.Now
	m := &Mitschrift{Boxen: l, Stellen: s, Takt: 5 * time.Millisecond}
	st := Stelle{Feed: "https://f.example/rss", Folge: "g1", Titel: "Eins", Dauer: 1800}
	vorher := st
	vorher.Sekunden, vorher.Am = 600, time.Now().Add(-time.Hour).UnixMilli()
	if _, err := s.Merken("ohne:Emil", vorher); err != nil {
		t.Fatal(err)
	}
	const box = "media_player.kueche"
	spielt := func(was string, sekunden float64) {
		f.Set(box, "playing", map[string]any{"friendly_name": "Küche", "supported_features": kannPlay | kannSeek | kannStop,
			"media_content_id": was, "media_position": sekunden, "media_duration": 1800.0})
	}
	stelle := func(person string) Stelle {
		fs, _ := s.Folgen(person)
		if len(fs) == 0 {
			return Stelle{}
		}
		return fs[0]
	}
	bis := func(was string, ok func() bool) {
		t.Helper()
		for range 600 {
			if ok() {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("never: %s: %+v", was, stelle("ohne:Emil"))
	}
	if ab := m.Ab("ohne:Emil", st); ab != 600 {
		t.Errorf("goes on at %v", ab)
	}
	if ab := m.Ab("anna", st); ab != 0 {
		t.Errorf("anna never heard it: %v", ab)
	}
	if e := m.Zuletzt("ohne:Emil", st.Feed); e != "g1" {
		t.Errorf("in the middle of %q", e)
	}
	if err := m.Spielen(daheim.Erlaubt(t.Context()), box, adresse, Worte{}, "ohne:Emil", st); err != nil {
		t.Fatal(err)
	}
	if !hatGesprungen(f, 600) {
		t.Errorf("it did not begin at 600: %v", f.Calls())
	}
	spielt(adresse, 900)
	bis("900 kept", func() bool { return stelle("ohne:Emil").Sekunden == 900 })
	spielt("http://93.184.216.34/anderes.mp3", 5)
	time.Sleep(60 * time.Millisecond)
	if x := stelle("ohne:Emil"); x.Sekunden != 900 || x.Fertig {
		t.Errorf("somebody else's is kept as theirs: %+v", x)
	}
	if x := stelle("anna"); x.Sekunden != 0 {
		t.Errorf("anna's: %+v", x)
	}

	// heard to its end, it begins anew
	spielt(adresse, 1790)
	m.Folgen(t.Context(), box, adresse, "ohne:Emil", st)
	bis("1790 kept", func() bool { return stelle("ohne:Emil").Sekunden == 1790 })
	f.Set(box, "idle", map[string]any{"friendly_name": "Küche", "supported_features": kannPlay | kannSeek | kannStop})
	bis("done", func() bool { return stelle("ohne:Emil").Fertig })
	if m.Ab("ohne:Emil", st) != 0 || m.Zuletzt("ohne:Emil", st.Feed) != "" {
		t.Error("what was heard to its end begins at its end")
	}
}

func hatGesprungen(f *hafake.HA, ab float64) bool {
	for _, c := range f.Calls() {
		if c.Service == "media_seek" && c.Data["seek_position"] == ab {
			return true
		}
	}
	return false
}
