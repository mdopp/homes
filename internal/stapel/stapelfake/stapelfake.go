// Package stapelfake is Dokumente's POST /stapel for the tests and
// cmd/homesdemo: it keeps the wishes and answers as told.
package stapelfake

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"

	"github.com/mdopp/homes/internal/stapel"
)

// Fake answers every wish with Text, or refuses it with Nein.
type Fake struct {
	Text, Nein string
	Stapel     map[string][]stapel.Dokument // the person's stacks, for Meine
	srv        *httptest.Server
	mu         sync.Mutex
	wuensche   []stapel.Wunsch
}

// New starts one that takes token.
func New(token string) *Fake {
	f := &Fake{Text: "Der Scanner startet."}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/stapel" || r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		var in stapel.Wunsch
		json.NewDecoder(r.Body).Decode(&in)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.wuensche = append(f.wuensche, in)
		out := map[string]any{"ok": f.Nein == "", "text": f.Text, "stapel": f.Stapel}
		if f.Nein != "" {
			out["text"] = f.Nein
		}
		json.NewEncoder(w).Encode(out)
	}))
	return f
}

// Client asks it with the token.
func (f *Fake) Client(token string) *stapel.Client {
	return &stapel.Client{URL: f.srv.URL, Token: token}
}

// Wuensche are the wishes so far.
func (f *Fake) Wuensche() []stapel.Wunsch {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]stapel.Wunsch(nil), f.wuensche...)
}

// Close ends it.
func (f *Fake) Close() { f.srv.Close() }
