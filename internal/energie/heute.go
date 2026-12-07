package energie

import (
	"context"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

// Added is what a counter added over its history points and its state
// now, in kWh: every rise counts; a fall below newMeter of the count is
// the counter starting over and counts from zero, a smaller dip is noise
// (HA's own rule for a total_increasing sensor). Without a reading among
// the points it is not known (false). The Energie page's Heute and the
// app's energy widget read today from here.
func Added(points []ha.State, now ha.State) (float64, bool) {
	var sum float64
	prev, seen, read := 0.0, false, false
	for i, p := range append(points[:len(points):len(points)], now) {
		v, err := strconv.ParseFloat(strings.TrimSpace(p.State), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		switch {
		case !seen:
			prev = v
		case v >= prev:
			sum += v - prev
			prev = v
		case v < newMeter*prev: // started over: counts from zero
			sum += v
			prev = v
		} // a smaller dip is noise: the count stands where it stood
		seen, read = true, read || i < len(points)
	}
	return sum * KWhScale(now), read
}

// newMeter: a counter falling below this share of its count started over
// (a new meter, a reset); HA's recorder draws the line at 10 %.
const newMeter = 0.9

// KWhScale turns a counter's unit into kWh.
func KWhScale(s ha.State) float64 {
	u, _ := s.Attributes["unit_of_measurement"].(string)
	switch strings.TrimSpace(u) {
	case "Wh":
		return 1e-3
	case "MWh":
		return 1e3
	}
	return 1
}

// HeuteMerker keeps what a counter added today for a while, so the Energie
// tile's line (web and app) asks HA's history at most every HeuteAlle per
// counter. The zero value is ready.
type HeuteMerker struct {
	mu sync.Mutex
	je map[heuteKey]heuteWert
}

type heuteKey struct {
	ha *ha.Client
	id string
}

type heuteWert struct {
	kwh  float64
	ok   bool
	um   time.Time
	seit time.Time
}

// HeuteAlle is how long a counter's today is kept; heuteWait how long one
// read of its history may take.
const (
	HeuteAlle = 5 * time.Minute
	heuteWait = 2 * time.Second
)

// Wert is what counter added since the house's midnight in kWh, kept or
// read now; false when HA's history does not say.
func (m *HeuteMerker) Wert(ctx context.Context, h *ha.Client, counter ha.State, now time.Time, loc *time.Location) (float64, bool) {
	y, mo, d := now.In(loc).Date()
	seit := time.Date(y, mo, d, 0, 0, 0, 0, loc)
	m.mu.Lock()
	key := heuteKey{h, counter.EntityID}
	w, da := m.je[key]
	m.mu.Unlock()
	if da && w.seit.Equal(seit) && now.Sub(w.um) < HeuteAlle && !now.Before(w.um) {
		return w.kwh, w.ok
	}
	ctx, cancel := context.WithTimeout(ctx, heuteWait)
	defer cancel()
	w = heuteWert{um: now, seit: seit}
	if points, err := h.History(ctx, counter.EntityID, seit, now.Add(time.Minute)); err == nil {
		w.kwh, w.ok = Added(points, counter)
	}
	m.mu.Lock()
	if m.je == nil {
		m.je = map[heuteKey]heuteWert{}
	}
	m.je[key] = w
	m.mu.Unlock()
	return w.kwh, w.ok
}
