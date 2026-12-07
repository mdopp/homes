package bote

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Stand is where one turn of the Bote is (owner 2026-12-07: „Aber auch
// eine gewisse Transparenz zum User hilft.“), the way an Aufträge card
// has its live line: what it does now in a short German step, how many
// steps it took, how long it runs, and the three steps before.
type Stand struct {
	Jetzt    string   `json:"jetzt,omitempty"`
	Schritt  int      `json:"schritt"`
	Sekunden int      `json:"sekunden"`
	Zuletzt  []string `json:"zuletzt,omitempty"`
}

// Verlauf follows one turn as Hermes' API server streams it (v0.22.2,
// gateway/platforms/api_server_openai_routes.py): each tool call's start
// as `event: hermes.tool.progress` {tool, label, status: running}, the
// model's thinking as `delta.reasoning_content`, a status as `event:
// hermes.status` {kind, text}, then the reply's pieces. Each becomes a
// short step in words a person reads; a tool's raw name, its JSON or a
// status' text never shows. Safe for one writer and many readers.
type Verlauf struct {
	mu       sync.Mutex
	beginn   time.Time
	jetzt    string
	vorher   []string
	n        int            // the tool calls so far: the step count
	je       map[string]int // tool calls per kind of step, for „Liest 3 Seiten“
	lebt     bool           // something came from the Bote
	schreibt bool
	erstes   func() // told once, at the Bote's first sign of life (Zug's first-word wait)
}

// NeuerVerlauf starts following a turn now.
func NeuerVerlauf() *Verlauf { return &Verlauf{beginn: time.Now(), je: map[string]int{}} }

// Stand is the turn's state now.
func (v *Verlauf) Stand() Stand {
	if v == nil {
		return Stand{}
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	s := Stand{Jetzt: v.jetzt, Schritt: v.n, Sekunden: int(time.Since(v.beginn) / time.Second)}
	if k := len(v.vorher); k > 0 {
		s.Zuletzt = append([]string(nil), v.vorher[max(0, k-3):]...)
	}
	return s
}

// Dauer is how long the turn runs.
func (v *Verlauf) Dauer() time.Duration {
	if v == nil {
		return 0
	}
	return time.Since(v.beginn)
}

// setze makes s the step now; the one before goes to the last steps.
func (v *Verlauf) setze(s string) {
	if v == nil || s == "" {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if s == v.jetzt {
		return
	}
	if v.jetzt != "" {
		v.vorher = append(v.vorher, v.jetzt)
		if len(v.vorher) > 3 {
			v.vorher = v.vorher[len(v.vorher)-3:]
		}
	}
	v.jetzt = s
}

// still is whether nothing came from the Bote yet.
func (v *Verlauf) still() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return !v.lebt
}

// regt is a sign of life from the Bote: a tool, a thought, a word.
func (v *Verlauf) regt() {
	v.mu.Lock()
	first, erstes := !v.lebt, v.erstes
	v.lebt = true
	v.mu.Unlock()
	if first && erstes != nil {
		erstes()
	}
}

// werkzeug is one tool call starting: a step and one more on the count.
func (v *Verlauf) werkzeug(tool, label string) {
	if v == nil {
		return
	}
	art := artVon(tool)
	v.regt()
	v.mu.Lock()
	v.n++
	v.je[art]++
	k := v.je[art]
	v.mu.Unlock()
	v.setze(werkzeugSatz(art, tool, label, k))
}

// schreibtJetzt is the reply's first piece: the turn writes its answer.
func (v *Verlauf) schreibtJetzt() {
	if v == nil {
		return
	}
	v.regt()
	v.mu.Lock()
	first := !v.schreibt
	v.schreibt = true
	v.mu.Unlock()
	if first {
		v.setze("Schreibt die Antwort")
	}
}

// What a step says before the Bote's first sign (laib's lease, ADR 0011:
// loading is the weights coming onto the card).
const (
	saysLaedt  = "Lädt das Sprachmodell (ca. 20 s) …"
	saysWartet = "Wartet auf das Sprachmodell …"
)

// stillFuer is how long a turn may be silent before its step says so; a
// variable for the tests.
var stillFuer = 4 * time.Second

// wartet says, while the Bote is still silent after stillFuer, whether the
// model is being loaded (laedt, from the lease) or the turn just waits for
// it; it ends with ctx or the first sign.
func (v *Verlauf) wartet(ctx context.Context, laedt func(context.Context) bool) {
	if v == nil {
		return
	}
	t := time.NewTimer(stillFuer)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if !v.still() {
			return
		}
		s := saysWartet
		if laedt != nil && laedt(ctx) {
			s = saysLaedt
		}
		if !v.still() {
			return
		}
		v.setze(s)
		t.Reset(5 * time.Second) // the lease again: a load ends, a window starts
	}
}

// Kinds of step, by the tool's name: Hermes names an MCP tool
// mcp__<server>__<tool> (tools/mcp_tool_schema.py), the Bote's servers are
// laib's (templates/bote/post-deploy: laib, frage, haushalt, ha, automat).
const (
	artNetz        = "netz"
	artSeite       = "seite"
	artHA          = "ha"
	artSchalten    = "schalten"
	artHaushalt    = "haushalt"
	artBox         = "box"
	artAutomat     = "automat"
	artGedaechtnis = "gedaechtnis"
	artGespraeche  = "gespraeche"
	artPlan        = "plan"
	artFrage       = "frage"
	artSonst       = "sonst"
)

func artVon(tool string) string {
	server, name := "", tool
	if rest, ok := strings.CutPrefix(tool, "mcp__"); ok {
		server, name, _ = strings.Cut(rest, "__")
	}
	switch {
	case server == "frage", tool == "web_search":
		return artNetz
	case tool == "web_extract", strings.HasPrefix(tool, "browser_"):
		return artSeite
	case server == "ha" && strings.HasPrefix(name, "Hass"):
		return artSchalten
	case server == "ha":
		return artHA
	case server == "haushalt":
		return artHaushalt
	case server == "laib":
		return artBox
	case server == "automat":
		return artAutomat
	case tool == "memory":
		return artGedaechtnis
	case tool == "session_search":
		return artGespraeche
	case tool == "todo":
		return artPlan
	case tool == "clarify":
		return artFrage
	}
	return artSonst
}

// werkzeugSatz is the step for the k-th call of its kind. Hermes' label
// is the call's main argument (agent/display.py build_tool_preview), or
// the tool's own name when there is none: only a search's words, which
// the person's own question led to, are shown back.
func werkzeugSatz(art, tool, label string, k int) string {
	switch art {
	case artNetz:
		q := strings.Join(strings.Fields(label), " ")
		if q == "" || q == tool || strings.HasPrefix(q, "mcp__") {
			return "Sucht im Netz"
		}
		if r := []rune(q); len(r) > 80 {
			q = string(r[:79]) + "…"
		}
		return "Sucht im Netz: „" + q + "“"
	case artSeite:
		if k > 1 {
			return "Liest " + strconv.Itoa(k) + " Seiten"
		}
		return "Liest eine Seite"
	case artHA:
		return "Schaut in Home Assistant nach"
	case artSchalten:
		return "Schaltet in Home Assistant"
	case artHaushalt:
		return "Schaut in Kalender und Notizen nach"
	case artBox:
		return "Fragt die Box"
	case artAutomat:
		return "Schaut in die Automationen"
	case artGedaechtnis:
		return "Schaut in sein Gedächtnis"
	case artGespraeche:
		return "Sucht in früheren Gesprächen"
	case artPlan:
		return "Plant die nächsten Schritte"
	case artFrage:
		return "Hat eine Rückfrage"
	}
	return "Arbeitet daran"
}

// hermesEreignis reads one named event of Hermes' stream into v.
func (v *Verlauf) hermesEreignis(name, data string) {
	if v == nil {
		return
	}
	switch name {
	case "hermes.tool.progress":
		var ev struct {
			Tool, Label, Status string
		}
		if json.Unmarshal([]byte(data), &ev) != nil {
			return
		}
		if ev.Status == "running" && ev.Tool != "" {
			v.werkzeug(ev.Tool, ev.Label)
		} else {
			v.regt()
		}
	case "hermes.status":
		var ev struct{ Kind, Text string }
		if json.Unmarshal([]byte(data), &ev) != nil {
			return
		}
		v.regt()
		if strings.Contains(ev.Kind, "compact") || strings.Contains(strings.ToLower(ev.Text), "compact") || strings.Contains(strings.ToLower(ev.Text), "summariz") {
			v.setze("Fasst das bisherige Gespräch zusammen")
		}
	}
}
