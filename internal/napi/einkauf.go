package napi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// einkaufAPI is the lists on the phone (owner 2026-12-24): all a person may
// see but the wish lists in one answer, so the phone has every one without a net, and the
// changes it made meanwhile, each done once however often it is sent
// (internal/einkauf/nachtrag.go, docs/REFERENCE.md).
type einkaufAPI struct {
	liste   *einkauf.Liste
	rezepte bool // the box has recipes: Homes' page of them
	whoami  func(string) (string, bool)
}

func (e *einkaufAPI) routes(gs gruppen) {
	gs.add("einkauf", "GET /napi/einkauf", e.get)
	gs.add("einkauf", "POST /napi/einkauf", e.post)
}

// einkaufFrist is how long the changes of one request may take; what is left
// then the phone sends again.
var einkaufFrist = 40 * time.Second

type einkaufListe struct {
	ID     string         `json:"id"`
	Name   string         `json:"name"`
	Meine  bool           `json:"meine"` // the person's own, nobody else sees it
	Zeilen []einkaufZeile `json:"zeilen"`
}

type einkaufZeile struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Herkunft string `json:"herkunft,omitempty"` // the recipes it came from
	Erledigt bool   `json:"erledigt"`
}

type abgelehnt struct {
	ID     string `json:"id"`
	Fehler string `json:"fehler"`
}

// einkaufAntwort: listen only when they were read, fehler why not.
type einkaufAntwort struct {
	Listen    []einkaufListe `json:"listen,omitempty"`
	Rezepte   string         `json:"rezepte,omitempty"`
	Getan     []string       `json:"getan,omitempty"`     // the changes done, now or before
	Abgelehnt []abgelehnt    `json:"abgelehnt,omitempty"` // the changes that never will be, and why
	Fehler    string         `json:"fehler,omitempty"`
}

func (e *einkaufAPI) get(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), einkaufFrist)
	defer cancel()
	e.antworten(ctx, w, r, einkaufAntwort{})
}

// POST /napi/einkauf {"aenderungen": [{id, liste, was, zeile, text, herkunft}]}, in
// their order; the first that does not get through ends it, so no later one
// overtakes it.
func (e *einkaufAPI) post(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Aenderungen []einkauf.Aenderung `json:"aenderungen"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(&in); err != nil {
		fehler(w, http.StatusBadRequest, saysUnreadable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), einkaufFrist)
	defer cancel()
	person, t := personOf(r, e.whoami), texte.Von(r)
	var out einkaufAntwort
	for _, a := range in.Aenderungen {
		switch err := e.liste.Nachtragen(ctx, person, a); {
		case err == nil:
			out.Getan = append(out.Getan, a.ID)
		case errors.Is(err, einkauf.ErrListeWeg):
			out.Abgelehnt = append(out.Abgelehnt, abgelehnt{a.ID, t.T("einkauf.liste-weg")})
		case errors.Is(err, einkauf.ErrUnklar):
			out.Abgelehnt = append(out.Abgelehnt, abgelehnt{a.ID, t.T("einkauf.unklar")})
		default:
			protokoll.Printf("homes: napi einkauf: a change of %s: %v", person, err)
			out.Fehler = t.T("einkauf.stumm")
			answer(w, http.StatusServiceUnavailable, out)
			return
		}
	}
	e.antworten(ctx, w, r, out)
}

// antworten is out with the person's lists as they are now.
func (e *einkaufAPI) antworten(ctx context.Context, w http.ResponseWriter, r *http.Request, out einkaufAntwort) {
	w.Header().Set("Cache-Control", "no-store")
	alle, err := e.liste.Alle(ctx, personOf(r, e.whoami))
	if err != nil {
		protokoll.Printf("homes: napi einkauf: %v", err)
		out.Fehler = texte.Von(r).T("einkauf.stumm")
		answer(w, http.StatusServiceUnavailable, out)
		return
	}
	for _, l := range alle {
		if l.Ref == einkauf.MusikListe || l.Ref == gesehen.Liste { // wishes: Hören & Sehen (wuensche.go)
			continue
		}
		zs := []einkaufZeile{}
		for _, it := range l.Zeilen {
			zs = append(zs, einkaufZeile{ID: it.UID, Text: it.Summary, Herkunft: it.Herkunft, Erledigt: it.Done})
		}
		out.Listen = append(out.Listen, einkaufListe{ID: l.Ref.ID(), Name: l.Name, Meine: l.Ref.Personal(), Zeilen: zs})
	}
	if e.rezepte {
		out.Rezepte = "/rezepte"
	}
	writeJSON(w, out)
}
