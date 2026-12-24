package napi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/musik"
	"github.com/mdopp/homes/internal/texte"
)

// musikAPI is the Musik page in the app (owner 2026-12-24): the files with
// where they stand, what the person may do with one kept back, the ways on.
type musikAPI struct {
	ein      *musik.Eingang
	links    func(context.Context, texte.Sprache, string) []musik.Link // nil: none
	wuensche *wuenscheAPI                                              // nil: no wish list
	netz     bool                                                      // music comes in from a computer too
	whoami   func(string) (string, bool)
	admin    func(string) bool
}

func (m *musikAPI) routes(gs gruppen) {
	gs.add("musik", "GET /napi/musik", func(w http.ResponseWriter, r *http.Request) { m.antworten(w, r, musikAntwort{}) })
	gs.add("musik", "POST /napi/musik/datei", m.tun)
	gs.add("musik", "POST /napi/musik", func(w http.ResponseWriter, r *http.Request) { musik.Hochladen(w, r, m.ein.Dir, m.whoami) })
}

// anzeigeFrist is how long the app's Musik and Gesehen wait for a backend, as the pages do.
var anzeigeFrist = 6 * time.Second

type musikAntwort struct {
	Dazu     []string      `json:"dazu"` // how music gets in, a sentence each
	Zeilen   []musik.Zeile `json:"zeilen"`
	Links    []musik.Link  `json:"links,omitempty"`
	Wuensche *wunschliste  `json:"wuensche,omitempty"` // what the household wishes, music, films and books
	Satz     string        `json:"satz,omitempty"`     // what was just done
	Zurueck  string        `json:"zurueck,omitempty"`  // the id that brings a deleted one back
}

// antworten is out with the files as they are now; never Laib's own measuring,
// which takes seconds: what it said last, renewed behind (laib.Eigenes).
func (m *musikAPI) antworten(w http.ResponseWriter, r *http.Request, out musikAntwort) {
	ctx, cancel := context.WithTimeout(r.Context(), anzeigeFrist)
	defer cancel()
	t, person := texte.Von(r), personOf(r, m.whoami)
	m.ein.KorbLeeren()
	out.Dazu = []string{t.T(texte.MusikHandy)}
	if m.netz {
		out.Dazu = append(out.Dazu, t.T(texte.MusikComputer))
	}
	out.Zeilen = m.ein.Zeilen(ctx, t, person, m.admin(person))
	if m.links != nil {
		out.Links = m.links(ctx, t, person)
	}
	if m.wuensche != nil {
		out.Wuensche = m.wuensche.lesen(ctx)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, out)
}

// POST /napi/musik/datei {"tun": nochmal|loeschen|zurueckholen, "lauf", "name", "id"}: one
// file beets kept back; who may delete it is decided on what Laib says now.
func (m *musikAPI) tun(w http.ResponseWriter, r *http.Request) {
	var in struct{ Tun, Lauf, Name, ID string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&in); err != nil {
		fehler(w, http.StatusBadRequest, saysUnreadable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), anzeigeFrist)
	defer cancel()
	var out musikAntwort
	person, err := personOf(r, m.whoami), error(&musik.Nein{Code: http.StatusBadRequest, Satz: saysUnreadable})
	switch in.Tun {
	case "nochmal":
		out.Satz, err = m.ein.Nochmal(person, in.Lauf, in.Name)
	case "loeschen":
		out.Satz, out.Zurueck, err = m.ein.Loeschen(ctx, person, m.admin(person), in.Lauf, in.Name)
	case "zurueckholen":
		out.Satz, err = m.ein.Zurueckholen(person, in.ID)
	}
	if n := (*musik.Nein)(nil); errors.As(err, &n) {
		fehler(w, n.Code, n.Satz)
		return
	}
	m.antworten(w, r, out)
}
