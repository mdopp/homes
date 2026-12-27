package charts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mdopp/homes/internal/abruf"
)

func TestDeutschland(t *testing.T) {
	body := `{"feed":{"results":[{"artistName":"Glasperlen","id":"7","name":"Erstes Lied","kind":"songs"}]}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.String() != "/api/v2/de/music/most-played/50/songs.json" {
			t.Errorf("asked %s", r.URL)
		}
		w.Write([]byte(body))
	}))
	defer srv.Close()
	c := New(abruf.Fetcher{AllowPrivate: true})
	c.Base = srv.URL
	if ls, err := c.Deutschland(context.Background()); err != nil || len(ls) != 1 || ls[0] != (Lied{"7", "Erstes Lied", "Glasperlen"}) {
		t.Fatalf("%v %v", ls, err)
	}
	body = "<html>busy"
	if _, err := c.Deutschland(context.Background()); err == nil {
		t.Error("no error for a page")
	}
}
