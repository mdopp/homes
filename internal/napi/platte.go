package napi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/platte"
	"github.com/mdopp/homes/internal/protokoll"
)

// platteAPI is Platte erfassen and the person's own Discogs in the app
// (owner 2026-12-24), the pages' logic. Whose collection: the device's person's.
type platteAPI struct {
	erfassen platte.Erfassen
	regale   *discogs.Regale
	zurueck  string // where Discogs sends the person's browser back to: Homes' page
	whoami   func(string) (string, bool)
}

func (p *platteAPI) routes(gs gruppen) {
	gs.add("musik", "GET /napi/discogs", p.fuer(p.stand))
	gs.add("musik", "POST /napi/discogs", p.fuer(p.konto))
	gs.add("musik", "POST /napi/platte", p.fuer(p.regal(p.suchen)))
	gs.add("musik", "POST /napi/platte/dazu", p.fuer(p.regal(p.dazu)))
	gs.add("musik", "GET /napi/platte/bild", p.fuer(p.regal(func(w http.ResponseWriter, r *http.Request, rg *discogs.Regal) { platte.Bild(w, r, rg) })))
}

// fuer is a route for the device's person; a phone that is nobody's: 403.
func (p *platteAPI) fuer(h func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		person := personOf(r, p.whoami)
		if person == "" {
			fehler(w, http.StatusForbidden, saysNoPerson)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), platte.Frist)
		defer cancel()
		h(w, r.WithContext(ctx), person)
	}
}

// regal is a route that needs the person's connected Discogs; without: 409.
func (p *platteAPI) regal(h func(http.ResponseWriter, *http.Request, *discogs.Regal)) func(http.ResponseWriter, *http.Request, string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		rg, ok := p.regale.For(person)
		if !ok {
			fehler(w, http.StatusConflict, "Verbinde zuerst dein Discogs-Konto.")
			return
		}
		h(w, r, rg)
	}
}

type discogsAntwort struct {
	Verbunden bool   `json:"verbunden"`
	Name      string `json:"name,omitempty"`
	Seit      string `json:"seit,omitempty"`   // RFC 3339
	Weiter    string `json:"weiter,omitempty"` // Discogs' own page, for the browser: the person says yes there
	Satz      string `json:"satz,omitempty"`
}

func (p *platteAPI) stand(w http.ResponseWriter, _ *http.Request, person string) {
	p.antworten(w, person, discogsAntwort{})
}

func (p *platteAPI) antworten(w http.ResponseWriter, person string, out discogsAntwort) {
	if k, ok := p.regale.Konto(person); ok {
		out.Verbunden, out.Name, out.Seit = true, k.Name, k.Seit.Format(time.RFC3339)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, out)
}

// konto is POST /napi/discogs {"tun": verbinden|trennen}.
func (p *platteAPI) konto(w http.ResponseWriter, r *http.Request, person string) {
	var in struct{ Tun string }
	json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&in)
	var out discogsAntwort
	switch in.Tun {
	case "verbinden":
		weiter, err := p.regale.Verbinden(r.Context(), person, p.zurueck)
		if err != nil {
			protokoll.Printf("homes: discogs: starting for %s: %v", person, err)
			fehler(w, http.StatusBadGateway, platte.SagtStumm)
			return
		}
		out.Weiter = weiter
	case "trennen":
		if err := p.regale.Trennen(person); err != nil {
			protokoll.Printf("homes: discogs: %s: %v", person, err)
			fehler(w, http.StatusInternalServerError, "Das ließ sich gerade nicht speichern.")
			return
		}
		out.Satz = platte.SagtGetrennt
	default:
		fehler(w, http.StatusBadRequest, saysUnreadable)
		return
	}
	p.antworten(w, person, out)
}

// suchen is POST /napi/platte, a form: barcode, katalognummer, foto (up to four).
func (p *platteAPI) suchen(w http.ResponseWriter, r *http.Request, rg *discogs.Regal) {
	err := platte.Formular(w, r)
	var g platte.Gefunden
	if err == nil {
		g, err = p.erfassen.Suchen(r.Context(), rg, r)
	}
	if !platteNein(w, err) {
		writeJSON(w, g)
	}
}

// dazu is POST /napi/platte/dazu {"release", "kuenstler", "titel"}: the one the person confirmed.
func (p *platteAPI) dazu(w http.ResponseWriter, r *http.Request, rg *discogs.Regal) {
	var in struct {
		Release          int
		Kuenstler, Titel string
	}
	json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&in)
	satz, err := p.erfassen.Hinzufuegen(r.Context(), rg, in.Release, in.Kuenstler, in.Titel)
	if !platteNein(w, err) {
		writeJSON(w, map[string]string{"satz": satz})
	}
}

// platteNein answers a refusal with its sentence; true when there was one.
func platteNein(w http.ResponseWriter, err error) bool {
	if n := (*platte.Nein)(nil); errors.As(err, &n) {
		fehler(w, n.Code, n.Satz)
	}
	return err != nil
}
