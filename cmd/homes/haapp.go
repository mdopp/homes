package main

import (
	"context"
	"crypto/rand"
	"net/http"
	"os"
	"time"

	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/protokoll"
)

// haStart says whether Homes runs as Home Assistant's app, and then takes its
// place there before anything reads the environment.
func haStart() bool {
	if !haapp.An() {
		return false
	}
	haapp.Umgebung()
	return true
}

// geheimnis is what the proxy before Homes proves itself with. Without it, or
// without Laib's token, Homes does not start; as Home Assistant's app it has
// neither, and the panel's door, in this very program, gets a word of its own.
func geheimnis(laib string, alsApp bool) string {
	if alsApp {
		return rand.Text()
	}
	if laib == "" {
		protokoll.Fatalf("homes: LAIB_TOKEN is required (minted on laib add homes as the homes hand)")
	}
	s := os.Getenv("HOMES_PROXY_SECRET")
	if s == "" {
		protokoll.Fatalf("homes: HOMES_PROXY_SECRET is required — Caddy sends it as X-Homes-Proxy, nothing else may reach the pages (ADR 0012 §3)")
	}
	return s
}

// haEinkauf takes Home Assistant's shopping list where there is no other.
func haEinkauf(alsApp bool, hh *haushalt.Config, c *ha.Client, wahl *haapp.Speicher, dir string) {
	if alsApp && hh.Einkauf == nil && c != nil {
		hh.Einkauf = einkauf.AusHA(c, func() string { return wahl.Wahl().Einkaufsliste })
		hh.Einkauf.Merken(dir)
	}
}

// haWahl is what the household chose in the panel; nil without the app.
func haWahl(alsApp bool, dir string) *haapp.Speicher {
	if !alsApp {
		return nil
	}
	s, err := haapp.Oeffnen(dir)
	if err != nil { // the displays work without it, and the next choice replaces it
		protokoll.Printf("homes: ha-app: reading the choice: %v", err)
	}
	return s
}

// haRouten are the pages only Homes as Home Assistant's app has.
func haRouten(s site, f pages.StartConfig) []modul.Route {
	if !s.alsApp || f.Anzeigen == nil {
		return nil
	}
	displays, wahl := pages.HADisplays(f), pages.HAWahl(f)
	return []modul.Route{
		{Muster: "GET " + haapp.Pfad, Handler: pages.HAPanel(), Klasse: modul.Person},
		{Muster: "GET " + haapp.Pfad + "/displays", Handler: displays, Klasse: modul.Admin},
		{Muster: "POST " + haapp.Pfad + "/displays", Handler: displays, Klasse: modul.Admin},
		{Muster: "GET " + haapp.Pfad + "/wahl", Handler: wahl, Klasse: modul.Admin},
		{Muster: "POST " + haapp.Pfad + "/wahl", Handler: wahl, Klasse: modul.Admin},
		{Muster: "GET " + haapp.Pfad + "/qr.png", Handler: http.HandlerFunc(pages.HAQR), Klasse: modul.Admin},
		{Muster: "GET " + pages.DisplayPfad, Handler: http.HandlerFunc(pages.Display), Klasse: modul.Offen},
	}
}

// haTueren are where Homes listens and to what: as Home Assistant's app it
// opens the panel's door until ctx ends and gives back the house's.
func haTueren(ctx context.Context, alsApp bool, secret, addr string, mux http.Handler) (string, http.Handler) {
	if !alsApp {
		return addr, mux
	}
	srv := &http.Server{Addr: ":" + haapp.TuerPort, Handler: haapp.Tuer(secret, mux), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 3 * time.Minute}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	go func() {
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			protokoll.Fatalf("homes: ha-app: the panel: %v", err)
		}
	}()
	return ":" + haapp.HausPort, haapp.Haus(mux)
}
