package player

import (
	"context"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha/hafake"
)

func steht(f *hafake.HA, id, state, titel string, wo float64) {
	f.Set(id, state, map[string]any{"supported_features": kannPlay | kannSeek | kannPause | kannStop, "media_title": titel, "media_position": wo, "media_content_id": adresse})
}

func bald(t *testing.T, was string, ok func() bool) {
	t.Helper()
	for range 400 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("not soon: %s", was)
}

func dienste(f *hafake.HA) (n []string) {
	for _, c := range f.Calls() {
		n = append(n, c.Service)
	}
	return n
}

// The owner, 2026-12-27: „Warum sind die Schlaftimer und co nicht bei allem
// vorhanden?“ On a speaker the box keeps the time, the phone may be gone.
func TestSchlafuhrAmLautsprecher(t *testing.T) {
	l, f := boxen(t)
	const k = "media_player.kueche"
	steht(f, k, "playing", "Eins", 10)
	ctx, weg := context.WithCancel(daheim.Erlaubt(t.Context()))
	d, _, err := l.Steuern(ctx, k, adresse, "schlaf", 30)
	if err != nil || d.Schlaf == nil || *d.Schlaf < 1790 || *d.Schlaf > 1800 {
		t.Fatalf("half an hour: %+v %v", d, err)
	}
	if d, _, _ := l.Steuern(ctx, k, adresse, "stand", 0); d.Schlaf == nil {
		t.Error("a look does not say that it runs")
	}
	if d, _, _ := l.Steuern(ctx, k, adresse, "schlaf", 0); d.Schlaf != nil {
		t.Errorf("off: %v", *d.Schlaf)
	}
	if n := dienste(f); len(n) != 0 {
		t.Errorf("setting it did something: %v", n)
	}
	if _, _, err := l.Steuern(ctx, k, adresse, "schlaf", 0.001); err != nil {
		t.Fatal(err)
	}
	weg() // the phone's request is over
	bald(t, "stopped", func() bool { n := dienste(f); return len(n) == 1 && n[0] == "media_pause" })
	bald(t, "gone", func() bool { return l.schlaf(t.Context(), k) == nil })
}

// After this song, or at a chapter's end; a song somebody chooses meanwhile plays on.
func TestSchlafuhrAmEnde(t *testing.T) {
	const k = "media_player.kueche"
	for _, c := range []struct {
		was   string
		wo    float64
		titel string
		halt  bool
	}{{"at its end", 199.99, "Eins", true}, {"the next one came by itself", 1, "Zwei", true}, {"another was chosen", 1, "Drei", false}} {
		t.Run(c.was, func(t *testing.T) {
			l, f := boxen(t)
			f.SetRegistries(nil, nil, []map[string]any{{"entity_id": k, "platform": musicAssistant}})
			vorher := 196.0
			if !c.halt {
				vorher = 20
			}
			steht(f, k, "playing", "Eins", vorher)
			d, _, err := l.MusikSteuern(daheim.Erlaubt(t.Context()), k, "schlafbis", 200)
			if err != nil || d.Schlaf == nil || *d.Schlaf != AmEnde {
				t.Fatalf("%+v %v", d, err)
			}
			time.Sleep(30 * time.Millisecond) // it looked at least once
			steht(f, k, "playing", c.titel, c.wo)
			bald(t, "over", func() bool { return l.schlaf(t.Context(), k) == nil })
			if got := len(dienste(f)) == 1; got != c.halt {
				t.Errorf("stopped: %v, want %v", got, c.halt)
			}
		})
	}
}

// A satellite's own player beside Music Assistant's of the same name: once.
func TestSatellitNurEinmal(t *testing.T) {
	l, f := boxen(t)
	kann := map[string]any{"friendly_name": "Stimme", "supported_features": kannPlay}
	f.Set("media_player.stimme", "idle", kann)
	f.Set("media_player.stimme_ansage", "idle", kann)
	f.SetRegistries(nil, []map[string]any{{"id": "a", "name": "Stimme"}, {"id": "b", "name": "Stimme"}},
		[]map[string]any{{"entity_id": "media_player.stimme", "device_id": "a", "platform": musicAssistant}, {"entity_id": "media_player.stimme_ansage", "device_id": "b", "platform": "esphome"}})
	alle, err := l.Alle(t.Context())
	n := 0
	for _, b := range alle {
		if b.Name == "Stimme" {
			n++
		}
	}
	if err != nil || n != 1 {
		t.Errorf("%d times: %+v %v", n, alle, err)
	}
}
