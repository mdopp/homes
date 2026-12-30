package deezer

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/abruf"
)

// Ein Bild gibt es nur unter genau dem Namen; ein ähnlicher Name, der graue
// Platzhalter und eine Absage geben keins.
func TestBild(t *testing.T) {
	var gefragt string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".jpg") {
			fmt.Fprint(w, "bild "+r.URL.Path)
			return
		}
		gefragt = r.URL.Query().Get("q")
		if gefragt == "zu oft" {
			fmt.Fprint(w, `{"error":{"type":"Exception","message":"Quota limit exceeded","code":4}}`)
			return
		}
		fmt.Fprintf(w, `{"data":[{"name":"Die Mondkatzen Kids","picture_xl":"%[1]s/kids.jpg"},{"name":"die Mond-Katzen ???","picture_xl":"%[1]s/katzen.jpg"},{"name":"Graue Maus","picture_xl":"%[1]s/images/artist//1000.jpg"}]}`, srv.URL)
	}))
	defer srv.Close()
	c := New(abruf.Fetcher{AllowPrivate: true})
	c.Base = srv.URL
	for name, will := range map[string]string{"Die Mondkatzen ???": "/katzen.jpg", "Die Mondkatzen Fragezeichen (Hörspiel)": "/katzen.jpg", "Die Mondkatzen": "", "Graue Maus": ""} {
		raw, err := c.Bild(t.Context(), name)
		if will != "" && string(raw) != "bild "+will || will == "" && err != ErrKeines {
			t.Errorf("%s: %q %v", name, raw, err)
		}
		if strings.Contains(gefragt, "Fragezeichen") || strings.Contains(gefragt, "(") {
			t.Errorf("asked for %q", gefragt)
		}
	}
	if _, err := c.Bild(t.Context(), "zu oft"); err == nil || errors.Is(err, ErrKeines) {
		t.Errorf("a refusal is no answer: %v", err)
	}
}
