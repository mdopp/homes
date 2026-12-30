package player

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
)

// Music Assistant is told the songs by Jellyfin's ids, then steered; from
// outside nothing plays.
func TestMusikSpieltDieListe(t *testing.T) {
	l, f := boxen(t)
	f.Set("media_player.ma", "idle", map[string]any{"friendly_name": "Küche", "supported_features": kannPlay | kannSeek | kannPause | kannStop | kannLaut, "volume_level": 0.2})
	f.SetRegistries(nil, nil, []map[string]any{{"entity_id": "media_player.ma", "platform": "music_assistant"}, {"entity_id": "media_player.kueche", "platform": "cast"}})
	if _, _, err := l.MusikSpielen(t.Context(), "media_player.ma", []string{"a"}, 0); err == nil {
		t.Error("played from outside")
	}
	ctx := daheim.Erlaubt(t.Context())
	d, _, err := l.MusikSpielen(ctx, "media_player.ma", []string{"a", "b"}, 60)
	if err != nil || !d.Da || !d.Spielt || d.Titel != "jellyfin://track/a" || d.Sekunden == nil || *d.Sekunden < 60 {
		t.Fatalf("%+v %v", d, err)
	}
	calls := f.Calls()
	c := calls[len(calls)-2]
	if ids, _ := c.Data["media_id"].([]any); c.Domain != "music_assistant" || !slices.Equal(ids, []any{"jellyfin://track/a", "jellyfin://track/b"}) || c.Data["enqueue"] != "replace" {
		t.Errorf("called %+v", c)
	}
	steuern := func(was string, wert float64) MusikDort {
		d, _, err := l.MusikSteuern(ctx, "media_player.ma", was, wert)
		if err != nil {
			t.Errorf("%s: %v", was, err)
		}
		return d
	}
	if d := steuern("vor", 0); d.Titel != "Lied b" {
		t.Errorf("next: %+v", d)
	}
	if d := steuern("laut", 3); d.Laut == nil || *d.Laut != 1 {
		t.Errorf("loud: %+v", d)
	}
	if d := steuern("pause", 0); d.Spielt || !d.Da {
		t.Errorf("paused: %+v", d)
	}
	if d := steuern("weiter", 0); !d.Spielt {
		t.Errorf("on: %+v", d)
	}
	if d := steuern("aus", 0); d.Da {
		t.Errorf("off: %+v", d)
	}
	if _, _, err := l.MusikSpielen(ctx, "media_player.kueche", []string{"a"}, 0); err != ErrKeinLautsprecher {
		t.Errorf("a cast player: %v", err)
	}
}

// The owner, 2026-12-27: „Wenn ich abspielen möchte während noch Radio läuft
// passiert nichts“: a station plays under the speaker's Cast id, and the app
// sends the music there too.
func TestMusikNachDemRadio(t *testing.T) {
	l, f := boxen(t)
	l.Sender = func(_ context.Context, a string) bool { return a == adresse }
	kann := map[string]any{"friendly_name": "Küche", "supported_features": kannPlay | kannSeek | kannPause | kannStop | kannLaut, "volume_level": 0.2}
	f.Set("media_player.kueche", "idle", kann)
	f.Set("media_player.ma", "idle", kann)
	f.SetRegistries(nil, []map[string]any{{"id": "c", "identifiers": [][]string{{"cast", "ddd3b687070104cf22c1"}}}, {"id": "m", "identifiers": [][]string{{"music_assistant", "ddd3b687-0701-04cf-22c1"}}}},
		[]map[string]any{{"entity_id": "media_player.kueche", "device_id": "c", "platform": "cast"}, {"entity_id": "media_player.ma", "device_id": "m", "platform": "music_assistant"},
			{"entity_id": "media_player.bad", "platform": "cast"}, {"entity_id": "media_player.stur", "platform": "cast"}})
	ctx := daheim.Erlaubt(t.Context())
	const k = "media_player.kueche"
	if alle, err := l.MusikAlle(ctx); err != nil || len(alle) != 1 || alle[0].ID != k || !alle[0].Google {
		t.Errorf("once, by the id the station has: %+v %v", alle, err)
	}
	if _, _, err := l.Spielen(ctx, k, adresse, 0, Worte{}); err != nil {
		t.Fatal(err)
	}
	d, _, err := l.MusikSpielen(ctx, k, []string{"a"}, 0)
	if err != nil || !d.Spielt || d.Titel != "jellyfin://track/a" {
		t.Fatalf("%+v %v", d, err)
	}
	if d, _, err := l.MusikSteuern(ctx, k, "pause", 0); err != nil || d.Spielt || !d.Da {
		t.Errorf("paused: %+v %v", d, err)
	}
}

// Music Assistant calls its player idle now and then while the speaker plays on
// (field report 2026-12-27): then the speaker's own word counts, where it is
// Music Assistant's stream; anything else that plays there does not.
func TestMusikAmGeraet(t *testing.T) {
	l, f := boxen(t)
	kann := func(mehr map[string]any) map[string]any {
		m := map[string]any{"friendly_name": "Küche", "supported_features": kannPlay | kannSeek | kannPause | kannStop | kannLaut, "volume_level": 0.2}
		maps.Copy(m, mehr)
		return m
	}
	f.SetRegistries(nil, []map[string]any{{"id": "c", "identifiers": [][]string{{"cast", "ddd3b687070104cf22c1"}}}, {"id": "m", "identifiers": [][]string{{"music_assistant", "ddd3b687-0701-04cf-22c1"}}}},
		[]map[string]any{{"entity_id": "media_player.kueche", "device_id": "c", "platform": "cast"}, {"entity_id": "media_player.ma", "device_id": "m", "platform": "music_assistant"}})
	f.Set("media_player.ma", "idle", kann(nil))
	for inhalt, da := range map[string]bool{"http://192.0.2.7:8097/single/x.flac": true, "https://funk.example/strom": false, "": false} {
		f.Set("media_player.kueche", "playing", kann(map[string]any{"media_content_id": inhalt, "media_title": "Lied", "media_position": 53}))
		d, _, err := l.MusikSteuern(daheim.Erlaubt(t.Context()), "media_player.ma", "stand", 0)
		if err != nil || d.Da != da || da && (d.Titel != "Lied" || !d.Spielt) {
			t.Errorf("%q: %+v %v", inhalt, d, err)
		}
	}
}

// A station and an audiobook go to the same speaker through Music Assistant:
// a station never with a place to go to (a seek ends the stream), a book
// always; steered and taken back there too.
func TestSenderUndBuchUeberMusicAssistant(t *testing.T) {
	l, f := boxen(t)
	l.Sender = func(_ context.Context, a string) bool { return a == adresse }
	kann := map[string]any{"friendly_name": "Küche", "supported_features": kannPlay | kannSeek | kannPause | kannStop | kannLaut, "volume_level": 0.2}
	f.Set("media_player.kueche", "idle", kann)
	f.Set("media_player.ma", "idle", kann)
	f.SetRegistries(nil, []map[string]any{{"id": "c", "identifiers": [][]string{{"cast", "ddd3b687070104cf22c1"}}}, {"id": "m", "identifiers": [][]string{{"music_assistant", "ddd3b687-0701-04cf-22c1"}}}},
		[]map[string]any{{"entity_id": "media_player.kueche", "device_id": "c", "platform": "cast"}, {"entity_id": "media_player.ma", "device_id": "m", "platform": "music_assistant"}})
	ctx := daheim.Erlaubt(t.Context())
	const k = "media_player.kueche"
	for i := range 2 { // the second time it plays already
		if sprung, _, err := l.Spielen(ctx, k, adresse, 596, Worte{}); err != nil || sprung != SprungJa {
			t.Fatalf("a station, %d: %q %v", i, sprung, err)
		}
	}
	for _, c := range f.Calls() {
		if c.Domain != "music_assistant" || c.Data["entity_id"] != "media_player.ma" || c.Data["media_type"] != "radio" {
			t.Errorf("a station: %+v", c)
		}
	}
	if d, _, err := l.Steuern(ctx, k, adresse, "laut", 0.5); err != nil || !d.Da || *d.Laut != 0.5 {
		t.Errorf("louder: %+v %v", d, err)
	}
	l.Buch = func(id string) (buecher.Buch, error) {
		if id != "b1" {
			return buecher.Buch{}, buecher.ErrKeinBuch
		}
		return buecher.Buch{Ordner: "H. M./Der Wal", Dateien: []buecher.Datei{{Name: "01 - Auf See.mp3"}}}, nil
	}
	const buch = "buch:b1"
	if _, _, err := l.Spielen(ctx, k, "buch:weg", 0, Worte{}); !errors.Is(err, buecher.ErrKeinBuch) {
		t.Errorf("a book there is not: %v", err)
	}
	if sprung, _, err := l.Spielen(ctx, k, buch, 700, Worte{}); err != nil || sprung != SprungJa {
		t.Fatalf("a book: %q %v", sprung, err)
	}
	c := f.Calls()
	if ids, _ := c[len(c)-2].Data["media_id"].([]any); !slices.Equal(ids, []any{"filesystem_local://audiobook/H. M./Der Wal/01 - Auf See.mp3"}) || c[len(c)-1].Data["seek_position"] != 700.0 {
		t.Errorf("a book: %+v", c[len(c)-2:])
	}
	if wo, da, _, err := l.Holen(ctx, k, buch); err != nil || !da || wo != 700 {
		t.Errorf("taken back: %v %v %v", wo, da, err)
	}
	f.MANimmtNicht("filesystem_local://audiobook/") // „a later chapter“: the volume's own number is above 1
	if sprung, _, err := l.Spielen(ctx, k, buch, 60, Worte{}); err != nil || sprung != SprungJa {
		t.Fatalf("a refused book: %q %v", sprung, err)
	}
	c = f.Calls()
	if x := c[len(c)-2].Data; x["media_type"] != "track" || !slices.Equal(x["media_id"].([]any), []any{"filesystem_local://track/H. M./Der Wal/01 - Auf See.mp3"}) {
		t.Errorf("as one piece: %+v", x)
	}
	f.MANimmtNicht("")
	f.SetRegistries(nil, nil, []map[string]any{{"entity_id": k, "platform": "cast"}})
	l.HA = &ha.Client{URL: f.URL, Token: "ha"}
	if _, _, err := l.Spielen(ctx, k, buch, 0, Worte{}); err != ErrKeinBuch {
		t.Errorf("no Music Assistant: %v", err)
	}
	if sprung, _, err := l.Spielen(ctx, k, adresse, 596, Worte{}); err != nil || sprung != SprungJa || f.Calls()[len(f.Calls())-1].Service != "play_media" {
		t.Errorf("a station without it: %q %v", sprung, err)
	}
}

// Several taps while a speaker is slow (field report 2026-12-27: four orders
// waited 12 to 20 s each): the newest is waited for, the one before ends at
// once. And a speaker that plays the new song counts, whatever Music
// Assistant calls it meanwhile.
func TestDerNeuesteBefehlGilt(t *testing.T) {
	l, f := boxen(t)
	l.Schritt = 100 * time.Millisecond
	kann := func(mehr map[string]any) map[string]any {
		m := map[string]any{"supported_features": kannPlay | kannStop}
		maps.Copy(m, mehr)
		return m
	}
	f.SetRegistries(nil, []map[string]any{{"id": "c", "identifiers": [][]string{{"cast", "ddd3b687070104cf22c1"}}}, {"id": "m", "identifiers": [][]string{{"music_assistant", "ddd3b687-0701-04cf-22c1"}}}},
		[]map[string]any{{"entity_id": "media_player.kueche", "device_id": "c", "platform": "cast"}, {"entity_id": "media_player.stur", "device_id": "m", "platform": "music_assistant"}})
	f.Set("media_player.stur", "idle", kann(nil))
	f.Set("media_player.kueche", "idle", kann(nil))
	f.ApplyCalls(false) // the order is taken, Music Assistant says nothing
	ctx := daheim.Erlaubt(t.Context())
	erster := make(chan error, 1)
	am := time.Now()
	go func() {
		_, _, err := l.MusikSpielen(ctx, "media_player.stur", []string{"a"}, 0)
		erster <- err
	}()
	time.Sleep(300 * time.Millisecond)
	zweiter := make(chan MusikDort, 1)
	go func() {
		d, _, _ := l.MusikSpielen(ctx, "media_player.stur", []string{"b"}, 0)
		zweiter <- d
	}()
	if err := <-erster; err != ErrStumm || time.Since(am) > 1500*time.Millisecond {
		t.Errorf("the first: %v after %v", err, time.Since(am))
	}
	f.Set("media_player.kueche", "playing", kann(map[string]any{"media_content_id": "http://192.0.2.7:8097/single/x.flac", "media_title": "Neu"}))
	if d := <-zweiter; !d.Spielt || d.Titel != "Neu" {
		t.Errorf("the speaker plays it: %+v", d)
	}
	if len(l.wartet) != 0 {
		t.Errorf("still waited for: %v", l.wartet)
	}
}
