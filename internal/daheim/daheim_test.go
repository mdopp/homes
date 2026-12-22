package daheim

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
)

// Home is what Caddy's LAN rule calls so, by Caddy's own word alone: no
// address, more than one header, or nothing readable is outside, and what a
// client writes before Caddy's word does not count.
func TestZuhause(t *testing.T) {
	for _, c := range []struct {
		xff  []string
		want bool
	}{
		{[]string{"192.168.178.20"}, true}, {[]string{"10.8.0.2"}, true}, {[]string{"172.16.0.9"}, true}, {[]string{"172.31.255.1"}, true},
		{[]string{"fd12:3456::1"}, true}, {[]string{"::ffff:192.168.1.5"}, true}, {[]string{"127.0.0.1"}, true}, {[]string{"::1"}, true},
		{nil, false}, {[]string{""}, false}, {[]string{"unbekannt"}, false}, {[]string{"192.168.178.20:4711"}, false},
		{[]string{"203.0.113.9"}, false}, {[]string{"172.32.0.1"}, false}, {[]string{"100.64.1.2"}, false}, {[]string{"169.254.1.1"}, false},
		{[]string{"2003:c0:1:2::20"}, false}, {[]string{"fe80::1"}, false}, {[]string{"64:ff9b::c0a8:b214"}, false},
		{[]string{"192.168.178.20, 203.0.113.9"}, false}, {[]string{"203.0.113.9, 192.168.178.20"}, true},
		{[]string{"192.168.178.20", "203.0.113.9"}, false}, {[]string{"203.0.113.9", "192.168.178.20"}, false},
	} {
		r := httptest.NewRequest("POST", "/napi/ha/call", nil)
		for _, x := range c.xff {
			r.Header.Add("X-Forwarded-For", x)
		}
		for _, h := range []string{"Forwarded", "X-Real-IP", "X-Client-IP", "True-Client-IP", "CF-Connecting-IP"} { // no one's word
			r.Header.Set(h, "192.168.178.20")
		}
		if Zuhause(r) != c.want {
			t.Errorf("%q: at home %v", c.xff, !c.want)
		}
		err := Pruefen(NachAdresse(r))
		if (err == nil) != c.want || !c.want && !errors.Is(err, ErrDraussen) {
			t.Errorf("%q: %v", c.xff, err)
		}
	}
}

// Without a permission nothing acts; only a refusal somebody asked for counts.
func TestPruefen(t *testing.T) {
	if Pruefen(context.Background()) == nil || Pruefen(Erlaubt(context.Background())) != nil {
		t.Error("no permission acts, or a given one does not")
	}
	ctx := NachAdresse(httptest.NewRequest("GET", "/", nil))
	if Abgewiesen(ctx) || Abgewiesen(context.Background()) {
		t.Error("refused before anything was asked")
	}
	sub, cancel := context.WithCancel(ctx)
	defer cancel()
	if Pruefen(sub) == nil || !Abgewiesen(ctx) {
		t.Error("the refusal does not show")
	}
}
