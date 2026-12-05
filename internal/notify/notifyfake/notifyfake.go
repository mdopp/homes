// Package notifyfake is bote-notify for the tests and cmd/homesdemo: POST
// /mitteilung with the bearer, the people it knows, what it was sent.
package notifyfake

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
)

// Fake is one bote-notify.
type Fake struct {
	Key    string   // the bearer it takes
	People []string // who has a channel; empty: everyone
	Status int      // answer this instead (429, 502, …); 0: as it would

	mu   sync.Mutex
	sent []string // "person: text"
	srv  *httptest.Server
}

// New starts a fake with key; Close it with t.Cleanup.
func New(key string) *Fake {
	f := &Fake{Key: key}
	f.srv = httptest.NewServer(f)
	return f
}

// URL is its base, as HOMES_NOTIFY_URL has it.
func (f *Fake) URL() string { return f.srv.URL }

// Close stops it.
func (f *Fake) Close() { f.srv.Close() }

// Sent is what went out, "person: text" each.
func (f *Fake) Sent() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.sent)
}

func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	reply := func(code int, v map[string]string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	var m struct{ An, Text string }
	switch {
	case r.Method != http.MethodPost || r.URL.Path != "/mitteilung":
		reply(404, map[string]string{"fehler": "unbekannter Pfad"})
	case r.Header.Get("Authorization") != "Bearer "+f.Key || f.Key == "":
		reply(401, map[string]string{"fehler": "kein gültiger Token"})
	case json.NewDecoder(r.Body).Decode(&m) != nil:
		reply(400, map[string]string{"fehler": "kein JSON"})
	case len(f.People) > 0 && !slices.Contains(f.People, m.An):
		reply(404, map[string]string{"fehler": "unbekannte Person"})
	case f.Status != 0:
		reply(f.Status, map[string]string{"fehler": "nach Wunsch"})
	default:
		f.mu.Lock()
		f.sent = append(f.sent, m.An+": "+m.Text)
		f.mu.Unlock()
		reply(200, map[string]string{"kanal": "signal"})
	}
}
