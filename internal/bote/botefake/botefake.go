// Package botefake is a fake of the Bote's API for tests (haus#12): Hermes'
// OpenAI-compatible API server as the bote pod serves it on 8642. POST
// /v1/chat/completions with the right bearer answers a chat completion
// whose content is Reply; a wrong or missing bearer is Hermes' 401; a
// failed run is Hermes' 502 envelope. Every request is recorded, so a test
// can say who Homes said was speaking, and that nothing was sent.
package botefake

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

// Request is one request the fake saw.
type Request struct {
	Method, Path, Auth string
	SessionKey         string // X-Hermes-Session-Key: whose memory scope
	Body               []byte
}

// Messages is the request's chat messages, role and content.
func (r Request) Messages() []map[string]string {
	var b struct {
		Messages []map[string]string `json:"messages"`
	}
	json.Unmarshal(r.Body, &b)
	return b.Messages
}

// Server is the fake.
type Server struct {
	*httptest.Server
	Key string // API_SERVER_KEY

	mu   sync.Mutex
	seen []Request

	// Reply is the assistant's content, verbatim.
	Reply string
	// Status, when set, answers every chat completion with it and Hermes'
	// error envelope (502: the run produced no answer).
	Status int
	// Hang holds every chat completion that long.
	Hang time.Duration
	// A request with stream: true gets Reply as server-sent events, a
	// word a chunk, Gap between them (haus#63); with NoStream, the whole
	// completion anyway, as a Bote without streaming would.
	Gap      time.Duration
	NoStream bool
	// Rewrite, when set, is what a plugin's transform_llm_output made of
	// Reply after it was streamed: Hermes v0.22.2 sends it as the last
	// piece behind its notice (api_server_openai_routes.py); a whole
	// completion carries the rewrite alone.
	Rewrite string
	// Werkzeuge are tool calls the run makes before its reply, streamed
	// as Hermes v0.22.2 streams them (api_server_openai_routes.py: `event:
	// hermes.tool.progress`, running then completed), Gap apart; Denkt adds
	// a thought (delta.reasoning_content) first.
	Werkzeuge []Werkzeug
	Denkt     bool
	// Schrittpause, when set, is the pause after each tool call instead of Gap
	Schrittpause time.Duration
}

// Werkzeug is one tool call: Hermes' tool name and its label (the main
// argument, or the tool's name when there is none).
type Werkzeug struct{ Tool, Label string }

// Tune changes the fake while runs may still be in flight (a test whose
// turns go on in the background, the demo).
func (s *Server) Tune(f func(*Server)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(s)
}

// New starts a fake Bote whose API key is key.
func New(key string) *Server {
	s := &Server{Key: key, Reply: "Erledigt: das Licht im Flur ist an."}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	return s
}

// Base is the OpenAI base, as HOMES_BOTE_URL has it.
func (s *Server) Base() string { return s.URL + "/v1" }

// SetReply changes what the fake answers from now on (the demo's
// /demo/bote); a test sets Reply directly.
func (s *Server) SetReply(reply string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Reply = reply
}

// Seen returns the requests so far.
func (s *Server) Seen() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.seen...)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.seen = append(s.seen, Request{Method: r.Method, Path: r.URL.Path, Auth: r.Header.Get("Authorization"),
		SessionKey: r.Header.Get("X-Hermes-Session-Key"), Body: body})
	reply, status, hang, gap, noStream, rewrite, tools, denkt, schritt := s.Reply, s.Status, s.Hang, s.Gap, s.NoStream, s.Rewrite, s.Werkzeuge, s.Denkt, cmp.Or(s.Schrittpause, s.Gap)
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if r.Header.Get("Authorization") != "Bearer "+s.Key {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "Invalid API key", "type": "invalid_request_error", "code": "invalid_api_key"}})
		return
	}
	if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if hang > 0 {
		select {
		case <-time.After(hang):
		case <-r.Context().Done():
			return
		}
	}
	if status != 0 {
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "Agent run did not produce a response.",
			"type": "server_error", "code": "agent_incomplete"}})
		return
	}
	w.Header().Set("X-Hermes-Session-Id", "sess-1")
	var asked struct {
		Stream bool `json:"stream"`
	}
	json.Unmarshal(body, &asked)
	if asked.Stream && !noStream {
		w.Header().Set("Content-Type", "text/event-stream")
		fl, _ := w.(http.Flusher)
		frame := func(event string, v any) {
			b, _ := json.Marshal(v)
			if event != "" {
				fmt.Fprintf(w, "event: %s\n", event)
			}
			fmt.Fprintf(w, "data: %s\n\n", b)
			if fl != nil {
				fl.Flush()
			}
		}
		pause := func() bool {
			if schritt <= 0 {
				return true
			}
			select {
			case <-time.After(schritt):
				return true
			case <-r.Context().Done():
				return false
			}
		}
		frame("", map[string]any{"object": "chat.completion.chunk", "choices": []map[string]any{{"index": 0, "delta": map[string]any{"role": "assistant"}}}})
		if denkt {
			frame("", map[string]any{"object": "chat.completion.chunk", "choices": []map[string]any{{"index": 0, "delta": map[string]any{"reasoning_content": "Ich sollte nachsehen."}}}})
		}
		for i, t := range tools {
			id := fmt.Sprintf("call_%d", i)
			frame("hermes.tool.progress", map[string]any{"tool": t.Tool, "emoji": "", "label": t.Label, "toolCallId": id, "status": "running"})
			if !pause() {
				return
			}
			frame("hermes.tool.progress", map[string]any{"tool": t.Tool, "toolCallId": id, "status": "completed"})
		}
		words := strings.SplitAfter(reply, " ")
		if rewrite != "" {
			words = append(words, "\n\n[Response transformed after streaming]\n"+rewrite)
		}
		for i, word := range words {
			if i > 0 && gap > 0 {
				select {
				case <-time.After(gap):
				case <-r.Context().Done():
					return
				}
			}
			frame("", map[string]any{"id": "chatcmpl-1", "object": "chat.completion.chunk",
				"choices": []map[string]any{{"index": 0, "delta": map[string]any{"content": word}}}})
		}
		io.WriteString(w, "data: [DONE]\n\n")
		return
	}
	if rewrite != "" {
		reply = rewrite
	}
	json.NewEncoder(w).Encode(map[string]any{"id": "chatcmpl-1", "object": "chat.completion", "created": 1, "model": "hermes-agent",
		"choices": []map[string]any{{"index": 0, "finish_reason": "stop", "message": map[string]any{"role": "assistant", "content": reply}}},
		"usage":   map[string]any{"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}})
}
