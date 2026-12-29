package pages

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
)

// A voice device in a display's room (owner 2026-12-29: „einen speaker / mic
// wie den HA voice mit dem gerät koppeln … so das wir gleichzeitig voice,
// speaker und display haben. das macht dann auch timer und so einfacher“).
// The room pairs them, nothing else is kept: while a voice device stands
// there, the room's timers are the ones it keeps in Home Assistant
// (timer_list), whoever set them, and it is the one that rings.
const stimmeListe = "timer_list"

// azStimme is a voice device an admin may put beside a display.
type azStimme struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Raum string `json:"raum,omitempty"`
}

// stimmen are the house's voice devices that keep timers, by name.
func stimmen(states []ha.State, reg ha.Registry) []azStimme {
	out := []azStimme{}
	for _, s := range states {
		if strings.HasPrefix(s.EntityID, stimmeListe+".") {
			out = append(out, azStimme{s.EntityID, stimmeName(s.EntityID, reg), reg.Rooms[s.EntityID]})
		}
	}
	slices.SortFunc(out, func(a, b azStimme) int { return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.ID, b.ID)) })
	return out
}

// stimmeGeraete are the devices that are this one thing: Music Assistant lists
// its speaker as a second one, under the same device name.
func stimmeGeraete(id string, reg ha.Registry) (out []string) {
	for e, d := range reg.Devices {
		gleich := d == reg.Devices[id] || reg.DeviceNames[id] != "" && reg.DeviceNames[e] == reg.DeviceNames[id]
		if gleich && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	slices.Sort(out)
	return out
}

// stimmeName is what the family calls it: the name a person gave its speaker,
// never the maker's.
func stimmeName(id string, reg ha.Registry) string {
	geraete, name := stimmeGeraete(id, reg), ""
	for e, n := range reg.Names {
		if strings.HasPrefix(e, "media_player.") && slices.Contains(geraete, reg.Devices[e]) && (name == "" || n < name) {
			name = n
		}
	}
	return cmp.Or(name, "Sprachgerät")
}

// stimmeIn is the voice device in raum that answers, "" without one.
func stimmeIn(states []ha.State, reg ha.Registry, raum string) string {
	for _, s := range stimmen(states, reg) {
		da := slices.ContainsFunc(states, func(x ha.State) bool { return x.EntityID == s.ID && x.State != "unavailable" })
		if raum != "" && s.Raum == raum && da {
			return s.ID
		}
	}
	return ""
}

// timerName is a timer's name as it was said; a lone article is none: Home
// Assistant takes „Stelle den Timer auf …“ for one called „den“ (owner 2026-12-29).
func timerName(gesagt string) string {
	switch strings.ToLower(strings.TrimSpace(gesagt)) {
	case "der", "die", "das", "den", "dem", "ein", "eine", "einen", "nen", "mein", "meinen", "mir", "uns", "noch", "bitte":
		return ""
	}
	return gesagt
}

// stimmeTimer are the timers it keeps; one that rang stays to be seen as long as a display's own.
func stimmeTimer(ctx context.Context, c *ha.Client, id string, now time.Time) ([]azTimer, error) {
	var a map[string]struct {
		Timers []struct {
			ID     string    `json:"timer_id"`
			Name   string    `json:"name"`
			Status string    `json:"status"`
			Rest   float64   `json:"remaining"`
			Ende   time.Time `json:"ended_at"`
		} `json:"timers"`
	}
	if err := c.Frage(ctx, stimmeListe, "get_timers", map[string]any{"entity_id": id}, &a); err != nil {
		return nil, err
	}
	var out []azTimer
	for _, t := range a[id].Timers {
		z := azTimer{ID: t.ID, Name: timerName(t.Name), Rest: int64(t.Rest * 1000), Steht: t.Status == "paused", Stimme: true}
		if t.Status == "finished" {
			z.Rest = min(-1, t.Ende.Sub(now).Milliseconds())
		}
		if t.Status != "cancelled" && z.Rest > -anzeige.Klingelt.Milliseconds() {
			out = append(out, z)
		}
	}
	return out, nil
}

// timerTat does what a finger wants of the room's timers: at the voice device
// there, unless the timer is one of the display's own.
func timerTat(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, f azFrage, um time.Duration) error {
	eigener := slices.ContainsFunc(cfg.Anzeigen.Timer(a.Raum), func(t anzeige.Timer) bool { return t.ID == f.ID })
	stimme := ""
	if cfg.HA != nil && !eigener {
		states, err := cfg.HA.States(ctx)
		if err != nil {
			return err
		}
		reg, _ := cfg.HA.CachedRegistry(ctx)
		stimme = stimmeIn(states, reg, a.Raum)
	}
	switch {
	case stimme == "" && f.Tun == "timer":
		return cfg.Anzeigen.Starten(a.Raum, f.Name, um)
	case stimme == "":
		return cfg.Anzeigen.Stellt(a.Raum, f.ID, f.Tun, um)
	case (f.Tun == "timer" || f.Tun == "mehr") && um < time.Second:
		return anzeige.ErrDauer
	}
	klingelt, name, err := stimmeKlingelt(ctx, cfg, stimme, f)
	if err != nil {
		return err
	}
	if klingelt && f.Tun == "mehr" { // one that rang takes no more time: it is set again
		if err := timerTat(ctx, cfg, a, azFrage{Tun: "weg", ID: f.ID}, 0); err != nil && !errors.Is(err, errKlingelt) {
			return err
		}
		f = azFrage{Tun: "timer", Name: name}
	}
	was, daten := map[string]string{"timer": "create_timer", "pause": "pause_timer", "weiter": "unpause_timer", "mehr": "add_time", "weg": "cancel_timer"}[f.Tun],
		map[string]any{"entity_id": stimme}
	if f.Tun == "timer" || f.Tun == "mehr" {
		daten["duration"] = int(um.Seconds())
	}
	if f.Tun == "timer" {
		if n := strings.Join(strings.Fields(f.Name), " "); n != "" {
			daten["name"] = n
		}
	} else {
		daten["timer_id"] = f.ID
	}
	if _, err := cfg.HA.Call(ctx, stimmeListe, was, daten); err != nil {
		return err
	}
	if f.Tun == "weg" { // cancelled it is still listed, and one that rang cannot be cancelled
		if _, err := cfg.HA.Call(ctx, stimmeListe, "remove_timer", daten); err != nil {
			return err
		}
		return stimmeStill(ctx, cfg, stimme, klingelt)
	}
	return nil
}

// stimmeKlingelt says whether the timer f takes away or prolongs rang, and its name.
func stimmeKlingelt(ctx context.Context, cfg StartConfig, stimme string, f azFrage) (bool, string, error) {
	if f.Tun != "mehr" && f.Tun != "weg" {
		return false, "", nil
	}
	now, _ := cfg.clock()
	ts, err := stimmeTimer(ctx, cfg.HA, stimme, now)
	i := slices.IndexFunc(ts, func(t azTimer) bool { return t.ID == f.ID && t.Rest < 0 })
	if err != nil || i < 0 {
		return false, "", err
	}
	return true, ts[i].Name, nil
}

// errKlingelt: only the device itself can end its ringing.
var errKlingelt = protokoll.Errorf("Das Sprachgerät klingelt noch. Sag „Stop“ oder drück auf seinen Knopf.")

// klingelSchalter ends the name of the switch that is on while the device
// rings (Voice PE 26.12.0); off, it is silent.
const klingelSchalter = "_timer_ringing"

// stimmeStill ends the ringing of a timer that was taken away (owner
// 2026-12-29: „weg“ took it off the list and it rang on until he said „Stop“).
func stimmeStill(ctx context.Context, cfg StartConfig, stimme string, laut bool) error {
	if !laut {
		return nil
	}
	reg, _ := cfg.HA.CachedRegistry(ctx)
	if s := klingelt(stimme, reg); s != "" {
		_, err := cfg.HA.Call(ctx, "switch", "turn_off", map[string]any{"entity_id": s})
		return err
	}
	return errKlingelt
}

// klingelt is the switch that is on while stimme rings, "" where it has none.
func klingelt(stimme string, reg ha.Registry) string {
	geraete := stimmeGeraete(stimme, reg)
	for e, d := range reg.Devices {
		if strings.HasPrefix(e, "switch.") && strings.HasSuffix(e, klingelSchalter) && slices.Contains(geraete, d) {
			return e
		}
	}
	return ""
}

// stimmeStellen puts the voice device id into the display's room: that pairs them.
func stimmeStellen(ctx context.Context, cfg StartConfig, display, id string) error {
	i := slices.IndexFunc(cfg.Anzeigen.Alle(), func(a anzeige.Anzeige) bool { return a.ID == display })
	if i < 0 || cfg.HA == nil {
		return anzeige.ErrWeg
	}
	reg, ok := cfg.HA.CachedRegistry(ctx)
	area := reg.AreaIDs[cfg.Anzeigen.Alle()[i].Raum]
	if !ok {
		return protokoll.Errorf("anzeige: %w", errors.New("Home Assistant's rooms are not known"))
	}
	if area == "" || !strings.HasPrefix(id, stimmeListe+".") || reg.Devices[id] == "" {
		return anzeige.ErrWeg
	}
	return cfg.HA.InRaum(ctx, area, stimmeGeraete(id, reg))
}
