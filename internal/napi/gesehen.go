package napi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/protokoll"
)

// gesehenAPI is „Sehen“ in the app (owner 2026-12-24, -25): what the
// device's person watched, never anybody else's, and the wishes. What they
// heard is on Hören, which the app draws from what it plays itself.
type gesehenAPI struct {
	svc    *gesehen.Service
	liste  *wuenscheAPI // nil: no wish list
	loc    *time.Location
	now    func() time.Time
	whoami func(string) (string, bool)
}

func (g *gesehenAPI) routes(gs gruppen) {
	gs.add("gesehen", "GET /napi/gesehen", g.get)
	gs.add("gesehen", "POST /napi/gesehen", g.wunsch)
}

type gesehenAntwort struct {
	Karten      []gesehen.Karte `json:"karten,omitempty"`
	Arten       []gesehen.Art   `json:"arten,omitempty"` // what a wish can be; none without the list
	Hinweis     string          `json:"hinweis,omitempty"`
	Wunschliste *gesehen.Karte  `json:"wunschliste,omitempty"`
	Wuensche    *wunschliste    `json:"wuensche,omitempty"` // every open wish, as GET /napi/musik has it
	Satz        string          `json:"satz,omitempty"`     // what the wish did
}

func (g *gesehenAPI) get(w http.ResponseWriter, r *http.Request) {
	person := personOf(r, g.whoami)
	if person == "" {
		fehler(w, http.StatusForbidden, saysNoPerson)
		return
	}
	now, loc := time.Now(), g.loc
	if g.now != nil {
		now = g.now()
	}
	if loc == nil {
		loc = time.Local
	}
	var out gesehenAntwort
	var lesen []func(context.Context) gesehen.Karte
	if g.svc.Filme != nil {
		lesen = append(lesen, func(ctx context.Context) gesehen.Karte { return g.svc.Geschaut(ctx, person, now, loc) })
	}
	if g.svc.DAV != nil {
		lesen = append(lesen, g.svc.Gewuenschtes)
	}
	karten := make([]gesehen.Karte, len(lesen)) // at once: a slow one is said so, the others are there
	var wg sync.WaitGroup
	if g.liste != nil {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(r.Context(), anzeigeFrist)
			defer cancel()
			out.Wuensche = g.liste.lesen(ctx)
		})
	}
	for i, l := range lesen {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(r.Context(), anzeigeFrist)
			defer cancel()
			karten[i] = l(ctx)
		})
	}
	wg.Wait()
	if n := len(karten) - 1; g.svc.DAV != nil {
		out.Wunschliste, out.Arten, out.Hinweis, karten = &karten[n], gesehen.Arten, gesehen.SagtNaechstes, karten[:n]
	}
	out.Karten = karten
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, out)
}

// POST /napi/gesehen {"titel", "art"}: a wish; the same one again says that it stands there.
func (g *gesehenAPI) wunsch(w http.ResponseWriter, r *http.Request) {
	var in struct{ Titel, Art string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&in); err != nil {
		fehler(w, http.StatusBadRequest, saysUnreadable)
		return
	}
	person := personOf(r, g.whoami)
	if person == "" {
		fehler(w, http.StatusForbidden, saysNoPerson)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	art := gesehen.ArtVon(in.Art)
	res, err := g.svc.Wuenschen(ctx, person, in.Titel, art)
	if errors.Is(err, gesehen.ErrNoTitle) {
		fehler(w, http.StatusBadRequest, err.Error())
		return
	} else if err != nil {
		protokoll.Printf("homes: gesehen: wish %s: %v", person, err)
		fehler(w, http.StatusServiceUnavailable, gesehen.SagtWunschDown)
		return
	}
	protokoll.Printf("homes: gesehen: %s wished a %s (on the list: %v)", person, protokoll.Wort(art), res.Dazu)
	liste := g.svc.Gewuenschtes(ctx)
	writeJSON(w, gesehenAntwort{Satz: res.Satz, Wunschliste: &liste})
}
