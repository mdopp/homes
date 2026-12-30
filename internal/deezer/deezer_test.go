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

// Ein Cover gibt es nur, wenn Reihe (oder Autor) und Titel dieselben sind, wie
// auch immer Nummer und Klammern dastehen: lieber keins als ein falsches.
func TestCover(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".jpg") {
			fmt.Fprint(w, r.URL.Path)
			return
		}
		fmt.Fprintf(w, `{"data":[{"title":"Folge 12: und der Sturm","cover_xl":"%[1]s/fremd.jpg","artist":{"name":"Graue Maus"}},
			{"title":"Folge 13: und der Sturm im Glas","cover_xl":"%[1]s/glas.jpg","artist":{"name":"Die Mondkatzen ???"}},
			{"title":"012/und der Sturm","cover_xl":"%[1]s/sturm.jpg","artist":{"name":"Die Mondkatzen ???"}},
			{"title":"017/und der grüne Löwen-Kater","cover_xl":"%[1]s/fremd2.jpg","artist":{"name":"Die Mondkatzen ???"}},
			{"title":"017/und der grüne Löwe-Kater","cover_xl":"%[1]s/loewe.jpg","artist":{"name":"Die Mondkatzen ???"}},
			{"title":"1984","cover_xl":"%[1]s/1984.jpg","artist":{"name":"G. O."}},
			{"title":"Los (Die Waldbande 1)","cover_xl":"%[1]s/los.jpg","artist":{"name":"A. Autorin"}},
			{"title":"Der Wal","cover_xl":"%[1]s/wal.jpg","artist":{"name":"H. M."}}]}`, srv.URL)
	}))
	defer srv.Close()
	c := New(abruf.Fetcher{AllowPrivate: true})
	c.Base = srv.URL
	for _, x := range [][4]string{
		{"Die Mondkatzen Fragezeichen", "012 - und der Sturm", "", "/sturm.jpg"},
		{"Die Mondkatzen ???", "Die Mondkatzen ???, Folge 12: Und der Sturm", "", "/sturm.jpg"},
		{"Die Waldbande", "Los", "", "/los.jpg"},
		{"", "Der Wal (ungekürzt)", "H. M.", "/wal.jpg"},
		{"Die Mondkatzen ???", "013 - und der Sturm im Glas voll Wasser", "", "/glas.jpg"},
		{"Die Mondkatzen ???", "014 - und der Sturm im Glas voll Wasser", "", ""}, // another volume
		{"Die Mondkatzen ???", "017 - Und Der Gruene Loewe Kater", "", "/loewe.jpg"},
		{"", "1984", "G. O.", "/1984.jpg"},
		{"", "Der Wal", "Jemand", ""}, {"", "Der Wal", "", ""}, {"Die Mondkatzen ???", "012", "", ""}, {"Die Mondkatzen ???", "und der Wind", "", ""},
	} {
		raw, err := c.Cover(t.Context(), x[0], x[1], x[2])
		if string(raw) != x[3] || (x[3] == "") != errors.Is(err, ErrKeines) {
			t.Errorf("%q %q %q: %q %v", x[0], x[1], x[2], raw, err)
		}
	}
}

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

// Gesucht wird mit den Wörtern, auf die es ankommt, und mit Umlauten.
func TestSuchworte(t *testing.T) {
	for kern, will := range map[string]string{"und der phantomsee": "phantomsee", "und der gruene loewe": "grüne löwe", "das neue abenteuer": "neue abenteuer",
		"1984": "1984", "der die das": "der die das", "die brüder im wald": "brüder wald", "und die raetselhaften bilder": "rätselhaften bilder"} {
		if s := suchworte(kern); s != will {
			t.Errorf("%q: %q", kern, s)
		}
	}
}
