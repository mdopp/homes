package schalter

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

func house(t *testing.T) (*hafake.HA, *ha.Client) {
	t.Helper()
	fake := hafake.New("ha-token")
	t.Cleanup(fake.Close)
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küche"})
	fake.Set("cover.rollo", "closed", map[string]any{"device_class": "shutter"})
	fake.Set("cover.garage", "open", map[string]any{"device_class": "garage"})
	fake.Set("lock.haustuer", "locked", nil)
	fake.Set("media_player.wohnzimmer", "playing", map[string]any{"supported_features": 1})
	fake.Set("vacuum.robert", "docked", nil)
	fake.Set("automation.gute_nacht", "on", nil)
	return fake, &ha.Client{URL: fake.URL, Token: "ha-token"}
}

// haus#35: one rule for what Homes switches, for the widgets' /napi/ha/call
// and the family's pages alike. A media player pauses and goes on, and
// steps its volume (Start's Pause, Medien's buttons, haus#12); playing a
// URL on the speakers, setting a volume, muting, stopping, turning off
// stay off the list.
func TestOneRuleForWhatHomesSwitches(t *testing.T) {
	fake, hc := house(t)
	for _, c := range []struct {
		entity, service string
		data            map[string]any
		confirmed       bool
		code            int
		reason          string
	}{
		{"light.kueche", "light.turn_off", nil, false, 0, ""},
		{"cover.rollo", "cover.open_cover", nil, false, 0, ""},
		// a robot vacuum's four buttons (owner 2026-12-15); its commands, spots and rooms stay out
		{"vacuum.robert", "vacuum.start", nil, false, 0, ""},
		{"vacuum.robert", "vacuum.pause", nil, false, 0, ""},
		{"vacuum.robert", "vacuum.return_to_base", nil, false, 0, ""},
		{"vacuum.robert", "vacuum.locate", nil, false, 0, ""},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "x"}, true, 400, "unsupported_service"},
		// its joystick and its rooms (owner 2026-12-15): move with one of five acts, clean_area with areas; nothing else
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "move", "params": map[string]any{"act": "forward"}}, false, 0, ""},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "move", "params": map[string]any{"act": "stop"}}, false, 0, ""},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "move", "params": map[string]any{"act": "jump"}}, false, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "spot_area", "params": map[string]any{"rooms": "1"}}, false, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "move", "params": map[string]any{"act": "forward", "speed": 9}}, false, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", nil, false, 400, "unsupported_service"},
		// a care part changed (owner 2026-12-16): resetLifeSpan with one of the four types, nothing else
		{"vacuum.robert", "vacuum.send_command", Gewechselt("heap"), false, 0, ""},
		{"vacuum.robert", "vacuum.send_command", Gewechselt("brush"), false, 0, ""},
		{"vacuum.robert", "vacuum.send_command", Gewechselt("sideBrush"), false, 0, ""},
		{"vacuum.robert", "vacuum.send_command", Gewechselt("unitCare"), false, 0, ""},
		{"vacuum.robert", "vacuum.send_command", Gewechselt("dustBag"), true, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", Gewechselt("Heap"), true, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", Gewechselt(""), true, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "resetLifeSpan", "params": map[string]any{"type": []any{"heap", "brush"}}}, true, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "resetLifeSpan", "params": map[string]any{"type": "heap", "x": 1}}, true, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "resetLifeSpan", "params": map[string]any{"act": "forward"}}, true, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "move", "params": map[string]any{"type": "heap"}}, true, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "resetLifeSpan"}, true, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "resetLifeSpan", "params": map[string]any{"type": "heap"}, "x": 1}, true, 400, "unsupported_service"},
		// deleting a map is the Hauskarte's alone (KarteLoeschen), never through Do, confirmed or not
		{"vacuum.robert", "vacuum.send_command", map[string]any{"command": "setCachedMapInfo", "params": map[string]any{"act": "del", "mid": "422199614"}}, true, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.clean_area", map[string]any{"cleaning_area_id": []any{"kueche", "1_og"}}, false, 0, ""},
		{"vacuum.robert", "vacuum.clean_area", map[string]any{"cleaning_area_id": []any{}}, false, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.clean_area", map[string]any{"cleaning_area_id": []any{"Küche!"}}, false, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.start", map[string]any{"x": 1}, false, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.clean_spot", nil, true, 400, "unsupported_service"},
		// a device's settings (owner 2026-12-16): its suction power, a select's option, a number's value, each its one value
		{"vacuum.robert", "vacuum.set_fan_speed", map[string]any{"fan_speed": "max"}, false, 0, ""},
		{"vacuum.robert", "vacuum.set_fan_speed", nil, false, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.set_fan_speed", map[string]any{"fan_speed": 3.0}, false, 400, "unsupported_service"},
		{"vacuum.robert", "vacuum.set_fan_speed", map[string]any{"fan_speed": "max", "x": 1}, false, 400, "unsupported_service"},
		{"select.robert_wasser", "select.select_option", map[string]any{"option": "high"}, false, 0, ""},
		{"select.robert_wasser", "select.select_option", map[string]any{"option": ""}, false, 400, "unsupported_service"},
		{"select.robert_wasser", "select.select_next", nil, false, 400, "unsupported_service"},
		{"number.robert_anzahl", "number.set_value", map[string]any{"value": 2.0}, false, 0, ""},
		{"number.robert_anzahl", "number.set_value", map[string]any{"value": "2"}, false, 400, "unsupported_service"},
		{"number.robert_anzahl", "number.increment", nil, false, 400, "unsupported_service"},
		{"switch.robert_teppich", "switch.turn_on", nil, false, 0, ""},
		// an automation on or off, like a lamp; running, reloading or toggling one stays out
		{"automation.gute_nacht", "automation.turn_off", nil, false, 0, ""},
		{"automation.gute_nacht", "automation.turn_on", nil, false, 0, ""},
		{"automation.gute_nacht", "automation.trigger", nil, true, 400, "unsupported_service"},
		{"automation.gute_nacht", "automation.reload", nil, true, 400, "unsupported_service"},
		{"automation.gute_nacht", "automation.toggle", nil, true, 400, "unsupported_service"},
		{"script.alles_aus", "script.turn_on", nil, true, 400, "unsupported_domain"},
		{"media_player.wohnzimmer", "media_player.media_play", nil, false, 0, ""},  // Medien's Weiter (haus#12)
		{"media_player.wohnzimmer", "media_player.volume_up", nil, false, 0, ""},   // Medien's Lauter
		{"media_player.wohnzimmer", "media_player.volume_down", nil, false, 0, ""}, // Medien's Leiser
		{"media_player.wohnzimmer", "media_player.media_pause", nil, false, 0, ""},
		{"media_player.wohnzimmer", "media_player.volume_mute", map[string]any{"is_volume_muted": true}, true, 400, "unsupported_service"},
		{"media_player.wohnzimmer", "media_player.media_stop", nil, true, 400, "unsupported_service"},
		{"media_player.wohnzimmer", "media_player.select_source", map[string]any{"source": "x"}, true, 400, "unsupported_service"},
		{"media_player.wohnzimmer", "media_player.play_media", map[string]any{"media_content_id": "http://x"}, false, 400, "unsupported_service"},
		{"media_player.wohnzimmer", "media_player.turn_off", nil, false, 400, "unsupported_service"},
		{"media_player.wohnzimmer", "media_player.volume_set", map[string]any{"volume_level": 1}, true, 400, "unsupported_service"},
		{"cover.garage", "cover.open_cover", nil, false, 403, "sensitive_action"},
		{"lock.haustuer", "lock.unlock", nil, false, 403, "sensitive_action"},
		{"lock.haustuer", "lock.lock", nil, false, 403, "sensitive_action"},
		{"button.tuer", "button.press", nil, true, 400, "unsupported_domain"},
		{"person.anna", "person.reload", nil, true, 400, "unsupported_domain"},
		{"light.kueche", "switch.turn_off", nil, false, 400, "service domain does not match entity"},
		{"light.Kueche", "light.turn_off", nil, false, 400, "invalid entity_id"},
		{"light.kueche", "light", nil, false, 400, "invalid service"},
		{"light.kueche", "light.turn_on", map[string]any{"area_id": "eg"}, false, 400, "data may not name a target"},
	} {
		before := len(fake.Calls())
		_, err := Do(context.Background(), hc, c.entity, c.service, c.data, c.confirmed)
		var r *Refusal
		switch {
		case c.code == 0 && err != nil:
			t.Errorf("%s %s: %v, want it done", c.service, c.entity, err)
		case c.code == 0 && len(fake.Calls()) != before+1:
			t.Errorf("%s %s: HA got no call", c.service, c.entity)
		case c.code != 0 && (!errors.As(err, &r) || r.Code != c.code || r.Reason != c.reason):
			t.Errorf("%s %s: %v, want %d %s", c.service, c.entity, err, c.code, c.reason)
		case c.code != 0 && len(fake.Calls()) != before:
			t.Errorf("%s %s: refused, yet HA got a call", c.service, c.entity)
		}
	}
	got := fake.Calls()
	if c := got[len(got)-1]; c.Domain != "media_player" || c.Service != "media_pause" || c.Data["entity_id"] != "media_player.wohnzimmer" {
		t.Fatalf("HA got %+v", c)
	}
}

// HA's own trouble is HA's error, not a refusal: the caller tells "not
// allowed" from "did not answer".
func TestHATroubleIsNotARefusal(t *testing.T) {
	fake, hc := house(t)
	fake.FailCalls(500)
	_, err := Do(context.Background(), hc, "light.kueche", "light.turn_off", nil, false)
	var r *Refusal
	var he *ha.Error
	if err == nil || errors.As(err, &r) || !errors.As(err, &he) {
		t.Fatalf("%v, want HA's error", err)
	}
}

// haus#12: a media player does exactly four things — pause, go on, a
// volume step down and up. Every other service HA has for a player is
// refused and HA hears nothing; a new one is refused until it is named.
func TestAPlayerDoesExactlyFourThings(t *testing.T) {
	fake, hc := house(t)
	allowed := set("media_pause", "media_play", "volume_down", "volume_up")
	for _, s := range []string{"turn_on", "turn_off", "toggle", "volume_up", "volume_down", "volume_set", "volume_mute",
		"media_play_pause", "media_play", "media_pause", "media_stop", "media_next_track", "media_previous_track", "media_seek",
		"play_media", "select_source", "select_sound_mode", "clear_playlist", "shuffle_set", "repeat_set", "join", "unjoin",
		"browse_media", "search_media", "reload", "some_future_service"} {
		before := len(fake.Calls())
		_, err := Do(context.Background(), hc, "media_player.wohnzimmer", "media_player."+s, nil, true)
		var r *Refusal
		switch {
		case allowed[s] && (err != nil || len(fake.Calls()) != before+1):
			t.Errorf("%s: %v, want it done", s, err)
		case !allowed[s] && (!errors.As(err, &r) || r.Reason != "unsupported_service" || len(fake.Calls()) != before):
			t.Errorf("%s: %v, want it refused and HA hearing nothing", s, err)
		}
	}
	// the player's services on anything but a player are not a player's
	for _, e := range []string{"light.kueche", "switch.kaffee", "cover.rollo"} {
		if _, err := Do(context.Background(), hc, e, "media_player.volume_up", nil, true); err == nil {
			t.Errorf("volume_up on %s was done", e)
		}
	}
}

// Deleting a robot's map (owner 2026-12-16): send_command setCachedMapInfo
// with act del and the map's id, exactly; no other entity, no id that is
// not one, and HA hears nothing then; HA's refusal comes back.
func TestKarteLoeschen(t *testing.T) {
	fake, hc := house(t)
	if err := KarteLoeschen(context.Background(), hc, "vacuum.robert", "422199614"); err != nil {
		t.Fatal(err)
	}
	calls := fake.Calls()
	if len(calls) != 1 || calls[0].Domain != "vacuum" || calls[0].Service != "send_command" {
		t.Fatalf("calls %+v", calls)
	}
	want := `map[command:setCachedMapInfo entity_id:vacuum.robert params:map[act:del mid:422199614]]`
	if got := fmt.Sprint(calls[0].Data); got != want {
		t.Errorf("data %s, want %s", got, want)
	}
	for _, c := range [][2]string{{"light.kueche", "1"}, {"vacuum.robert", ""}, {"vacuum.robert", "Erdgeschoss"}, {"vacuum.robert", "1,2"}, {"vacuum.Robert", "1"}} {
		var no *Refusal
		if err := KarteLoeschen(context.Background(), hc, c[0], c[1]); !errors.As(err, &no) || no.Code != 400 {
			t.Errorf("%v: %v", c, err)
		}
	}
	if n := len(fake.Calls()); n != 1 {
		t.Errorf("a refused delete reached HA: %d calls", n)
	}
	fake.FailCalls(500)
	var refused *ha.Error
	if err := KarteLoeschen(context.Background(), hc, "vacuum.robert", "422199614"); !errors.As(err, &refused) {
		t.Errorf("HA's refusal: %v", err)
	}
}
