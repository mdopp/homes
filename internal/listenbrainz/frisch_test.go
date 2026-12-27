package listenbrainz

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mdopp/homes/internal/abruf"
)

// The whole list, the same for everybody: no band's id goes out.
func TestFrisch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/1/explore/fresh-releases/" || r.URL.RawQuery != "days=14&future=false&past=true&sort=release_date" {
			t.Errorf("asked %s", r.URL)
		}
		w.Write([]byte(`{"payload":{"releases":[{"artist_credit_name":"Glasperlen","artist_mbids":["g"],"release_name":"Neu","release_date":"2026-12-18","release_group_mbid":"r"}]}}`))
	}))
	defer srv.Close()
	c := &Client{API: srv.URL, Fetch: abruf.Fetcher{AllowPrivate: true}}
	if ns, err := c.Frisch(context.Background()); err != nil || len(ns) != 1 || ns[0].Titel != "Neu" || ns[0].MBIDs[0] != "g" || ns[0].Art != "" {
		t.Fatalf("%v %v", ns, err)
	}
}
