package listenbrainz

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mdopp/homes/internal/abruf"
)

// Only the band's id goes out; the nearest is 1, the others by their score.
func TestAehnlich(t *testing.T) {
	body := `[{"artist_mbid":"n","name":"Nah","score":200},{"artist_mbid":"f","name":"Fern","score":50},{"artist_mbid":"x","name":"Selbst","score":9}]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query(); r.URL.Path != "/similar-artists/json" || q.Get("artist_mbids") != "x" || len(q) != 2 {
			t.Errorf("asked %s", r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	defer srv.Close()
	c := &Client{Base: srv.URL, Fetch: abruf.Fetcher{AllowPrivate: true}}
	bs, err := c.Aehnlich(context.Background(), "x")
	if err != nil || len(bs) != 2 || bs[0] != (Band{"n", "Nah", 1}) || bs[1].Naehe != 0.25 {
		t.Fatalf("%v %v", bs, err)
	}
	body = `{"x":[{"recording_mbid":"b","total_listen_count":5},{"recording_mbid":"a","total_listen_count":9}],"y":[{"recording_mbid":"c","total_listen_count":99}]}`
	lieder := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/1/lb-radio/artist/x" || r.URL.Query().Get("max_similar_artists") != "0" {
			t.Errorf("asked %s", r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	defer lieder.Close()
	c.API = lieder.URL
	if ids, err := c.MeistGehoert(context.Background(), "x"); err != nil || len(ids) != 2 || ids[0] != "a" {
		t.Errorf("songs %v %v", ids, err)
	}
	body = "<html>busy"
	if _, err := c.Aehnlich(context.Background(), "x"); err == nil {
		t.Error("no error for a page")
	}
}
