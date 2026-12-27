package pages

import (
	"net/http/httptest"
	"testing"
)

func TestAbmeldenSendsToAutheliasLogout(t *testing.T) {
	for _, c := range []struct{ public, host, want string }{
		{"https://homes.example.org", "", "https://auth.example.org/logout?rd=https%3A%2F%2Fhomes.example.org%2F"},
		{"https://homes.example.org/", "ignored.test", "https://auth.example.org/logout?rd=https%3A%2F%2Fhomes.example.org%2F"},
		{"https://www.dopp.cloud", "", "https://auth.dopp.cloud/logout?rd=https%3A%2F%2Fwww.dopp.cloud%2F"}, // Homes' address since 2026-11-07
		{"", "homes.dopp.cloud:443", "https://auth.dopp.cloud/logout?rd=https%3A%2F%2Fhomes.dopp.cloud%2F"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/abmelden", nil)
		req.Host = c.host
		Abmelden(c.public)(rec, req)
		if rec.Code != 303 || rec.Header().Get("Location") != c.want {
			t.Errorf("%q/%q: %d %q, want %q", c.public, c.host, rec.Code, rec.Header().Get("Location"), c.want)
		}
	}
	rec := httptest.NewRecorder()
	Abmelden("https://homes.example.org")(rec, httptest.NewRequest("POST", "/abmelden", nil))
	if rec.Code != 405 {
		t.Errorf("POST /abmelden: %d, want 405", rec.Code)
	}
}
