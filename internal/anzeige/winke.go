package anzeige

import (
	"context"
	"sync"
	"time"
)

// Wetter is what a display shows for a moment when somebody asked their voice
// device (owner 2026-12-29: „für 15 sekunden auf dem display auch“).
const Wetter = "wetter"

// Winke tells the displays that something is new: one waits for it instead of
// asking every few seconds. In memory; the zero one is ready.
type Winke struct {
	mu    sync.Mutex
	stand uint64
	neu   chan struct{}
	zeigt map[string]gezeigt // by room
}

type gezeigt struct {
	was      string
	seit, um time.Time
}

// Geaendert wakes every display that waits.
func (w *Winke) Geaendert() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stand++
	if w.neu != nil {
		close(w.neu)
		w.neu = nil
	}
}

// Zeigen lets raum's displays show was for dauer.
func (w *Winke) Zeigen(raum, was string, now time.Time, dauer time.Duration) {
	w.mu.Lock()
	if w.zeigt == nil {
		w.zeigt = map[string]gezeigt{}
	}
	w.zeigt[raum] = gezeigt{was, now, now.Add(dauer)}
	w.mu.Unlock()
	w.Geaendert()
}

// Zeigt is what raum's displays show now, since when and for how long still; "": nothing.
func (w *Winke) Zeigt(raum string, now time.Time) (was string, seit time.Time, rest time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	z, da := w.zeigt[raum]
	if !da || !now.Before(z.um) {
		return "", time.Time{}, 0
	}
	return z.was, z.seit, z.um.Sub(now)
}

// Warten returns when there is something newer than stand, or ctx is over, with the newest.
func (w *Winke) Warten(ctx context.Context, stand uint64) uint64 {
	w.mu.Lock()
	if w.stand != stand {
		defer w.mu.Unlock()
		return w.stand
	}
	if w.neu == nil {
		w.neu = make(chan struct{})
	}
	neu := w.neu
	w.mu.Unlock()
	select {
	case <-neu:
	case <-ctx.Done():
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.stand
}
