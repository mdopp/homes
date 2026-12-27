package appversion

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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
	if q.Adresse != "https://api.github.com/repos/mdopp/homes-android/releases" {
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
			ok := n.Load() == fragen && q.neu.naech.Equal(jetzt.Add(naech))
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

// The test versions: the newest of any kind whose file is there.
func TestVorab(t *testing.T) {
	antwort := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.String() != "/?per_page=5" {
			t.Errorf("asks %s", r.URL)
		}
		io.WriteString(w, antwort)
	}))
	defer srv.Close()
	q := &Quelle{Adresse: srv.URL + "/", Fetch: abruf.Fetcher{AllowPrivate: true}, Now: time.Now}
	const da = `"assets":[{"name":"app-release.apk"}]`
	for _, f := range []struct{ body, want string }{
		{`[{"tag_name":"v4.1.48-dev.1121","prerelease":true,` + da + `},{"tag_name":"v4.1.47",` + da + `}]`, "4.1.48-dev.1121"},
		{`[{"tag_name":"v4.1.48-dev.1122","assets":[]},{"tag_name":"v4.1.48-dev.1121",` + da + `}]`, "4.1.48-dev.1121"}, // still being built
		{`[{"tag_name":"v4.1.48",` + da + `},{"tag_name":"v4.1.48-dev.1130",` + da + `}]`, "4.1.48"},
		{`[{"tag_name":"probe",` + da + `}]`, ""},
		{`[]`, ""},
		{`{"message":"API rate limit exceeded"}`, ""},
	} {
		antwort = f.body
		if got, err := q.lesenVorab(t.Context()); got != f.want || (err == nil) != (f.want != "") {
			t.Errorf("%s: %q, %v", f.body, got, err)
		}
	}
	if (*Quelle)(nil).Vorab() != "" {
		t.Error("none is none")
	}
}

// A newer release is told, the first one known is not: a restart tells nobody anything.
func TestNeu(t *testing.T) {
	var mu sync.Mutex
	tag := "v4.1.47"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		io.WriteString(w, `{"tag_name":"`+tag+`","assets":[{"name":"app-release.apk"}]}`)
	}))
	defer srv.Close()
	now, gesagt := time.Now(), make(chan struct{}, 9)
	q := &Quelle{Adresse: srv.URL, Fetch: abruf.Fetcher{AllowPrivate: true}, Neu: func() { gesagt <- struct{}{} }}
	q.Now = func() time.Time { return now }
	bis := func(v string) {
		t.Helper()
		for range 300 {
			if q.Neueste() == v {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("never %s", v)
	}
	weiter := func() { q.mu.Lock(); now = now.Add(2 * time.Hour); q.mu.Unlock() }
	bis("4.1.47")
	mu.Lock()
	tag = "v4.1.48"
	mu.Unlock()
	weiter()
	bis("4.1.48")
	select {
	case <-gesagt:
	case <-time.After(3 * time.Second):
		t.Fatal("a newer one was not told")
	}
	if len(gesagt) > 0 {
		t.Error("told more than once")
	}
}

// The box looks by itself: whoever opens the app first has the answer.
func TestLaufen(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const one = `{"tag_name":"v4.1.47","assets":[{"name":"app-release.apk"}]}`
		io.WriteString(w, map[bool]string{true: one, false: "[" + one + "]"}[strings.HasSuffix(r.URL.Path, "/latest")])
	}))
	defer srv.Close()
	q := &Quelle{Adresse: srv.URL, Fetch: abruf.Fetcher{AllowPrivate: true}, Now: time.Now}
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { q.Laufen(ctx, time.Hour); close(done) }()
	for range 200 {
		q.mu.Lock()
		da := q.neu.version == "4.1.47" && q.vorab.version == "4.1.47"
		q.mu.Unlock()
		if da {
			stop()
			<-done
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("nobody asked, nothing known")
}
