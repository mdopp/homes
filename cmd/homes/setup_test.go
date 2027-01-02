package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/haapp"
)

// Homes Setup is there only when it is switched on, behind Homes' own login,
// for an admin, and looks and acts only at home.
func TestHomesSetup(t *testing.T) {
	f := hafake.New("tok")
	defer f.Close()
	s := leafSite(t)
	s.proxySecret, s.publicURL, s.haPublic, s.dataDir = "vorn", "https://www.example.org", "https://home.example.org", t.TempDir()
	s.napi.HA = &ha.Client{URL: f.URL, Token: "tok"}
	s.napi.Einrichtung.Admins = einrichten.OpenAdmins(t.TempDir())
	wohin := func() string {
		for _, p := range haMenue(s) {
			if p.Pfad == "homes-setup" {
				return p.Link
			}
		}
		return ""
	}
	frag := func(art, pfad, gruppen, von, body string) (int, string) {
		r := httptest.NewRequest(art, "https://www.example.org"+pfad, strings.NewReader(body))
		for k, v := range map[string]string{"X-Homes-Proxy": "vorn", "Remote-User": "anna", "Remote-Groups": gruppen, "X-Forwarded-For": von, "Content-Type": "application/json", "Sec-Fetch-Site": "same-origin"} {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		routes(s).ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	s.napi.Einrichtung.SahAdmin("anna", true)
	s.napi.Validate = func(_ context.Context, b string) bool { return b == "a" || b == "b" }
	s.napi.Whoami = func(b string) (string, bool) { return map[string]string{"a": "anna", "b": "ben"}[b], true }
	zeile := func(wer string) bool { // the row behind the app's gear
		r := httptest.NewRequest("GET", "https://www.example.org/napi/kann", nil)
		r.Header.Set("Authorization", "Bearer "+wer)
		w := httptest.NewRecorder()
		routes(s).ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal("kann:", w.Code, w.Body)
		}
		return strings.Contains(w.Body.String(), `"homes-setup"`)
	}
	const hier, weg, alle = "192.168.1.20", "203.0.113.9", "family,admins"
	if n := len(homesSetup(s)); n != 0 || wohin() != "https://www.example.org/box/haushalt" {
		t.Error("not switched on:", n, wohin())
	}
	if zeile("a") {
		t.Error("the app's row, and it is not switched on")
	}
	t.Setenv("HOMES_SETUP", "on")
	if !zeile("a") || zeile("b") {
		t.Error("the app's row: an admin's, and only theirs", zeile("a"), zeile("b"))
	}
	if wohin() != "https://www.example.org/box/setup/" {
		t.Error("the menu's entry:", wohin())
	}
	if c, b := frag("GET", "/box/setup/", alle, hier, ""); c != 200 || !strings.Contains(b, "/box/personen") || !strings.Contains(b, `data-ha="https://home.example.org/config/`) {
		t.Error(c, b)
	}
	if c, b := frag("GET", "/box/setup/stand", alle, hier, ""); c != 200 || !strings.Contains(b, `"stand":"weg"`) {
		t.Error("what waits, and no music offered where Laib decides:", c, b)
	}
	if c, b := frag("POST", "/box/setup/tun", alle, hier, `{"tun":"musik"}`); c != 400 {
		t.Error("music:", c, b)
	}
	if c, b := frag("POST", "/box/setup/tun", alle, weg, `{"tun":"keinraum","id":"x"}`); c != 409 {
		t.Error("from outside:", c, b)
	}
	if c, _ := frag("GET", "/box/setup/stand", "family", hier, ""); c != http.StatusSeeOther {
		t.Error("a family member looks:", c)
	}
	if c, _ := frag("POST", "/box/setup/tun", "family", hier, `{"tun":"keinraum","id":"x"}`); c != 403 {
		t.Error("a family member acts:", c)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "http://homes:8653/box/setup/stand", nil)
	r.Header.Set("X-Homes-Schluessel", "k")
	haapp.Bruecke{Key: "k", Secret: "vorn", Wer: func(string, string) string { return "anna" }, Weiter: routes(s)}.ServeHTTP(w, r)
	if w.Code == 200 {
		t.Error("through Home Assistant's menu:", w.Code)
	}
	s.haPublic = ""
	if len(homesSetup(s)) != 0 {
		t.Error("no address of Home Assistant: its links would lead nowhere")
	}
}
