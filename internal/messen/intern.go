package messen

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Pfad is where the Werkstatt files a request and reads it back (ADR 0006
// §6, its amendment 2026-12-05: `werkstatt messen`, no longer through
// Laib): Homes' own port on the box, never through Caddy.
const Pfad = "/intern/messen"

// Intern serves Pfad with the bearer only the Werkstatt holds
// (HOMES_MESSEN_TOKEN, laib#1359). Wer is the person and device a name stands for:
// a device's id, or a person with a paired phone (device ""); ok false:
// nobody to ask.
type Intern struct {
	Token string
	Store *Store
	Wer   func(name string) (person, geraet string, ok bool)
}

// anfrageIn is the Werkstatt's request; Von names who asked there (a label,
// shown to the person, never a right).
type anfrageIn struct {
	An       string `json:"an"`
	Art      string `json:"art"`
	Ziel     string `json:"ziel"`
	Port     int    `json:"port"`
	TLS      bool   `json:"tls"`
	Kopf     bool   `json:"kopf"`
	Von      string `json:"von"`
	Sekunden int    `json:"sekunden"`
}

func antwort(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (in *Intern) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tok, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	switch {
	case r.Header.Get("X-Homes-Proxy") != "" || r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("X-Forwarded-Host") != "" || r.Header.Get("Remote-User") != "":
		antwort(w, http.StatusForbidden, map[string]string{"grund": "Nur von der Box, nicht über die öffentliche Route."})
		return
	case in.Token == "" || subtle.ConstantTimeCompare([]byte(tok), []byte(in.Token)) != 1:
		antwort(w, http.StatusUnauthorized, map[string]string{"grund": "Nur die Werkstatt fragt hier, mit ihrem Schlüssel."})
		return
	}
	if id, ok := strings.CutPrefix(r.URL.Path, Pfad+"/"); ok && r.Method == http.MethodGet {
		in.lies(w, r, id)
		return
	}
	if r.URL.Path != Pfad || r.Method != http.MethodPost {
		antwort(w, http.StatusNotFound, map[string]string{"grund": "POST " + Pfad + " oder GET " + Pfad + "/<id>"})
		return
	}
	var q anfrageIn
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&q); err != nil {
		antwort(w, http.StatusBadRequest, map[string]string{"grund": "kein JSON"})
		return
	}
	person, geraet, ok := in.Wer(q.An)
	if !ok {
		antwort(w, http.StatusNotFound, map[string]string{"grund": q.An + " hat kein gekoppeltes Telefon mit der Homes-App"})
		return
	}
	a, err := in.Store.Neu(person, geraet, q.Von, q.Art, q.Ziel, q.Port, q.TLS, q.Kopf, time.Duration(q.Sekunden)*time.Second)
	var regel Regel
	switch {
	case errors.As(err, &regel):
		antwort(w, http.StatusBadRequest, map[string]string{"grund": regel.Grund})
	case errors.Is(err, ErrZuViele):
		antwort(w, http.StatusTooManyRequests, map[string]string{"grund": "Höchstens 30 Messungen in 10 Minuten je Telefon; später noch einmal."})
	case err != nil:
		antwort(w, http.StatusInternalServerError, map[string]string{"grund": "Homes konnte die Anfrage nicht speichern."})
	default:
		antwort(w, http.StatusCreated, map[string]string{"id": a.ID, "beschreibung": a.Beschreibung, "an": a.An})
	}
}

// lies answers one request as it stands, held up to ?warten= seconds (at
// most 60) until it is final.
func (in *Intern) lies(w http.ResponseWriter, r *http.Request, id string) {
	s, _ := strconv.Atoi(r.URL.Query().Get("warten"))
	a, ok := in.Store.Warte(r.Context(), id, time.Duration(min(max(s, 0), 60))*time.Second)
	if !ok {
		antwort(w, http.StatusNotFound, map[string]string{"grund": "keine Messung " + id})
		return
	}
	antwort(w, http.StatusOK, map[string]any{"id": a.ID, "status": a.Status, "geraet": a.GeraetName, "beschreibung": a.Beschreibung, "ergebnis": a.Ergebnis})
}
