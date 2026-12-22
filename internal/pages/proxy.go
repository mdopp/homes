package pages

import (
	"crypto/subtle"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/mdopp/homes/internal/texte"
)

// Wache is the one guard before every page (a page checks none of this
// itself):
//   - only with the secret Caddy adds as X-Homes-Proxy (ADR 0012 §3): Homes'
//     port is on the host's loopback, which every host-network container
//     shares, and Remote-User is just a header — without the secret nobody is
//     anybody. /healthz is free.
//   - what changes something (any method but GET and HEAD) only for a person
//     and only from Homes' own page (haus#35): another site, a neighbour on
//     the same domain included, cannot act with the family's session.
//   - no other site shows a page in a frame, guesses at its type or learns
//     its address.
func Wache(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		got := r.Header.Get("X-Homes-Proxy")
		if secret == "" || subtle.ConstantTimeCompare([]byte(got), []byte(secret)) != 1 {
			http.Error(w, "nur über den Proxy der Box", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "frame-ancestors 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		if r.Method != http.MethodGet && r.Method != http.MethodHead && (r.Header.Get("Remote-User") == "" || herkunft(r) != eigene) {
			http.Error(w, texte.Von(r).T("seite.fremd"), http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Where a request that changes something comes from.
const (
	ungesagt = iota // the browser says neither: too old, or no browser
	eigene          // this very origin
	andere          // another site, or another host of the same domain
)

// herkunft reads Sec-Fetch-Site or, from a browser too old to send it, the
// Origin.
func herkunft(r *http.Request) int {
	is := func(own bool) int {
		if own {
			return eigene
		}
		return andere
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" {
		return is(site == "same-origin")
	}
	if o := r.Header.Get("Origin"); o != "" {
		u, err := url.Parse(o)
		return is(err == nil && u.Host != "" && u.Host == r.Host)
	}
	return ungesagt
}

// Lesefrist gives every request's body a time to arrive: 30 seconds and one
// more per 32 KB it announces, so a slow phone's photo comes through and a
// connection that sends nothing is let go. An upload that knows better sets
// its own deadline. Once the body is read there is none: a stream or a long
// answer goes on (http.Server's ReadTimeout would end it).
func Lesefrist(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength != 0 {
			rc := http.NewResponseController(w)
			rc.SetReadDeadline(time.Now().Add(leseZeit + time.Duration(max(r.ContentLength, 0)>>15)*time.Second))
			r.Body = &gelesen{r.Body, rc}
		}
		next.ServeHTTP(w, r)
	})
}

var leseZeit = 30 * time.Second

// gelesen is a body that lifts its deadline at its end.
type gelesen struct {
	io.ReadCloser
	rc *http.ResponseController
}

func (g *gelesen) Read(p []byte) (int, error) {
	n, err := g.ReadCloser.Read(p)
	if err == io.EOF {
		g.rc.SetReadDeadline(time.Time{})
	}
	return n, err
}
