package napi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/protokoll"
)

// A followed turn (owner 2026-12-07, 23:40: a research question ran
// minutes, „Warum dauert das so lange … Aber auch eine gewisse Transparenz
// zum User hilft.“): POST /napi/sprechen with "verfolgen" answers at once
// with the turn's id, and GET /napi/sprechen/zug/{id} says where it is —
// the step now, the count, the seconds, the three steps before — until
// its answer. When the person left (no GET for a while) and it ran long,
// the answer goes to their chat channel through bote-notify (laib ADR
// 0022 §3: messages to people go through their chat channel).
type zug struct {
	id, person, frage string
	bote              *bote.Client // the Bote, or from outside the Hermes without a switch
	nurDaheim         string       // from outside: the sentence a switch gets
	v                 *bote.Verlauf

	mu        sync.Mutex
	fertig    bool
	out       map[string]any // the answer as POST /napi/sprechen gives it, or {"fehler"}
	abgefragt time.Time      // the last GET: the sheet is open
	ende      time.Time
	sekunden  int // how long it ran, at its end
}

// zuege are the followed turns, in memory only (a restart forgets them; the
// Bote keeps its own history), each kept an hour after its end.
type zuege struct {
	mu sync.Mutex
	m  map[string]*zug
}

// Of a followed turn: lang is when its sheet says it may be left, weg how
// long without a GET counts as left, behalten how long an end is kept,
// proPerson how many may run for one person at once.
var (
	zugLang     = 30 * time.Second
	zugWeg      = 15 * time.Second
	zugBehalten = time.Hour
)

const zugProPerson = 3

const saysZugWeg = "Diese Frage kennt Homes nicht mehr. Stell sie bitte noch einmal."
const saysZugViele = "Es laufen schon drei Fragen von dir. Warte, bis eine fertig ist."

func (zs *zuege) neu(person, frage string) (*zug, bool) {
	zs.mu.Lock()
	defer zs.mu.Unlock()
	laufen := 0
	for id, z := range zs.m {
		z.mu.Lock()
		alt, fertig := !z.ende.IsZero() && time.Since(z.ende) > zugBehalten, z.fertig
		z.mu.Unlock()
		if alt {
			delete(zs.m, id)
		} else if z.person == person && !fertig {
			laufen++
		}
	}
	if laufen >= zugProPerson {
		return nil, false
	}
	b := make([]byte, 9)
	rand.Read(b)
	z := &zug{id: hex.EncodeToString(b), person: person, frage: frage, v: bote.NeuerVerlauf(), abgefragt: time.Now()}
	zs.m[z.id] = z
	return z, true
}

func (zs *zuege) von(id, person string) *zug {
	zs.mu.Lock()
	defer zs.mu.Unlock()
	if z := zs.m[id]; z != nil && person != "" && z.person == person {
		return z
	}
	return nil
}

// verfolgen starts text as a followed turn: {"zug", "stand": "laeuft"}, 202.
func (s *sprechen) verfolgen(w http.ResponseWriter, r *http.Request, b *bote.Client, person, text, nurDaheim string) {
	z, ok := s.zuege.neu(person, text)
	if !ok {
		sagFehler(w, http.StatusTooManyRequests, saysZugViele)
		return
	}
	z.bote, z.nurDaheim = b, nurDaheim
	go s.laufen(context.WithoutCancel(r.Context()), z)
	w.Header().Set("Cache-Control", "no-store")
	answer(w, http.StatusAccepted, map[string]any{"zug": z.id, "stand": "laeuft"})
}

// laufen runs the turn to its end, and when the person left a long one,
// tells them the answer in their chat.
func (s *sprechen) laufen(ctx context.Context, z *zug) {
	reply, aus := z.bote.Zug(ctx, bote.Person{User: z.person}, z.frage, sprechenWait, sprechenTurn, z.v, nil)
	out := zugAntwort(reply, aus, z.nurDaheim)
	z.mu.Lock()
	z.fertig, z.out, z.ende, z.sekunden = true, out, time.Now(), int(z.v.Dauer()/time.Second)
	weg := time.Since(z.abgefragt) > zugWeg
	z.mu.Unlock()
	if !weg || z.v.Dauer() < zugLang || s.notify == nil || z.person == "" {
		return
	}
	text, _ := out["antwort"].(string)
	if f, ok := out["fehler"].(string); ok {
		text = f
	}
	if err := s.notify.Tell(ctx, z.person, assistent.Nachgereicht(assistent.Name(), z.frage, text)); err != nil {
		protokoll.Printf("homes: sprechen: the answer for %q not sent on: %v", z.person, err)
	}
}

// zugAntwort is the turn's end as POST /napi/sprechen answers it; nurDaheim,
// from outside, is what a reply says that was asked to switch something.
func zugAntwort(reply string, aus bote.Ausgang, nurDaheim string) map[string]any {
	switch aus {
	case bote.Stumm:
		return map[string]any{"fehler": assistent.Stumm(assistent.Name())}
	case bote.Langsam:
		return map[string]any{"fehler": assistent.Langsam(assistent.Name())}
	case bote.Zeitende:
		return map[string]any{"fehler": assistent.ZuLange(assistent.Name())}
	}
	schalten := nurDaheim != "" && strings.Contains(reply, bote.Schalten)
	if schalten {
		reply = strings.TrimSpace(strings.TrimSpace(strings.ReplaceAll(reply, bote.Schalten, "")) + "\n\n" + nurDaheim)
	}
	antwort, wahl := brett.WahlAus(reply)
	out := map[string]any{"antwort": antwort}
	if schalten {
		out["grund"], out["seite"] = GrundDraussen, raeume
	}
	if wahl != nil {
		out["wahl"] = wahl
	}
	if aus == bote.Abgebrochen {
		out["hinweis"] = assistent.Abgebrochen(assistent.Name())
	}
	return out
}

// GET /napi/sprechen/zug/{id} → {"zug", "stand": "laeuft"|"fertig"|"fehler",
// "sekunden", "schritt", "jetzt"?, "zuletzt"?, "lang"?} and at the end the
// answer's fields ("antwort", "wahl"?, "hinweis"?) or "fehler". "lang" is
// the sentence the sheet shows once the turn runs over half a minute. Only
// the person who asked; anyone else's, or one forgotten, 404 in words.
func (s *sprechen) zugStand(w http.ResponseWriter, r *http.Request) {
	z := s.zuege.von(r.PathValue("id"), personOf(r, s.whoami))
	if z == nil {
		sagFehler(w, http.StatusNotFound, saysZugWeg)
		return
	}
	st := z.v.Stand()
	out := map[string]any{"zug": z.id, "stand": "laeuft", "sekunden": st.Sekunden, "schritt": st.Schritt}
	z.mu.Lock()
	z.abgefragt = time.Now()
	fertig, end := z.fertig, z.out
	if fertig {
		out["sekunden"] = z.sekunden
	}
	z.mu.Unlock()
	if st.Jetzt != "" {
		out["jetzt"] = st.Jetzt
	}
	if len(st.Zuletzt) > 0 {
		out["zuletzt"] = st.Zuletzt
	}
	switch {
	case fertig:
		out["stand"] = "fertig"
		if _, ok := end["fehler"]; ok {
			out["stand"] = "fehler"
		}
		for k, v := range end {
			out[k] = v
		}
	case z.v.Dauer() >= zugLang:
		out["lang"] = assistent.Lang(s.notify != nil)
	}
	sag(w, out)
}
