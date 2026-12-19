// Package proxyfake is a fake of Laib's model proxy for tests (haus#13):
// GET /api/model-lease answers the lease as laib's contract has it (ADR
// 0011: state, model — the window —, alias, holder), GET /v1/models
// laib-lease's catalogue of the box's presets as laib's presets.json
// gives it (testdata/modelle.json, written by laib-lease itself), and POST
// /v1/chat/completions answers an OpenAI chat completion whose content is
// Content. Anything else — taking or giving back the lease, loading a
// model — is recorded and answered 405, so a test can say it never
// happened.
package proxyfake

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

// Katalog is laib-lease's /v1/models with laib's presets.json (laib ADR 0038, amendment 2026-12-05).
//
//go:embed testdata/modelle.json
var Katalog []byte

// Lease is what GET /api/model-lease answers.
type Lease struct {
	State  string `json:"state"`  // none, preparing, ready
	Model  string `json:"model"`  // the window: shared, full, …; "" with none
	Alias  string `json:"alias"`  // the preset that answers
	Holder string `json:"holder"` // who holds it; "" with none
	// Loading: the router is loading the answering model now (laib's
	// lease, an additive field of GET)
	Loading bool `json:"loading"`
}

// Request is one request the fake saw.
type Request struct {
	Method, Path, Auth string
	Body               []byte
}

// Server is the fake.
type Server struct {
	*httptest.Server

	mu   sync.Mutex
	seen []Request

	// Lease is GET /api/model-lease's answer.
	Lease Lease
	// Content is the chat completion's message content, verbatim.
	Content string
	// Status, when set, answers every chat completion with it (409: the
	// model is not allowed in the window).
	Status int
	// Hang holds every chat completion that long.
	Hang time.Duration
	// Modelle is GET /v1/models' body; nil: the catalogue answers 503.
	Modelle []byte
	// Leihen answers POST and DELETE /api/model-lease: a holder takes the
	// window (409 while another holds it), DELETE gives it back.
	Leihen bool
	// ProModell answers a chat for that model in place of Content, Status, Hang.
	ProModell map[string]Antwort
	// Antwortet, when set and true, answers a chat for model by its request body, before ProModell.
	Antwortet func(model string, body []byte) (Antwort, bool)
	haushalt  string
}

// Antwort is one model's chat completion: its content, a status (with Text, its error's message), a delay;
// Abgeschnitten: it stopped at max_tokens (finish_reason length).
type Antwort struct {
	Content, Text string
	Status        int
	Hang          time.Duration
	Abgeschnitten bool
}

// New starts a fake whose lease is the household model, loaded and ready
// in the shared window, and whose model keeps the first two hits.
func New(model string) *Server {
	s := &Server{Lease: Lease{State: "ready", Model: "shared", Alias: model, Holder: "chronicle"}, Content: `{"ids":[1,2]}`, Modelle: Katalog, haushalt: model}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	return s
}

// Setze makes model answer a, from now on.
func (s *Server) Setze(model string, a Antwort) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ProModell[model] = a
}

// Base is the OpenAI base, as HOMES_LLM_URL has it.
func (s *Server) Base() string { return s.URL + "/v1" }

// Seen returns the requests so far.
func (s *Server) Seen() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.seen...)
}

// Chats returns the chat completion requests so far.
func (s *Server) Chats() []Request {
	var out []Request
	for _, r := range s.Seen() {
		if r.Method == http.MethodPost && r.Path == "/v1/chat/completions" {
			out = append(out, r)
		}
	}
	return out
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.seen = append(s.seen, Request{Method: r.Method, Path: r.URL.Path, Auth: r.Header.Get("Authorization"), Body: body})
	lease, content, status, hang, modelle, ende, text := s.Lease, s.Content, s.Status, s.Hang, s.Modelle, "stop", "Modell im Modus nicht erlaubt."
	var req struct{ Model, Holder string }
	json.Unmarshal(body, &req)
	a, ok := s.ProModell[req.Model]
	if s.Antwortet != nil {
		if b, ja := s.Antwortet(req.Model, body); ja {
			a, ok = b, true
		}
	}
	if ok {
		content, status, hang, ende, text = a.Content, a.Status, a.Hang, map[bool]string{true: "length", false: "stop"}[a.Abgeschnitten], cmp.Or(a.Text, text)
	}
	if s.Leihen && r.URL.Path == "/api/model-lease" && (r.Method == http.MethodPost || r.Method == http.MethodDelete) {
		if lease.Holder != "" && lease.Holder != req.Holder {
			s.mu.Unlock()
			w.WriteHeader(http.StatusConflict)
			return
		}
		s.Lease = map[bool]Lease{true: {State: "ready", Model: "shared", Alias: req.Model, Holder: req.Holder}, false: {State: "none", Alias: s.haushalt}}[r.Method == http.MethodPost]
	}
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/model-lease":
		json.NewEncoder(w).Encode(map[string]any{"state": lease.State, "model": lease.Model, "alias": lease.Alias, "holder": lease.Holder, "loading": lease.Loading,
			"expires_at": nil, "last_renewed_at": nil, "renew_after": nil, "retry_after": 30})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/models":
		if modelle == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Write(modelle)
	case r.Method == http.MethodPost && r.URL.Path == "/v1/chat/completions":
		if hang > 0 {
			select {
			case <-time.After(hang):
			case <-r.Context().Done():
				return
			}
		}
		if status != 0 {
			w.WriteHeader(status)
			json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": text, "mode": lease.Model}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"object": "chat.completion", "model": req.Model,
			"choices": []map[string]any{{"index": 0, "finish_reason": ende, "message": map[string]any{"role": "assistant", "content": content}}}})
	case s.Leihen && r.URL.Path == "/api/model-lease":
		json.NewEncoder(w).Encode(map[string]any{"ok": true})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// KatalogMit is Katalog with one more preset outside the household, in the shared window.
func KatalogMit(id, short string) []byte {
	var k struct{ Data []map[string]any }
	json.Unmarshal(Katalog, &k)
	k.Data = append(k.Data, map[string]any{"id": id, "label": short, "short": short, "household": false, "allowed_in_mode": false, "ctx": 32768,
		"window": map[string]any{"label": "geteilt", "name": "shared", "stops": []string{}, "voice": "gpu"}})
	b, _ := json.Marshal(map[string]any{"data": k.Data})
	return b
}
