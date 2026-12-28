package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/einrichten"
)

// tick is the person's „Ist eingerichtet“ on a module's block, from Homes' own page.
func tick(t *testing.T, cfg StartConfig, name, from string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", EinrichtenPages+name, strings.NewReader(url.Values{"zurueck": {from}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	rec := httptest.NewRecorder()
	Einrichten(cfg).ServeHTTP(rec, req)
	return rec
}

// The person's tick: from Homes' own page only, back where it was
// pressed (a local path), and it holds; a module that is off is no task.
func TestTheTickByHand(t *testing.T) {
	cfg := setupBox(t)
	req := httptest.NewRequest("POST", EinrichtenPages+"fotos", nil)
	req.Header.Set("Remote-User", "anna")
	rec := httptest.NewRecorder()
	bewacht(Einrichten(cfg)).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("a POST from elsewhere: %d", rec.Code)
	}
	if rec := tick(t, cfg, "fotos", "//elsewhere.example"); rec.Header().Get("Location") != "/einrichten/fotos" {
		t.Errorf("back to another site: %q", rec.Header().Get("Location"))
	}
	if s := cfg.Einrichtung.Haken.Von("anna")["fotos"]; s.Wie != einrichten.Hand {
		t.Errorf("kept: %+v", s)
	}
	if rec := tick(t, cfg, "notizen", "/"); rec.Code != http.StatusNotFound {
		t.Errorf("a module without an app: %d", rec.Code)
	}
	cfg.Einrichtung.Haken = einrichten.Open(t.TempDir() + "/gibtsnicht")
	if rec := tick(t, cfg, "kalender", "/kalender"); rec.Code != http.StatusNotFound {
		t.Errorf("the calendar has no setup task: %d", rec.Code)
	}
	if rec := tick(t, cfg, "podcasts", "/podcasts"); rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "ließ sich gerade nicht abhaken") {
		t.Errorf("a tick that cannot be kept: %d %s", rec.Code, rec.Body)
	}
}

// A setup's own page has the steps and the tick; once done the steps alone, for the next device.
func TestTheSetupsOwnPage(t *testing.T) {
	cfg := setupBox(t)
	_, body, _ := familyPage(t, Einrichten, cfg, "GET", "/einrichten/podcasts", "")
	mustContain(t, body, "<h1>Podcasts auf dem Handy einrichten</h1>", "Lade die App „Audiobookshelf“", "Ist eingerichtet")
	tick(t, cfg, "podcasts", "/einrichten/podcasts")
	_, body, _ = familyPage(t, Einrichten, cfg, "GET", "/einrichten/podcasts", "")
	mustContain(t, body, "Lade die App „Audiobookshelf“")
	mustNotContain(t, body, "Ist eingerichtet")
	if code, _, _ := familyPage(t, Einrichten, cfg, "GET", "/einrichten/gibtsnicht", ""); code != http.StatusNotFound {
		t.Errorf("/einrichten/gibtsnicht → %d", code)
	}
}
