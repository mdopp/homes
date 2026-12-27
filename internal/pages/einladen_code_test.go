package pages

import (
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/devices"
)

var miaWartet = []map[string]any{{"user": "mia", "name": "Mia Muster", "email": "mia@example.org", "invited_at": "2026-12-27T10:00:00Z"}}

func einladeSeite(t *testing.T, f *inviteLaib, store *devices.Store, form url.Values) string {
	t.Helper()
	h := bewachtAdmin(Einladen(BoxConfig{Laib: f.client(t), Devices: store, Origin: "https://www.box.test"}))
	return post(t, h, "/box/einladen", form, "core", map[string]string{"Remote-Groups": "admins"}).Body.String()
}

// Inviting shows the code at once, and „Code zeigen“ a new one; the page
// hears of the phone that came with it.
func TestEinladenZeigtDenCode(t *testing.T) {
	store, _ := devices.Open(t.TempDir())
	f := &inviteLaib{reply: map[string]any{"user": "mia", "mailed": true, "expires": "24h"}, pending: miaWartet}
	for name, form := range map[string]url.Values{
		"invited": {"vorname": {"Mia"}, "email": {"mia@example.org"}},
		"again":   {"tun": {"code"}, "benutzer": {"mia"}},
	} {
		page := einladeSeite(t, f, store, form)
		for _, w := range []string{"Code für Mia", "<svg role=img", "ohne Passwort", "10 Minuten", "Code zeigen"} {
			if !strings.Contains(page, w) {
				t.Errorf("%s: the page lacks %q", name, w)
			}
		}
		if strings.Contains(page, "code=") { // only drawn, never written out
			t.Errorf("%s: the code stands on the page as text", name)
		}
	}
	page := einladeSeite(t, f, store, url.Values{"tun": {"code"}, "benutzer": {"mia"}})
	seit := regexp.MustCompile(`data-seit=(\d+)`).FindStringSubmatch(page)
	if seit == nil {
		t.Fatal("no data-seit")
	}
	frage := func(seit string) string {
		rec := httptest.NewRecorder()
		Einladen(BoxConfig{Devices: store}).ServeHTTP(rec, httptest.NewRequest("GET", "/box/einladen?dabei=mia&seit="+seit, nil))
		return rec.Body.String()
	}
	if got := frage(seit[1]); !strings.Contains(got, "false") {
		t.Errorf("before the phone: %s", got)
	}
	if _, _, err := store.Einloesen(store.Einladen("Handy von Mia", "mia"), ""); err != nil {
		t.Fatal(err)
	}
	if got := frage(seit[1]); !strings.Contains(got, "true") {
		t.Errorf("after the phone: %s", got)
	}
	if got := frage(""); !strings.Contains(got, "false") {
		t.Errorf("without a time: %s", got)
	}
}

// Nobody gets into an account in use this way: Laib does not list the person
// as waiting for a password, so there is no code.
func TestEinladenKeinCodeFuerEinBenutztesKonto(t *testing.T) {
	store, _ := devices.Open(t.TempDir())
	page := einladeSeite(t, &inviteLaib{pending: miaWartet}, store, url.Values{"tun": {"code"}, "benutzer": {"anna"}})
	if !strings.Contains(page, saysCodeNein) || strings.Contains(page, "Code für") && strings.Contains(page, "<svg role=img") {
		t.Fatalf("a code for an account in use:\n%s", page)
	}
}
