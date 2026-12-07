package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/napi"
)

// The owner, 2026-12-07: „Stell sicher dass das UI responsive ist!“ Every
// GET /napi route of a box with every module on answers within 300 ms
// against the fakes, as an admin: what the app opens a screen with must
// not wait on Homes itself. Where this site has no fake (the board) the
// answer is an error in words, also measured; at least ten answer 200, so
// the check cannot pass on refusals alone. A backend's own slowness is the
// box's: the log line „napi slow“ says it there (internal/napi).
func TestEveryNapiGetAnswersWithin300ms(t *testing.T) {
	s, _ := switched(t, leafSite(t), "")
	s.napi.Einrichtung.Admins = einrichten.OpenAdmins(t.TempDir())
	s.napi.Einrichtung.SahAdmin("anna", true) // the Aufträge and Skills are an admin's
	h := napi.Handler(s.napi)
	wege := []string{"GET /napi/kann", "GET /napi/start", "GET /napi/einrichtung", "GET /napi/assistent", "GET /napi/whoami"}
	for _, rs := range napi.Gruppen(s.napi) {
		for _, r := range rs {
			if strings.HasPrefix(r.Muster, "GET ") {
				wege = append(wege, r.Muster)
			}
		}
	}
	ok := 0
	for _, w := range wege {
		req := beispiel(w)
		req.Header.Set("Authorization", "Bearer dev1")
		rec := httptest.NewRecorder()
		start := time.Now()
		h.ServeHTTP(rec, req)
		if d := time.Since(start); d > 300*time.Millisecond {
			t.Errorf("%s took %v", w, d)
		}
		if rec.Code == 200 {
			ok++
		}
	}
	if ok < 10 {
		t.Fatalf("only %d of %d routes answered 200: the box is not the full one", ok, len(wege))
	}
}
