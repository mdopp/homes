package musicbrainz

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
)

// A band by its name, the exact one before a likelier other; busy twice is
// asked again; one it does not know is ErrNichts.
func TestBand(t *testing.T) {
	n, body := 0, `{"artists":[{"id":"o","name":"Moos & Farn","score":100},{"id":"m","name":"MOOS","score":80}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n++; n < 3 {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	defer srv.Close()
	c := &Client{Base: srv.URL, Fetch: abruf.Fetcher{AllowPrivate: true}, Pause: time.Millisecond}
	if name, id, err := c.Band(context.Background(), "moos"); name != "MOOS" || id != "m" || err != nil {
		t.Fatalf("%q %q %v", name, id, err)
	}
	body = `{"recordings":[{"id":"r1","title":"Eins"}]}`
	if m, err := c.Titel(context.Background(), []string{"r1", "r2"}); err != nil || len(m) != 1 || m["r1"] != "Eins" {
		t.Errorf("titles %v %v", m, err)
	}
	body = `{"artists":[{"id":"m","name":"Moos","aliases":[{"name":"Das Moos"}]}]}`
	if m, err := c.Namen(context.Background(), []string{"m", "weg"}); err != nil || len(m) != 1 || strings.Join(m["m"], ",") != "Moos,Das Moos" {
		t.Errorf("names %v %v", m, err)
	}
	body = `{"artists":[{"id":"x","name":"Etwas","score":40}]}`
	if _, _, err := c.Band(context.Background(), "moos"); !errors.Is(err, ErrNichts) {
		t.Errorf("unknown: %v", err)
	}
}
