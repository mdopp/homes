package player

import (
	"cmp"
	"context"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
)

// The sleep timer of a speaker (owner 2026-12-27: „Warum sind die Schlaftimer
// und co nicht bei allem vorhanden?“). It runs here and not on the phone,
// which sleeps or is empty by then. Kept in memory: a restart of Homes ends it.

// AmEnde is what Dort.Schlaf says of a timer for the end of a song or a chapter.
const AmEnde = -1

const (
	laengsterSchlaf = 12 * time.Hour
	knappVorEnde    = 6.0                    // seconds: a song that changes by itself, not by a hand
	aufWeg          = 400 * time.Millisecond // the order's way to the speaker
)

type schlafOrt struct {
	ha *ha.Client
	id string
}

type schlafuhr struct {
	bis  time.Time // zero: AmEnde
	halt context.CancelFunc
}

// schlaeft are the timers that run, by speaker: one of a device reached in two ways.
var schlaeft = struct {
	sync.Mutex
	uhren map[schlafOrt]*schlafuhr
}{uhren: map[schlafOrt]*schlafuhr{}}

func (l *Lautsprecher) schlafOrt(ctx context.Context, id string) (schlafOrt, ha.Registry) {
	reg, _ := l.HA.CachedRegistry(ctx)
	return schlafOrt{l.HA, cmp.Or(reg.Twins[id], id)}, reg
}

// schlaf is how long the speaker still plays, in seconds; nil: no timer runs.
func (l *Lautsprecher) schlaf(ctx context.Context, id string) *int {
	o, _ := l.schlafOrt(ctx, id)
	schlaeft.Lock()
	defer schlaeft.Unlock()
	u := schlaeft.uhren[o]
	if u == nil {
		return nil
	}
	s := AmEnde
	if !u.bis.IsZero() {
		s = max(0, int(time.Until(u.bis).Seconds()))
	}
	return &s
}

// schlafen does the order schlaf (wert minutes from now; 0: no timer) or
// schlafbis (when what plays is at wert seconds); sieht is how that stands on
// the speaker, and its title.
func (l *Lautsprecher) schlafen(ctx context.Context, id, was string, wert float64, sieht func(ha.State) (Dort, string)) {
	o, reg := l.schlafOrt(ctx, id)
	schlaeft.Lock()
	defer schlaeft.Unlock()
	if u := schlaeft.uhren[o]; u != nil {
		u.halt()
		delete(schlaeft.uhren, o)
	}
	if wert <= 0 {
		return
	}
	// set by somebody who may act on the house now, for this one stop later
	ctx, halt := context.WithTimeout(daheim.Erlaubt(context.WithoutCancel(ctx)), laengsterSchlaf+time.Minute)
	u := &schlafuhr{halt: halt}
	schlaeft.uhren[o] = u
	warte := func() bool { return l.bisStelle(ctx, id, wert, sieht) }
	if was == "schlaf" {
		dauer := min(time.Duration(wert*float64(time.Minute)), laengsterSchlaf)
		u.bis = time.Now().Add(dauer)
		warte = func() bool { return ruht(ctx, dauer) }
	}
	go func() {
		defer halt()
		if warte() {
			l.stillen(ctx, id, reg)
		}
		schlaeft.Lock()
		defer schlaeft.Unlock()
		if schlaeft.uhren[o] == u {
			delete(schlaeft.uhren, o)
		}
	}()
}

// ruht waits for d; false: called off.
func ruht(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

// bisStelle waits until what plays now is at stelle; false: it was called
// off, or somebody put on something else.
func (l *Lautsprecher) bisStelle(ctx context.Context, id string, stelle float64, sieht func(ha.State) (Dort, string)) bool {
	blick := 10 * cmp.Or(l.Schritt, 500*time.Millisecond)
	var titel string
	ende := time.Time{} // when it is there, as it last stood
	for {
		if s, err := l.HA.State(ctx, id); err == nil {
			d, t := sieht(s)
			switch {
			case !d.Da:
				return false
			case !ende.IsZero() && t != titel:
				return time.Until(ende).Seconds() < knappVorEnde
			}
			titel = t
			if d.Sekunden != nil && d.Spielt {
				rest := time.Duration((stelle - *d.Sekunden) * float64(time.Second))
				if rest <= blick {
					return ruht(ctx, max(0, rest-aufWeg))
				}
				ende = time.Now().Add(rest)
			}
		}
		if !ruht(ctx, blick) {
			return false
		}
	}
}

// stillen stops what plays on the speaker, by whichever way it plays.
func (l *Lautsprecher) stillen(ctx context.Context, id string, reg ha.Registry) {
	l.senderBefehl(ctx, id, "aus")
	wege := []string{id}
	for e, z := range reg.Twins {
		if z == reg.Twins[id] && e != id && strings.HasPrefix(e, "media_player.") {
			wege = append(wege, e)
		}
	}
	for _, e := range wege {
		s, err := l.HA.State(ctx, e)
		if err != nil || s.State != "playing" && s.State != "buffering" {
			continue
		}
		dienst := "media_stop"
		if kann(s, kannPause) {
			dienst = "media_pause"
		}
		if _, err := l.HA.Call(ctx, "media_player", dienst, map[string]any{"entity_id": e}); err != nil {
			protokoll.Printf("homes: hoeren: a sleep timer's stop: %v", err)
			continue
		}
		l.warten(ctx, e, 3*time.Second, func(s ha.State) bool { return s.State != "playing" })
	}
}
