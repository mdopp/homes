package pages

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// laib#1429: Laib's „Mit der Box besprechen“ in a browser without the app
// leads an admin (the owner and another admin alike) to the app's link for
// the entry and back to the decision; anyone else gets the admins'
// sentence; the Aufträge off or a number no entry can have is a 404. The
// page files nothing: the app does, with the admin's tap.
func TestAuftragBesprechenPerViewer(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(AuftragBesprechenPath, AuftragBesprechen(StartConfig{Auftraege: true, LaibURL: "https://laib.example.org/"}))
	off := http.NewServeMux()
	off.HandleFunc(AuftragBesprechenPath, AuftragBesprechen(StartConfig{}))
	for _, c := range []struct {
		h            http.Handler
		path, groups string
		code         int
		want         []string
	}{
		{mux, "/auftraege/besprechen/12", "family,admins", 200, []string{`href="cloud.dopp.homes://auftrag/besprechen/12">In der Homes-App öffnen`, `href="https://laib.example.org/inbox#12">Zur Entscheidung`, "Entschieden wird weiter in Laibs Inbox"}},
		{mux, "/auftraege/besprechen/12", "admins", 200, []string{`cloud.dopp.homes://auftrag/besprechen/12`}},
		{mux, "/auftraege/besprechen/12", "family", 403, []string{"nur für die Admins"}},
		{mux, "/auftraege/besprechen/0", "admins", 404, []string{"Diese Entscheidung kennt Homes nicht."}},
		{mux, "/auftraege/besprechen/x%22y", "admins", 404, []string{"Diese Entscheidung kennt Homes nicht."}},
		{off, "/auftraege/besprechen/12", "admins", 404, []string{"Diese Entscheidung kennt Homes nicht."}},
	} {
		req := httptest.NewRequest("GET", c.path, nil)
		req.Header.Set("Remote-User", "michael")
		req.Header.Set("Remote-Groups", c.groups)
		rec := httptest.NewRecorder()
		c.h.ServeHTTP(rec, req)
		for _, w := range c.want {
			if rec.Code != c.code || !strings.Contains(rec.Body.String(), w) {
				t.Errorf("%s as %s: %d, lacks %q", c.path, c.groups, rec.Code, w)
			}
		}
		if c.code != 200 && strings.Contains(rec.Body.String(), "cloud.dopp.homes://") {
			t.Errorf("%s as %s: the app's link on a refusal", c.path, c.groups)
		}
	}
}
