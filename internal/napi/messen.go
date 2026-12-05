package napi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mdopp/homes/internal/messen"
	"github.com/mdopp/homes/internal/telefon"
)

// Das Telefon misst für die Werkstatt (homes ADR 0006, owner 2026-12-03):
// what the Werkstatt asked this device's person to measure waits here; the
// app asks her, says yes or no, measures and posts the result. Only the
// device's person's requests, never the request's; the result only from
// the device that said yes.

const (
	saysMessungWeg    = "Ein anderes Telefon hat schon geantwortet, oder die Anfrage ist abgelaufen."
	saysMessungFremd  = "Diese Messung wartet nicht auf dieses Telefon."
	saysMessungKaputt = "Das Ergebnis ist kein JSON oder größer als 16 KB."
)

type messenAPI struct {
	store  *messen.Store
	geraet func(bearer string) (telefon.Geraet, bool)
}

// messungRaus is a request as the app reads it (homes-android data/Napi.kt).
type messungRaus struct {
	ID           string `json:"id"`
	Art          string `json:"art"`
	Ziel         string `json:"ziel"`
	Port         int    `json:"port"`
	TLS          bool   `json:"tls"`
	Kopf         bool   `json:"kopf"`
	Beschreibung string `json:"beschreibung"`
	Von          string `json:"von"`
	BisMS        int64  `json:"bis_ms"`
}

// routes are core (ADR 0003 §1, ADR 0006 §6): no module, no backend; without the queue none.
func (m *messenAPI) routes(mux *http.ServeMux, auth func(http.HandlerFunc) http.HandlerFunc) {
	if m.store == nil || m.geraet == nil {
		return
	}
	mux.HandleFunc("GET /napi/messen", auth(m.mit(m.list)))
	mux.HandleFunc("POST /napi/messen/{id}/antwort", auth(m.mit(m.antwort)))
	mux.HandleFunc("POST /napi/messen/{id}/ergebnis", auth(m.mit(m.ergebnis)))
}

// mit hands a route the device behind the bearer: 403 for one of nobody.
func (m *messenAPI) mit(next func(http.ResponseWriter, *http.Request, telefon.Geraet)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		b, _ := bearerOf(r)
		g, ok := m.geraet(b)
		if !ok || !validPerson(g.Person) {
			fehler(w, http.StatusForbidden, saysNoPerson)
			return
		}
		next(w, r, g)
	}
}

// GET /napi/messen → {messungen: [{id, art, ziel, port, tls, kopf, beschreibung, von, bis_ms}]}: what waits for this device.
func (m *messenAPI) list(w http.ResponseWriter, _ *http.Request, g telefon.Geraet) {
	out := []messungRaus{}
	for _, a := range m.store.Offen(g.Person, g.ID) {
		out = append(out, messungRaus{a.ID, a.Art, a.Ziel, a.Port, a.TLS, a.Kopf, a.Beschreibung, a.Von, a.Bis.UnixMilli()})
	}
	answer(w, http.StatusOK, map[string]any{"messungen": out})
}

// POST /napi/messen/{id}/antwort {erlaubt} → {ok}; 409 {fehler} when another phone took it or it expired, 404 when it is not hers.
func (m *messenAPI) antwort(w http.ResponseWriter, r *http.Request, g telefon.Geraet) {
	var in struct {
		Erlaubt *bool `json:"erlaubt"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in) != nil || in.Erlaubt == nil {
		fehler(w, http.StatusBadRequest, "Erwartet {\"erlaubt\": true oder false}.")
		return
	}
	m.fertig(w, m.store.Antworte(r.PathValue("id"), g.Person, g.ID, g.Name, *in.Erlaubt))
}

// POST /napi/messen/{id}/ergebnis {ok, zusammenfassung, ms, fehler?, daten} → {ok}; only after this device's yes.
func (m *messenAPI) ergebnis(w http.ResponseWriter, r *http.Request, g telefon.Geraet) {
	var e messen.Ergebnis
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, messen.MaxErgebnis)).Decode(&e) != nil {
		fehler(w, http.StatusBadRequest, saysMessungKaputt)
		return
	}
	m.fertig(w, m.store.Ergebnis(r.PathValue("id"), g.Person, g.ID, e))
}

func (m *messenAPI) fertig(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, messen.ErrWeg):
		fehler(w, http.StatusConflict, saysMessungWeg)
	case errors.Is(err, messen.ErrFremd):
		fehler(w, http.StatusNotFound, saysMessungFremd)
	case err != nil:
		fehler(w, http.StatusInternalServerError, "Homes konnte die Antwort nicht speichern.")
	default:
		answer(w, http.StatusOK, map[string]any{"ok": true})
	}
}
