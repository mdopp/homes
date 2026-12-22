package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// The app's admin routes follow the household's list, not who was an admin
// once: anna, an admin on her last page visit, is taken out of the group,
// and her phone gets no Aufträge any more.
func TestAnAdminTakenOutOfTheGroupLosesTheAppsAdminRoutes(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOMES_SAMBA_DIR", dir)
	list := func(admins string) {
		for f, text := range map[string]string{"members": "anna\nben\n", "admins": admins} {
			if err := os.WriteFile(filepath.Join(dir, f), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	s := leafSite(t)
	s.dataDir = t.TempDir()
	s, _ = switched(t, s, "")
	s.napi.Validate = func(context.Context, string) bool { return true }
	h := routes(s)
	auftraege := func() int {
		req := httptest.NewRequest("GET", "/napi/auftraege", nil)
		req.Header.Set("Authorization", "Bearer dev1")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	list("anna\n")
	as(h, "GET", "/start", "anna", "family,admins", nil)
	if c := auftraege(); c != http.StatusBadGateway { // past the guard; the test's board does not answer
		t.Fatalf("an admin's phone: %d", c)
	}
	list("ben\n")
	if c := auftraege(); c != http.StatusForbidden {
		t.Errorf("no admin any more: %d", c)
	}
}
