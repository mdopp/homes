package pages

import (
	"strings"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
)

// saysNoPlayers is what Was wird genutzt says when the players do not answer.
const saysNoPlayers = "Lautsprecher und Fernseher antworten gerade nicht."

// HA's media player features (MediaPlayerEntityFeature) a button needs.
const (
	playFeature       = 16384
	volumeSetFeature  = 4
	volumeStepFeature = 1024
)

// The players' words and buttons, on Start's and Räume's „Läuft gerade“
// (the page Medien went with homes#362: nothing led to it).

// twinPlayers is the media players to leave out, so a thing is one tile
// (haus#83): of twins (one Chromecast through Cast and through Music
// Assistant, ha.Registry.Twins) all but the one to steer — the one that
// plays, then the paused one, then the device's own integration over
// Music Assistant's mirror, which can only steer what Music Assistant
// plays itself. A Jellyfin session is someone's app, not a thing in the
// house: always left out.
func twinPlayers(states []ha.State, reg ha.Registry) map[string]bool {
	rank := func(s ha.State) int {
		r := 0
		switch s.State {
		case "playing":
			r = 4
		case "paused":
			r = 2
		}
		if reg.Platforms[s.EntityID] != "music_assistant" {
			r++
		}
		return r
	}
	out := map[string]bool{}
	best := map[string]ha.State{}
	for _, s := range states {
		if !strings.HasPrefix(s.EntityID, "media_player.") {
			continue
		}
		if reg.Platforms[s.EntityID] == "jellyfin" {
			out[s.EntityID] = true
			continue
		}
		k := reg.Twins[s.EntityID]
		if k == "" {
			continue
		}
		b, ok := best[k]
		switch {
		case !ok:
			best[k] = s
		case rank(s) > rank(b):
			out[b.EntityID] = true
			best[k] = s
		default:
			out[s.EntityID] = true
		}
	}
	return out
}

// playerButtons are what a playing or paused player can take, by its
// features: Pause or Weiter, then Leiser and Lauter; each lands on back.
// None for a player that is neither playing nor paused. Also is never nil
// when there is a button, so even a lone Pause sits on its own line, like
// the others' buttons.
func playerButtons(s ha.State, back string) (*cards.Action, []*cards.Action) {
	f, _ := number(s.Attributes["supported_features"])
	has := func(bit int64) bool { return int64(f)&bit != 0 }
	button := func(label, service string) *cards.Action {
		return &cards.Action{Label: label, Entity: s.EntityID, Do: "media_player." + service, Back: back}
	}
	var all []*cards.Action
	switch {
	case s.State == "playing" && has(pauseFeature):
		all = append(all, button("Pause", "media_pause"))
	case s.State == "paused" && has(playFeature):
		all = append(all, button("Weiter", "media_play"))
	}
	if (s.State == "playing" || s.State == "paused") && (has(volumeSetFeature) || has(volumeStepFeature)) {
		all = append(all, button("Leiser", "volume_down"), button("Lauter", "volume_up"))
	}
	if len(all) == 0 {
		return nil, nil
	}
	return all[0], append([]*cards.Action{}, all[1:]...)
}
