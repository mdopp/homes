package napi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/judge"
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
	ha      *ha.Client
	stt     ha.STT
	modell  *judge.Client // takes a spoken sentence apart; nil: Homes does it plainly
}

func (e *einkaufAPI) routes(gs gruppen) {
	gs.add("einkauf", "GET /napi/einkauf", e.get)
	gs.add("einkauf", "POST /napi/einkauf", e.post)
	if e.stt.Hoert(e.ha) {
		gs.add("einkauf", "POST /napi/einkauf/gesagt", e.gesagt)
	}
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
	Gesagt    bool           `json:"gesagt,omitempty"`    // a recording for the list is understood (POST …/gesagt)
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
		if l.Ref == einkauf.MusikListe || l.Ref == gesehen.Liste { // wishes: Hören (wuensche.go)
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
	out.Gesagt = e.stt.Hoert(e.ha)
	writeJSON(w, out)
}

// modellFrist is how long the model may think over a sentence; then Homes takes it apart plainly.
var modellFrist = 20 * time.Second

// POST /napi/einkauf/gesagt?liste=<id>, a WAV as the dictation takes it → {"zeilen": [text]}: what was said, a line a
// thing, written as it was bought before (owner 2026-12-28). It puts nothing on the list: the phone does, as with
// every line, and can take it back. Neither the recording nor the words are kept or logged.
func (e *einkaufAPI) gesagt(w http.ResponseWriter, r *http.Request) {
	ref, ok := caldav.ParseListRef(r.URL.Query().Get("liste"))
	if !ok || (ref.Personal() && ref.Person != personOf(r, e.whoami)) {
		fehler(w, http.StatusGone, texte.Von(r).T("einkauf.liste-weg"))
		return
	}
	satz, ok := gehoert(w, r, e.ha, e.stt, saysKeinHoeren)
	if !ok {
		return
	}
	var zeilen []string
	if e.modell != nil {
		ctx, cancel := context.WithTimeout(r.Context(), modellFrist)
		defer cancel()
		l, err := e.modell.Einkauf(ctx, satz, e.liste.Andere(ref).Frueher(150))
		if err != nil {
			protokoll.Printf("homes: napi einkauf: the model took no sentence apart: %v", err)
		}
		zeilen = einkauf.Gesagt(l, satz)
	}
	if len(zeilen) == 0 {
		zeilen = einkauf.Zerlegen(satz)
	}
	if len(zeilen) == 0 {
		fehler(w, http.StatusUnprocessableEntity, saysDiktatLeer)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, map[string]any{"zeilen": zeilen})
}
