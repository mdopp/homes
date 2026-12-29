package napi

import (
	"net/http"

	"github.com/mdopp/homes/internal/texte"
)

// wartet is GET /napi/wartet (owner 2026-12-11: „Ein Frontend muss immer
// konsistent sein!“): what waits for the device's person, as
// internal/warten counts it for every surface — the number the badge and
// /napi/jetzt say, its parts and exactly its items, each with the address
// that opens it. Another person than an admin gets 0 and no item.
//
//	{"anzahl":2,"satz":"1 Freigabe · 1 Auftrag fragt dich",
//	 "teile":[{"art":"entscheidung","anzahl":1,"text":"1 Freigabe"},…],
//	 "eintraege":[{"art":"entscheidung","id":"848","titel":"…","warum":"…","link":"https://laib.…/inbox#848"},…],
//	 "stumm":["Die Werkstatt hat nicht geantwortet: …"]}
func (c Config) wartet(w http.ResponseWriter, r *http.Request) {
	person := personOf(r, c.Whoami)
	sag(w, c.Wartet.Fuer(r.Context(), texte.Von(r), person, person != "" && c.Einrichtung.IstAdmin(person)))
}

// fuerDich is GET and POST /napi/fuer-dich for the device's person.
func (c Config) fuerDich(w http.ResponseWriter, r *http.Request) { c.seite(w, r, c.FuerDich) }

// gaeste is GET and POST /napi/gaeste; that the person is an admin, the handler checks.
func (c Config) anzeigen(w http.ResponseWriter, r *http.Request) { c.seite(w, r, c.Anzeigen) }

func (c Config) mitbewohner(w http.ResponseWriter, r *http.Request) { c.seite(w, r, c.Mitbewohner) }

func (c Config) zertifikate(w http.ResponseWriter, r *http.Request) { c.seite(w, r, c.Zertifikate) }

func (c Config) gaeste(w http.ResponseWriter, r *http.Request) { c.seite(w, r, c.Gaeste) }

// seite hands a page's own answer the device's person.
func (c Config) seite(w http.ResponseWriter, r *http.Request, h personHandler) {
	person := personOf(r, c.Whoami)
	switch {
	case h == nil:
		http.NotFound(w, r)
		return
	case person == "":
		fehler(w, http.StatusForbidden, saysNoPerson)
		return
	}
	h(w, r, person)
}
