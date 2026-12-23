package pages

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// haus#61, owner 2026-12-06: who is signed in and Abmelden are the
// gear's last line (owner 2026-12-23), quiet, for everyone; no other page carries them (there is no
// Mehr any more). /abmelden sends to Authelia's logout beside Homes, and
// the login afterwards returns to Homes.
func TestAbmeldenOnStart(t *testing.T) {
	for _, groups := range []string{"family", "admins"} {
		_, body, _ := familyPage(t, Zahnrad, StartConfig{}, "GET", ZahnradPath, groups)
		mustContain(t, body, `<p class=konto>Angemeldet als <span class=wer>anna</span> · <a href=/abmelden>Abmelden</a></p>`)
		_, body, _ = familyPage(t, Raeume, StartConfig{}, "GET", "/raeume", groups)
		mustNotContain(t, body, "class=konto", "/abmelden")
	}
	req := httptest.NewRequest("GET", "/start", nil)
	req.Header.Set("Remote-User", `<x>`)
	if got := kontoZeile(req); strings.Contains(got, "<x>") {
		t.Errorf("the account is not escaped: %s", got)
	}
	if got := kontoZeile(httptest.NewRequest("GET", "/start", nil)); got != "" {
		t.Errorf("nobody signed in, yet %q", got)
	}
}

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
