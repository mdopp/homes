package napi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/judge"
)

// Besprechung (laib ADR 0038, amendment „Besprechung als Normalfall“, owner
// 2026-12-05): a new card waits in Hermes' triage until „Los“, and the
// household model talks it through with the admin meanwhile. Homes passes
// the card to the model (internal/judge, the proxy it already has: no
// tools, no memory, no lease) and the model's line and brief back to the
// board through the door; the only thing Homes holds is which answer it is
// writing now (antwortet), in memory, for the app's live line.

const (
	saysNichtInBesprechung = "Dieser Auftrag ist nicht mehr in Besprechung: er ist schon losgegangen oder fertig. Lade ihn neu."
	saysNichtAnzuhalten    = "Dieser Auftrag läuft nicht und wartet nicht: es gibt nichts anzuhalten. Lade ihn neu."
	saysBriefFest          = "Den Brief kannst du nur in der Besprechung ändern. Halte den Auftrag erst an."
	saysBriefLeer          = "Schreib unter „Was“, was die Box tun soll."
	saysHausmodellWeg      = "Ich kann gerade nicht antworten: auf dieser Box ist kein Sprachmodell für die Besprechung eingerichtet. Du kannst den Brief selbst schreiben und mit „Los“ starten."
	saysHausmodellStumm    = "Ich kann gerade nicht antworten: das Sprachmodell hat sich nicht gemeldet. Schreib es gleich noch einmal – oder starte mit „Los“, der Brief steht oben."
	maxBilder              = 3       // the newest pictures the household model sees
	maxBildBytes           = 6 << 20 // a bigger one goes by its name
	maxTextAnhang          = 8 << 10 // a small text file goes in as words
)

// besprechungWait is how long the household model may take for one answer.
var besprechungWait = 120 * time.Second

// schreibt are the cards whose answer Homes is writing now.
type schreibt struct {
	mu    sync.Mutex
	karte map[string]bool
}

func (s *schreibt) an(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.karte == nil {
		s.karte = map[string]bool{}
	}
	if s.karte[id] {
		return false
	}
	s.karte[id] = true
	return true
}

func (s *schreibt) aus(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.karte, id)
}

func (s *schreibt) jetzt(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.karte[id]
}

// offen says whether a card in Besprechung waits for the household model: its talk's last line is the admin's.
func offen(s brett.Show) bool {
	if s.Task.Status != "triage" {
		return false
	}
	if len(s.Comments) == 0 {
		return false
	}
	von, _ := brett.Wer(s.Comments[len(s.Comments)-1].Author)
	return von == "du"
}

// besprechen starts the household model's answer to a card in Besprechung
// whose last line is the admin's, unless one is being written; true when
// one is being written now. The answer runs on without the request.
func (a *auftraege) besprechen(s brett.Show) bool {
	id := s.Task.ID
	if !offen(s) {
		return a.laufend.jetzt(id)
	}
	if !a.laufend.an(id) {
		return true
	}
	go func() {
		defer a.laufend.aus(id)
		ctx, cancel := context.WithTimeout(context.Background(), besprechungWait)
		defer cancel()
		a.antworten(ctx, id)
	}()
	return true
}

// antworten reads the card again, asks the household model and writes its
// line and brief on the card; a model that cannot answer says so as its
// line, so the card never waits for an answer that does not come.
func (a *auftraege) antworten(ctx context.Context, id string) {
	s, err := a.brett.Task(ctx, id)
	if err != nil || !offen(s) {
		return
	}
	satz := saysHausmodellWeg
	if a.haus != nil {
		b, err := a.haus.Besprich(ctx, a.gespraech(ctx, s))
		switch {
		case err == nil:
			a.schreibeBesprochen(ctx, s, b)
			return
		case errors.Is(err, judge.ErrNotLoaded):
			satz = grafikkarte(err)
		default:
			satz = saysHausmodellStumm
		}
		log.Printf("homes: auftraege besprechung %s: %v", id, err)
	}
	if err := a.brett.Hausmodell(ctx, id, satz); err != nil {
		log.Printf("homes: auftraege besprechung %s: the sentence why not: %v", id, err)
	}
}

// grafikkarte is why the household model cannot answer now: who holds the GPU without it.
func grafikkarte(err error) string {
	var nl *judge.NotLoaded
	wer := ""
	if errors.As(err, &nl) && nl.Holder != "" {
		wer = " (" + nl.Holder
		if nl.Until != "" {
			wer += " bis " + nl.Until
		}
		wer += ")"
	}
	return "Ich kann gerade nicht antworten: die Grafikkarte hat jemand anderes" + wer + ", ohne Platz für mich. " +
		"Schreib es später noch einmal – oder starte mit „Los“, der Brief steht oben."
}

func (a *auftraege) schreibeBesprochen(ctx context.Context, s brett.Show, b judge.Besprochen) {
	id := s.Task.ID
	neu := brett.Brief{Was: b.Was, FertigWenn: b.FertigWenn, Grenzen: b.Grenzen}
	if alt, _ := brett.BriefAus(deref(s.Task.Body)); strings.TrimSpace(neu.Was) != "" && neu != alt {
		if err := a.brett.Brief(ctx, id, neu); err != nil {
			log.Printf("homes: auftraege besprechung %s: the brief: %v", id, err)
		}
	}
	if err := a.brett.Hausmodell(ctx, id, strings.TrimSpace(b.Antwort)); err != nil {
		log.Printf("homes: auftraege besprechung %s: the line: %v", id, err)
	}
}

// gespraech is the card as the household model reads it: the brief, the
// talk (the workers' and the Box's lines as they are), the newest pictures
// and the other files by name, a small text file with its words.
func (a *auftraege) gespraech(ctx context.Context, s brett.Show) judge.Gespraech {
	name := assistent.Name()
	g := judge.Gespraech{Assistent: name, Titel: s.Task.Title, Brief: deref(s.Task.Body)}
	for _, c := range s.Comments {
		von, wer := brett.Wer(c.Author)
		if von == "du" {
			wer = "Admin"
		}
		g.Zeilen = append(g.Zeilen, judge.Zeile{Wer: wer, Text: c.Body})
	}
	bilder := 0
	for _, f := range slices.Backward(s.Attachments) {
		typ := deref(f.ContentType)
		switch {
		case strings.HasPrefix(typ, "image/") && typ != "image/svg+xml" && bilder < maxBilder && f.Size <= maxBildBytes:
			if data, err := a.brett.Datei(ctx, fmt.Sprint(f.ID)); err == nil {
				g.Bilder = append(g.Bilder, judge.Anblick{Name: f.Filename, Bild: judge.Bild{Data: data, Type: typ}})
				bilder++
				continue
			}
		case (strings.HasPrefix(typ, "text/") || typ == "image/svg+xml") && f.Size <= maxTextAnhang:
			if data, err := a.brett.Datei(ctx, fmt.Sprint(f.ID)); err == nil {
				g.Dateien = append(g.Dateien, f.Filename+":\n"+string(data))
				continue
			}
		}
		g.Dateien = append(g.Dateien, fmt.Sprintf("%s (%s, %d Bytes)", f.Filename, typ, f.Size))
	}
	return g
}

// POST /napi/auftraege/{id}/los: Besprechung over, the card to its worker
// (triage → ready), whose task is the brief; {"id","stand"}.
func (a *auftraege) los(w http.ResponseWriter, r *http.Request) {
	a.standWechsel(w, r, "ready", "bereit", saysNichtInBesprechung)
}

// POST /napi/auftraege/{id}/anhalten: a ready, running or asking card back
// into Besprechung; its worker stops and gives the GPU back (the Werkstatt
// watches for it). {"id","stand"}.
func (a *auftraege) anhalten(w http.ResponseWriter, r *http.Request) {
	a.standWechsel(w, r, "triage", "besprechung", saysNichtAnzuhalten)
}

func (a *auftraege) standWechsel(w http.ResponseWriter, r *http.Request, status, stand, nein string) {
	id := r.PathValue("id")
	if status == "ready" { // „Los“ only from Besprechung: a blocked card is woken by an answer, not by Los
		s, err := a.brett.Task(r.Context(), id)
		if err != nil {
			gescheitert(w, "los", err)
			return
		}
		if s.Task.Status != "triage" {
			sagFehler(w, http.StatusConflict, nein)
			return
		}
	}
	ok, err := a.brett.Stand(r.Context(), id, status)
	switch {
	case err != nil:
		gescheitert(w, "stand "+status, err)
	case !ok:
		sagFehler(w, http.StatusConflict, nein)
	default:
		sag(w, map[string]string{"id": id, "stand": stand})
	}
}

// POST /napi/auftraege/{id}/brief {was, fertig_wenn, grenzen}: the admin's
// own brief, only in Besprechung; {"id","brief"}.
func (a *auftraege) brief(w http.ResponseWriter, r *http.Request) {
	body, ok := lies(w, r)
	if !ok {
		return
	}
	b := brett.Brief{Was: strings.TrimSpace(body["was"]), FertigWenn: strings.TrimSpace(body["fertig_wenn"]), Grenzen: strings.TrimSpace(body["grenzen"])}
	switch {
	case b.Was == "":
		sagFehler(w, http.StatusBadRequest, saysBriefLeer)
		return
	case len([]rune(b.Text())) > maxText:
		sagFehler(w, http.StatusBadRequest, saysAuftragLang)
		return
	}
	id := r.PathValue("id")
	err := a.brett.Brief(r.Context(), id, b)
	switch {
	case brett.Status(err) == http.StatusConflict:
		sagFehler(w, http.StatusConflict, saysBriefFest)
	case err != nil:
		gescheitert(w, "brief", err)
	default:
		sag(w, map[string]any{"id": id, "brief": b})
	}
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
