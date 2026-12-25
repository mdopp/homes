package player

import (
	"slices"
	"testing"

	"github.com/mdopp/homes/internal/daheim"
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
	if d := steuern("vor", 0); d.Titel != "das nächste" {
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
