package pages

import (
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/mdopp/homes/internal/ha/hafake"
)

// HA's media player features: PAUSE, VOLUME_SET, VOLUME_STEP, PLAY
const fullPlayer = 1.0 + 4 + 1024 + 16384

// a house with players: two playing, one paused, one off, one ready, one
// HA cannot reach, one hidden, one group
func players(t *testing.T, fake *hafake.HA) {
	t.Helper()
	fake.SetRegistries(
		[]map[string]any{{"area_id": "wohnzimmer", "name": "Wohnzimmer"}, {"area_id": "kueche", "name": "Küche"}, {"area_id": "kinder", "name": "Kinderzimmer"}},
		[]map[string]any{{"id": "dev-tv", "area_id": "wohnzimmer"}},
		[]map[string]any{
			{"entity_id": "media_player.wz", "area_id": "wohnzimmer"},
			{"entity_id": "media_player.tv", "device_id": "dev-tv"},
			{"entity_id": "media_player.kueche", "area_id": "kueche"},
			{"entity_id": "media_player.kinder", "area_id": "kinder"},
			{"entity_id": "media_player.alt", "area_id": "kueche", "hidden_by": "user"},
		})
	fake.Set("media_player.wz", "playing", map[string]any{"friendly_name": "Sonos", "media_title": "Abbey Road", "media_artist": "The Beatles",
		"volume_level": 0.35, "supported_features": fullPlayer})
	fake.Set("media_player.tv", "playing", map[string]any{"friendly_name": "Fernseher", "app_name": "Netflix", "supported_features": 1.0})
	fake.Set("media_player.kueche", "paused", map[string]any{"friendly_name": "Küchenradio", "media_title": "Deutschlandfunk",
		"volume_level": 0.2, "supported_features": fullPlayer})
	fake.Set("media_player.kinder", "off", map[string]any{"friendly_name": "Kinderzimmer", "supported_features": fullPlayer})
	fake.Set("media_player.bad", "idle", map[string]any{"friendly_name": "Badradio", "supported_features": fullPlayer})
	fake.Set("media_player.garage", "unavailable", map[string]any{"friendly_name": "Garagenlautsprecher"})
	fake.Set("media_player.alt", "playing", map[string]any{"friendly_name": "Altes Radio", "media_title": "Versteckt", "supported_features": fullPlayer})
	fake.Set("media_player.alle", "playing", map[string]any{"friendly_name": "Überall", "entity_id": []any{"media_player.wz", "media_player.kueche"},
		"supported_features": fullPlayer})
	fake.Set("light.flur", "on", map[string]any{"friendly_name": "Flurlicht"})
}

// The buttons switch through the one path: a player's page has them, they land back on it, and HA hears each.
func TestMedienSwitchesThroughSchalten(t *testing.T) {
	fake, hc := house(t)
	players(t, fake)
	h := Schalten(StartConfig{HA: hc, Module: modulListe(t, "geraete")})
	for _, tun := range []string{"media_player.media_pause", "media_player.media_play", "media_player.volume_down", "media_player.volume_up"} {
		rec := post(t, h, "/schalten", url.Values{"geraet": {"media_player.wz"}, "tun": {tun}, "zurueck": {"/raeume/media_player.wz"}}, "anna", nil)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/raeume/media_player.wz" {
			t.Errorf("%s → %d %q, want 303 the page", tun, rec.Code, rec.Header().Get("Location"))
		}
	}
	want := []string{"media_player.media_pause media_player.wz", "media_player.media_play media_player.wz",
		"media_player.volume_down media_player.wz", "media_player.volume_up media_player.wz"}
	if got := calls(fake); !reflect.DeepEqual(got, want) {
		t.Fatalf("HA got %v, want %v", got, want)
	}
	// still no URL on the speakers, no set volume, no mute, no turning off
	for _, tun := range []string{"media_player.play_media", "media_player.volume_set", "media_player.volume_mute", "media_player.turn_off",
		"media_player.media_stop", "media_player.media_next_track", "media_player.select_source"} {
		if rec := post(t, h, "/schalten", url.Values{"geraet": {"media_player.wz"}, "tun": {tun}, "zurueck": {"/raeume/media_player.wz"}}, "anna", nil); rec.Code != http.StatusBadRequest {
			t.Errorf("%s → %d, want 400", tun, rec.Code)
		}
	}
	if len(fake.Calls()) != len(want) {
		t.Fatalf("HA got %v", calls(fake))
	}
	// HA failing a switch from its page: the plain line, the way back
	fake.FailCalls(502)
	rec := post(t, h, "/schalten", url.Values{"geraet": {"media_player.wz"}, "tun": {"media_player.volume_up"}, "zurueck": {"/raeume/media_player.wz"}}, "anna", nil)
	mustContain(t, rec.Body.String(), saysSwitchFailed, "<p><a href=/raeume/media_player.wz>Zurück</a></p>", "<nav class=zurueck")
	mustNotLeak(t, rec.Body.String())
	// the player refusing it (HA 500, "The command to the player failed", haus#83): said as such
	fake.FailCalls(500)
	rec = post(t, h, "/schalten", url.Values{"geraet": {"media_player.wz"}, "tun": {"media_player.media_pause"}, "zurueck": {"/raeume/media_player.wz"}}, "anna", nil)
	mustContain(t, rec.Body.String(), saysPlayerNo, "<p><a href=/raeume/media_player.wz>Zurück</a></p>")
	mustNotContain(t, rec.Body.String(), saysSwitchFailed)
	mustNotLeak(t, rec.Body.String())
}

// A player's own page has the same buttons, landing back on its page.
func TestDingPlayerHasMedienButtons(t *testing.T) {
	fake, hc := house(t)
	players(t, fake)
	_, body, _ := familyPage(t, Ding, StartConfig{HA: hc}, "GET", "/raeume/media_player.kueche", "family")
	mustContain(t, body, `name=tun value="media_player.media_play"`, `name=tun value="media_player.volume_up"`,
		`name=zurueck value="/raeume/media_player.kueche"`, ">Weiter</button>", ">Lauter</button>")
	_, body, _ = familyPage(t, Ding, StartConfig{HA: hc}, "GET", "/raeume/media_player.kinder", "family")
	mustNotContain(t, body, "action=/schalten")
}
