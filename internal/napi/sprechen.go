package napi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/texte"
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
	notify *notify.Client // a long answer the person left, to their chat; nil: it waits in the app
	zuege  *zuege
}

// sprechenWait is the Bote's first word, sprechenTurn the whole turn
// (bote.Zug), haWait Home Assistant's own intents; variables for the tests.
var sprechenWait, sprechenTurn, haWait = bote.ErstesWort, bote.GanzerZug, 8 * time.Second

// What the tile's routes say, as {"fehler"}.
const (
	saysSprechenLeer = "Sag oder schreib etwas, bevor du es schickst."
	saysSprechenLang = "Das ist zu lang: höchstens 1000 Zeichen."
	saysKeinHoeren   = "Zuhören geht auf dieser Box noch nicht: es gibt keine Spracherkennung."
	maxSprechen      = 1000
)

func (s *sprechen) routes(gs gruppen) {
	if s.zuege == nil {
		s.zuege = &zuege{m: map[string]*zug{}}
	}
	gs.add("sprechen", "POST /napi/sprechen", s.senden)
	gs.add("sprechen", "GET /napi/sprechen/zug/{id}", s.zugStand)
	gs.add("sprechen", "POST /napi/sprechen/hoeren", func(w http.ResponseWriter, r *http.Request) { hoeren(w, r, s.ha, s.stt, saysKeinHoeren) })
}

// POST /napi/sprechen {"text", "verfolgen"?} → {"antwort", "erledigt"?,
// "wahl"?, "hinweis"?}; with "verfolgen": true and a person, a sentence
// HA did not take is a followed turn instead: 202 {"zug", "stand"}, its
// steps and its end at GET /napi/sprechen/zug/{id} (sprechen_zug.go). Home Assistant's own intents hear the sentence first
// (field report 2026-12-07: „Schalte das Bürolicht aus.“ switched at once,
// and the sheet then waited half a minute for the model's „OK“): what HA
// did or answered is the reply at once, erledigt true when it switched.
// The Bote's directory asks HA first the same way (laib#520), but Hermes
// still runs the model for every message; here the model is not asked.
// Everything else is the Bote's reply as it came (Markdown), its choices
// taken off its last line (brett.WahlAus), and when it broke off what came
// with Homes' line why. No reply: {"fehler"}, 503 the assistant is silent,
// 504 no first word in time.
//
// From outside (ADR 0009 §4) nothing of this may act on the house: HA is
// asked only whether the sentence would switch something, and then the
// answer is the refusal with the device's page (409, draussen.go);
// everything else goes to the Hermes without a switch, and a reply that
// says it was asked to switch carries "grund" and "seite" too. Without
// that Hermes the whole route is refused.
func (s *sprechen) senden(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text      string
		Verfolgen bool
	}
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
	b, nurDaheimSatz := s.bote, ""
	if !daheim.Darf(r.Context()) { // the Bote switches when asked to: from outside only the Hermes that reads (ADR 0009 §4)
		if b = s.bote.Unterwegs; b == nil {
			daheim.Pruefen(r.Context()) // refused; draussen answers
			return
		}
		nurDaheimSatz = texte.Von(r).T(GrundDraussen)
	}
	s.usage.Count("sprechen.senden") // that one was sent, never what (haus#50), as the web's field
	if nurDaheimSatz != "" {
		if geraet, ja := s.willSchalten(r, text); ja {
			seite := raeume
			if geraet != "" {
				seite = cards.ThingPage(geraet)
			}
			nurDaheim(w, r, seite)
			return
		}
	} else if e, ok := s.hausZuerst(r, text); ok {
		out := map[string]any{"antwort": e.Satz}
		if e.Geschalt {
			out["erledigt"] = true
		}
		sag(w, out)
		return
	}
	person := personOf(r, s.whoami)
	if body.Verfolgen && person != "" {
		s.verfolgen(w, r, b, person, text, nurDaheimSatz)
		return
	}
	reply, aus := b.Zug(r.Context(), bote.Person{User: person}, text, sprechenWait, sprechenTurn, nil, nil)
	out := zugAntwort(reply, aus, nurDaheimSatz)
	code := http.StatusOK
	switch aus {
	case bote.Stumm:
		code = http.StatusServiceUnavailable
	case bote.Langsam, bote.Zeitende:
		code = http.StatusGatewayTimeout
	}
	w.Header().Set("Cache-Control", "no-store")
	answer(w, code, out)
}

// willSchalten is whether Home Assistant's own intents take text for a
// switch, within haWait; nothing is run.
func (s *sprechen) willSchalten(r *http.Request, text string) (string, bool) {
	if s.ha == nil {
		return "", false
	}
	ctx, cancel := context.WithTimeout(r.Context(), haWait)
	defer cancel()
	lang, _, _ := strings.Cut(s.stt.Sprache(), "-")
	return s.ha.WillSchalten(ctx, text, lang)
}

// hausZuerst is Home Assistant's own answer to text, within haWait; not ok
// without HA or when it did not understand.
func (s *sprechen) hausZuerst(r *http.Request, text string) (ha.Erledigt, bool) {
	if s.ha == nil {
		return ha.Erledigt{}, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), haWait)
	defer cancel()
	lang, _, _ := strings.Cut(s.stt.Sprache(), "-")
	return s.ha.Verstehen(ctx, text, lang)
}
