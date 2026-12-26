package lrclib

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mdopp/homes/internal/abruf"
)

// Band, title and length go out and nothing else; words with times come before
// those without, a song it does not know is no error, one it cannot answer is.
func TestText(t *testing.T) {
	antwort := map[string]string{
		"Mit":   `{"syncedLyrics":"[00:12.50] Leinen los\n[ar: Nordlicht]\n[01:02.00]\n","plainLyrics":"x"}`,
		"Ohne":  `{"syncedLyrics":null,"plainLyrics":"Leinen los\n\nAhoi\n"}`,
		"Still": `{"instrumental":true,"syncedLyrics":null,"plainLyrics":null}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/api/get" || q.Get("artist_name") != "Nordlicht" || q.Get("duration") != "200" || len(q) != 3 {
			t.Errorf("asked %s", r.URL)
		}
		switch b := antwort[q.Get("track_name")]; {
		case b != "":
			w.Write([]byte(b))
		case q.Get("track_name") == "Fremd":
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	defer srv.Close()
	c := &Client{Base: srv.URL, Fetch: abruf.Fetcher{AllowPrivate: true}}
	frage := func(titel string) []Zeile {
		zs, err := c.Text(context.Background(), "Nordlicht", titel, 199.6)
		if err != nil {
			t.Fatal(titel, err)
		}
		return zs
	}
	if zs := frage("Mit"); len(zs) != 2 || *zs[0].Ab != 12.5 || zs[0].Text != "Leinen los" || *zs[1].Ab != 62 {
		t.Errorf("with times: %+v", zs)
	}
	if zs := frage("Ohne"); len(zs) != 3 || zs[0].Ab != nil || zs[2].Text != "Ahoi" {
		t.Errorf("without times: %+v", zs)
	}
	if a, b := frage("Still"), frage("Fremd"); len(a)+len(b) != 0 {
		t.Errorf("none: %v %v", a, b)
	}
	if _, err := c.Text(context.Background(), "Nordlicht", "Voll", 199.6); err == nil {
		t.Error("a refusal is not „no words“")
	}
}
