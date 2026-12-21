// Package bumperfake is bumper-wlan for the tests and cmd/homesdemo: GET
// /wlan with its key answers the maps set (the newest's fields at the top,
// every one in `karten`, laib-apps#63), 404 without one, Status if set.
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
	karten []Ebene
	status int
	Server *httptest.Server
}

// New starts the fake, with no map yet.
func New() *Fake {
	f := &Fake{}
	f.Server = httptest.NewServer(f)
	return f
}

// Ebene is one map's measurement: when, which map (its id, its name if
// any), each level's rectangles.
type Ebene struct {
	Gemessen time.Time               `json:"gemessen"`
	Karte    string                  `json:"mid"`
	Name     string                  `json:"name,omitempty"`
	Stufen   map[string][][4]float64 `json:"stufen"`
}

// Setze is the map the robot brought, the only one; nil: none yet.
func (f *Fake) Setze(e *Ebene) {
	f.SetzeAlle()
	if e != nil {
		f.SetzeAlle(*e)
	}
}

// SetzeAlle is every map's measurement, newest first; none: none yet.
func (f *Fake) SetzeAlle(karten ...Ebene) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.karten = karten
}

// Status makes every answer this status (0: the map or 404).
func (f *Fake) Status(s int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status = s
}

// Demo is a map over hafake's DeebotKarte (map 422199614, viewBox 0 0 120
// 80): good by the router in the hall, weak in the far corner.
var Demo = Ebene{Gemessen: time.Date(2026, 12, 16, 10, 4, 0, 0, time.UTC), Karte: "422199614", Stufen: map[string][][4]float64{
	"gut":     {{8, 8, 50, 40}},
	"mittel":  {{58, 8, 30, 40}, {8, 48, 50, 24}},
	"schwach": {{88, 8, 24, 64}, {58, 48, 30, 24}},
}}

// DemoOben is the Büro's map upstairs (1059044456, viewBox 0 0 60 40).
var DemoOben = Ebene{Gemessen: time.Date(2026, 12, 15, 16, 40, 0, 0, time.UTC), Karte: "1059044456", Stufen: map[string][][4]float64{
	"gut":     {{6, 6, 18, 14}},
	"mittel":  {{24, 6, 30, 14}},
	"schwach": {{6, 20, 48, 14}},
}}

func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	karten, status := f.karten, f.status
	f.mu.Unlock()
	switch {
	case r.URL.Path != "/wlan":
		http.NotFound(w, r)
	case r.Header.Get("Authorization") != "Bearer "+Key:
		w.WriteHeader(http.StatusUnauthorized)
	case status != 0:
		w.WriteHeader(status)
	case len(karten) == 0:
		w.WriteHeader(http.StatusNotFound)
	default:
		json.NewEncoder(w).Encode(struct {
			Ebene
			Karten []Ebene `json:"karten"`
		}{karten[0], karten})
	}
}
