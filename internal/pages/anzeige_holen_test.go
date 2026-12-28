package pages

import (
	"net/http"
	"testing"
)

// Ein Tablet ohne Homes bekommt hinter dem Code eines neuen Displays die App,
// nur zu Hause, auch wenn es keine Einladung und kein Home Assistant gibt.
func TestAnzeigeHolen(t *testing.T) {
	h := Gast(StartConfig{})
	rec := gastReq(t, h, "GET", GastPrefix+"display", zuhauseIP, nil, map[string]string{"Accept-Language": "de"})
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
	mustContain(t, rec.Body.String(), "Ein Display für euer Zuhause", "/releases/latest/download/app-release.apk", "denselben Code noch einmal")
	if rec = gastReq(t, h, "GET", GastPrefix+"display", draussenIP, nil, nil); rec.Code != http.StatusForbidden {
		t.Errorf("from outside: %d", rec.Code)
	}
}
