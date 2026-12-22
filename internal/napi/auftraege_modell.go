package napi

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/protokoll"
)

// A card's model (laib ADR 0038, amendment 2026-12-05; the owner: „ich kann
// auch andere Modelle, die llama anbietet, auswählen, richtig?“): any
// preset the box's llama lists, or Claude. The list is llama's own
// catalogue (judge.Katalog, the proxy's /v1/models with the access Homes
// has, no Laib verb); Homes only says each model's effect in one German
// line. The switch is one call of the board's door, which checks the model
// against llama's list itself. A model whose window is below what a worker
// needs (minFenster, Hermes' floor) is not offered and refused in words
// (field bug 2026-12-08: Gemma 4 E4B at 32k died at every start; laib
// Ablauf L-158).

const (
	saysModellUnbek = "Dieses Modell hat die Box nicht (mehr). Öffne die Auswahl neu und wähl eines, das sie hat."
	saysModelleWeg  = "Die Modelle der Box sind gerade nicht zu sehen: das Sprachmodell antwortet nicht. Claude geht trotzdem; sonst versuch es gleich noch einmal."
	saysModellLeer  = "Wähl ein Modell aus der Liste."
	claudeID        = "claude"
	minFenster      = 64000 // Hermes' MINIMUM_CONTEXT_LENGTH: a worker refuses a smaller window at its start
)

// zuKlein says a model cannot work a card: llama lists its window below Hermes' floor.
func zuKlein(m judge.Modell) bool { return m.Ctx > 0 && m.Ctx < minFenster }

// saysModellKlein is the refusal of such a model, in plain German.
func saysModellKlein(m judge.Modell) string {
	return m.Name() + " kann keine Aufträge bearbeiten – sein Gedächtnis ist zu klein (" + tausend(m.Ctx) +
		", ein Auftrag braucht 64k). Wähl ein anderes Modell oder Claude."
}

// modellWahl is one row of the model sheet.
type modellWahl struct {
	ID      string `json:"id"`
	Name    string `json:"name"`    // the chip's word: Qwen 4, Claude
	Label   string `json:"label"`   // the full name: Qwen 4 35B-A3B (Test)
	Zeile   string `json:"zeile"`   // one German line: its window and what it does to the voice
	Fenster *int64 `json:"fenster"` // its context window in tokens; null for Claude
	Box     bool   `json:"box"`     // runs on the box; false: the task leaves the house
}

var claudeWahl = modellWahl{ID: claudeID, Name: "Claude", Label: "Claude Code", Zeile: "Verlässt das Haus · über das Abo bei Anthropic"}

// tausend is a token count as people read it: 131072 → 131k.
func tausend(n int64) string { return fmt.Sprintf("%dk", (n+500)/1000) }

// wirkung is what choosing a model of the box does to the house.
func wirkung(m judge.Modell) string {
	switch {
	case m.Household:
		return "das Hausmodell, teilt die Grafikkarte mit der Sprache"
	case m.Allein():
		return "belegt die Grafikkarte allein — Sprache solange langsamer"
	}
	return "teilt die Grafikkarte mit der Sprache"
}

// zeile is the sheet's line of a model: its window and its effect.
func zeile(m judge.Modell) string {
	if m.Ctx > 0 {
		return tausend(m.Ctx) + " Kontext · " + wirkung(m)
	}
	return wirkung(m)
}

func wahl(m judge.Modell) modellWahl {
	w := modellWahl{ID: m.ID, Name: m.Name(), Label: m.Label, Zeile: zeile(m), Box: true}
	if w.Label == "" {
		w.Label = w.Name
	}
	if m.Ctx > 0 {
		w.Fenster = &m.Ctx
	}
	return w
}

// modelle is llama's list now; nil and an error when it does not answer (or the box has no model role).
func (a *auftraege) modelle(ctx context.Context) ([]judge.Modell, error) {
	if a.katalog == nil {
		return nil, protokoll.Errorf("auftraege: no HOMES_LLM_URL")
	}
	return a.katalog.Modelle(ctx)
}

// GET /napi/auftraege/modelle: every model of the box's llama that can
// work a card, the household's first, then Claude; {"modelle", "hinweis"}. Without llama's
// list only Claude, and the hint says why.
func (a *auftraege) modellListe(w http.ResponseWriter, r *http.Request) {
	ms, err := a.modelle(r.Context())
	out := []modellWahl{}
	var hinweis *string
	if err != nil {
		protokoll.Printf("homes: auftraege modelle: %v", err)
		hinweis = new(saysModelleWeg)
	}
	for _, m := range ms {
		if !zuKlein(m) {
			out = append(out, wahl(m))
		}
	}
	sag(w, map[string]any{"modelle": append(out, claudeWahl), "hinweis": hinweis})
}

// benennen gives each card its model's short name from llama's list (one
// look per answer); a model the list lacks keeps its id as its name.
func (a *auftraege) benennen(ctx context.Context, karten ...*brett.Karte) {
	var ms []judge.Modell
	for _, k := range karten {
		if k.Modell == nil {
			continue
		}
		if ms == nil {
			ms, _ = a.modelle(ctx)
			ms = append(ms, judge.Modell{}) // asked once, even when it failed
		}
		name := *k.Modell
		if name == claudeID {
			name = claudeWahl.Name
		} else if i := slices.IndexFunc(ms, func(m judge.Modell) bool { return m.ID == *k.Modell }); i >= 0 {
			name = ms[i].Name()
		}
		k.ModellName = &name
	}
}

// POST /napi/auftraege/{id}/modell {modell}: the card to that model of the
// box, or to Claude; the answer says what it means for the house, in place.
func (a *auftraege) modell(w http.ResponseWriter, r *http.Request) {
	body, ok := lies(w, r)
	if !ok {
		return
	}
	m, id := strings.TrimSpace(body["modell"]), r.PathValue("id")
	if m == "" {
		sagFehler(w, http.StatusBadRequest, saysModellLeer)
		return
	}
	var gewaehlt *judge.Modell
	if m != claudeID {
		ms, err := a.modelle(r.Context())
		if err != nil {
			protokoll.Printf("homes: auftraege modell: %v", err)
			sagFehler(w, http.StatusServiceUnavailable, saysModelleWeg)
			return
		}
		i := slices.IndexFunc(ms, func(x judge.Modell) bool { return x.ID == m })
		if i < 0 {
			sagFehler(w, http.StatusBadRequest, saysModellUnbek)
			return
		}
		if zuKlein(ms[i]) {
			sagFehler(w, http.StatusBadRequest, saysModellKlein(ms[i]))
			return
		}
		gewaehlt = &ms[i]
	}
	s, err := a.brett.Modell(r.Context(), id, m)
	switch st := brett.Status(err); {
	case st == http.StatusUnprocessableEntity:
		protokoll.Printf("homes: auftraege modell %s: %v", id, err)
		sagFehler(w, http.StatusBadRequest, saysModellUnbek)
		return
	case st == http.StatusServiceUnavailable:
		protokoll.Printf("homes: auftraege modell %s: %v", id, err)
		sagFehler(w, http.StatusServiceUnavailable, saysModelleWeg)
		return
	case err != nil:
		gescheitert(w, "modell", err)
		return
	}
	k := s.Karte()
	k.Verlauf = nil
	name, msg := claudeWahl.Name, brett.Effekt[claudeID]
	if gewaehlt != nil {
		name, msg = gewaehlt.Name(), gewaehlt.Name()+" arbeitet jetzt daran, auf der Box: "+wirkung(*gewaehlt)+"."
		if k.Stand == "laeuft" {
			msg = "Ab dem nächsten Schritt arbeitet " + gewaehlt.Name() + " daran, auf der Box: " + wirkung(*gewaehlt) + "."
		}
	}
	sag(w, map[string]any{"id": id, "modell": m, "modell_name": name, "arbeiter": k.Arbeiter, "message": msg})
}
