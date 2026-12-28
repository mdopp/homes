package napi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// auftraege are the app's Aufträge (laib ADR 0038 §4), admins only: the
// cards of the Auftragsbrett, from Hermes' own Kanban API behind its door
// in the bote pod (internal/brett), never through Laib (owner 2026-12-04:
// „Laib muss sicher und stabil sein“). Each route is one or two calls of
// the door; Homes keeps no state of a card and decides nothing of it (no
// routing, no worker choice): it says the board in the app's words. The
// list is the board's cards only (owner 2026-12-06: „Es bleibt getrennt.“):
// Laib's Box-Aufgaben and proposals are on the Box page, decided in Laib's
// inbox. The dictation is the one route without the board: speech to
// text through Home Assistant (Whisper on the box), the recording never kept.
type auftraege struct {
	brett   *brett.Client
	whoami  func(string) (string, bool)
	admin   func(string) bool
	ha      *ha.Client
	stt     ha.STT
	katalog *judge.Katalog // llama's models for a card (the proxy's /v1/models); nil: Claude only
	haus    *judge.Client  // the household model, which talks a card through in Besprechung; nil: it says it cannot
	laufend *schreibt      // the Besprechung answers being written now
	laib    *laib.Client   // the Skills area's list (skills.go); nil: it says Laib is not set up for Homes
	vorrat  skillVorrat    // Laib's last skill list (skillvorrat.go)
	loc     *time.Location // the house's clock, for a skill's last and next run
	now     func() time.Time
}

// auftragWait is how long a route may wait for the board (a 25 MB
// attachment included); diktatWait how long Whisper may take for a few
// minutes of speech.
var auftragWait, diktatWait = 30 * time.Second, 90 * time.Second

// The answers a person reads, as {"fehler":…}.
const (
	saysKeinBrett      = "Die Werkstatt ist noch nicht fertig eingerichtet; das geschieht bei ihrem nächsten Start. Versuch es später noch einmal."
	saysBrettLangsam   = "Die Werkstatt hat nicht rechtzeitig geantwortet. Versuch es gleich noch einmal."
	saysBrettWeg       = "Die Werkstatt antwortet gerade nicht. Versuch es gleich noch einmal; hilft das nicht, sieh auf Laibs Seite nach, ob der Bote läuft."
	saysBrettZu        = "Die Werkstatt lässt Homes gerade nicht hinein. Sieh auf Laibs Seite nach, ob der Bote läuft; nach seinem nächsten Start geht es wieder."
	saysBrettNein      = "Die Werkstatt hat das nicht angenommen. Lade den Auftrag neu und versuch es noch einmal."
	saysAuftragWeg     = "Diesen Auftrag gibt es auf dem Brett nicht (mehr). Lade die Liste neu."
	saysAnhangWeg      = "Diese Datei hat der Auftrag nicht. Öffne den Auftrag neu."
	saysAuftragLeer    = "Schreib etwas hinein, bevor du es schickst."
	saysAuftragLang    = "Das ist zu lang: der Titel höchstens 200 Zeichen, der Text höchstens 20.000."
	saysAnhangFehlt    = "Es kam keine Datei an. Wähle sie noch einmal aus."
	saysAnhangZuGross  = "Die Datei ist zu groß: höchstens 25 MB."
	saysKeinDiktat     = "Diktieren geht auf dieser Box noch nicht: es gibt keine Spracherkennung. Nimm die Diktierfunktion der Tastatur."
	saysDiktatUnlesbar = "Die Aufnahme ließ sich nicht lesen. Versuch es noch einmal."
	saysDiktatZuLang   = "Die Aufnahme ist zu lang: höchstens vier Minuten am Stück."
	saysDiktatLeer     = "Nichts verstanden. Sprich etwas näher am Telefon und versuch es noch einmal."
	saysDiktatSchweigt = "Die Spracherkennung antwortet gerade nicht. Tipp es lieber ein."
	maxAnhang          = brett.MaxAnhang
	maxDiktat          = 8 << 20 // 16 kHz, 16 bit, mono: about four minutes
	auftragFeldGrenze  = 64 << 10
	maxTitel, maxText  = 200, 20000
)

func (a *auftraege) routes(gs gruppen) {
	gs.add("auftraege", "GET /napi/auftraege", a.nur(brettZeit(a.liste)))
	gs.add("auftraege", "POST /napi/auftraege", a.nur(brettZeit(a.neu)))
	gs.add("auftraege", "POST /napi/auftraege/diktat", a.nur(a.diktat))
	gs.add("auftraege", "GET /napi/auftraege/{id}", a.nur(brettZeit(a.zeige)))
	gs.add("auftraege", "POST /napi/auftraege/{id}/nachricht", a.nur(brettZeit(a.nachricht)))
	gs.add("auftraege", "POST /napi/auftraege/{id}/anhang", a.nur(brettZeit(a.anhaengen)))
	gs.add("auftraege", "GET /napi/auftraege/{id}/anhang/{aid}", a.nur(brettZeit(a.anhang)))
	gs.add("auftraege", "POST /napi/auftraege/{id}/los", a.nur(brettZeit(a.los)))
	gs.add("auftraege", "POST /napi/auftraege/{id}/anhalten", a.nur(brettZeit(a.anhalten)))
	gs.add("auftraege", "POST /napi/auftraege/{id}/brief", a.nur(brettZeit(a.brief)))
	gs.add("auftraege", "DELETE /napi/auftraege/{id}", a.nur(brettZeit(a.wegraeumen)))
	gs.add("auftraege", "GET /napi/auftraege/modelle", a.nur(brettZeit(a.modellListe)))
	gs.add("auftraege", "POST /napi/auftraege/{id}/modell", a.nur(brettZeit(a.modell)))
	a.skillRoutes(gs)
}

// nur lets only an admin's device through (ADR 0038 §2: build orders only
// from the box's admins); everyone else gets 403 in words. A card's id
// that cannot be the board's is the board's „gibt es nicht“, asked nowhere.
func (a *auftraege) nur(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p := personOf(r, a.whoami); p == "" || a.admin == nil || !a.admin(p) {
			sagFehler(w, http.StatusForbidden, texte.Von(r).T("auftraege.nur-admins"))
			return
		}
		if id := r.PathValue("id"); id != "" && !brett.GueltigeID(id) {
			sagFehler(w, http.StatusNotFound, saysAuftragWeg)
			return
		}
		next(w, r)
	}
}

// brettZeit is a route of the board, within auftragWait.
func brettZeit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), auftragWait)
		defer cancel()
		next(w, r.WithContext(ctx))
	}
}

func sagFehler(w http.ResponseWriter, code int, satz string) {
	w.Header().Set("Cache-Control", "no-store")
	answer(w, code, map[string]string{"fehler": satz})
}

func sag(w http.ResponseWriter, v any) {
	w.Header().Set("Cache-Control", "no-store")
	answer(w, http.StatusOK, v)
}

// gescheitert says a failed call of the board in words: Hermes' own (English,
// raw) go to the log only.
func gescheitert(w http.ResponseWriter, was string, err error) {
	code, satz := http.StatusBadGateway, saysBrettWeg
	switch st := brett.Status(err); {
	case errors.Is(err, context.DeadlineExceeded):
		code, satz = http.StatusGatewayTimeout, saysBrettLangsam
	case errors.Is(err, brett.ErrID):
		code, satz = http.StatusNotFound, saysAnhangWeg
	case brett.KeinBrett(err):
		code, satz = http.StatusServiceUnavailable, saysKeinBrett
	case st == http.StatusNotFound:
		code, satz = http.StatusNotFound, saysAuftragWeg
	case st == http.StatusRequestEntityTooLarge:
		code, satz = http.StatusRequestEntityTooLarge, saysAnhangZuGross
	case st == http.StatusUnauthorized || st == http.StatusForbidden:
		satz = saysBrettZu
	case st == http.StatusConflict || st == http.StatusBadRequest || st == http.StatusUnprocessableEntity:
		code, satz = http.StatusConflict, saysBrettNein
	}
	protokoll.Printf("homes: auftraege %s: %v", protokoll.Wort(was), err)
	sagFehler(w, code, satz)
}

// liste: the board's cards, newest first. A card the board does not settle in its own view (a
// question or a failure, the context gauge) is read whole, in parallel;
// one that cannot be read stays as the board listed it.
func (a *auftraege) liste(w http.ResponseWriter, r *http.Request) {
	if a.laib != nil { // the Skills tab beside the list draws from what is kept
		a.vorrat.vorwaermen(a.skillsHolen)
	}
	ctx := r.Context()
	b, err := a.brett.Board(ctx)
	if err != nil {
		gescheitert(w, "board", err)
		return
	}
	a.entschieden(ctx, &b)
	karten := b.Karten()
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i := range karten {
		if karten[i].Stand == "fertig" || karten[i].Stand == "archiviert" {
			continue
		}
		wg.Add(1)
		go func(k *brett.Karte) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if s, err := a.brett.Task(ctx, k.ID); err == nil {
				ganz := s.Karte()
				ganz.Verlauf, ganz.Antwortet = nil, a.laufend.jetzt(k.ID)
				*k = ganz
			}
		}(&karten[i])
	}
	wg.Wait()
	ptrs := make([]*brett.Karte, len(karten))
	for i := range karten {
		ptrs[i] = &karten[i]
	}
	a.benennen(ctx, ptrs...)
	for i := range karten {
		karten[i].Vor = b.Vor(karten[i].ID)
	}
	slices.SortStableFunc(karten, func(x, y brett.Karte) int { return strings.Compare(y.Aktualisiert, x.Aktualisiert) })
	sag(w, map[string]any{"karten": karten})
}

// zeige: one card with its thread. A card in Besprechung whose last line
// is the admin's (filed on Signal, or an answer that was lost) gets the
// household model's answer now: antwortet says it is being written.
func (a *auftraege) zeige(w http.ResponseWriter, r *http.Request) {
	s, err := a.brett.Task(r.Context(), r.PathValue("id"))
	if err != nil {
		gescheitert(w, "task", err)
		return
	}
	k := s.Karte()
	k.Antwortet = a.besprechen(s)
	a.benennen(r.Context(), &k)
	if k.Stand == "bereit" { // what it waits behind; without the board it says nothing of it
		if b, err := a.brett.Board(r.Context()); err == nil {
			k.Vor = b.Vor(k.ID)
		}
	}
	sag(w, k)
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

// POST /napi/auftraege {titel, text, sofort, still}: a new card from the admin,
// for the box's lane first (ADR 0038 §3), in Besprechung (the amendment of
// 2026-12-05): his words are its brief's „Was“ and his first line, and the
// household model answers them at once; sofort files it ready for work.
// still (Teilen → Homes, owner 2026-12-08): its brief only, no line and no
// answer: the app's line (nachricht) comes after the shared page's files,
// so the household model answers with the page at hand. {"id"}.
func (a *auftraege) neu(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Titel, Text   string
		Sofort, Still bool
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, auftragFeldGrenze)).Decode(&body); err != nil {
		sagFehler(w, http.StatusBadRequest, saysAuftragLeer)
		return
	}
	titel, text, sofort := strings.Join(strings.Fields(body.Titel), " "), strings.TrimSpace(body.Text), body.Sofort
	switch {
	case titel == "":
		sagFehler(w, http.StatusBadRequest, saysAuftragLeer)
		return
	case len([]rune(titel)) > maxTitel || len([]rune(text)) > maxText:
		sagFehler(w, http.StatusBadRequest, saysAuftragLang)
		return
	}
	wunsch, inhalt := cmp.Or(text, titel), text
	if !sofort {
		inhalt = brett.Brief{Was: wunsch}.Text()
	}
	id, err := a.brett.Neu(r.Context(), titel, inhalt, "qwen", !sofort)
	if err != nil {
		gescheitert(w, "neu", err)
		return
	}
	if sofort || body.Still {
		sag(w, map[string]string{"id": id})
		return
	}
	if err := a.brett.Schreibe(r.Context(), id, wunsch); err != nil { // the card is there; its wish stays its brief
		protokoll.Printf("homes: auftraege neu %s: the first line: %v", protokoll.Wort(id), err)
	} else if s, err := a.brett.Task(r.Context(), id); err == nil {
		a.besprechen(s)
	}
	sag(w, map[string]string{"id": id})
}

// POST /napi/auftraege/{id}/nachricht {text} or {wahl}: the admin's line,
// or the choice he tapped, as he gave it; a card that asked goes back to
// its worker ({"id", "geweckt"}).
func (a *auftraege) nachricht(w http.ResponseWriter, r *http.Request) {
	body, ok := lies(w, r)
	if !ok {
		return
	}
	id, text := r.PathValue("id"), cmp.Or(strings.TrimSpace(body["wahl"]), strings.TrimSpace(body["text"]))
	switch {
	case text == "":
		sagFehler(w, http.StatusBadRequest, saysAuftragLeer)
		return
	case len([]rune(text)) > maxText:
		sagFehler(w, http.StatusBadRequest, saysAuftragLang)
		return
	}
	if err := a.brett.Schreibe(r.Context(), id, text); err != nil {
		gescheitert(w, "schreibe", err)
		return
	}
	s, err := a.brett.Task(r.Context(), id)
	if err == nil && s.Task.Status == "triage" { // Besprechung: the household model answers, no worker wakes
		sag(w, map[string]any{"id": id, "geweckt": false, "antwortet": a.besprechen(s)})
		return
	}
	if err == nil && halt(text) { // „Stopp“ in the chat is „Anhalten“ (laib#1567): the worker stops, the card back to Besprechung
		ok, err := a.brett.Stand(r.Context(), id, "triage")
		if err != nil {
			protokoll.Printf("homes: auftraege stopp %s: %v", id, err)
		}
		sag(w, map[string]any{"id": id, "geweckt": false, "antwortet": false, "angehalten": ok})
		return
	}
	geweckt, err := a.brett.Stand(r.Context(), id, "ready")
	if err != nil { // the line is on the card; the worker takes it up at its next look (the Claude lane wakes itself)
		protokoll.Printf("homes: auftraege weiter %s: %v", id, err)
	}
	sag(w, map[string]any{"id": id, "geweckt": geweckt, "antwortet": false})
}

// POST /napi/auftraege/{id}/anhang, multipart with one file "datei": a
// photo, a screenshot, a sketch or any file, ≤ 25 MB, onto the card as his.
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
	if err != nil || len(data) == 0 || strings.TrimSpace(h.Filename) == "" {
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
	att, err := a.brett.Haenge(r.Context(), r.PathValue("id"), h.Filename, typ, data)
	if err != nil {
		gescheitert(w, "haenge", err)
		return
	}
	an := att.Anhang()
	sag(w, map[string]any{"id": an.ID, "name": an.Name, "typ": an.Typ, "groesse": an.Groesse})
}

// GET /napi/auftraege/{id}/anhang/{aid}: one file of this card, as the
// board holds it (an SVG stays an SVG; the app draws it).
func (a *auftraege) anhang(w http.ResponseWriter, r *http.Request) {
	files, err := a.brett.Anhaenge(r.Context(), r.PathValue("id"))
	if err != nil {
		gescheitert(w, "anhaenge", err)
		return
	}
	i := slices.IndexFunc(files, func(f brett.Attachment) bool { return f.Anhang().ID == r.PathValue("aid") })
	if i < 0 {
		sagFehler(w, http.StatusNotFound, saysAnhangWeg)
		return
	}
	an := files[i].Anhang()
	data, err := a.brett.Datei(r.Context(), an.ID)
	if err != nil {
		gescheitert(w, "datei", err)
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
	hoeren(w, r, a.ha, a.stt, saysKeinDiktat)
}

// hoeren is a recording turned into words, for the Aufträge' dictation and
// the Sprechen tile alike: {"text"}, or {"fehler"} in words — keinSTT
// when the box has no speech-to-text.
func hoeren(w http.ResponseWriter, r *http.Request, h *ha.Client, stt ha.STT, keinSTT string) {
	if text, ok := gehoert(w, r, h, stt, keinSTT); ok {
		w.Header().Set("Cache-Control", "no-store")
		answer(w, http.StatusOK, map[string]string{"text": text})
	}
}

// gehoert is the words of the recording in r's body; !ok: the refusal is written.
func gehoert(w http.ResponseWriter, r *http.Request, h *ha.Client, stt ha.STT, keinSTT string) (string, bool) {
	if !stt.Hoert(h) {
		sagFehler(w, http.StatusServiceUnavailable, keinSTT)
		return "", false
	}
	speech, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxDiktat))
	var tooBig *http.MaxBytesError
	rate, wav := ha.WAVRate(speech)
	switch {
	case errors.As(err, &tooBig):
		sagFehler(w, http.StatusRequestEntityTooLarge, saysDiktatZuLang)
		return "", false
	case err != nil || !wav:
		sagFehler(w, http.StatusBadRequest, saysDiktatUnlesbar)
		return "", false
	}
	ctx, cancel := context.WithTimeout(r.Context(), diktatWait)
	defer cancel()
	text, err := h.Transcribe(ctx, stt.Provider, stt.Sprache(), rate, speech)
	switch {
	case errors.Is(err, ha.ErrNotUnderstood):
		sagFehler(w, http.StatusUnprocessableEntity, saysDiktatLeer)
	case errors.Is(err, context.DeadlineExceeded):
		sagFehler(w, http.StatusGatewayTimeout, saysDiktatSchweigt)
	case err != nil:
		protokoll.Printf("homes: speech-to-text %s: %v", protokoll.Wort(stt.Provider), err)
		sagFehler(w, http.StatusBadGateway, saysDiktatSchweigt)
	default:
		return text, true
	}
	return "", false
}

// haltKern and haltWort: a line of haltWort with a haltKern is „Stopp“ („Stopp!“, „Hör auf“, „Halt, sofort“); „Halt, mach noch X“ is a line for the worker.
var (
	haltKern = map[string]bool{"stopp": true, "stop": true, "halt": true, "anhalten": true, "aufhören": true, "abbrechen": true, "hör": true, "hoer": true}
	haltWort = map[string]bool{"auf": true, "bitte": true, "sofort": true, "jetzt": true, "mal": true, "erst": true, "einmal": true}
)

func halt(text string) bool {
	kern := false
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) }) {
		kern = kern || haltKern[w]
		if !haltKern[w] && !haltWort[w] {
			return false
		}
	}
	return kern
}
