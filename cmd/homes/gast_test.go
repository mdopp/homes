package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/gast"

	"github.com/mdopp/homes/internal/pages"
)

// A guest's page (ADR 0007) is served as Laib's route sends it: past the
// login, without the proxy secret, from the house's network; Box → Gäste
// stays behind the secret like every page. Without Home Assistant (geraete
// off) there is no guest's page at all.
func TestGastIsServedWithoutTheProxyAndAtHomeOnly(t *testing.T) {
	s := leafSite(t)
	token, e, err := s.gaeste.Neu("anna", "Oma", nil, []string{"light.decke"}, gast.Musik{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	eigen, p, _ := s.gaeste.Anmelden(e.ID, "Oma")
	s.gaeste.Herein(e.ID, p.ID)
	h := routes(s)
	get := func(path, ip string, hdr ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("X-Forwarded-For", ip)
		for i := 0; i+1 < len(hdr); i += 2 {
			req.Header.Set(hdr[i], hdr[i+1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := get(pages.GastPrefix+token, "192.168.1.5"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Wie heißt du?") {
		t.Fatalf("at home, no secret: %d\n%s", rec.Code, rec.Body)
	}
	if rec := get(pages.GastPrefix+token, "192.168.1.5", "Cookie", "homes_gast_"+e.ID+"="+eigen); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Deckenlampe") {
		t.Fatalf("signed in: %d\n%s", rec.Code, rec.Body)
	}
	if rec := get(pages.GastPrefix+token, "198.51.100.7"); rec.Code != http.StatusForbidden {
		t.Fatalf("from outside: %d", rec.Code)
	}
	if rec := get(pages.GaestePath, "192.168.1.5", "Remote-User", "anna", "Remote-Groups", "admins"); rec.Code != http.StatusForbidden {
		t.Fatalf("Box → Gäste without the secret: %d", rec.Code)
	}
	if rec := get(pages.GaestePath, "192.168.1.5", "Remote-User", "anna", "Remote-Groups", "admins", "X-Homes-Proxy", "geheim"); rec.Code != http.StatusOK {
		t.Fatalf("Box → Gäste behind the proxy: %d", rec.Code)
	}
	off, _ := switched(t, leafSite(t), "geraete")
	req := httptest.NewRequest("GET", pages.GastPrefix+token, nil)
	req.Header.Set("X-Forwarded-For", "192.168.1.5")
	rec := httptest.NewRecorder()
	routes(off).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden { // the family's mux behind the secret: nobody
		t.Fatalf("geraete off: %d", rec.Code)
	}
}
