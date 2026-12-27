// Package absfake is a fake Audiobookshelf for the tests and the demo: its
// users, how far they are in their books, and the books.
package absfake

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

// Server is the fake.
type Server struct {
	*httptest.Server
	Token string

	mu       sync.Mutex
	n        int
	users    []string                    // the users by name (haus#152)
	progress map[string][]map[string]any // a user's progress, as findOne answers it
	sessions map[string][]map[string]any // a user's listening sessions, newest first, as getListeningSessions answers them
	books    []string                    // the book library's titles
	// the app's player (hoerbuch.go): audiobooks with files, API keys by user id and their names
	hoerbuecher       []buch
	schluessel, namen map[string]string
}

// New starts the fake.
func New(token string) *Server {
	s := &Server{Token: token, progress: map[string][]map[string]any{}, sessions: map[string][]map[string]any{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	return s
}

// Hoert is the user name listening to the book title: progress 0–1,
// finished or not, last at at; the user is made the first time.
func (s *Server) Hoert(user, title string, progress float64, finished bool, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.user(user)
	s.n++
	s.progress[user] = append(s.progress[user], map[string]any{"libraryItemId": "book" + itoa(s.n), "episodeId": nil, "mediaItemType": "book",
		"displayTitle": title, "progress": progress, "isFinished": finished, "lastUpdate": at.UnixMilli(), "finishedAt": nil})
}

// Sitzung is a listening session of user from a phone (its DeviceInfo has
// an sdkVersion, as ABS gives "Abs Android") or else the web page (none).
func (s *Server) Sitzung(user string, phone bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.user(user)
	info := map[string]any{"clientName": "Abs Web", "osName": "Linux", "browserName": "Firefox"}
	if phone {
		info = map[string]any{"clientName": "Abs Android", "sdkVersion": "34", "manufacturer": "Google", "model": "Pixel"}
	}
	s.sessions[user] = append([]map[string]any{{"id": "s" + itoa(len(s.sessions[user])), "deviceInfo": info}}, s.sessions[user]...)
}

// user makes the user name known once. s.mu is held.
func (s *Server) user(name string) {
	for _, u := range s.users {
		if u == name {
			return
		}
	}
	s.users = append(s.users, name)
}

// Buch puts a book in the book library.
func (s *Server) Buch(title string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.books = append(s.books, title)
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	wer := "" // Homes itself, or whose key it is
	if bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "); bearer != s.Token {
		uid, da := s.schluessel[bearer]
		for i, u := range s.users {
			if da && "u"+itoa(i) == uid {
				wer = u
			}
		}
		if wer == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}
	answer := func(v any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(v) }
	var in map[string]any
	var raw []byte
	if r.Body != nil {
		raw, _ = io.ReadAll(r.Body)
		json.Unmarshal(raw, &in)
	}
	if s.player(w, r, wer, in) {
		return
	}
	switch {
	case r.Method == "GET" && r.URL.Path == "/api/libraries":
		answer(map[string]any{"libraries": []any{
			map[string]any{"id": "lib-books", "mediaType": "book", "folders": []any{map[string]any{"id": "f-books", "fullPath": "/audiobooks"}}}}})
	case r.Method == "GET" && r.URL.Path == "/api/users":
		var us []any
		for i, u := range s.users {
			us = append(us, map[string]any{"id": "u" + itoa(i), "username": u, "type": "user"})
		}
		answer(map[string]any{"users": us})
	case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/api/users/") && strings.HasSuffix(r.URL.Path, "/listening-sessions"):
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/users/"), "/listening-sessions")
		for i, u := range s.users {
			if "u"+itoa(i) == id {
				answer(map[string]any{"total": len(s.sessions[u]), "page": 0, "sessions": s.sessions[u]})
				return
			}
		}
		http.NotFound(w, r)
	case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/api/users/"):
		id := strings.TrimPrefix(r.URL.Path, "/api/users/")
		for i, u := range s.users {
			if "u"+itoa(i) == id {
				answer(map[string]any{"id": id, "username": u, "mediaProgress": s.progress[u]})
				return
			}
		}
		http.NotFound(w, r)
	case r.Method == "GET" && r.URL.Path == "/api/libraries/lib-books/search":
		q := strings.ToLower(r.URL.Query().Get("q"))
		var hits []any
		for _, b := range s.books {
			if strings.Contains(strings.ToLower(b), q) {
				hits = append(hits, map[string]any{"libraryItem": map[string]any{"media": map[string]any{"metadata": map[string]any{"title": b}}}})
			}
		}
		answer(map[string]any{"book": hits, "authors": []any{}, "series": []any{}})
	default:
		http.NotFound(w, r)
	}
}
