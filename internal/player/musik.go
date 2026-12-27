package player

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
)

// Music on a speaker at home (owner 2026-12-25): Music Assistant has the
// household's Jellyfin as its source, so it is told the songs by their ids
// there and plays the whole list itself, on with the phone away. Only its
// players take them; no address and no key leaves the box.

// MusikBoxen are the speakers that play music, by name.
func (l *Lautsprecher) MusikBoxen(ctx context.Context) ([]Box, error) {
	states, err := l.HA.States(ctx)
	if err != nil {
		return nil, err
	}
	reg, _ := l.HA.CachedRegistry(ctx)
	boxen := []Box{}
	for _, s := range states {
		if nimmtAdresse(s) && !reg.Hidden[s.EntityID] && reg.Platforms[s.EntityID] == musicAssistant {
			boxen = append(boxen, Box{ID: s.EntityID, Name: reg.Name(s), Raum: reg.Rooms[s.EntityID], Spielt: s.State == "playing", Google: bei(reg, s.EntityID, "cast") != ""})
		}
	}
	slices.SortStableFunc(boxen, func(a, b Box) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return boxen, nil
}

// MusikAlle are the speakers of Alle that play music too, by the same ids: what
// begins as a station and goes on as music stays on one speaker for the app.
func (l *Lautsprecher) MusikAlle(ctx context.Context) ([]Box, error) {
	alle, err := l.Alle(ctx)
	reg, _ := l.HA.CachedRegistry(ctx)
	return slices.DeleteFunc(alle, func(b Box) bool { return beiMA(reg, b.ID) == "" }), err
}

const musicAssistant = "music_assistant"

// MusikDort is how the music stands on a speaker: Titel and Von are what it
// plays now, by which the phone finds the place in its list.
type MusikDort struct {
	Dort
	Titel string `json:"titel,omitempty"`
	Von   string `json:"von,omitempty"`
}

func musikDort(s ha.State) MusikDort {
	if s.State != "playing" && s.State != "paused" && s.State != "buffering" {
		return MusikDort{}
	}
	d := MusikDort{Dort: Dort{Da: true, Spielt: s.State != "paused", Springt: kann(s, kannSeek)}}
	d.Titel, _ = s.Attributes["media_title"].(string)
	d.Von, _ = s.Attributes["media_artist"].(string)
	if p, ok := position(s, time.Now()); ok {
		d.Sekunden = &p
	}
	if v, ok := s.Attributes["volume_level"].(float64); ok && kann(s, kannLaut) {
		d.Laut = &v
	}
	return d
}

// MusikSpielen plays the songs (Jellyfin's ids) one after the other, the first
// from ab seconds on where the speaker can.
func (l *Lautsprecher) MusikSpielen(ctx context.Context, id string, lieder []string, ab float64) (MusikDort, string, error) {
	id, err := l.musikBox(ctx, id)
	if err != nil {
		return MusikDort{}, "", err
	}
	uris := make([]string, len(lieder))
	for i, x := range lieder {
		uris[i] = "jellyfin://track/" + x
	}
	vorher, err := l.stand(ctx, id)
	if err != nil {
		return MusikDort{}, "", err
	}
	davor := l.amGeraet(ctx, id)
	jetzt, ende := l.neuester(ctx, id)
	defer ende()
	kontext, err := l.HA.Call(ctx, musicAssistant, "play_media", map[string]any{"entity_id": id, "media_id": uris, "media_type": "track", "enqueue": "replace"})
	if err != nil {
		return MusikDort{}, "", err
	}
	alt, _ := vorher.Attributes["media_title"].(string)
	s, da := l.warten(jetzt, id, 12*time.Second, func(s ha.State) bool {
		t, _ := s.Attributes["media_title"].(string)
		p, ok := position(s, time.Now())
		return s.State == "playing" && (vorher.State != "playing" || t != alt || ok && p < 12)
	})
	if !da {
		// Music Assistant may call it idle while the speaker itself plays the new song
		if d := l.amGeraet(ctx, id); jetzt.Err() == nil && d.Spielt && (!davor.Spielt || d.Titel != davor.Titel) {
			return d, kontext, nil
		}
		return MusikDort{}, "", ErrStumm
	}
	if ab >= 5 && kann(s, kannSeek) {
		if _, err := l.HA.Call(ctx, "media_player", "media_seek", map[string]any{"entity_id": id, "seek_position": ab}); err != nil {
			protokoll.Printf("homes: hoeren: a speaker's seek: %v", err) // it plays, from the start
		} else {
			s, _ = l.warten(ctx, id, 4*time.Second, func(s ha.State) bool { p, ok := position(s, time.Now()); return ok && p > ab-15 })
		}
	}
	d := musikDort(s)
	d.Schlaf = l.schlaf(ctx, id)
	return d, kontext, nil
}

// musikBox is the speaker as Music Assistant knows it.
func (l *Lautsprecher) musikBox(ctx context.Context, id string) (string, error) {
	reg, _ := l.HA.CachedRegistry(ctx)
	if ha.EntityRE.MatchString(id) {
		id = beiMA(reg, id)
	} else {
		id = ""
	}
	if id == "" {
		return "", ErrKeinLautsprecher
	}
	return id, nil
}

// amGeraet is the music as the speaker itself says it plays: Music Assistant
// calls its player idle for a while now and then though it goes on (field
// report 2026-12-27). Only Music Assistant's own stream counts, by its port.
func (l *Lautsprecher) amGeraet(ctx context.Context, id string) MusikDort {
	reg, _ := l.HA.CachedRegistry(ctx)
	if g := bei(reg, id, "cast"); g != "" {
		if s, err := l.stand(ctx, g); err == nil && strings.Contains(inhalt(s), ":8097/") {
			return musikDort(s)
		}
	}
	return MusikDort{}
}

// musikDienst are the orders to the music there, by the app's word.
var musikDienst = map[string]string{"pause": "media_pause", "weiter": "media_play", "vor": "media_next_track", "zurueck": "media_previous_track",
	"springen": "media_seek", "laut": "volume_set", "aus": "media_stop"}

// MusikSteuern does was to the music on the speaker (stand looks only) and
// says how it stands then.
func (l *Lautsprecher) MusikSteuern(ctx context.Context, id, was string, wert float64) (MusikDort, string, error) {
	id, err := l.musikBox(ctx, id)
	if err != nil {
		return MusikDort{}, "", err
	}
	s, err := l.stand(ctx, id)
	if err != nil {
		return MusikDort{}, "", err
	}
	vorher := musikDort(s)
	if !vorher.Da {
		if vorher = l.amGeraet(ctx, id); !vorher.Da {
			return vorher, "", nil
		}
	}
	if strings.HasPrefix(was, "schlaf") {
		l.schlafen(ctx, id, was, wert, func(s ha.State) (Dort, string) { d := musikDort(s); return d.Dort, d.Titel })
	}
	vorher.Schlaf = l.schlaf(ctx, id)
	if was == "stand" || strings.HasPrefix(was, "schlaf") {
		return vorher, "", nil
	}
	dienst, ok := musikDienst[was]
	if !ok {
		return MusikDort{}, "", ErrBefehl
	}
	daten := map[string]any{"entity_id": id}
	in := func(d MusikDort) bool { return d.Titel != vorher.Titel } // vor, zurueck
	switch was {
	case "pause", "aus":
		in = func(d MusikDort) bool { return !d.Spielt }
	case "weiter":
		in = func(d MusikDort) bool { return d.Spielt }
	case "springen":
		wert = max(wert, 0)
		daten["seek_position"] = wert
		in = func(d MusikDort) bool { return d.Sekunden != nil && *d.Sekunden > wert-5 && *d.Sekunden < wert+15 }
	case "laut":
		wert = min(max(wert, 0), 1)
		daten["volume_level"] = wert
		in = func(d MusikDort) bool { return d.Laut != nil && *d.Laut > wert-0.03 && *d.Laut < wert+0.03 }
	}
	kontext, err := l.HA.Call(ctx, "media_player", dienst, daten)
	if err != nil {
		return MusikDort{}, "", err
	}
	s, _ = l.warten(ctx, id, 3*time.Second, func(s ha.State) bool { return in(musikDort(s)) })
	d := musikDort(s)
	d.Schlaf = vorher.Schlaf
	return d, kontext, nil
}
