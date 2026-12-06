package napi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/usage"
)

// sprechen is the app's Sprechen tile (owner 2026-12-06: a tap listens at
// once, the answer right there): what the person said, heard by the box's
// speech-to-text, and one sentence to the Bote as that person, as the web's
// Sprechen field sends it (internal/pages/sprechen.go, the same bote.Zug).
// Homes relays and decides nothing (haus#1); neither the recording nor the
// words are kept.
type sprechen struct {
	bote   *bote.Client
	whoami func(string) (string, bool)
	ha     *ha.Client
	stt    ha.STT
	usage  *usage.Counter
}

// sprechenWait is the Bote's first word, sprechenTurn the whole turn
// (bote.Zug); variables for the tests.
var sprechenWait, sprechenTurn = bote.ErstesWort, bote.GanzerZug

// What the tile's routes say, as {"fehler"}.
const (
	saysSprechenLeer = "Sag oder schreib etwas, bevor du es schickst."
	saysSprechenLang = "Das ist zu lang: höchstens 1000 Zeichen."
	saysKeinHoeren   = "Zuhören geht auf dieser Box noch nicht: es gibt keine Spracherkennung."
	maxSprechen      = 1000
)

func (s *sprechen) routes(gs gruppen) {
	gs.add("sprechen", "POST /napi/sprechen", s.senden)
	gs.add("sprechen", "POST /napi/sprechen/hoeren", func(w http.ResponseWriter, r *http.Request) { hoeren(w, r, s.ha, s.stt, saysKeinHoeren) })
}

// POST /napi/sprechen {"text"} → {"antwort", "wahl"?, "hinweis"?}: the
// Bote's reply as it came (Markdown), its choices taken off its last line
// (brett.WahlAus), and when it broke off what came with Homes' line why.
// No reply: {"fehler"}, 503 the assistant is silent, 504 no first word in
// time.
func (s *sprechen) senden(w http.ResponseWriter, r *http.Request) {
	var body struct{ Text string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&body); err != nil {
		sagFehler(w, http.StatusBadRequest, saysSprechenLeer)
		return
	}
	text := strings.TrimSpace(body.Text)
	switch {
	case text == "":
		sagFehler(w, http.StatusBadRequest, saysSprechenLeer)
		return
	case utf8.RuneCountInString(text) > maxSprechen:
		sagFehler(w, http.StatusBadRequest, saysSprechenLang)
		return
	}
	s.usage.Count("sprechen.senden") // that one was sent, never what (haus#50), as the web's field
	reply, aus := s.bote.Zug(r.Context(), bote.Person{User: personOf(r, s.whoami)}, text, sprechenWait, sprechenTurn, nil)
	switch aus {
	case bote.Stumm:
		sagFehler(w, http.StatusServiceUnavailable, assistent.Stumm(assistent.Name()))
		return
	case bote.Langsam:
		sagFehler(w, http.StatusGatewayTimeout, assistent.Langsam(assistent.Name()))
		return
	}
	antwort, wahl := brett.WahlAus(reply)
	out := map[string]any{"antwort": antwort}
	if wahl != nil {
		out["wahl"] = wahl
	}
	if aus == bote.Abgebrochen {
		out["hinweis"] = assistent.Abgebrochen(assistent.Name())
	}
	w.Header().Set("Cache-Control", "no-store")
	answer(w, http.StatusOK, out)
}
