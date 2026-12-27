// Package feedfake is a publisher's server for the tests and the demo:
// podcasts by their feed's path, each with five old episodes ("Folge 1" to
// "Folge 5", the newest last, as feeds often have them), and what a test adds.
package feedfake

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

// Server is the publisher.
type Server struct {
	*httptest.Server
	mu    sync.Mutex
	feeds map[string]*feed
	n     int
	Mal   int // how often a feed was read
}

type feed struct{ titel, folgen string }

// New starts it without a podcast.
func New() *Server {
	s := &Server{feeds: map[string]*feed{}}
	s.Server = httptest.NewServer(s)
	return s
}

// ServeHTTP answers the feeds.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.feeds[r.URL.Path]
	if f == nil {
		http.NotFound(w, r)
		return
	}
	s.Mal++
	w.Header().Set("Content-Type", "application/rss+xml")
	fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?><rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>%s</title>%s</channel></rss>`, xmlText(f.titel), f.folgen)
}

func xmlText(t string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(t))
	return b.String()
}

// Add puts a podcast at path and answers its feed's address.
func (s *Server) Add(path, titel string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := &feed{titel: titel}
	for i := 1; i <= 5; i++ {
		f.folgen += folge(fmt.Sprintf("Folge %d", i), "", fmt.Sprint(i), time.UnixMilli(1_700_000_000_000+int64(i)*86_400_000))
	}
	s.feeds[path] = f
	return s.URL + path
}

// Folge adds an episode published at am.
func (s *Server) Folge(path, titel, text string, am time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
	s.feeds[path].folgen += folge(titel, text, fmt.Sprintf("neu%d", s.n), am)
}

func folge(titel, text, datei string, am time.Time) string {
	return fmt.Sprintf(`<item><title>%s</title><itunes:title>kurz</itunes:title><description>%s</description><guid>%s</guid><pubDate>%s</pubDate><enclosure url="https://example.org/%s.mp3" type="audio/mpeg" length="1"/></item>`,
		xmlText(titel), xmlText(text), datei, am.Format(time.RFC1123Z), datei)
}
