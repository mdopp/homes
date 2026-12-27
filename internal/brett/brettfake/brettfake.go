// Package brettfake is the Auftragsbrett's door (laib templates/bote
// bote-brett) for Homes' tests: the same nine routes of Hermes' Kanban
// API and nothing else, the board haus only, the same bearer and the same
// refusals. Its cards are Hermes' own answers, pinned in testdata/ from
// the door against Hermes v0.22.2 (laib templates/bote/tests/
// test_brett_tuer.py writes them with BRETT_PROBEN), and what it makes is
// shaped after them. Every request is kept: a test sees each route Homes
// asked, and Fremd those the door does not have.
package brettfake

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed testdata/*.json
var proben embed.FS

// Key is the fake's bearer.
const Key = "brett-key"

const prefix = "/api/plugins/kanban"

// The pinned cards: a question with choices and a file, a Claude card that failed, a finished
// one, one in Besprechung (its brief, the owner's and the household model's lines), a model test's archived.
const (
	Frage       = "t_ecb2a712"
	Gescheitert = "t_d838041f"
	Fertig      = "t_32576781"
	Besprechung = "t_cf9f0601"
	Archiviert  = "t_bd4ff55a"
)

// Probe is one pinned answer of the door, decoded.
func Probe(name string) map[string]any {
	b, err := proben.ReadFile("testdata/" + name + ".json")
	if err != nil {
		panic(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		panic(err)
	}
	return m
}

// Brett is the board and the requests it got.
type Brett struct {
	mu       sync.Mutex
	shows    map[string]map[string]any // a card's GET /tasks/{id}, as Hermes answers it
	order    []string
	bytes    map[int64][]byte
	nextFile int64
	next     int
	keys     map[string]string // a card's idempotency key, as Hermes keeps it
	anfragen []string
	fremd    []string

	Status   int           // every request answers this status with Hermes' detail; 0: none
	Langsam  time.Duration // every answer waits this long
	OhneHaus bool          // the board haus does not exist yet
	// Modelle is llama's list as the door asks it for a card's model; nil:
	// llama does not answer (503, nothing changes).
	Modelle []string
	// Metadaten: the door takes a new card's metadata (a skill's trial,
	// laib ADR 0039 §6); false: it refuses the field (422), as today's.
	Metadaten bool
}

// BoxModelle is the box's presets as laib's presets.json has them.
var BoxModelle = []string{"qwen3.6-35b-a3b", "gemma-4-e4b", "gemma-4-12b", "qwen3.8-27b", "qwen4-35b-a3b"}

// New is the board with the pinned cards.
func New() *Brett {
	b := &Brett{shows: map[string]map[string]any{}, keys: map[string]string{}, bytes: map[int64][]byte{}, nextFile: 100, next: 1, Modelle: slices.Clone(BoxModelle)}
	for _, n := range []string{"task-frage", "task-gescheitert", "task-fertig", "task-besprechung", "task-archiviert"} {
		s := Probe(n)
		id := s["task"].(map[string]any)["id"].(string)
		b.shows[id] = s
		b.order = append(b.order, id)
		for _, a := range s["attachments"].([]any) {
			b.bytes[num(a.(map[string]any)["id"])] = []byte("\x89PNG\r\n\x1a\nbild")
		}
	}
	return b
}

// Server serves the door.
func (b *Brett) Server() *httptest.Server { return httptest.NewServer(b) }

// Anfragen are the requests so far, "METHOD path?query".
func (b *Brett) Anfragen() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.anfragen)
}

// Fremd are the requests for a route the door does not have.
func (b *Brett) Fremd() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.fremd)
}

// Show is a card as GET /tasks/{id} answers it now; nil without it.
// Show is a copy of the card as the board holds it now (nil: no such
// card), safe to read while Homes still writes to it.
func (b *Brett) Show(id string) map[string]any {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.shows[id] == nil {
		return nil
	}
	raw, _ := json.Marshal(b.shows[id])
	var out map[string]any
	json.Unmarshal(raw, &out)
	return out
}

// Arbeitet puts a card to work as the dispatcher does (status running, a
// new open run of qwen begun at start) with the live line laib's
// laib-kontext writes into the run's metadata (`stand`); stand nil: a run
// whose worker made no step yet. Ende ends that run as Hermes' block,
// failed (`gescheitert` set) or complete does: the run's metadata
// replaced, the card blocked or done.
func (b *Brett) Arbeitet(id string, start int64, stand map[string]any) {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.shows[id]
	runs, _ := s["runs"].([]any)
	run := map[string]any{"id": len(runs) + 10, "task_id": id, "profile": "qwen", "status": "running", "started_at": start,
		"ended_at": nil, "outcome": nil, "summary": nil, "metadata": map[string]any{"kontext": map[string]any{"benutzt": 9000, "fenster": 32000, "verdichtet_um": nil}}}
	if stand != nil {
		run["metadata"].(map[string]any)["stand"] = stand
	}
	s["runs"] = append(runs, run)
	t := task(s)
	t["status"], t["current_run_id"], t["last_failure_error"] = "running", run["id"], nil
}

// Ende ends the card's open run: "fertig" completes it, "gescheitert" blocks it with that word.
func (b *Brett) Ende(id, wie string, end int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.shows[id]
	runs := s["runs"].([]any)
	run := runs[len(runs)-1].(map[string]any)
	run["ended_at"], run["summary"] = end, "Ende."
	t := task(s)
	t["current_run_id"] = nil
	if wie == "fertig" {
		run["outcome"], run["metadata"], t["status"] = "completed", map[string]any{}, "done"
		return
	}
	run["outcome"], run["metadata"], t["status"] = "blocked", map[string]any{"ergebnis": "gescheitert"}, "blocked"
}

// num is an id as JSON decoded it (float64) or as the fake made it (int64).
func num(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	}
	return -1
}

func task(s map[string]any) map[string]any { return s["task"].(map[string]any) }

func sag(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func detail(w http.ResponseWriter, code int, d string) { sag(w, code, map[string]any{"detail": d}) }

// route is one of the door's nine, and its handler.
type route struct {
	method, path string // path with {id} for one segment
	h            func(b *Brett, w http.ResponseWriter, r *http.Request, id string)
}

var routes = []route{
	{"GET", "/board", (*Brett).board},
	{"GET", "/tasks/{id}", (*Brett).get},
	{"POST", "/tasks", (*Brett).create},
	{"PATCH", "/tasks/{id}", (*Brett).patch},
	{"POST", "/tasks/{id}/comments", (*Brett).comment},
	{"GET", "/tasks/{id}/attachments", (*Brett).files},
	{"POST", "/tasks/{id}/attachments", (*Brett).attach},
	{"GET", "/attachments/{id}", (*Brett).download},
	{"POST", "/tasks/{id}/reassign", (*Brett).reassign},
}

func match(pattern, path string) (string, bool) {
	ps, xs := strings.Split(pattern, "/"), strings.Split(path, "/")
	if len(ps) != len(xs) {
		return "", false
	}
	id := ""
	for i := range ps {
		switch {
		case ps[i] == "{id}" && xs[i] != "":
			id = xs[i]
		case ps[i] != xs[i]:
			return "", false
		}
	}
	return id, true
}

func (b *Brett) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	b.anfragen = append(b.anfragen, r.Method+" "+r.URL.RequestURI())
	status, langsam, ohne := b.Status, b.Langsam, b.OhneHaus
	b.mu.Unlock()
	if langsam > 0 {
		select {
		case <-time.After(langsam):
		case <-r.Context().Done():
			return
		}
	}
	switch {
	case r.Header.Get("Authorization") != "Bearer "+Key:
		sag(w, http.StatusUnauthorized, Probe("fehler-401"))
		return
	case r.URL.Query().Has("board") && r.URL.Query().Get("board") != "haus":
		detail(w, http.StatusForbidden, "only the board 'haus'")
		return
	}
	for _, rt := range routes {
		if id, ok := match(prefix+rt.path, r.URL.EscapedPath()); ok && r.Method == rt.method {
			switch {
			case status != 0:
				detail(w, status, "something went wrong in Hermes")
			case ohne:
				detail(w, http.StatusNotFound, "board 'haus' does not exist")
			default:
				b.mu.Lock()
				defer b.mu.Unlock()
				rt.h(b, w, r, id)
			}
			return
		}
	}
	b.mu.Lock()
	b.fremd = append(b.fremd, r.Method+" "+r.URL.RequestURI())
	b.mu.Unlock()
	detail(w, http.StatusNotFound, "Not Found")
}

// strict reads a JSON body whose fields are all in allowed, as the door's pydantic models do (422 otherwise).
func strict(w http.ResponseWriter, r *http.Request, allowed ...string) (map[string]any, bool) {
	var m map[string]any
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&m); err != nil {
		detail(w, http.StatusUnprocessableEntity, "body is not JSON")
		return nil, false
	}
	for k := range m {
		if !slices.Contains(allowed, k) {
			sag(w, http.StatusUnprocessableEntity, Probe("fehler-422"))
			return nil, false
		}
	}
	return m, true
}

func (b *Brett) show(w http.ResponseWriter, id string) map[string]any {
	s := b.shows[id]
	if s == nil {
		detail(w, http.StatusNotFound, "task "+id+" not found")
	}
	return s
}

func (b *Brett) board(w http.ResponseWriter, r *http.Request, _ string) {
	out := Probe("board-erledigt")
	cols := map[string][]any{}
	for _, id := range b.order {
		t := task(b.shows[id])
		cols[t["status"].(string)] = append(cols[t["status"].(string)], t)
	}
	for _, c := range out["columns"].([]any) {
		col := c.(map[string]any)
		col["tasks"] = append([]any{}, cols[col["name"].(string)]...)
	}
	sag(w, http.StatusOK, out)
}

func (b *Brett) get(w http.ResponseWriter, r *http.Request, id string) {
	if s := b.show(w, id); s != nil {
		sag(w, http.StatusOK, s)
	}
}

func lane(v any) bool { return v == "qwen" || v == "claude" }

func (b *Brett) create(w http.ResponseWriter, r *http.Request, _ string) {
	felder := []string{"title", "body", "assignee", "triage", "idempotency_key"}
	if b.Metadaten {
		felder = append(felder, "metadata")
	}
	in, ok := strict(w, r, felder...)
	if !ok {
		return
	}
	title, _ := in["title"].(string)
	key, hat := in["idempotency_key"].(string)
	if _, da := in["idempotency_key"]; da && (!hat || !inboxKey.MatchString(key)) { // the door takes Hermes' key only as inbox-<n> (laib#1429)
		sag(w, http.StatusUnprocessableEntity, Probe("fehler-422"))
		return
	}
	for i := len(b.order) - 1; key != "" && i >= 0; i-- { // Hermes: the card with the key, unless it is archived
		if t := task(b.shows[b.order[i]]); b.keys[b.order[i]] == key && t["status"] != "archived" {
			sag(w, http.StatusOK, map[string]any{"task": t})
			return
		}
	}
	status := "ready"
	if in["triage"] == true {
		status = "triage"
	}
	if in["assignee"] == nil {
		in["assignee"] = "qwen"
	}
	if title == "" || !lane(in["assignee"]) {
		sag(w, http.StatusUnprocessableEntity, Probe("fehler-422"))
		return
	}
	s := b.neu(title, in["body"], in["assignee"], status, key)
	if m, ok := in["metadata"]; ok {
		task(s)["metadata"] = m
	}
	sag(w, http.StatusOK, s)
}

// neu is a new card on the board, as Hermes answers its creation.
func (b *Brett) neu(title string, body, assignee any, status, key string) map[string]any {
	s := Probe("task-created")
	t := task(s)
	id := fmt.Sprintf("t_neu%04d", b.next)
	b.next++
	t["id"], t["title"], t["body"], t["assignee"], t["created_at"], t["started_at"], t["status"] = id, title, body, assignee, time.Now().Unix(), nil, status
	b.shows[id] = map[string]any{"task": t, "comments": []any{}, "events": []any{}, "attachments": []any{}, "runs": []any{},
		"links": map[string]any{"parents": []any{}, "children": []any{}}, "link_tasks": []any{}, "child_results": []any{}}
	b.order = append(b.order, id)
	if key != "" {
		b.keys[id] = key
		t["idempotency_key"] = key // Hermes' _task_dict carries it
	}
	return s
}

// Wissen is the Werkstatt's standing card „Wissen“ as its CLI makes it (blocked, key werkstatt-wissen), not through the door.
func (b *Brett) Wissen() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return task(b.neu("Wissen", "Das weiß die Werkstatt über dich und diese Box.\n\n## Wie der Besitzer arbeitet\n- Diagramme gehen immer von 0 bis 100.", "qwen", "blocked", "werkstatt-wissen"))["id"].(string)
}

// Karte is a card in status, not through the door.
func (b *Brett) Karte(titel, status string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return task(b.neu(titel, "", "qwen", status, ""))["id"].(string)
}

// Leeren takes every card off the board.
func (b *Brett) Leeren() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.shows, b.order = map[string]map[string]any{}, nil
}

// Schreibt is a line on card id as Hermes' CLI writes it, any author (the Werkstatt, a worker).
func (b *Brett) Schreibt(id, author, body string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	schreib(b.shows[id], author, body)
}

func schreib(s map[string]any, author, body string) {
	s["comments"] = append(s["comments"].([]any), map[string]any{"id": len(s["comments"].([]any)) + 1, "task_id": s["task"].(map[string]any)["id"], "author": author, "body": body, "created_at": time.Now().Unix()})
}

// inboxKey is the one idempotency key the door takes (laib#1429).
var inboxKey = regexp.MustCompile(`^inbox-[1-9][0-9]{0,8}$`)

// Archiviere archives a card, as the Werkstatt or Hermes' dashboard does.
func (b *Brett) Archiviere(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if s := b.shows[id]; s != nil {
		task(s)["status"] = "archived"
	}
}

// patch is the door's PATCH, one field: {"status":"ready"} (unblock, „Los“),
// {"status":"triage"} („Anhalten“), {"body": brief} (in Besprechung) or
// {"model_override": m} (the card's model).
func (b *Brett) patch(w http.ResponseWriter, r *http.Request, id string) {
	in, ok := strict(w, r, "status", "model_override", "body")
	if !ok {
		return
	}
	if len(in) != 1 {
		sag(w, http.StatusUnprocessableEntity, Probe("fehler-422"))
		return
	}
	if m, set := in["model_override"]; set {
		b.modell(w, id, m)
		return
	}
	if body, set := in["body"]; set {
		b.brief(w, id, body)
		return
	}
	b.unblock(w, in, id)
}

// brief is the door's: the card's body, only on a triage card.
func (b *Brett) brief(w http.ResponseWriter, id string, v any) {
	body, _ := v.(string)
	if strings.TrimSpace(body) == "" {
		sag(w, http.StatusUnprocessableEntity, Probe("fehler-422"))
		return
	}
	s := b.show(w, id)
	if s == nil {
		return
	}
	if st := task(s)["status"]; st != "triage" {
		detail(w, http.StatusConflict, fmt.Sprintf("task %s is not in triage: its brief is fixed", id))
		return
	}
	task(s)["body"] = body
	sag(w, http.StatusOK, map[string]any{"task": task(s)})
}

// modell is the door's set_model: a model llama lists, or claude (the other lane).
func (b *Brett) modell(w http.ResponseWriter, id string, v any) {
	m, _ := v.(string)
	m = strings.TrimSpace(m)
	switch {
	case b.Modelle == nil:
		detail(w, http.StatusServiceUnavailable, "Die Modelle der Box sind gerade nicht zu sehen: das Sprachmodell antwortet nicht.")
		return
	case m != "claude" && !slices.Contains(b.Modelle, m):
		detail(w, http.StatusUnprocessableEntity, "Das Modell „"+m+"“ hat die Box nicht. Sie hat: "+strings.Join(b.Modelle, ", ")+" – oder Claude.")
		return
	}
	s := b.show(w, id)
	if s == nil {
		return
	}
	if m == "claude" {
		task(s)["model_override"], task(s)["assignee"] = nil, "claude"
	} else {
		task(s)["model_override"], task(s)["assignee"] = m, "qwen"
	}
	sag(w, http.StatusOK, s)
}

// unblock is the door's status move: to ready from blocked or triage, to triage from ready, todo, running or blocked,
// to archived from anything but running (Wegräumen; archived again is no change).
func (b *Brett) unblock(w http.ResponseWriter, in map[string]any, id string) {
	von := map[any][]string{"ready": {"blocked", "triage"}, "triage": {"ready", "todo", "running", "blocked"},
		"archived": {"triage", "todo", "ready", "blocked", "done", "review", "archived"}}[in["status"]]
	if von == nil {
		sag(w, http.StatusUnprocessableEntity, Probe("fehler-422"))
		return
	}
	s := b.show(w, id)
	if s == nil {
		return
	}
	if st, _ := task(s)["status"].(string); !slices.Contains(von, st) {
		detail(w, http.StatusConflict, fmt.Sprintf("task %s is %s", id, st))
		return
	}
	task(s)["status"] = in["status"]
	sag(w, http.StatusOK, map[string]any{"task": task(s)})
}

func (b *Brett) comment(w http.ResponseWriter, r *http.Request, id string) {
	in, ok := strict(w, r, "body", "author")
	if !ok {
		return
	}
	body, _ := in["body"].(string)
	author, _ := in["author"].(string)
	if in["author"] == nil {
		author = "du"
	}
	if strings.TrimSpace(body) == "" || (author != "du" && author != "hausmodell") {
		sag(w, http.StatusUnprocessableEntity, Probe("fehler-422"))
		return
	}
	s := b.show(w, id)
	if s == nil {
		return
	}
	if author != "du" && task(s)["status"] != "triage" {
		detail(w, http.StatusConflict, fmt.Sprintf("task %s is not in triage: the household model talks only there", id))
		return
	}
	schreib(s, author, body)
	sag(w, http.StatusOK, Probe("comment"))
}

func (b *Brett) files(w http.ResponseWriter, r *http.Request, id string) {
	if s := b.show(w, id); s != nil {
		sag(w, http.StatusOK, map[string]any{"attachments": s["attachments"]})
	}
}

func (b *Brett) attach(w http.ResponseWriter, r *http.Request, id string) {
	s := b.show(w, id)
	if s == nil {
		return
	}
	f, h, err := r.FormFile("file")
	if err != nil || len(r.MultipartForm.Value) > 0 {
		detail(w, http.StatusUnprocessableEntity, "file is required, nothing else")
		return
	}
	data, _ := io.ReadAll(io.LimitReader(f, 25<<20+1))
	if len(data) > 25<<20 {
		detail(w, http.StatusRequestEntityTooLarge, "attachment exceeds 25 MB limit")
		return
	}
	att := Probe("attachment-uploaded")["attachment"].(map[string]any)
	b.nextFile++
	att["id"], att["task_id"], att["filename"], att["content_type"], att["size"], att["created_at"] = b.nextFile, id, h.Filename, h.Header.Get("Content-Type"), len(data), time.Now().Unix()
	att["stored_path"] = "/auftragsbrett/kanban/boards/haus/attachments/" + id + "/" + h.Filename
	b.bytes[b.nextFile] = data
	s["attachments"] = append(s["attachments"].([]any), att)
	sag(w, http.StatusOK, map[string]any{"attachment": att})
}

func (b *Brett) download(w http.ResponseWriter, r *http.Request, aid string) {
	n, err := strconv.ParseInt(aid, 10, 64)
	if err != nil {
		detail(w, http.StatusUnprocessableEntity, "attachment_id is not an integer")
		return
	}
	for _, s := range b.shows {
		for _, a := range s["attachments"].([]any) {
			if att := a.(map[string]any); num(att["id"]) == n {
				w.Header().Set("Content-Type", fmt.Sprint(att["content_type"]))
				w.Write(b.bytes[n])
				return
			}
		}
	}
	detail(w, http.StatusNotFound, "attachment not found")
}

func (b *Brett) reassign(w http.ResponseWriter, r *http.Request, id string) {
	in, ok := strict(w, r, "profile")
	if !ok {
		return
	}
	if !lane(in["profile"]) {
		sag(w, http.StatusUnprocessableEntity, Probe("fehler-422"))
		return
	}
	s := b.show(w, id)
	if s == nil {
		return
	}
	task(s)["assignee"] = in["profile"]
	sag(w, http.StatusOK, map[string]any{"ok": true, "task_id": id, "assignee": in["profile"]})
}
