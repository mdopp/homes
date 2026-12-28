package napi

import (
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/sammlung"
	"github.com/mdopp/homes/internal/schalter"
)

// laeuftAPI is what plays in the house, the same for every phone of the
// household, and everybody's to steer (owner 2026-12-28, ADR 0001 §17):
// each room, its one list, and taking it to another room. Only at home: from
// outside the app does not show it, so no everyday key opens it (alltag).
type laeuftAPI struct {
	boxen   *player.Lautsprecher
	musik   *sammlung.Service // nil: nothing to add to a list
	witness *schalter.Witness
	whoami  func(bearer string) (string, bool)
}

func (l laeuftAPI) routes(gs gruppen) {
	add := jePerson(gs, "podcasts", l.whoami, hoerenFehler)
	add("GET /napi/hoeren/laeuft", l.raeume)
	add("POST /napi/hoeren/laeuft", l.steuern)
	add("POST /napi/hoeren/laeuft/umziehen", l.umziehen)
	add("GET /napi/hoeren/laeuft/liste", l.liste)
	add("POST /napi/hoeren/laeuft/liste", l.aendern)
}

func (l laeuftAPI) raeume(w http.ResponseWriter, r *http.Request, _ string) error {
	if err := daheim.Pruefen(r.Context()); err != nil {
		return err
	}
	alle, err := l.boxen.Raeume(r.Context())
	if err != nil {
		return ausHaus(err)
	}
	writeJSON(w, map[string]any{"raeume": alle})
	return nil
}

func (l laeuftAPI) steuern(w http.ResponseWriter, r *http.Request, person string) error {
	var in aufBox
	if err := liesDaheim(r, &in); err != nil {
		return err
	}
	kontext, err := l.boxen.RaumSteuern(r.Context(), in.EntityID, in.Was, in.Wert)
	return l.getan(w, person, in.Was, in.EntityID, kontext, err)
}

func (l laeuftAPI) umziehen(w http.ResponseWriter, r *http.Request, person string) error {
	var in struct {
		EntityID string `json:"entity_id"`
		Nach     string `json:"nach"`
	}
	if err := liesDaheim(r, &in); err != nil {
		return err
	}
	if !ha.EntityRE.MatchString(in.Nach) {
		return errAnfrage
	}
	kontext, err := l.boxen.Umziehen(r.Context(), in.EntityID, in.Nach)
	return l.getan(w, person, "umziehen", in.Nach, kontext, err)
}

func (l laeuftAPI) getan(w http.ResponseWriter, person, was, id, kontext string, err error) error {
	if err != nil {
		return ausHaus(err)
	}
	l.witness.Saw(person, "media_player."+was, id, kontext)
	writeJSON(w, map[string]any{"ok": true})
	return nil
}

func (l laeuftAPI) liste(w http.ResponseWriter, r *http.Request, _ string) error {
	if err := daheim.Pruefen(r.Context()); err != nil {
		return err
	}
	liste, err := l.boxen.RaumListe(r.Context(), r.URL.Query().Get("entity_id"))
	if err != nil {
		return ausHaus(err)
	}
	writeJSON(w, liste)
	return nil
}

func (l laeuftAPI) aendern(w http.ResponseWriter, r *http.Request, person string) error {
	var in struct {
		EntityID string `json:"entity_id"`
		player.Aendern
	}
	if err := daheim.Pruefen(r.Context()); err != nil {
		return err
	}
	if err := liesLang(r, &in); err != nil {
		return err
	}
	if in.Was == "dazu" || in.Was == "danach" {
		if l.musik == nil || len(in.Lieder) == 0 {
			return errAnfrage
		}
		gibt, err := l.musik.Vorhanden(r.Context(), in.Lieder[:min(len(in.Lieder), meisteLieder)])
		if err != nil {
			return err
		}
		in.Lieder = gibt
	}
	liste, kontext, err := l.boxen.RaumAendern(r.Context(), in.EntityID, in.Aendern, gross(person))
	if err != nil {
		return ausHaus(err)
	}
	l.witness.Saw(person, "media_player.liste", in.EntityID, kontext)
	writeJSON(w, liste)
	return nil
}

// gross is a login as a name on the page: anna → Anna.
func gross(person string) string {
	c, n := utf8.DecodeRuneInString(person)
	return strings.TrimSpace(string(unicode.ToUpper(c)) + person[n:])
}
