package pages

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/devices"
)

// haus#1: without Caddy's secret nobody reaches a page, however the
// Remote-User header reads.
func TestPagesNeedTheProxySecret(t *testing.T) {
	hit := 0
	h := Wache("s3cret", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit++ }))
	for _, c := range []struct {
		header string
		want   int
	}{{"", 403}, {"wrong", 403}, {"s3cret", 200}} {
		req := httptest.NewRequest("GET", "/box", nil)
		req.Header.Set("Remote-User", "admin")
		if c.header != "" {
			req.Header.Set("X-Homes-Proxy", c.header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Fatalf("header %q → %d, want %d", c.header, rec.Code, c.want)
		}
	}
	if hit != 1 {
		t.Fatalf("the page ran %d times, want 1", hit)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != 200 {
		t.Fatal("healthz must stay free")
	}
	if rec := httptest.NewRecorder(); func() int {
		Wache("", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).ServeHTTP(rec, httptest.NewRequest("GET", "/box", nil))
		return rec.Code
	}() != 403 {
		t.Fatal("an empty secret must not open the pages")
	}
}

// haus#1: the Box page decides nothing — a POST is refused, the page links
// to Laib's inbox.
func TestBoxDecidesNothing(t *testing.T) {
	h := Box(nil, "https://laib.box.test")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/box/inbox/7/approve", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("a verdict through Homes → %d, want 403", rec.Code)
	}
}

// haus#5: the family pairs "the app".
func TestPairingPageSaysApp(t *testing.T) {
	store, err := devices.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/box/geraete", strings.NewReader("name=Pixel"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Remote-Groups", "admins")
	rec := httptest.NewRecorder()
	Geraete(store, "https://homes.example", StartConfig{}).ServeHTTP(rec, req)
	if body := rec.Body.String(); !strings.Contains(body, "In der App") {
		t.Fatalf("the pairing page names the app:\n%s", body)
	}
}

// What the guard adds to every page: a change only by a person on Homes'
// own page — a neighbour on the same domain is another site — and the
// headers that keep it out of foreign frames.
func TestWacheHeadersAndOrigin(t *testing.T) {
	hit := 0
	h := bewacht(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit++ }))
	for _, c := range []struct {
		method, user, site, origin string
		want                       int
	}{
		{"GET", "anna", "cross-site", "", 200}, {"GET", "", "", "", 200}, // a link leads here
		{"POST", "anna", "same-origin", "", 200}, {"POST", "anna", "", "https://homes.box.test", 200},
		{"POST", "", "same-origin", "", 403}, {"POST", "anna", "cross-site", "", 403}, {"POST", "anna", "same-site", "", 403},
		{"POST", "anna", "none", "", 403}, {"POST", "anna", "", "https://apps.box.test", 403}, {"POST", "anna", "", "null", 403},
		{"POST", "anna", "", "", 403}, {"DELETE", "anna", "cross-site", "https://homes.box.test", 403},
	} {
		req := httptest.NewRequest(c.method, "https://homes.box.test/pair-device", nil)
		for k, v := range map[string]string{"Remote-User": c.user, "Sec-Fetch-Site": c.site, "Origin": c.origin} {
			if v != "" {
				req.Header.Set(k, v)
			}
		}
		rec, before := httptest.NewRecorder(), hit
		h.ServeHTTP(rec, req)
		if rec.Code != c.want || (hit > before) != (c.want == 200) {
			t.Errorf("%+v → %d", c, rec.Code)
		}
		if g := rec.Header(); g.Get("Content-Security-Policy") != "frame-ancestors 'self'" || g.Get("X-Content-Type-Options") != "nosniff" || g.Get("Referrer-Policy") != "same-origin" {
			t.Errorf("%+v: headers %v", c, g)
		}
	}
}

// A body that never comes is let go; one read in time leaves no deadline
// behind, so a long answer (a stream, a turn of the Bote) goes on.
func TestLesefrist(t *testing.T) {
	old := leseZeit
	leseZeit = 200 * time.Millisecond
	t.Cleanup(func() { leseZeit = old })
	srv := httptest.NewServer(Lesefrist(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/abgewiesen" { // answers without reading, as a missing token does
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if _, err := io.ReadAll(r.Body); err != nil {
			w.WriteHeader(http.StatusRequestTimeout)
			return
		}
		select {
		case <-r.Context().Done():
		case <-time.After(3 * leseZeit):
			w.Write([]byte("fertig"))
		}
	})))
	t.Cleanup(srv.Close)
	for path, want := range map[string]string{"/abgewiesen": "401", "/liest": "408"} {
		c, err := net.Dial("tcp", srv.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(c, "POST %s HTTP/1.1\r\nHost: x\r\nContent-Length: 1000\r\n\r\n", path)
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		got, err := io.ReadAll(c) // to its end: the server closed it
		c.Close()
		if err != nil || !strings.Contains(string(got), want) {
			t.Errorf("%s: %q %v", path, got, err)
		}
	}
	res, err := http.Post(srv.URL+"/liest", "text/plain", strings.NewReader("da"))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if b, _ := io.ReadAll(res.Body); string(b) != "fertig" {
		t.Errorf("a long answer after its body: %d %q", res.StatusCode, b)
	}
}
