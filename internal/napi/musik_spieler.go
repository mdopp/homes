package napi

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/sammlung"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// spielerAPI is the music in the app's player (owner 2026-12-25, ADR 0001
// §17): the household's collection as the device's person has it, whole, so
// the phone searches it by itself; the sound and the covers; hearts, plays,
// playlists; music on a speaker at home. Jellyfin's address and key stay here.
type spielerAPI struct {
	musik   *sammlung.Service
	boxen   *player.Lautsprecher // nil: no Home Assistant
	witness *schalter.Witness
	whoami  func(bearer string) (string, bool)
}

// liedRoute sends a whole song; how long that takes is the phone's line.
const liedRoute = "GET /napi/hoeren/musik/lied/{id}"

func (m spielerAPI) routes(gs gruppen) {
	add := jePerson(gs, "musik", m.whoami, musikFehler)
	add("GET /napi/hoeren/musik", m.alles)
	add(liedRoute, m.lied)
	add("GET /napi/hoeren/musik/bild/{id}", m.bild)
	add("GET /napi/hoeren/musik/welle/{id}", m.welle)
	add("GET /napi/hoeren/musik/text/{id}", m.text)
	add("GET /napi/hoeren/musik/mix/{id}", m.ausLied)
	add("POST /napi/hoeren/musik/herz", m.herz)
	add("POST /napi/hoeren/musik/gehoert", m.gehoert)
	add("POST /napi/hoeren/musik/nicht", m.nicht)
	add("POST /napi/hoeren/musik/playlist", m.playlist)
	if m.boxen != nil {
		add("GET /napi/hoeren/musik/lautsprecher", alltag(m.lautsprecher))
		add("POST /napi/hoeren/musik/lautsprecher", alltag(m.spielen))
		add("POST /napi/hoeren/musik/lautsprecher/steuern", alltag(m.steuern))
	}
}

func musikFehler(w http.ResponseWriter, r *http.Request, err error) {
	ablehnung(r, err)
	var haus errHaus
	switch code := player.Bekannt(err); {
	case code != 0:
		fehler(w, code, err.Error())
	case errors.Is(err, errAnfrage), errors.Is(err, sammlung.ErrName), errors.Is(err, sammlung.ErrWas):
		fehler(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, sammlung.ErrUnbekannt), errors.Is(err, jellyfin.ErrFremd):
		fehler(w, http.StatusNotFound, err.Error())
	case errors.Is(err, sammlung.ErrLiest):
		fehler(w, http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, jellyfin.ErrNoUser):
		fehler(w, http.StatusConflict, texte.Von(r).T("spieler.kein-konto"))
	case errors.Is(err, daheim.ErrDraussen): // the answer is draussen's
	default:
		wort := texte.ID("spieler.stumm")
		if errors.As(err, &haus) {
			wort = "hoeren.haus-weg"
		}
		fehler(w, http.StatusBadGateway, texte.Von(r).T(wort))
	}
}

// alles is the whole collection: packed, and only when it changed (ETag).
func (m spielerAPI) alles(w http.ResponseWriter, r *http.Request, person string) error {
	a, err := m.musik.Lesen(r.Context(), person)
	if err != nil {
		return err
	}
	return sagSammlung(w, r, a)
}

func sagSammlung(w http.ResponseWriter, r *http.Request, a sammlung.Alles) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	summe := sha256.Sum256(raw)
	stand := `"` + hex.EncodeToString(summe[:12]) + `"`
	w.Header().Set("ETag", stand)
	w.Header().Set("Vary", "Accept-Encoding")
	if r.Header.Get("If-None-Match") == stand {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Write(raw)
		return nil
	}
	w.Header().Set("Content-Encoding", "gzip")
	z := gzip.NewWriter(w)
	io.Copy(z, bytes.NewReader(raw))
	z.Close()
	return nil
}

func (m spielerAPI) lied(w http.ResponseWriter, r *http.Request, person string) error {
	res, err := m.musik.Ton(r.Context(), r.PathValue("id"), r.URL.Query().Get("klein") != "", r.Header.Get("Range"))
	if err != nil {
		return err
	}
	tonWeiter(w, res)
	return nil
}

func (m spielerAPI) bild(w http.ResponseWriter, r *http.Request, person string) error {
	raw, err := m.musik.Bild(r.Context(), r.PathValue("id"))
	if err != nil {
		if strings.HasPrefix(err.Error(), "jellyfin 404") {
			return sammlung.ErrUnbekannt
		}
		return err
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Write(raw)
	return nil
}

func (m spielerAPI) welle(w http.ResponseWriter, r *http.Request, _ string) error {
	b, err := m.musik.Welle(r.Context(), r.PathValue("id"))
	if err == nil {
		SagWelle(w, b)
	}
	return err
}

// SagWelle is a song's loudness as the app reads it.
func SagWelle(w http.ResponseWriter, b []byte) {
	werte := make([]int, len(b))
	for i, v := range b {
		werte[i] = int(v)
	}
	writeJSON(w, map[string]any{"welle": werte})
}

func (m spielerAPI) text(w http.ResponseWriter, r *http.Request, _ string) error {
	zs, err := m.musik.Text(r.Context(), r.PathValue("id"))
	if err == nil {
		writeJSON(w, map[string]any{"zeilen": zs})
	}
	return err
}

func (m spielerAPI) ausLied(w http.ResponseWriter, r *http.Request, person string) error {
	ids, err := m.musik.AusLied(r.Context(), person, r.PathValue("id"))
	if err == nil {
		writeJSON(w, map[string]any{"lieder": ids})
	}
	return err
}

func (m spielerAPI) herz(w http.ResponseWriter, r *http.Request, person string) error {
	var in struct {
		ID string `json:"id"`
		An bool   `json:"an"`
	}
	if err := liesKoerper(r, &in); err != nil {
		return err
	}
	return musikJa(w, m.musik.Herz(r.Context(), person, in.ID, in.An))
}

func musikJa(w http.ResponseWriter, err error) error {
	if err == nil {
		writeJSON(w, map[string]any{"ok": true})
	}
	return err
}

// gehoert counts plays; genommen is how many of them from the front.
func (m spielerAPI) gehoert(w http.ResponseWriter, r *http.Request, person string) error {
	var in struct {
		Lieder []sammlung.Gehoert `json:"lieder"`
	}
	if err := liesKoerper(r, &in); err != nil {
		return err
	}
	n, err := m.musik.Melden(r.Context(), person, in.Lieder)
	if n == 0 && err != nil {
		return err
	}
	writeJSON(w, map[string]any{"genommen": n})
	return nil
}

func (m spielerAPI) nicht(w http.ResponseWriter, r *http.Request, person string) error {
	var in struct {
		ID string `json:"id"`
	}
	if err := liesKoerper(r, &in); err != nil {
		return err
	}
	return musikJa(w, m.musik.NichtImMix(r.Context(), person, in.ID))
}

func (m spielerAPI) playlist(w http.ResponseWriter, r *http.Request, person string) error {
	var in sammlung.Aenderung
	if err := liesLang(r, &in); err != nil {
		return err
	}
	id, err := m.musik.Aendern(r.Context(), person, in)
	if err != nil {
		return err
	}
	writeJSON(w, map[string]any{"id": id})
	return nil
}

// liesLang reads a body that names many songs.
func liesLang(r *http.Request, in any) error {
	if json.NewDecoder(io.LimitReader(r.Body, 512<<10)).Decode(in) != nil {
		return errAnfrage
	}
	return nil
}

func (m spielerAPI) lautsprecher(w http.ResponseWriter, r *http.Request, _ string) error {
	return boxen(w, r, m.boxen.MusikAlle)
}

// meisteLieder a speaker is given at once.
const meisteLieder = 200

func (m spielerAPI) spielen(w http.ResponseWriter, r *http.Request, person string) error {
	var in struct {
		EntityID string   `json:"entity_id"`
		Lieder   []string `json:"lieder"`
		Sekunden float64  `json:"sekunden"`
	}
	if err := cmp.Or(daheim.Pruefen(r.Context()), liesLang(r, &in)); err != nil {
		return err
	}
	lieder := in.Lieder[:min(len(in.Lieder), meisteLieder)]
	gibt, err := m.musik.Vorhanden(r.Context(), lieder)
	if err != nil {
		return err
	}
	if gibt[0] != lieder[0] {
		in.Sekunden = 0 // the place was in a song that is gone
	}
	d, kontext, err := m.boxen.MusikSpielen(r.Context(), in.EntityID, gibt, in.Sekunden)
	if err != nil {
		return ausHaus(err)
	}
	m.boxen.Gestartet(r.Context(), in.EntityID, gross(person))
	m.witness.Saw(person, "music_assistant.play_media", in.EntityID, kontext)
	writeJSON(w, d)
	return nil
}

func (m spielerAPI) steuern(w http.ResponseWriter, r *http.Request, person string) error {
	return steuere(w, r, person, m.witness, func(in aufBox) (any, string, error) {
		return m.boxen.MusikSteuern(r.Context(), in.EntityID, in.Was, in.Wert)
	})
}
