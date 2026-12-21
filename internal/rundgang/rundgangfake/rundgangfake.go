// Package rundgangfake is the Rundgang's /intern/hauskarte for the tests and cmd/homesdemo: it wants the key,
// answers the house it holds and its map pictures, and can fail (Status) or be slow (Langsam), as a Rundgang that
// is down or busy.
package rundgangfake

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/rundgang"
)

// Token is the fake's bearer.
const Token = "rundgang-test-key"

// Bild is a map picture: its type and bytes.
type Bild struct {
	Typ   string
	Daten []byte
}

// Server is the fake.
type Server struct {
	*httptest.Server

	mu      sync.Mutex
	haus    rundgang.Haus
	bilder  map[string]Bild
	status  int
	langsam time.Duration
}

// New starts a fake with a house without floors.
func New() *Server {
	s := &Server{bilder: map[string]Bild{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	return s
}

// Client is Homes' client of the fake.
func (s *Server) Client() *rundgang.Client {
	return &rundgang.Client{URL: s.URL, Token: Token, HTTP: s.Server.Client()}
}

// Pfad is where the Rundgang serves vacuum's map karte.
func Pfad(vacuum, karte string) string {
	return "/intern/hauskarte/karte/" + vacuum + "/" + hex.EncodeToString([]byte(karte))
}

// Setze makes the fake answer h from now on.
func (s *Server) Setze(h rundgang.Haus) {
	b, _ := json.Marshal(h)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.haus = rundgang.Haus{}
	_ = json.Unmarshal(b, &s.haus)
}

// Legen keeps b as vacuum's map karte's picture.
func (s *Server) Legen(vacuum, karte string, b Bild) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bilder[Pfad(vacuum, karte)] = b
}

// Status makes every answer this status (0: as it should be).
func (s *Server) Status(code int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = code
}

// Langsam makes every answer wait d first (0: none).
func (s *Server) Langsam(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.langsam = d
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	status, langsam, haus, bild := s.status, s.langsam, s.haus, s.bilder[r.URL.Path]
	s.mu.Unlock()
	if langsam > 0 {
		select {
		case <-time.After(langsam):
		case <-r.Context().Done():
			return
		}
	}
	switch {
	case r.Header.Get("Authorization") != "Bearer "+Token:
		http.Error(w, "Nur Homes fragt hier, mit seinem Schlüssel.", http.StatusUnauthorized)
	case status != 0:
		http.Error(w, "kaputt", status)
	case r.Method != http.MethodGet:
		http.Error(w, "GET", http.StatusMethodNotAllowed)
	case r.URL.Path == "/intern/hauskarte.json":
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(haus)
	case bild.Typ != "":
		w.Header().Set("Content-Type", bild.Typ)
		w.Write(bild.Daten)
	default:
		http.NotFound(w, r)
	}
}
