package napi

import (
	"net/http"

	"github.com/mdopp/homes/internal/modul"
)

// start is GET /napi/start (owner 2026-12-06): Start's sections in their
// one order, the web's and the app's (modul.Start), for the app to draw
// its start screen by; {"abschnitte":["jetzt","geraete","aufgaben","bereiche","spuren"]}.
// An app that does not know an id leaves it out; an older Homes answers
// 404, and the app keeps its own order, which is this one.
func (c Config) start(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string][]string{"abschnitte": modul.Start})
}
