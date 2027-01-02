package main

import (
	"cmp"
	"context"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"strings"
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
func alleinBruecke(ctx context.Context, h haapp.Bruecke, dir string, c *ha.Client, vorn http.Handler) http.Handler {
	haTuer(ctx, "127.0.0.1:"+haapp.BrueckePort, alleinMitSetup(h, "127.0.0.1:"+haapp.SetupPort))
	a := alleinAnfang(dir)
	a.Bruecke, a.Key = "http://127.0.0.1:"+haapp.BrueckePort, h.Key
	go a.Eintragen(ctx, c)
	return alleinTuer(a, vorn)
}

// alleinSetup is Homes Setup's entry; its page is another container's.
var alleinSetup = haapp.Punkt{Pfad: "homes-setup", Name: "Homes Setup", Bild: "mdi:home-edit-outline", Teile: []string{"setup"}, Seite: "setup/", Admin: true}

// alleinMitSetup hands what is below /setup/ to that container as it came:
// the key and who asks are for it to check, as next does for the rest.
func alleinMitSetup(next http.Handler, wo string) http.Handler {
	dort := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.Out.URL.Scheme, r.Out.URL.Host = "http", wo
			r.Out.URL.Path, r.Out.URL.RawPath = strings.TrimPrefix(r.In.URL.Path, "/setup"), ""
			for _, k := range []string{"X-Forwarded-For", "X-Forwarded-Host"} {
				r.Out.Header[k] = r.In.Header[k]
			}
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			protokoll.Printf("homes: allein: Homes Setup: %v", err)
			http.Error(w, "Homes Setup antwortet gerade nicht. Versuch es gleich noch einmal.", http.StatusBadGateway)
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/setup/") {
			dort.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
