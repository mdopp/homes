package abruf

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"
)

// The owner, 2026-10-25: "es gibt zu wenig Infos warum es nicht geht" — a
// page that does not answer says why: the name, the way, the time.
func TestNoAnswerSaysWhy(t *testing.T) {
	ctx := context.Background()
	u, _ := url.Parse("https://gibt-es-nicht.invalid/rezept")
	_, _, err := Fetcher{}.Fetch(ctx, u)
	if !errors.Is(err, ErrNoAnswer) || !strings.Contains(err.Error(), "gibt-es-nicht.invalid") || !strings.Contains(err.Error(), "nicht") {
		t.Errorf("no such name: %v", err)
	}
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}))
	defer slow.Close()
	su, _ := url.Parse(slow.URL)
	_, _, err = Fetcher{AllowPrivate: true, Wait: 50 * time.Millisecond}.Fetch(ctx, su)
	if !errors.Is(err, ErrNoAnswer) || !strings.Contains(err.Error(), "nicht rechtzeitig") {
		t.Errorf("slow: %v", err)
	}
	closed := httptest.NewServer(http.NotFoundHandler())
	cu, _ := url.Parse(closed.URL)
	closed.Close()
	_, _, err = Fetcher{AllowPrivate: true}.Fetch(ctx, cu)
	if !errors.Is(err, ErrNoAnswer) || !strings.Contains(err.Error(), "kommt nicht zu 127.0.0.1 durch") {
		t.Errorf("no way: %v", err)
	}
}

// Only the internet is fetched, whatever a name says it is: a name that
// points into the house is refused where its address is known, on the way
// there and after a redirect too.
func TestOnlyTheInternet(t *testing.T) {
	for a, want := range map[string]bool{
		"93.184.216.34": true, "8.8.8.8": true, "::ffff:8.8.8.8": true,
		"127.0.0.1": false, "::1": false, "10.0.0.1": false, "172.16.3.4": false, "192.168.178.1": false, "::ffff:192.168.178.1": false,
		"169.254.169.254": false, "100.64.1.2": false, "0.0.0.0": false, "0.1.2.3": false, "192.0.0.8": false, "198.18.0.1": false, "224.0.0.1": false,
		"255.255.255.255": false, "fd00::1": false, "fe80::1": false,
		"64:ff9b::c0a8:b201": false, "2002:c0a8:b201::1": false, "2606:2800:220:1::1": false, // IPv6: a house's device has a public one too
	} {
		ip := netip.MustParseAddr(a)
		if public(ip) != want {
			t.Errorf("%s: public %v", a, !want)
		}
		if want {
			continue
		}
		f := Fetcher{Wait: 2 * time.Second, Lookup: func(context.Context, string) ([]netip.Addr, error) { return []netip.Addr{ip}, nil }}
		u, _ := url.Parse("http://seite.example/rezept")
		if _, _, err := f.Fetch(context.Background(), u); !errors.Is(err, ErrPrivate) {
			t.Errorf("a name that is %s: %v", a, err)
		}
	}
	for _, z := range []string{"file:///etc/passwd", "ftp://seite.example/", "http://anna:pw@seite.example/"} { // where a redirect may not lead
		u, _ := url.Parse(z)
		if err := (Fetcher{}).client().CheckRedirect(&http.Request{URL: u}, nil); !errors.Is(err, ErrNoAddress) {
			t.Errorf("a redirect to %s: %v", z, err)
		}
	}
}
