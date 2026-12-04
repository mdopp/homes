package napi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/laib"
)

// auftraege are the app's Aufträge (laib ADR 0038 §4), admins only: the
// cards of the Auftragsbrett, passed through. Each route is one
// laib_auftrag call and answers the door's JSON as it is; Homes keeps no
// state and no logic of a card (no status, no routing, no worker choice).
// The dictation is the one route without Laib: speech to text through
// Home Assistant's speech-to-text (Whisper on the box), the recording
// never kept.
type auftraege struct {
	laib   *laib.Client
	whoami func(string) (string, bool)
	admin  func(string) bool
	ha     *ha.Client
	stt    ha.STT
}

// auftragWait is how long one laib_auftrag call may take (a 25 MB attachment
// included); diktatWait how long Whisper may take for a few minutes of speech.
var auftragWait, diktatWait = 30 * time.Second, 90 * time.Second

// The answers a person reads, as {"fehler":…} like the door's own.
const (
	saysNurAdmins      = "Aufträge gibt es nur für die Admins der Box."
	saysKeinBrett      = "Das Auftragsbrett gibt es auf dieser Box noch nicht: Laib kennt es erst nach seinem nächsten Update."
	saysBrettLangsam   = "Das Auftragsbrett hat nicht rechtzeitig geantwortet. Versuch es gleich noch einmal."
	saysBrettWeg       = "Die Box antwortet gerade nicht. Versuch es gleich noch einmal; hilft das nicht, sieh auf Laibs Seite nach."
	saysAuftragLeer    = "Schreib etwas hinein, bevor du es schickst."
	saysAnhangFehlt    = "Es kam keine Datei an. Wähle sie noch einmal aus."
	saysAnhangZuGross  = "Die Datei ist zu groß: höchstens 25 MB."
	saysArbeiterUnbek  = "Diesen Arbeiter gibt es nicht: qwen oder claude."
	saysKeinDiktat     = "Diktieren geht auf dieser Box noch nicht: es gibt keine Spracherkennung. Nimm die Diktierfunktion der Tastatur."
	saysDiktatUnlesbar = "Die Aufnahme ließ sich nicht lesen. Versuch es noch einmal."
	saysDiktatZuLang   = "Die Aufnahme ist zu lang: höchstens vier Minuten am Stück."
	saysDiktatLeer     = "Nichts verstanden. Sprich etwas näher am Telefon und versuch es noch einmal."
	saysDiktatSchweigt = "Die Spracherkennung antwortet gerade nicht. Tipp es lieber ein."
	maxAnhang          = 25 << 20
	maxDiktat          = 8 << 20 // 16 kHz, 16 bit, mono: about four minutes
	auftragFeldGrenze  = 64 << 10
)

func (a *auftraege) routes(gs gruppen) {
	gs.add("auftraege", "GET /napi/auftraege", a.nur(func(w http.ResponseWriter, r *http.Request) { a.tue(w, r, "liste", nil) }))
	gs.add("auftraege", "POST /napi/auftraege", a.nur(a.neu))
	gs.add("auftraege", "POST /napi/auftraege/diktat", a.nur(a.diktat))
	gs.add("auftraege", "GET /napi/auftraege/{id}", a.nur(func(w http.ResponseWriter, r *http.Request) {
		a.tue(w, r, "zeige", map[string]any{"id": r.PathValue("id")})
	}))
	gs.add("auftraege", "POST /napi/auftraege/{id}/nachricht", a.nur(a.nachricht))
	gs.add("auftraege", "POST /napi/auftraege/{id}/anhang", a.nur(a.anhaengen))
	gs.add("auftraege", "GET /napi/auftraege/{id}/anhang/{aid}", a.nur(a.anhang))
	gs.add("auftraege", "POST /napi/auftraege/{id}/arbeiter", a.nur(a.arbeiter))
}

// nur lets only an admin's device through (ADR 0038 §2: build orders only
// from the box's admins); everyone else gets 403 in words.
func (a *auftraege) nur(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p := personOf(r, a.whoami); p == "" || a.admin == nil || !a.admin(p) {
			sagFehler(w, http.StatusForbidden, saysNurAdmins)
			return
		}
		next(w, r)
	}
}

func sagFehler(w http.ResponseWriter, code int, satz string) {
	w.Header().Set("Cache-Control", "no-store")
	answer(w, code, map[string]string{"fehler": satz})
}

// ruf is one laib_auftrag call within auftragWait, its error in words.
func (a *auftraege) ruf(w http.ResponseWriter, r *http.Request, verb string, felder map[string]any) (json.RawMessage, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), auftragWait)
	defer cancel()
	out, err := a.laib.Auftrag(ctx, verb, felder)
	var nein *laib.AuftragFehler
	switch {
	case err == nil:
		return out, true
	case errors.As(err, &nein):
		sagFehler(w, http.StatusUnprocessableEntity, nein.Satz)
	case errors.Is(err, laib.ErrNoTool):
		sagFehler(w, http.StatusServiceUnavailable, saysKeinBrett)
	case errors.Is(err, context.DeadlineExceeded):
		sagFehler(w, http.StatusGatewayTimeout, saysBrettLangsam)
	default:
		log.Printf("homes: auftraege %s: %v", verb, err)
		sagFehler(w, http.StatusBadGateway, saysBrettWeg)
	}
	return nil, false
}

// tue is one call whose answer goes to the app as the door gave it.
func (a *auftraege) tue(w http.ResponseWriter, r *http.Request, verb string, felder map[string]any) {
	if out, ok := a.ruf(w, r, verb, felder); ok {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(append(out, '\n'))
	}
}

// lies is the body's JSON object of strings; false has answered 400.
func lies(w http.ResponseWriter, r *http.Request) (map[string]string, bool) {
	var body map[string]string
	if err := json.NewDecoder(io.LimitReader(r.Body, auftragFeldGrenze)).Decode(&body); err != nil {
		sagFehler(w, http.StatusBadRequest, saysAuftragLeer)
		return nil, false
	}
	return body, true
}

// POST /napi/auftraege {titel, text}: a new card, filed by the admin (the
// board gives it its worker).
func (a *auftraege) neu(w http.ResponseWriter, r *http.Request) {
	body, ok := lies(w, r)
	if !ok {
		return
	}
	titel, text := strings.TrimSpace(body["titel"]), strings.TrimSpace(body["text"])
	if titel == "" {
		sagFehler(w, http.StatusBadRequest, saysAuftragLeer)
		return
	}
	a.tue(w, r, "neu", map[string]any{"titel": titel, "text": text})
}

// POST /napi/auftraege/{id}/nachricht {text} or {wahl}: the admin's
// message, or the choice button he tapped, as he gave it.
func (a *auftraege) nachricht(w http.ResponseWriter, r *http.Request) {
	body, ok := lies(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	switch {
	case strings.TrimSpace(body["wahl"]) != "":
		a.tue(w, r, "antworte", map[string]any{"id": id, "wahl": body["wahl"]})
	case strings.TrimSpace(body["text"]) != "":
		a.tue(w, r, "schreibe", map[string]any{"id": id, "text": body["text"]})
	default:
		sagFehler(w, http.StatusBadRequest, saysAuftragLeer)
	}
}

// POST /napi/auftraege/{id}/arbeiter {auf}: qwen or claude; the board's
// answer says the effect.
func (a *auftraege) arbeiter(w http.ResponseWriter, r *http.Request) {
	body, ok := lies(w, r)
	if !ok {
		return
	}
	if auf := body["auf"]; auf != "qwen" && auf != "claude" {
		sagFehler(w, http.StatusBadRequest, saysArbeiterUnbek)
		return
	}
	a.tue(w, r, "arbeiter", map[string]any{"id": r.PathValue("id"), "auf": body["auf"]})
}

// POST /napi/auftraege/{id}/anhang, multipart with one file "datei": a
// photo, a screenshot, a sketch or any file, ≤ 25 MB, onto the card.
func (a *auftraege) anhaengen(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAnhang+1<<20)
	f, h, err := r.FormFile("datei")
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		sagFehler(w, http.StatusRequestEntityTooLarge, saysAnhangZuGross)
		return
	case err != nil:
		sagFehler(w, http.StatusBadRequest, saysAnhangFehlt)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxAnhang+1))
	if err != nil || len(data) == 0 {
		sagFehler(w, http.StatusBadRequest, saysAnhangFehlt)
		return
	}
	if len(data) > maxAnhang {
		sagFehler(w, http.StatusRequestEntityTooLarge, saysAnhangZuGross)
		return
	}
	typ := h.Header.Get("Content-Type")
	if _, _, err := mime.ParseMediaType(typ); err != nil {
		typ = http.DetectContentType(data)
	}
	a.tue(w, r, "haenge-an", map[string]any{"id": r.PathValue("id"), "name": h.Filename, "typ": typ,
		"daten": base64.StdEncoding.EncodeToString(data)})
}

// GET /napi/auftraege/{id}/anhang/{aid}: one attachment's bytes, as the
// board holds it (an SVG stays an SVG; the app draws it).
func (a *auftraege) anhang(w http.ResponseWriter, r *http.Request) {
	out, ok := a.ruf(w, r, "anhang", map[string]any{"id": r.PathValue("id"), "anhang": r.PathValue("aid")})
	if !ok {
		return
	}
	var an struct{ Name, Typ, Daten string }
	err := json.Unmarshal(out, &an)
	data, err2 := base64.StdEncoding.DecodeString(an.Daten)
	if err = errors.Join(err, err2); err != nil {
		log.Printf("homes: auftraege anhang: %v", err)
		sagFehler(w, http.StatusBadGateway, saysBrettWeg)
		return
	}
	if _, _, err := mime.ParseMediaType(an.Typ); err != nil {
		an.Typ = "application/octet-stream"
	}
	w.Header().Set("Content-Type", an.Typ)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": an.Name}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Write(data)
}

// POST /napi/auftraege/diktat: a 16-bit mono PCM WAV → {"text":…} through
// Home Assistant's speech-to-text, Whisper on the box (ADR 0038 §4: the
// voice stays in the house). Neither the recording nor the words are kept.
func (a *auftraege) diktat(w http.ResponseWriter, r *http.Request) {
	if !a.stt.Hoert(a.ha) {
		sagFehler(w, http.StatusServiceUnavailable, saysKeinDiktat)
		return
	}
	speech, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxDiktat))
	var tooBig *http.MaxBytesError
	rate, wav := ha.WAVRate(speech)
	switch {
	case errors.As(err, &tooBig):
		sagFehler(w, http.StatusRequestEntityTooLarge, saysDiktatZuLang)
		return
	case err != nil || !wav:
		sagFehler(w, http.StatusBadRequest, saysDiktatUnlesbar)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), diktatWait)
	defer cancel()
	text, err := a.ha.Transcribe(ctx, a.stt.Provider, a.stt.Sprache(), rate, speech)
	switch {
	case errors.Is(err, ha.ErrNotUnderstood):
		sagFehler(w, http.StatusUnprocessableEntity, saysDiktatLeer)
	case errors.Is(err, context.DeadlineExceeded):
		sagFehler(w, http.StatusGatewayTimeout, saysDiktatSchweigt)
	case err != nil:
		log.Printf("homes: auftraege diktat %s: %v", a.stt.Provider, err)
		sagFehler(w, http.StatusBadGateway, saysDiktatSchweigt)
	default:
		w.Header().Set("Cache-Control", "no-store")
		answer(w, http.StatusOK, map[string]string{"text": text})
	}
}
