package player

import (
	"errors"
	"fmt"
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
	return neueBoxen(f), f
}

func neueBoxen(f *hafake.HA) *Lautsprecher {
	return &Lautsprecher{HA: &ha.Client{URL: f.URL, Token: "ha"}, Schritt: time.Millisecond}
}

func maStand(state string, seit time.Time) ha.State {
	return ha.State{EntityID: "media_player.x", State: state, LastChanged: seit.Format(time.RFC3339Nano)}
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

// A speaker that starts its network anew is back in seconds: it stays in the
// list, and what is to play there waits for it.
func TestKurzWeg(t *testing.T) {
	l, f := boxen(t)
	weg := time.Date(2026, 10, 14, 10, 0, 0, 0, time.UTC) // hafake's last_changed
	l.Now = func() time.Time { return weg.Add(5 * time.Second) }
	alle, err := l.Alle(t.Context())
	if err != nil || len(alle) != 4 || alle[0].Name != "Aus" || !alle[0].Weg || alle[1].Weg {
		t.Errorf("%+v %v", alle, err)
	}
	ctx := daheim.Erlaubt(t.Context())
	if _, _, err := l.Spielen(ctx, "media_player.aus", adresse, 0, Worte{}); err != ErrKeinLautsprecher || len(f.Calls()) != 0 {
		t.Errorf("it did not come back: %v", err)
	}
	l.Schritt = 20 * time.Millisecond
	go func() {
		time.Sleep(30 * time.Millisecond)
		f.Set("media_player.aus", "idle", map[string]any{"friendly_name": "Aus", "supported_features": kannPlay})
	}()
	if _, _, err := l.Spielen(ctx, "media_player.aus", adresse, 0, Worte{}); err != nil {
		t.Errorf("back again, it plays: %v", err)
	}
	f.Set("media_player.aus", "unavailable", map[string]any{"supported_features": kannPlay})
	l.Now = func() time.Time { return weg.Add(nochDa + time.Second) }
	if alle, _ := l.Alle(t.Context()); len(alle) != 3 {
		t.Errorf("really gone: %+v", alle)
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
		if got, _, err := l.Spielen(ctx, "media_player."+c.id, adresse, c.ab, Worte{}); err != nil || got != c.want {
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

// The phone steers what it started there, and only that.
func TestSteuern(t *testing.T) {
	l, f := boxen(t)
	ctx := daheim.Erlaubt(t.Context())
	const k = "media_player.kueche"
	f.Set(k, "idle", map[string]any{"supported_features": kannPlay | kannSeek | kannPause | kannLaut, "volume_level": 0.3})
	if d, _, err := l.Steuern(ctx, k, adresse, "pause", 0); err != nil || d.Da || len(f.Calls()) != 0 {
		t.Errorf("nothing of ours there: %+v %v", d, err)
	}
	if _, _, err := l.Spielen(ctx, k, adresse, 600, Worte{}); err != nil {
		t.Fatal(err)
	}
	mach := func(was string, wert float64) Dort {
		t.Helper()
		d, _, err := l.Steuern(ctx, k, adresse, was, wert)
		if err != nil || !d.Da || !d.Springt || d.Sekunden == nil || d.Laut == nil {
			t.Fatalf("%s: %+v %v", was, d, err)
		}
		return d
	}
	if d := mach("stand", 0); !d.Spielt || *d.Sekunden != 600 || *d.Laut != 0.3 {
		t.Errorf("%+v", d)
	}
	if d := mach("pause", 0); d.Spielt {
		t.Error("plays on")
	}
	if d := mach("weiter", 0); !d.Spielt {
		t.Error("stays paused")
	}
	if d := mach("springen", 90); *d.Sekunden != 90 {
		t.Errorf("at %v", *d.Sekunden)
	}
	if d := mach("laut", 7); *d.Laut != 1 {
		t.Errorf("volume %v", *d.Laut)
	}
	if _, _, err := l.Steuern(ctx, k, adresse, "explodieren", 0); !errors.Is(err, ErrBefehl) {
		t.Errorf("%v", err)
	}
	if _, _, err := l.Steuern(t.Context(), k, adresse, "pause", 0); !errors.Is(err, daheim.ErrDraussen) {
		t.Errorf("from outside: %v", err)
	}
	f.Set(k, "playing", map[string]any{"supported_features": kannPlay | kannPause, "media_content_id": "radio"})
	n := len(f.Calls())
	if d, _, err := l.Steuern(ctx, k, adresse, "pause", 0); err != nil || d.Da || len(f.Calls()) != n {
		t.Errorf("somebody's music was touched: %+v %v", d, err)
	}
}

func TestWasNichtGespieltWird(t *testing.T) {
	l, f := boxen(t)
	ctx := daheim.Erlaubt(t.Context())
	for id, want := range map[string]error{"media_player.aus": ErrKeinLautsprecher, "media_player.fernseher": ErrKeinLautsprecher, "media_player.weg": ErrKeinLautsprecher, "light.x": ErrKeinLautsprecher, "../x": ErrKeinLautsprecher} {
		if _, _, err := l.Spielen(ctx, id, adresse, 0, Worte{}); !errors.Is(err, want) {
			t.Errorf("%s: %v", id, err)
		}
	}
	for _, a := range []string{"http://192.168.178.1/", "http://homeassistant.local/x", "media-source://x"} {
		if _, _, err := l.Spielen(ctx, "media_player.kueche", a, 0, Worte{}); !errors.Is(err, abruf.ErrPrivate) && !errors.Is(err, abruf.ErrNoAddress) {
			t.Errorf("%s: %v", a, err)
		}
	}
	if _, _, err := l.Spielen(t.Context(), "media_player.kueche", adresse, 0, Worte{}); !errors.Is(err, daheim.ErrDraussen) {
		t.Errorf("without being at home: %v", err)
	}
	if n := len(f.Calls()); n != 0 {
		t.Errorf("%d calls", n)
	}
	f.ApplyCalls(false) // it takes the order and stays silent
	if _, _, err := l.Spielen(ctx, "media_player.kueche", adresse, 0, Worte{}); !errors.Is(err, ErrStumm) {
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

// A Google speaker is told what it plays, for the phones' notice; another is not.
func TestGoogleErfaehrtDenTitel(t *testing.T) {
	l, f := boxen(t)
	f.SetRegistries(nil, nil, []map[string]any{{"entity_id": "media_player.kueche", "platform": "cast"}, {"entity_id": "media_player.bad", "platform": "sonos"}})
	for id, want := range map[string]string{
		"kueche": "map[metadata:map[artist:Moos FM images:[map[url:https://example.org/b.jpg]] metadataType:3 title:Folge 1]]",
		"bad":    "<nil>",
	} {
		if _, _, err := l.Spielen(daheim.Erlaubt(t.Context()), "media_player."+id, adresse, 0, Worte{"Folge 1", "Moos FM", "https://example.org/b.jpg"}); err != nil {
			t.Fatal(err)
		}
		c := f.Calls()
		if got := fmt.Sprint(c[len(c)-1].Data["extra"]); got != want {
			t.Errorf("%s: %s", id, got)
		}
	}
	if m := (Worte{Titel: "x", Bild: "http://192.168.178.1/b.jpg"}).fuerCast(); fmt.Sprint(m) != "map[metadata:map[artist: metadataType:3 title:x]]" {
		t.Errorf("a picture without https: %v", m)
	}
}
