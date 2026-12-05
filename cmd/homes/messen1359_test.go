package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// laib#1359: without HOMES_MESSEN_TOKEN (no Werkstatt key rendered) there
// is no /intern/messen at all: nothing is filed, whatever bearer is sent.
// With it, only the Werkstatt's key is answered.
func TestInternMessenOnlyWithTheWerkstattsKey(t *testing.T) {
	post := func(st site, bearer string) (int, string) {
		req := httptest.NewRequest("POST", "/intern/messen", strings.NewReader(`{"an":"anna","art":"netinfo"}`))
		req.Header.Set("Authorization", "Bearer "+bearer)
		rec := httptest.NewRecorder()
		routes(st).ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	t.Setenv("HOMES_MESSEN_TOKEN", "")
	st := testSite(t)
	st.dataDir = t.TempDir()
	messenAnschliessen(&st)
	if st.messen != nil {
		t.Fatal("served without a key")
	}
	if code, body := post(st, ""); code == 201 || strings.Contains(body, `"id"`) {
		t.Errorf("without a key: %d %s", code, body)
	}
	t.Setenv("HOMES_MESSEN_TOKEN", "werkstatt-geheim")
	st = testSite(t)
	st.dataDir = t.TempDir()
	messenAnschliessen(&st)
	if code, body := post(st, "falsch"); code != 401 || !strings.Contains(body, "Nur die Werkstatt fragt hier") {
		t.Errorf("a wrong key: %d %s", code, body)
	}
}
