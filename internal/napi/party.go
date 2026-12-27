package napi

import (
	"net/http"

	"github.com/mdopp/homes/internal/party"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// partyAPI is the party on the speakers (owner 2026-12-27): an administrator
// at home opens it for guests and closes it again, without a card.
type partyAPI struct {
	tuer   *party.Client
	whoami func(bearer string) (string, bool)
	admin  func(string) bool
}

func (p partyAPI) routes(gs gruppen) {
	add := jePerson(gs, "musik", p.whoami, musikFehler)
	add("GET /napi/hoeren/party", p.nur(func(w http.ResponseWriter, r *http.Request, _ string) error {
		if err := liesDaheim(r, nil); err != nil {
			return err
		}
		s, err := p.tuer.Lesen(r.Context())
		return p.sag(w, r, s, err)
	}))
	add("POST /napi/hoeren/party", p.nur(func(w http.ResponseWriter, r *http.Request, person string) error {
		var in struct {
			An *bool `json:"an"`
		}
		if err := liesDaheim(r, &in); err != nil {
			return err
		}
		if in.An == nil {
			return errAnfrage
		}
		s, err := p.tuer.Setzen(r.Context(), *in.An)
		if err == nil {
			protokoll.Printf("homes: party: an=%t by %s", s.An, person)
		}
		return p.sag(w, r, s, err)
	}))
}

func (p partyAPI) nur(f personRoute) personRoute {
	return func(w http.ResponseWriter, r *http.Request, person string) error {
		if !p.admin(person) {
			fehler(w, http.StatusForbidden, texte.Von(r).T("party.nur-admins"))
			return nil
		}
		return f(w, r, person)
	}
}

func (p partyAPI) sag(w http.ResponseWriter, r *http.Request, s party.Stand, err error) error {
	if err != nil {
		protokoll.Printf("homes: party: %v", err)
		fehler(w, http.StatusBadGateway, texte.Von(r).T("party.stumm"))
		return nil
	}
	writeJSON(w, s)
	return nil
}
