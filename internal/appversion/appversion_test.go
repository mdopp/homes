package appversion

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
)

func TestLesen(t *testing.T) {
	antwort := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, antwort)
	}))
	defer srv.Close()
	q := New(abruf.Fetcher{AllowPrivate: true})
	if q.Adresse != "https://api.github.com/repos/mdopp/homes-android/releases/latest" {
		t.Fatalf("asks %s", q.Adresse)
	}
	q.Adresse = srv.URL
	for _, f := range []struct{ body, want string }{
		{`{"tag_name":"v4.1.47","assets":[{"name":"app-release.apk"}]}`, "4.1.47"},
		{`{"tag_name":"v4.1.47","assets":[]}`, ""}, // published, its file not there yet
		{`{"tag_name":"v4.1.48-dev.1050","assets":[{"name":"app-release.apk"}]}`, ""},
		{`{"tag_name":"v4.1.47","prerelease":true,"assets":[{"name":"app-release.apk"}]}`, ""},
		{`{"message":"API rate limit exceeded"}`, ""},
		{`<html>`, ""},
	} {
		antwort = f.body
		got, err := q.lesen(t.Context())
		if got != f.want || (err == nil) != (f.want != "") {
			t.Errorf("%s: %q, %v", f.body, got, err)
		}
	}
}

// Asked by many it goes out once, answers at once, and keeps what it knew
// when GitHub is silent.
func TestNeuesteNeverWaitsAndAsksRarely(t *testing.T) {
	if (*Quelle)(nil).Neueste() != "" {
		t.Error("none is none")
	}
	var n atomic.Int32
	still := atomic.Bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		if still.Load() {
			w.WriteHeader(503)
			return
		}
		io.WriteString(w, `{"tag_name":"v4.1.47","assets":[{"name":"app-release.apk"}]}`)
	}))
	defer srv.Close()
	jetzt := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	q := &Quelle{Adresse: srv.URL, Fetch: abruf.Fetcher{AllowPrivate: true}, Now: func() time.Time { return jetzt }}
	warte := func(fragen int32, naech time.Duration) {
		t.Helper()
		for range 500 {
			q.mu.Lock()
			ok := n.Load() == fragen && q.naech.Equal(jetzt.Add(naech))
			q.mu.Unlock()
			if ok {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("asked %d times, want %d", n.Load(), fragen)
	}
	if v := q.Neueste(); v != "" {
		t.Errorf("knows %q before it asked", v)
	}
	warte(1, gilt)
	for range 5 {
		if v := q.Neueste(); v != "4.1.47" {
			t.Errorf("says %q", v)
		}
	}
	if n.Load() != 1 {
		t.Errorf("asked %d times within six hours", n.Load())
	}
	still.Store(true)
	jetzt = jetzt.Add(gilt)
	q.Neueste()
	warte(2, nochmal)
	if v := q.Neueste(); v != "4.1.47" {
		t.Errorf("GitHub silent: %q", v)
	}
}
