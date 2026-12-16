// Package bumperfake is bumper-wlan for the tests and cmd/homesdemo: GET
// /wlan with its key answers the map set, 404 without one, Status if set.
// It speaks bumper-wlan's JSON, not package bumper's types (a connector's
// fake imports no Homes package, scripts/loc.sh).
package bumperfake

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

// Key is the fake's bearer.
const Key = "bumper-test-key"

// Fake is bumper-wlan.
type Fake struct {
	mu     sync.Mutex
	ebene  *Ebene
	status int
	Server *httptest.Server
}

// New starts the fake, with no map yet.
func New() *Fake {
	f := &Fake{}
	f.Server = httptest.NewServer(f)
	return f
}

// Ebene is bumper-wlan's answer: when, which map, each level's rectangles.
type Ebene struct {
	Gemessen time.Time               `json:"gemessen"`
	Karte    string                  `json:"mid"`
	Stufen   map[string][][4]float64 `json:"stufen"`
}

// Setze is the map the robot brought; nil: none yet.
func (f *Fake) Setze(e *Ebene) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ebene = e
}

// Status makes every answer this status (0: the map or 404).
func (f *Fake) Status(s int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status = s
}

// Demo is a map over hafake's DeebotKarte (viewBox 0 0 120 80): good by
// the router in the hall, weak in the far corner.
var Demo = Ebene{Gemessen: time.Date(2026, 12, 16, 10, 4, 0, 0, time.UTC), Karte: "1", Stufen: map[string][][4]float64{
	"gut":     {{8, 8, 50, 40}},
	"mittel":  {{58, 8, 30, 40}, {8, 48, 50, 24}},
	"schwach": {{88, 8, 24, 64}, {58, 48, 30, 24}},
}}

func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	e, status := f.ebene, f.status
	f.mu.Unlock()
	switch {
	case r.URL.Path != "/wlan":
		http.NotFound(w, r)
	case r.Header.Get("Authorization") != "Bearer "+Key:
		w.WriteHeader(http.StatusUnauthorized)
	case status != 0:
		w.WriteHeader(status)
	case e == nil:
		w.WriteHeader(http.StatusNotFound)
	default:
		json.NewEncoder(w).Encode(e)
	}
}
