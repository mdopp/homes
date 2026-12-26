package napi

import (
	"net/http"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/sammlung"
)

// What the app reads in the same shape for the family and for a guest (homes
// ADR 0007 §9): the guest's side (pages/gast_napi.go) decides what is in it,
// these say it.

// Assistent is GET /napi/assistent: the assistant's name, the one thing the
// app takes from the box about it ({"name":"Homes"}).
func Assistent(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]string{"name": assistent.Name()})
}

// Start is GET /napi/start (owner 2026-12-06): Start's sections in their one
// order, the web's and the app's (modul.Start).
func Start(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string][]string{"abschnitte": modul.Start})
}

// SagKann is GET /napi/kann's answer: k, with an ETag.
func SagKann(w http.ResponseWriter, r *http.Request, k modul.Kann) { sagKann(w, r, k) }

// SagSammlung is GET /napi/hoeren/musik's answer: a, packed, with an ETag.
func SagSammlung(w http.ResponseWriter, r *http.Request, a sammlung.Alles) error {
	return sagSammlung(w, r, a)
}

// SagBoxen is the answer of both lists of speakers.
func SagBoxen(w http.ResponseWriter, alle []player.Box) { sagBoxen(w, alle) }

// SagPodcasts is GET /napi/hoeren/podcasts' answer without anybody's positions.
func SagPodcasts(w http.ResponseWriter, abos []podcasts.Abo) { sagPodcasts(w, abos, []player.Stelle{}) }

// SagTon passes a sound on.
func SagTon(w http.ResponseWriter, res *http.Response) { tonWeiter(w, res) }

// Sag is any other answer; Refuse one that did not happen, as /napi/ha/call says it.
func Sag(w http.ResponseWriter, v any)                              { writeJSON(w, v) }
func Refuse(w http.ResponseWriter, code int, reason string)         { refuse(w, code, reason) }
func NoSuchPath(w http.ResponseWriter, r *http.Request)             { noSuchPath(w, r) }
func Fehler(w http.ResponseWriter, code int, satz string)           { fehler(w, code, satz) }
func AusHaus(err error) error                                       { return ausHaus(err) }
func MusikFehler(w http.ResponseWriter, r *http.Request, err error) { musikFehler(w, r, err) }
