package main

import (
	"context"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/protokoll"
)

// haWahl is what the person set for the app in Home Assistant; empty without it.
func haWahl(alsApp bool, dir string) haapp.Wahl {
	if !alsApp {
		return haapp.Wahl{}
	}
	w, err := haapp.Lesen(dir)
	if err != nil { // the displays work without it
		protokoll.Printf("homes: ha-app: reading the options: %v", err)
	}
	return w
}

// haRouten are the pages only Homes as Home Assistant's app has.
func haRouten(s site, f pages.StartConfig) []modul.Route {
	if !s.alsApp || f.Anzeigen == nil {
		return nil
	}
	displays := pages.HADisplays(f)
	return []modul.Route{
		{Muster: "GET " + haapp.Pfad, Handler: pages.HAPanel(), Klasse: modul.Person},
		{Muster: "GET " + haapp.Pfad + "/displays", Handler: displays, Klasse: modul.Admin},
		{Muster: "POST " + haapp.Pfad + "/displays", Handler: displays, Klasse: modul.Admin},
		{Muster: "GET " + haapp.Pfad + "/qr.png", Handler: http.HandlerFunc(pages.HAQR), Klasse: modul.Admin},
		{Muster: "GET " + pages.DisplayPfad, Handler: http.HandlerFunc(pages.Display), Klasse: modul.Offen},
	}
}

// haTueren opens the panel's door until ctx ends and returns the house's.
func haTueren(ctx context.Context, secret string, mux http.Handler) http.Handler {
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
	return haapp.Haus(mux)
}
