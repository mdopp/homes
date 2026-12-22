package napi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/protokoll"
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
	maxGeraete             = 20      // the devices the household model sees, the best first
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
		for {
			for weiter := true; weiter; {
				ctx, cancel := context.WithTimeout(context.Background(), besprechungWait)
				weiter = a.antworten(ctx, id)
				cancel()
			}
			a.laufend.aus(id) // a line he wrote after the answer landed, before this ended, is answered too
			ctx, cancel := context.WithTimeout(context.Background(), auftragWait)
			s, err := a.brett.Task(ctx, id)
			cancel()
			if err != nil || !offen(s) || !a.laufend.an(id) {
				return
			}
		}
	}()
	return true
}

// antworten reads the card again, asks the household model and writes its
// line and brief on the card; a model that cannot answer says so as its
// line, so the card never waits for an answer that does not come. True:
// he wrote another line while it was asked (the field report 2026-12-07),
// so this answer is dropped and the talk asked again, his line with it.
func (a *auftraege) antworten(ctx context.Context, id string) bool {
	s, err := a.brett.Task(ctx, id)
	if err != nil || !offen(s) {
		return false
	}
	push := gedraengt(s) // his push is „Los“ (laib#1564); the model is asked only whether it is heikel (laib#1567)
	satz := saysHausmodellWeg
	if a.haus != nil {
		g := a.gespraech(ctx, s)
		g.Gedraengt = push
		b, err := a.haus.Besprich(ctx, g)
		switch {
		case err == nil:
			if n, err := a.brett.Task(ctx, id); err == nil && offen(n) && len(n.Comments) > len(s.Comments) {
				return true
			}
			if push || b.Los || klar(s, b) || schonGesagt(s, b.Antwort) { // clear, pushed, or said before: to work (laib#1564, #1567)
				a.losOderFragen(ctx, s, b)
				return false
			}
			a.schreibeBesprochen(ctx, s, b)
			return false
		case errors.Is(err, judge.ErrNotLoaded):
			satz = grafikkarte(err)
		default:
			satz = saysHausmodellStumm
		}
		protokoll.Printf("homes: auftraege besprechung %s: %v", id, err)
	}
	if push { // his push works without the model, the guard list still asks
		a.losOderFragen(ctx, s, judge.Besprochen{})
		return false
	}
	if err := a.brett.Hausmodell(ctx, id, satz); err != nil {
		protokoll.Printf("homes: auftraege besprechung %s: the sentence why not: %v", id, err)
	}
	return false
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

// neuerBrief writes the brief the household model answered with, when it has a Was and differs.
func (a *auftraege) neuerBrief(ctx context.Context, s brett.Show, b judge.Besprochen) {
	neu := brett.Brief{Was: b.Was, FertigWenn: b.FertigWenn, Grenzen: b.Grenzen}
	if alt, _ := brett.BriefAus(deref(s.Task.Body)); strings.TrimSpace(neu.Was) != "" && neu != alt {
		if err := a.brett.Brief(ctx, s.Task.ID, neu); err != nil {
			protokoll.Printf("homes: auftraege besprechung %s: the brief: %v", protokoll.Wort(s.Task.ID), err)
		}
	}
}

func (a *auftraege) schreibeBesprochen(ctx context.Context, s brett.Show, b judge.Besprochen) {
	id := s.Task.ID
	a.neuerBrief(ctx, s, b)
	satz := strings.TrimSpace(b.Antwort)
	if i := strings.Index(satz, "?"); i >= 0 && strings.Contains(satz[i+1:], "?") { // one question at a time (laib#1567, measured 2026-12-14)
		satz = satz[:i+1]
	}
	if w := slices.DeleteFunc(slices.Clone(b.Wahl), func(w string) bool { return strings.TrimSpace(w) == "" }); len(w) >= 2 && len(w) <= 5 {
		j, _ := json.Marshal(w)
		satz += "\nwahl: " + string(j) // the app's chips (brett.WahlAus)
	}
	if err := a.brett.Hausmodell(ctx, id, satz); err != nil {
		protokoll.Printf("homes: auftraege besprechung %s: the line: %v", id, err)
	}
}

// gespraech is the card as the household model reads it: the brief, the
// talk (the workers' and the Box's lines as they are), the newest pictures
// and the other files by name, a small text file with its words.
func (a *auftraege) gespraech(ctx context.Context, s brett.Show) judge.Gespraech {
	name := assistent.Name()
	geraete, box := a.geraete(ctx, s)
	g := judge.Gespraech{Assistent: name, Titel: s.Task.Title, Brief: deref(s.Task.Body), Geraete: geraete, Box: box && len(geraete) == 0, Gefragt: gefragt(s)}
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

// geraete are the house's devices the talk names (the field report
// 2026-12-07: the household model asked him for „die genauen Namen der
// Entitäten“): a device whose name or room holds a word of four letters or
// more of the title or his lines, the most words first, at most
// maxGeraete. Read from HA as the pages read it, never written; none
// without HA or a match. A word of the box or the Werkstatt (Claude, Laib,
// a service) names no device, and HA's own helpers (an assistant, speech,
// an update) are none (laib#1564: „Claude läuft nicht“ became a brief
// about HA's Claude); box says the talk names the box or the Werkstatt.
func (a *auftraege) geraete(ctx context.Context, s brett.Show) (_ []string, box bool) {
	text := s.Task.Title
	for _, c := range s.Comments {
		if von, _ := brett.Wer(c.Author); von == "du" {
			text += " " + c.Body
		}
	}
	art := false
	worte := slices.DeleteFunc(woerter(text), func(w string) bool {
		box = box || boxWort[w]
		art = art || slices.ContainsFunc(geraeteArt, func(a string) bool { return strings.Contains(w, a) })
		return len([]rune(w)) < 4 || fuellwort[w] || boxWort[w]
	})
	worte = slices.Compact(slices.Sorted(slices.Values(worte)))
	if a.ha == nil || len(worte) == 0 || box && !art {
		return nil, box
	}
	states, err := a.ha.States(ctx)
	if err != nil {
		return nil, box
	}
	reg, _ := a.ha.CachedRegistry(ctx)
	type treffer struct {
		zeile  string
		punkte int
	}
	var t []treffer
	for _, st := range states {
		name, _ := st.Attributes["friendly_name"].(string)
		raum, p := reg.Rooms[st.EntityID], 0
		for _, w := range worte {
			if strings.Contains(strings.ToLower(name), w) {
				p += 2 // a word of its name counts more than its room's
			}
			if strings.Contains(strings.ToLower(raum), w) {
				p++
			}
		}
		if dom, _, _ := strings.Cut(st.EntityID, "."); p > 0 && name != "" && !reg.Hidden[st.EntityID] && !keinGeraet[dom] {
			t = append(t, treffer{fmt.Sprintf("„%s“ (%s), %s", name, st.EntityID, cmp.Or(raum, "ohne Raum")), p})
		}
	}
	slices.SortStableFunc(t, func(x, y treffer) int { return cmp.Or(y.punkte-x.punkte, strings.Compare(x.zeile, y.zeile)) })
	var out []string
	for _, x := range t[:min(len(t), maxGeraete)] {
		out = append(out, x.zeile)
	}
	return out, box
}

// boxWort are words of the box and the Werkstatt; keinGeraet HA's domains that are no device of the house; geraeteArt the kinds
// of device a wish about the box must name for devices to count (laib#1564: „automatischen“, „Verbindung“ named Backup sensors).
var (
	geraeteArt = []string{"licht", "lampe", "leuchte", "rollo", "jalousie", "heizung", "thermostat", "steckdose", "schalter", "sensor",
		"melder", "fenster", "lautsprecher", "soundbar", "fernseher", "garage", "klingel", "kamera", "waschmaschine", "trockner", "spülmaschine"}
	boxWort = map[string]bool{"claude": true, "werkstatt": true, "laib": true, "sitzung": true, "sitzungen": true, "dienst": true,
		"dienste": true, "service": true, "sprachmodell": true, "modell": true, "arbeiter": true, "auftragsbrett": true, "server": true,
		"container": true, "github": true, "homes": true, "bote": true, "boten": true, "qwen": true, "gemma": true, "box": true}
	keinGeraet = map[string]bool{"conversation": true, "ai_task": true, "stt": true, "tts": true, "wake_word": true, "update": true}
)

// fuellwort are words of a wish that name no device.
var fuellwort = map[string]bool{"wenn": true, "dann": true, "soll": true, "sollen": true, "wird": true, "werden": true, "wieder": true,
	"nach": true, "eine": true, "einen": true, "einer": true, "auch": true, "noch": true, "also": true, "erst": true, "muss": true,
	"müssen": true, "bitte": true, "schalten": true, "geschaltet": true, "angeschaltet": true, "ausgeschaltet": true, "zustand": true,
	"vorher": true, "automatisierung": true, "automation": true, "bauen": true, "home": true, "assistant": true, "assistent": true,
	"schau": true, "dass": true, "sich": true, "sein": true, "sind": true, "haben": true, "kann": true, "können": true, "immer": true,
	"nicht": true, "warum": true, "frage": true, "läuft": true, "laufen": true, "geht": true, "funktioniert": true}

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
		gescheitert(w, "stand", err)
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
