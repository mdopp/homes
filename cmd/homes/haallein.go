package main

import (
	"cmp"
	"context"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/mdopp/homes"
	"github.com/mdopp/homes/internal/allein"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/protokoll"
)

// Homes beside a Home Assistant in Docker, without Laib and without an app
// store (homes#702): the app's pages and doors, and a first start of its own.

// alleinStart waits at the first start for the administrator's yes; with it
// Homes starts anew and takes its place.
func alleinStart() {
	dir := cmp.Or(os.Getenv("HOMES_DATA"), "/data")
	zugang := allein.Zugang(dir)
	if zugang == "" {
		protokoll.Printf("homes: allein: waiting for the first sign-in on port %s", protokoll.Wort(haapp.HausPort))
		srv := &http.Server{Addr: ":" + haapp.HausPort, Handler: alleinTuer(alleinAnfang(dir), http.NotFoundHandler()), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute}
		protokoll.Fatalf("homes: allein: the first start: %v", srv.ListenAndServe())
	}
	os.Setenv("HOMES_HA_URL", allein.Adresse())
	os.Setenv("HOMES_HA_TOKEN", zugang)
}

func alleinAnfang(dir string) *allein.Anfang {
	paket, err := homes.Integration()
	if err != nil {
		protokoll.Fatalf("homes: allein: the extension: %v", err)
	}
	return &allein.Anfang{Dir: dir, Ziel: env("HOMES_HA_ERWEITERUNG", "/ha-erweiterung"), Paket: paket, Neu: haNeustart}
}

// alleinTuer has the first start's page before next. No proxy stands before
// it: it says itself where a request comes from.
func alleinTuer(a *allein.Anfang, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allein.Nimmt(r.URL.Path) && (allein.Zugang(a.Dir) != "" || r.URL.Path != "/healthz") {
			next.ServeHTTP(w, r)
			return
		}
		r = r.Clone(r.Context())
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		r.Header.Set("X-Forwarded-For", host)
		a.ServeHTTP(w, r)
	})
}

// alleinBruecke opens the menu's door to this machine only and puts Homes into
// the menu.
func alleinBruecke(ctx context.Context, h http.Handler, key, dir string, c *ha.Client, vorn http.Handler) http.Handler {
	haTuer(ctx, "127.0.0.1:"+haapp.BrueckePort, h)
	a := alleinAnfang(dir)
	a.Bruecke, a.Key = "http://127.0.0.1:"+haapp.BrueckePort, key
	go a.Eintragen(ctx, c)
	return alleinTuer(a, vorn)
}
