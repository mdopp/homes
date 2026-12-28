package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/appversion"
	"github.com/mdopp/homes/internal/pages"
)

// Die Seite hinter dem Code eines neuen Displays gibt die neueste App heraus,
// auch eine Testversion: die feste kannte Displays nicht (field bug 2026-12-28).
func TestANewDisplayGetsTheNewestApp(t *testing.T) {
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const neu = `{"tag_name":"v4.1.48-dev.7","prerelease":true,"assets":[{"name":"app-release.apk"}]}`
		const alt = `{"tag_name":"v4.1.47","assets":[{"name":"app-release.apk"}]}`
		if strings.HasSuffix(r.URL.Path, "/latest") {
			w.Write([]byte(alt))
			return
		}
		w.Write([]byte("[" + neu + "," + alt + "]"))
	}))
	defer gh.Close()
	s := leafSite(t)
	s.napi.AppVersion = appversion.New(abruf.Fetcher{AllowPrivate: true})
	s.napi.AppVersion.Adresse = gh.URL + "/releases"
	for range 100 {
		if s.napi.AppVersion.Vorab() != "" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	req := httptest.NewRequest("GET", pages.GastPrefix+"display", nil)
	req.Header.Set("X-Forwarded-For", "192.168.1.5")
	rec := httptest.NewRecorder()
	routes(s).ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), "/releases/download/v4.1.48-dev.7/app-release.apk") {
		t.Fatalf("the page hands out another app:\n%s", rec.Body)
	}
}
