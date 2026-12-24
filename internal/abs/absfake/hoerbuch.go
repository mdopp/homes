package absfake

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// buch is an audiobook with its files, each a minute a byte long.
type buch struct {
	id, titel, autor string
	dateien          [][]byte
}

// Hoerbuch puts an audiobook with these audio files in the book library:
// its files' ids are <id>-0, <id>-1, …, each byte 60 seconds.
func (s *Server) Hoerbuch(id, titel, autor string, dateien ...[]byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hoerbuecher = append(s.hoerbuecher, buch{id, titel, autor, dateien})
}

// Konto makes user an account, as their first login does.
func (s *Server) Konto(user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.user(user)
}

// Schluessel are the API keys there are, user by key; Sperren makes them invalid.
func (s *Server) Schluessel() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := map[string]string{}
	for k, u := range s.schluessel {
		m[k] = u
	}
	return m
}

func (s *Server) Sperren() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.schluessel = nil
}

func (b buch) json(expanded bool) map[string]any {
	var tracks []any
	groesse, dauer := 0, 0
	for i, d := range b.dateien {
		tracks = append(tracks, map[string]any{"index": i + 1, "ino": b.id + "-" + itoa(i), "duration": len(d) * 60, "mimeType": "audio/mpeg", "metadata": map[string]any{"size": len(d)}})
		groesse, dauer = groesse+len(d), dauer+len(d)*60
	}
	media := map[string]any{"metadata": map[string]any{"title": b.titel, "authorName": b.autor}, "numTracks": len(tracks), "duration": dauer, "size": groesse}
	if expanded {
		media["tracks"] = tracks
		media["chapters"] = []any{map[string]any{"id": 0, "start": 0, "end": 420.5, "title": "Der Hafen"}, map[string]any{"id": 1, "start": 420.5, "end": dauer, "title": "Auf See"}}
	}
	return map[string]any{"id": b.id, "mediaType": "book", "isMissing": false, "addedAt": 1766000000000, "media": media}
}

// player answers what the app's player asks, as wer ("" Homes itself); false:
// another path. s.mu is held.
func (s *Server) player(w http.ResponseWriter, r *http.Request, wer string, in map[string]any) bool {
	answer := func(v any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(v) }
	id, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/items/"), "/")
	for _, b := range s.hoerbuecher {
		if r.Method != "GET" || !strings.HasPrefix(r.URL.Path, "/api/items/") || b.id != id {
			continue
		}
		if rest == "" {
			answer(b.json(true))
			return true
		}
		if rest == "cover" {
			w.Header().Set("Content-Type", "image/jpeg")
			w.Write([]byte("bild von " + b.id))
			return true
		}
		for i, d := range b.dateien {
			if rest == "file/"+b.id+"-"+itoa(i) {
				w.Header().Set("Content-Type", "audio/mpeg")
				w.Header().Set("ETag", `"`+rest+`"`)
				http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(d))
				return true
			}
		}
	}
	path, stand := strings.CutPrefix(r.URL.Path, "/api/me/progress/")
	switch {
	case r.URL.Path == "/api/libraries/lib-books/items":
		rows := []any{}
		for _, b := range s.hoerbuecher {
			rows = append(rows, b.json(false))
		}
		answer(map[string]any{"results": rows})
	case r.URL.Path == "/api/me":
		answer(map[string]any{"username": wer, "mediaProgress": s.progress[wer]})
	case r.URL.Path == "/api/api-keys" && wer == "" && r.Method == "GET":
		rows := []any{}
		for k, u := range s.schluessel {
			rows = append(rows, map[string]any{"id": "id-" + k, "name": s.namen[k], "userId": u})
		}
		answer(map[string]any{"apiKeys": rows})
	case r.URL.Path == "/api/api-keys" && wer == "" && in["userId"] == "u0" && s.users[0] == "root":
		http.Error(w, "Forbidden", http.StatusForbidden)
	case r.URL.Path == "/api/api-keys" && wer == "":
		s.n++
		k := "key" + itoa(s.n)
		if s.schluessel == nil {
			s.schluessel, s.namen = map[string]string{}, map[string]string{}
		}
		s.schluessel[k], s.namen[k] = in["userId"].(string), in["name"].(string)
		answer(map[string]any{"apiKey": map[string]any{"id": "id-" + k, "apiKey": k}})
	case strings.HasPrefix(r.URL.Path, "/api/api-keys/id-") && wer == "" && r.Method == "DELETE":
		delete(s.schluessel, strings.TrimPrefix(r.URL.Path, "/api/api-keys/id-"))
	case stand:
		for _, p := range s.progress[wer] {
			if p["libraryItemId"] == path {
				if r.Method == "PATCH" {
					for _, k := range []string{"currentTime", "duration", "isFinished", "lastUpdate"} {
						if v, da := in[k]; da {
							p[k] = v
						}
					}
				}
				answer(p)
				return true
			}
		}
		if r.Method != "PATCH" {
			http.NotFound(w, r)
			return true
		}
		in["libraryItemId"], in["mediaItemType"] = path, "book"
		s.progress[wer] = append(s.progress[wer], in)
	default:
		return false
	}
	return true
}
