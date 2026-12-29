package player

import (
	"cmp"
	"context"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/protokoll"
)

// A station that fell silent goes on by itself (owner 2026-12-30: „die
// wiedergabe ist nicht neu gestartet, sollte es aber in zukunft“). Music
// Assistant tries three times and gives up after two minutes. That it was the
// station and not a person who ended it is seen by asking the station: one that
// delivers was switched off by somebody, by voice or at the speaker, and stays
// off. In memory: a restart of Homes forgets it.

const (
	senderTakt    = 10 * time.Second
	senderHoffen  = 15 * time.Minute // later nobody expects it any more, and it would startle
	senderVersuch = 3                // so often the speaker may refuse
)

// sender is the station a speaker plays or should play.
type sender struct {
	adresse, wer string
	worte        Worte
	seit         time.Time // when it fell silent; zero: it plays
	halt         bool      // somebody pressed pause meanwhile
	versuche     int
}

// senderAdresse is the station's address in what Music Assistant calls it
// (builtin://radio/https://…); "": it does not say one.
func senderAdresse(uri string) string {
	_, a, _ := strings.Cut(uri, "://radio/")
	if !strings.HasPrefix(a, "http://") && !strings.HasPrefix(a, "https://") {
		return ""
	}
	return a
}

// SenderHalten watches the stations that play until ctx ends.
func (l *Lautsprecher) SenderHalten(ctx context.Context) {
	if l == nil {
		return
	}
	for ruht(ctx, senderTakt) {
		l.senderBlick(ctx, time.Now())
	}
}

func (l *Lautsprecher) senderBlick(ctx context.Context, jetzt time.Time) {
	raeume, err := l.Raeume(ctx)
	if err != nil {
		return // Home Assistant is away: that says nothing of the station
	}
	da := map[string]Raum{}
	l.mu.Lock()
	for _, r := range raeume {
		da[r.ID] = r
		a := cmp.Or(r.adresse, senderAdresse(r.strom))
		if r.Art != ArtRadio || !r.Spielt || a == "" {
			continue
		}
		if l.sender == nil {
			l.sender = map[string]sender{}
		}
		l.sender[r.ID] = sender{adresse: a, wer: r.Wer, worte: r.worte}
	}
	still := map[string]sender{}
	for id, s := range l.sender {
		if r, ok := da[id]; !ok || !r.Spielt {
			still[id] = s
		} else if r.Art != ArtRadio {
			delete(l.sender, id) // something else plays there by now
		}
	}
	l.mu.Unlock()
	for id, s := range still {
		l.senderStill(ctx, id, s, jetzt)
	}
}

// senderStill is one look at a speaker whose station is not heard.
func (l *Lautsprecher) senderStill(ctx context.Context, id string, s sender, jetzt time.Time) {
	liefert := l.Fetch.Liefert(ctx, s.adresse)
	switch {
	case s.seit.IsZero() && liefert, !s.seit.IsZero() && jetzt.Sub(s.seit) > senderHoffen:
		l.senderMerken(id, nil)
		return
	case s.seit.IsZero():
		protokoll.Printf("homes: hoeren: a station delivers nothing; it goes on when it does")
		l.senderMerken(id, func(s *sender) { s.seit = jetzt })
		return
	case !liefert || s.halt:
		return
	case l.fernseherAn(ctx, id): // the loudspeaker is the film's now
		l.senderMerken(id, nil)
		return
	}
	// somebody who may act on the house laid it on; this lays the same on again
	ctx, ende := context.WithTimeout(daheim.Erlaubt(ctx), time.Minute)
	defer ende()
	if _, _, err := l.Spielen(ctx, id, s.adresse, 0, s.worte); err != nil {
		protokoll.Printf("homes: hoeren: the station is back, the speaker is not: %v", err)
		if s.versuche+1 >= senderVersuch {
			l.senderMerken(id, nil)
		} else {
			l.senderMerken(id, func(s *sender) { s.versuche++ })
		}
		return
	}
	protokoll.Printf("homes: hoeren: the station is back and plays again, after %v", jetzt.Sub(s.seit).Round(time.Second))
	if s.wer != "" {
		l.Gestartet(ctx, id, s.wer)
	}
	l.senderMerken(id, func(s *sender) { s.seit, s.versuche = time.Time{}, 0 })
}

// senderMerken changes what is kept of the speaker's station; nil forgets it.
func (l *Lautsprecher) senderMerken(id string, neu func(*sender)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	s, da := l.sender[id]
	if !da {
		return
	}
	if neu == nil {
		delete(l.sender, id)
		return
	}
	neu(&s)
	l.sender[id] = s
}

// senderBefehl is what a person ordered on the speaker, by whichever way it is named.
func (l *Lautsprecher) senderBefehl(ctx context.Context, id, was string) {
	if was != "pause" && was != "weiter" && was != "aus" {
		return
	}
	reg, _ := l.HA.CachedRegistry(ctx)
	l.mu.Lock()
	defer l.mu.Unlock()
	for e, s := range l.sender {
		if e != id && (reg.Twins[id] == "" || reg.Twins[e] != reg.Twins[id]) {
			continue
		}
		if was == "aus" {
			delete(l.sender, e)
			continue
		}
		s.halt = was == "pause"
		l.sender[e] = s
	}
}

// fernseherAn: a television in the speaker's room is on.
func (l *Lautsprecher) fernseherAn(ctx context.Context, id string) bool {
	reg, _ := l.HA.CachedRegistry(ctx)
	states, err := l.HA.States(ctx)
	if err != nil || reg.Rooms[id] == "" {
		return false
	}
	for _, s := range states {
		if s.Attributes["device_class"] == "tv" && reg.Rooms[s.EntityID] == reg.Rooms[id] && (s.State == "on" || aktiv(s)) {
			return true
		}
	}
	return false
}
