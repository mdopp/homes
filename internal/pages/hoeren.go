package pages

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

// STT is the speech-to-text the Sprechen field's microphone uses (haus#63):
// Home Assistant's, through Homes, so a sentence spoken into the field is
// heard by Whisper on the box, never by a browser's cloud. No provider, or
// no HA: no microphone.
type STT = ha.STT

// HoerenPath is where the field's microphone sends what it recorded.
const HoerenPath = "/sprechen/hoeren"

// sttWait is how long Homes waits for HA's speech-to-text; maxSpeech caps a
// recording (16 kHz, 16 bit, mono: about a minute; the page stops at 30 s).
var sttWait = 60 * time.Second

const maxSpeech = 2 << 20

// What the microphone says when it gets no words (haus#63): plain, and
// what to do instead.
const (
	saysNotHeard   = "Nichts verstanden. Sprich etwas näher am Telefon und versuch es noch einmal."
	saysNoSTT      = "Die Spracherkennung antwortet gerade nicht. Tippe deine Frage lieber ein."
	saysBadSpeech  = "Die Aufnahme ließ sich nicht lesen. Versuch es noch einmal."
	saysSpeechLong = "Die Aufnahme ist zu lang: höchstens eine halbe Minute."
)

// canHear says whether the field gets a microphone.
func canHear(cfg StartConfig) bool {
	return cfg.STT.Hoert(cfg.HA)
}

// micButton is the microphone beside the field: hidden until the page's
// script knows the browser can record.
const micButton = `<button type=button class="rund mikro" aria-label="Sprechen statt tippen" aria-pressed=false hidden>` +
	`<svg viewBox="0 0 24 24" aria-hidden=true><rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5.5 11a6.5 6.5 0 0 0 13 0M12 17.5V21"/></svg></button>`

// Hoeren turns the microphone's recording into words (haus#63): a 16-bit
// mono PCM WAV from the page, passed to HA's speech-to-text as it is, and
// the words back as {"ok":true,"text":…}; the page then sends them like
// typed ones. Only a person, only from Homes' own page; nothing is kept —
// not the recording, not the words. Anything that is no words is one
// plain line ({"ok":false,"says":…}), HA's detail in the log.
func Hoeren(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "Hier geht nur eine Aufnahme aus dem Sprechen-Feld hin.", http.StatusMethodNotAllowed)
			return
		}
		if !canHear(cfg) {
			http.NotFound(w, r)
			return
		}
		if !fromHomes(r) {
			http.Error(w, "Sprechen geht nur von Homes' eigener Seite.", http.StatusForbidden)
			return
		}
		speech, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSpeech))
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &tooBig):
			heard(w, http.StatusRequestEntityTooLarge, "", saysSpeechLong)
			return
		case err != nil:
			heard(w, http.StatusBadRequest, "", saysBadSpeech)
			return
		}
		rate, ok := ha.WAVRate(speech)
		if !ok {
			heard(w, http.StatusBadRequest, "", saysBadSpeech)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), sttWait)
		defer cancel()
		text, err := cfg.HA.Transcribe(ctx, cfg.STT.Provider, cfg.STT.Sprache(), rate, speech)
		switch {
		case errors.Is(err, ha.ErrNotUnderstood):
			heard(w, http.StatusOK, "", saysNotHeard)
		case err != nil:
			log.Printf("homes: sprechen: speech-to-text %s: %v", cfg.STT.Provider, err)
			heard(w, http.StatusBadGateway, "", saysNoSTT)
		default:
			cfg.Usage.Count("sprechen.mikrofon") // that the microphone was used, never what was said (haus#50)
			heard(w, http.StatusOK, text, "")
		}
	}
}

// heard is Hoeren's answer: the words, or the line why there are none.
func heard(w http.ResponseWriter, code int, text, says string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if says != "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "says": says})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "text": text})
}
