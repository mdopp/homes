package main

import (
	"net/http"
	"os"

	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/setup"
)

// setupPfad is Homes Setup (ADR 0016): new devices, for admins behind Homes' own login.
const setupPfad = "/box/setup/"

// homesSetup is its routes, none unless HOMES_SETUP is on and the house has Home Assistant.
func homesSetup(s site) []modul.Route {
	if os.Getenv("HOMES_SETUP") != "on" {
		return nil
	}
	if s.napi.HA == nil || s.haPublic == "" {
		protokoll.Printf("homes: HOMES_SETUP is on, but there is no Home Assistant with an address (HOMES_HA_URL, HOMES_HA_PUBLIC_URL): no Homes Setup")
		return nil
	}
	h := &setup.Setup{Haus: s.napi.HA, Dir: s.dataDir, HA: s.haPublic, Fest: true, Wege: [][3]string{
		{"/box/personen", "Personen", "Wer hier einen Zugang hat, und neue einladen"},
		{pages.GaestePath, "Gäste", "Ein Link für Besuch, mit den Räumen, die du erlaubst"},
		{pages.HaushaltPfad, "Haushalt", "Telefone, die Adresse des Hauses und was Homes zeigt"},
	}}
	return []modul.Route{{Muster: setupPfad, Handler: http.StripPrefix(setupPfad[:len(setupPfad)-1], h), Klasse: modul.Admin}}
}
