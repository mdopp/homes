package pages

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// laib ADR 0038: a card's link from Signal leads an admin to the app (the
// owner and another admin alike), tells anyone else it is the admins',
// and is a 404 with the Aufträge off or an id no card can have.
func TestAuftragLinkPerViewer(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(AuftragPath, Auftrag(StartConfig{Auftraege: true}))
	off := http.NewServeMux()
	off.HandleFunc(AuftragPath, Auftrag(StartConfig{}))
	for _, c := range []struct {
		h            http.Handler
		path, groups string
		code         int
		want         string
	}{
		{mux, "/auftraege/t_12", "family,admins", 200, `href="cloud.dopp.homes://auftrag/t_12">In der Homes-App öffnen`},
		{mux, "/auftraege/t_12", "admins", 200, `href="cloud.dopp.homes://auftrag/t_12"`},
		{mux, "/auftraege/t_12", "family", 403, "nur für die Admins"},
		{mux, "/auftraege/x%22y", "admins", 404, "Diesen Auftrag kennt Homes nicht."},
		{off, "/auftraege/t_12", "admins", 404, "Diesen Auftrag kennt Homes nicht."},
	} {
		req := httptest.NewRequest("GET", c.path, nil)
		req.Header.Set("Remote-User", "michael")
		req.Header.Set("Remote-Groups", c.groups)
		rec := httptest.NewRecorder()
		c.h.ServeHTTP(rec, req)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("%s as %s: %d, lacks %q", c.path, c.groups, rec.Code, c.want)
		}
		if c.code != 200 && strings.Contains(rec.Body.String(), "cloud.dopp.homes://") {
			t.Errorf("%s as %s: the app's link on a refusal", c.path, c.groups)
		}
	}
}
