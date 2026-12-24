package player

import (
	"errors"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

const adresse = "http://93.184.216.34/folge.mp3"

func boxen(t *testing.T) (*Lautsprecher, *hafake.HA) {
	t.Helper()
	f := hafake.New("ha")
	t.Cleanup(f.Close)
	f.ApplyCalls(true)
	set := func(id, state, name string, kann int, mehr ...string) {
		a := map[string]any{"friendly_name": name, "supported_features": kann}
		for _, m := range mehr {
			a[m] = "tv"
		}
		f.Set("media_player."+id, state, a)
	}
	set("kueche", "idle", "Küche", kannPlay|kannSeek|kannStop)
	set("stur", "idle", "Stur", kannPlay|kannSeek|kannPause, "stur")
	set("bad", "idle", "Bad", kannPlay)
	set("fernseher", "on", "Fernseher", kannPlay|kannSeek, "device_class")
	set("aus", "unavailable", "Aus", kannPlay)
	set("radio", "idle", "Radio", kannPause)
	return &Lautsprecher{HA: &ha.Client{URL: f.URL, Token: "ha"}, Schritt: time.Millisecond}, f
}

func TestWelcheLautsprecher(t *testing.T) {
	l, _ := boxen(t)
	alle, err := l.Alle(t.Context())
	var namen []string
	for _, b := range alle {
		namen = append(namen, b.Name)
	}
	if err != nil || len(namen) != 3 || namen[0] != "Bad" || namen[1] != "Küche" || namen[2] != "Stur" {
		t.Errorf("%v %v", namen, err)
	}
}

// It says whether the speaker went to the position: read back, not assumed.
func TestSpieltAbDerStelle(t *testing.T) {
	l, f := boxen(t)
	ctx := daheim.Erlaubt(t.Context())
	for _, c := range []struct {
		id   string
		ab   float64
		want string
	}{{"kueche", 600, SprungJa}, {"stur", 600, SprungNein}, {"bad", 600, SprungNein}, {"bad", 0, SprungJa}} {
		if got, _, err := l.Spielen(ctx, "media_player."+c.id, adresse, c.ab); err != nil || got != c.want {
			t.Errorf("%s from %v: %q %v, want %s", c.id, c.ab, got, err, c.want)
		}
	}
	sekunden, da, _, err := l.Holen(ctx, "media_player.kueche", adresse)
	if err != nil || !da || sekunden != 600 {
		t.Errorf("back: %v %v %v", sekunden, da, err)
	}
	if c := f.Calls(); c[len(c)-1].Service != "media_stop" {
		t.Errorf("the speaker was not stopped: %+v", c[len(c)-1])
	}
	// it plays something else by now: that stays
	f.Set("media_player.kueche", "playing", map[string]any{"supported_features": kannPlay | kannStop, "media_content_id": "radio", "media_position": 9.0})
	n := len(f.Calls())
	if _, da, _, err := l.Holen(ctx, "media_player.kueche", adresse); da || err != nil || len(f.Calls()) != n {
		t.Errorf("somebody's music was stopped: %v %v", da, err)
	}
}

func TestWasNichtGespieltWird(t *testing.T) {
	l, f := boxen(t)
	ctx := daheim.Erlaubt(t.Context())
	for id, want := range map[string]error{"media_player.aus": ErrKeinLautsprecher, "media_player.fernseher": ErrKeinLautsprecher, "media_player.weg": ErrKeinLautsprecher, "light.x": ErrKeinLautsprecher, "../x": ErrKeinLautsprecher} {
		if _, _, err := l.Spielen(ctx, id, adresse, 0); !errors.Is(err, want) {
			t.Errorf("%s: %v", id, err)
		}
	}
	for _, a := range []string{"http://192.168.178.1/", "http://homeassistant.local/x", "media-source://x"} {
		if _, _, err := l.Spielen(ctx, "media_player.kueche", a, 0); !errors.Is(err, abruf.ErrPrivate) && !errors.Is(err, abruf.ErrNoAddress) {
			t.Errorf("%s: %v", a, err)
		}
	}
	if _, _, err := l.Spielen(t.Context(), "media_player.kueche", adresse, 0); !errors.Is(err, daheim.ErrDraussen) {
		t.Errorf("without being at home: %v", err)
	}
	if n := len(f.Calls()); n != 0 {
		t.Errorf("%d calls", n)
	}
	f.ApplyCalls(false) // it takes the order and stays silent
	if _, _, err := l.Spielen(ctx, "media_player.kueche", adresse, 0); !errors.Is(err, ErrStumm) {
		t.Errorf("silent: %v", err)
	}
}

// HA keeps a position as it was when it changed; it goes on while playing.
func TestPositionLaeuftWeiter(t *testing.T) {
	am := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	s := ha.State{State: "playing", Attributes: map[string]any{"media_position": 100.0, "media_position_updated_at": am.Format(time.RFC3339)}}
	if p, ok := position(s, am.Add(30*time.Second)); !ok || p != 130 {
		t.Errorf("%v %v", p, ok)
	}
	s.State = "paused"
	if p, _ := position(s, am.Add(30*time.Second)); p != 100 {
		t.Errorf("paused %v", p)
	}
}
