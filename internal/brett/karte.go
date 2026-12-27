package brett

import (
	"cmp"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/assistent"
)

// Hermes' JSON (plugin_api.py's _task_dict, asdict of its Run, Comment and
// _attachment_dict, v0.22.2), the fields Homes reads; times are Unix seconds.
type (
	Task struct {
		ID               string         `json:"id"`
		Title            string         `json:"title"`
		Body             *string        `json:"body"`
		Assignee         *string        `json:"assignee"`
		Status           string         `json:"status"`
		LastFailureError *string        `json:"last_failure_error"`
		ModelOverride    *string        `json:"model_override"`
		CreatedAt        int64          `json:"created_at"`
		StartedAt        *int64         `json:"started_at"`
		CompletedAt      *int64         `json:"completed_at"`
		Metadata         map[string]any `json:"metadata"`        // a skill's trial: {"probe": true} (laib ADR 0039 §6), where the door keeps it
		IdempotencyKey   *string        `json:"idempotency_key"` // inbox-<n>: the card that talks Laib's Inbox entry n through (laib#1429)
	}
	Run struct {
		ID        int             `json:"id"`
		Profile   *string         `json:"profile"`
		Summary   *string         `json:"summary"`
		StartedAt int64           `json:"started_at"`
		EndedAt   *int64          `json:"ended_at"`
		Metadata  json.RawMessage `json:"metadata"`
	}
	Comment struct {
		ID        int64  `json:"id"`
		Author    string `json:"author"`
		Body      string `json:"body"`
		CreatedAt int64  `json:"created_at"`
	}
	Attachment struct {
		ID          int64   `json:"id"`
		Filename    string  `json:"filename"`
		ContentType *string `json:"content_type"`
		Size        int64   `json:"size"`
		UploadedBy  *string `json:"uploaded_by"`
		CreatedAt   int64   `json:"created_at"`
	}
	// Show is GET /tasks/{id}.
	Show struct {
		Task        Task         `json:"task"`
		Comments    []Comment    `json:"comments"`
		Runs        []Run        `json:"runs"`
		Attachments []Attachment `json:"attachments"`
	}
	// Board is GET /board.
	Board struct {
		Columns []struct {
			Name  string `json:"name"`
			Tasks []Task `json:"tasks"`
		} `json:"columns"`
	}
)

// The app's contract (laib ADR 0038 stage 1; homes-android
// auftraege/AuftraegeClient.kt): a card of the board and its thread. Laib's
// Box-Aufgaben and proposals are not cards (owner 2026-12-06: „Es bleibt
// getrennt.“).
type (
	Karte struct {
		ID           string    `json:"id"`
		Titel        string    `json:"titel"`
		Stand        string    `json:"stand"` // besprechung | bereit | laeuft | rueckfrage | pruefung | fertig | blockiert | archiviert
		Art          string    `json:"art"`   // auftrag, the one kind
		Arbeiter     *string   `json:"arbeiter"`
		Aktualisiert string    `json:"aktualisiert"`
		Kontext      *Kontext  `json:"kontext"`
		Jetzt        *Jetzt    `json:"jetzt"`                  // what its worker is doing now, while it runs; null otherwise
		Modell       *string   `json:"modell"`                 // the card's model: one of llama's presets, claude, or null before its first run
		ModellName   *string   `json:"modell_name"`            // its short name (Qwen 4), from llama's catalogue
		Brief        *Brief    `json:"brief"`                  // the card's body as its brief; null when it is none (a card filed „sofort“)
		Antwortet    bool      `json:"antwortet"`              // the household model is writing its answer now (Homes says it, not the board)
		Vor          int       `json:"vor,omitempty"`          // a waiting card (bereit): the cards of its lane ahead of it, running or waiting longer
		Skill        *SkillVon `json:"skill,omitempty"`        // a card made from a skill on Homes' Skills area (Bearbeiten, Ausprobieren)
		Grund        *string   `json:"grund,omitempty"`        // a failed card (blockiert): its run's one sentence, what happened and what now (laib Ablauf L-158)
		ModellGrund  string    `json:"modell_grund,omitempty"` // who works on it and why: the newest run's modellwahl.satz (laib ADR 0040, Ablauf L-159)
		Skills       *Skills   `json:"skills,omitempty"`       // the Werkstatt's skills this order was given and those its workers opened (laib Ablauf L-219)
		Ruht         bool      `json:"ruht,omitempty"`         // the standing card „Wissen“ while it asks nothing: there to be talked to, no question (owner 2026-12-22)
		Verlauf      []Eintrag `json:"verlauf,omitempty"`
	}
	// SkillVon is the skill a card was made from; Probe: a trial, whose
	// proposals change nothing (laib ADR 0039 §6).
	SkillVon struct {
		Name  string `json:"name"`
		Titel string `json:"titel"`
		Probe bool   `json:"probe"`
	}
	// Brief is what a worker gets after „Los“ (laib ADR 0038, amendment
	// „Besprechung“): the card's body in three labelled parts.
	Brief struct {
		Was        string `json:"was"`
		FertigWenn string `json:"fertig_wenn"`
		Grenzen    string `json:"grenzen"`
	}
	// Kontext is how full the card's context is, as its last worker reported it.
	Kontext struct {
		Benutzt      int64   `json:"benutzt"`
		Fenster      int64   `json:"fenster"`
		VerdichtetUm *string `json:"verdichtet_um"`
	}
	// Jetzt is a running card's one live line (laib's laib-kontext writes
	// the run's `stand` before every tool call of its worker, laib Ablauf
	// L-111): a short German step („liest die Logs von werkstatt“), when
	// that step began, how many steps the run took so far, and when the
	// run began (the app counts its minutes from it).
	Jetzt struct {
		Text     string `json:"text"`
		Seit     string `json:"seit"`
		Schritte int    `json:"schritte"`
		LaufSeit string `json:"lauf_seit"`
	}
	Eintrag struct {
		ID       string   `json:"id"`  // stable within the card: w (the wish), k<comment>, l<run>, a<file>
		Von      string   `json:"von"` // du | arbeiter | hausmodell | bote | laib
		Name     string   `json:"name"`
		Zeit     string   `json:"zeit"`
		Text     string   `json:"text"`
		Anhaenge []Anhang `json:"anhaenge"`
		Wahl     []string `json:"wahl"`
	}
	Anhang struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Typ     string `json:"typ"`
		Groesse int64  `json:"groesse"`
	}
)

// Effekt is what a lane means for the house (ADR 0038 §4), said when a card changes lane.
var Effekt = map[string]string{
	"qwen":   "Qwen 4 arbeitet jetzt daran, auf der Box: es belegt die Grafikkarte, die Sprache antwortet solange langsamer.",
	"claude": "Claude arbeitet jetzt daran: die Aufgabe verlässt das Haus und geht über das Abo an Anthropic.",
}

// Hausmodell is the board's author of the household model's lines in a Besprechung.
const Hausmodell = "hausmodell"

// The brief's labels, as the card's body carries them (one line each, a
// part may run on over the lines after it).
const (
	labelWas        = "Was:"
	labelFertigWenn = "Fertig, wenn:"
	labelGrenzen    = "Grenzen:"
)

// Text is the brief as the card's body: the three labels, an empty part left out.
func (b Brief) Text() string {
	var out []string
	for _, p := range [][2]string{{labelWas, b.Was}, {labelFertigWenn, b.FertigWenn}, {labelGrenzen, b.Grenzen}} {
		if v := strings.TrimSpace(p[1]); v != "" {
			out = append(out, p[0]+" "+v)
		}
	}
	return strings.Join(out, "\n")
}

// BriefAus reads a card's body as its brief; false when it is none (its
// first line names no label: a wish filed „sofort“, a card from before).
func BriefAus(body string) (Brief, bool) {
	var b Brief
	var ziel *string
	for i, line := range strings.Split(strings.TrimSpace(body), "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, labelWas):
			ziel, t = &b.Was, strings.TrimPrefix(t, labelWas)
		case strings.HasPrefix(t, labelFertigWenn):
			ziel, t = &b.FertigWenn, strings.TrimPrefix(t, labelFertigWenn)
		case strings.HasPrefix(t, labelGrenzen):
			ziel, t = &b.Grenzen, strings.TrimPrefix(t, labelGrenzen)
		case i == 0:
			return Brief{}, false
		}
		*ziel = strings.TrimSpace(strings.TrimSpace(*ziel) + "\n" + strings.TrimSpace(t))
	}
	return b, true
}

// Zeit is a Unix time as the contract's ISO 8601, "" for none.
func Zeit(t int64) string {
	if t <= 0 {
		return ""
	}
	return time.Unix(t, 0).UTC().Format(time.RFC3339)
}

// wert is what p points at, the zero value for nil.
func wert[T any](p *T) (v T) {
	if p != nil {
		v = *p
	}
	return v
}

// stand is a Hermes status in the contract's words; a block the dispatcher
// set after failures is blockiert, a worker's block a question to you.
func stand(t Task) string {
	switch t.Status {
	case "triage":
		return "besprechung" // laib ADR 0038, amendment „Besprechung“: never dispatched until Los
	case "running":
		return "laeuft"
	case "blocked":
		if wert(t.LastFailureError) != "" {
			return "blockiert"
		}
		return "rueckfrage"
	case "review":
		return "pruefung"
	case "done":
		return "fertig"
	case "archived":
		return "archiviert"
	}
	return "bereit" // todo, scheduled, ready
}

// Aus is the card as the list shows it, from the board's view of it.
func Aus(t Task) Karte {
	k := Karte{ID: t.ID, Titel: t.Title, Stand: stand(t), Art: "auftrag",
		Aktualisiert: Zeit(max(t.CreatedAt, wert(t.StartedAt), wert(t.CompletedAt)))}
	if b, ok := BriefAus(wert(t.Body)); ok {
		k.Brief = &b
	}
	if _, sk, ok := SkillAus(wert(t.Body)); ok && sk.Name != "" {
		sk.Probe = sk.Probe || t.Metadata["probe"] == true
		k.Skill = &sk
	}
	if a := wert(t.Assignee); slices.Contains(Lanes, a) {
		k.Arbeiter = &a
	}
	switch m := wert(t.ModelOverride); {
	case wert(t.Assignee) == "claude":
		k.Modell = new("claude")
	case m != "":
		k.Modell = &m
	}
	return k
}

// Karten are the board's cards, in its columns' order.
func (b Board) Karten() []Karte {
	out := []Karte{}
	for _, t := range b.tasks() {
		out = append(out, Aus(t))
	}
	return out
}

func (b Board) tasks() (alle []Task) {
	for _, col := range b.Columns {
		alle = append(alle, col.Tasks...)
	}
	return alle
}

// Vor is how many cards of a waiting card's lane are ahead of it: running, or waiting since longer (the field
// report 2026-12-07: „Qwen 4 arbeitet …“ on a card that waited behind a model test); 0 for any other card.
func (b Board) Vor(id string) (n int) {
	alle := b.tasks()
	i := slices.IndexFunc(alle, func(t Task) bool { return t.ID == id })
	if i < 0 || stand(alle[i]) != "bereit" {
		return 0
	}
	k := alle[i]
	for _, t := range alle {
		frueher := t.CreatedAt < k.CreatedAt || t.CreatedAt == k.CreatedAt && t.ID < k.ID
		if wert(t.Assignee) == wert(k.Assignee) && (t.Status == "running" || t.Status == "ready" && frueher) {
			n++
		}
	}
	return n
}

// Offen is the tile „Werkstatt“'s line (homes-android): only what happens there, „2 laufen · 1 wartet auf den Start“;
// what needs him is said in one place, „Für dich“ (owner 2026-12-22).
func (b Board) Offen() string {
	n, z := map[string]int{}, []string{}
	for _, k := range b.Karten() {
		n[k.Stand]++
	}
	for _, g := range [][3]string{{"laeuft", "läuft", "laufen"}, {"bereit", "wartet auf den Start", "warten auf den Start"}} {
		if v := n[g[0]]; v > 0 {
			z = append(z, strconv.Itoa(v)+" "+g[1+min(v-1, 1)])
		}
	}
	return map[bool]string{true: "Gerade nichts in Arbeit", false: strings.Join(z, " · ")}[len(z) == 0]
}

// Wer is who wrote a line: the owner (du; the dashboard is a person at it),
// the Bote, Laib or a worker by its lane.
func Wer(author string) (von, name string) {
	switch author {
	case "du", "user", "dashboard", "":
		return "du", "Du"
	case Hausmodell: // the household model in a Besprechung speaks as the box's assistant
		return Hausmodell, assistent.Name()
	case "bote", "laib":
		return author, strings.ToUpper(author[:1]) + author[1:]
	case "qwen", "claude":
		return "arbeiter", map[string]string{"qwen": "Qwen 4", "claude": "Claude"}[author]
	}
	return "arbeiter", author
}

// lauf is what the last run said: its choices, its word (frage,
// gescheitert, the Claude lane's), the context gauge of the last run that
// reported one.
type lauf struct {
	skills   *Skills
	wahl     []string
	ergebnis string
	grund    string
	modell   string // who works on the card and why, the newest run's that says it
	kontext  *Kontext
	jetzt    *Jetzt
}

// jetztText is the most of a step the line shows: one line, short.
const jetztText = 80

// jetztAus is the open run's live line; nil when it has none.
func jetztAus(r Run, raw json.RawMessage) *Jetzt {
	st := &Jetzt{}
	if r.EndedAt != nil || len(raw) == 0 || json.Unmarshal(raw, st) != nil {
		return nil
	}
	t := strings.Join(strings.Fields(st.Text), " ")
	if t == "" {
		return nil
	}
	if rs := []rune(t); len(rs) > jetztText {
		t = string(rs[:jetztText-1]) + "…"
	}
	if _, err := time.Parse(time.RFC3339, st.Seit); err != nil {
		st.Seit = ""
	}
	return &Jetzt{Text: t, Seit: st.Seit, Schritte: max(st.Schritte, 0), LaufSeit: Zeit(r.StartedAt)}
}

// grundAus is a failed run's sentence: the Werkstatt's (metadata.fehler.satz),
// else its summary; "" for a run that did not fail.
func grundAus(r Run, ergebnis, satz string) string {
	if satz = strings.TrimSpace(satz); satz != "" || ergebnis != "gescheitert" {
		return satz
	}
	return strings.TrimSpace(vorsatz.ReplaceAllString(wert(r.Summary), ""))
}

// Skills are the titles of the Werkstatt's skills over all runs of a card:
// those it was given and those its workers opened themselves.
type Skills struct {
	Gegeben   []string `json:"gegeben"`
	Geoeffnet []string `json:"geoeffnet"`
}

// dazu adds one run's record {gegeben: [{name, titel}], geoeffnet: […]},
// each title once; a run without one, or of another shape, adds nothing.
func (s *Skills) dazu(roh json.RawMessage) *Skills {
	var m struct {
		Gegeben, Geoeffnet []struct{ Titel string }
	}
	if json.Unmarshal(roh, &m) != nil || len(m.Gegeben)+len(m.Geoeffnet) == 0 {
		return s
	}
	if s == nil {
		s = &Skills{Gegeben: []string{}, Geoeffnet: []string{}}
	}
	for _, x := range m.Gegeben {
		s.Gegeben = einmal(s.Gegeben, x.Titel)
	}
	for _, x := range m.Geoeffnet {
		s.Geoeffnet = einmal(s.Geoeffnet, x.Titel)
	}
	return s
}

func einmal(l []string, titel string) []string {
	if titel == "" || slices.Contains(l, titel) {
		return l
	}
	return append(l, titel)
}

func laeufe(runs []Run) lauf {
	var l lauf
	runs = slices.Clone(runs)
	slices.SortFunc(runs, func(a, b Run) int { return a.ID - b.ID })
	for _, r := range runs {
		var m struct {
			Wahl     []string              `json:"wahl"`
			Ergebnis string                `json:"ergebnis"`
			Kontext  *Kontext              `json:"kontext"`
			Stand    json.RawMessage       `json:"stand"`      // apart: a line of another shape must not lose the rest
			Fehler   struct{ Satz string } `json:"fehler"`     // the Werkstatt's sentence for a run that ended without a word (laib Ablauf L-158)
			Modell   struct{ Satz string } `json:"modellwahl"` // the Werkstatt's routing: who works on the card now and why (laib ADR 0040)
			Skills   json.RawMessage       `json:"skills"`     // apart, as stand
		}
		_ = json.Unmarshal(r.Metadata, &m) // a run without metadata, or another shape, says nothing
		l.wahl, l.ergebnis, l.jetzt = m.Wahl, m.Ergebnis, jetztAus(r, m.Stand)
		l.grund, l.modell = grundAus(r, m.Ergebnis, m.Fehler.Satz), cmp.Or(strings.TrimSpace(m.Modell.Satz), l.modell)
		l.skills = l.skills.dazu(m.Skills)
		if m.Kontext != nil && m.Kontext.Fenster > 0 {
			l.kontext = m.Kontext
		}
	}
	return l
}

// Karte is the card with its thread, oldest first: the wish, the
// comments, the workers' summaries and the files, each with its stable
// id; a question's choices on the worker's last line. A run's summary is
// left out when its lane commented during the run: the comments said it
// already (field test 2026-12-06, card t_191a2533: the block's reason and
// the completed summary repeated the worker's last comment). A comment
// that ends with a line `wahl: [...]` has its choices taken from it.
func (s Show) Karte() Karte {
	k := Aus(s.Task)
	l := laeufe(s.Runs)
	k.Kontext = l.kontext
	if k.Stand == "laeuft" {
		k.Jetzt = l.jetzt
	}
	if k.Stand == "rueckfrage" && l.ergebnis == "gescheitert" || k.Stand == "blockiert" && l.ergebnis == "frage" {
		k.Stand = map[string]string{"gescheitert": "blockiert", "frage": "rueckfrage"}[l.ergebnis] // the worker's own word (laib#1349)
	}
	if k.Stand == "blockiert" && l.grund != "" {
		k.Grund = &l.grund
	}
	k.ModellGrund, k.Skills = l.modell, l.skills
	v := []Eintrag{}
	if k.Brief == nil { // a brief is shown above the thread, not as a line of it; the wish is the owner's first line
		wunsch := wert(s.Task.Body)
		if w, _, ok := SkillAus(wunsch); ok { // a skill's card: his words, not the worker's instructions under them
			wunsch = w
		}
		v = append(v, Eintrag{ID: "w", Von: "du", Name: "Du", Zeit: Zeit(s.Task.CreatedAt), Text: wunsch, Anhaenge: []Anhang{}})
	}
	wahlen := map[string][]string{}
	for _, c := range s.Comments {
		von, name := Wer(c.Author)
		id := "k" + strconv.FormatInt(c.ID, 10)
		text, wahl := WahlAus(vorsatz.ReplaceAllString(c.Body, ""))
		if wahl != nil {
			wahlen[id] = wahl
		}
		v = append(v, Eintrag{ID: id, Von: von, Name: name, Zeit: Zeit(c.CreatedAt), Text: text, Anhaenge: []Anhang{}})
	}
	for _, r := range s.Runs {
		if wert(r.Summary) != "" && !s.kommentiert(r) && !s.gesagt(wert(r.Summary)) {
			_, name := Wer(wert(r.Profile))
			v = append(v, Eintrag{ID: "l" + strconv.Itoa(r.ID), Von: "arbeiter", Name: name, Zeit: Zeit(wert(r.EndedAt)), Text: *r.Summary, Anhaenge: []Anhang{}})
		}
	}
	for _, f := range s.Attachments {
		von, name := Wer(wert(f.UploadedBy))
		v = append(v, Eintrag{ID: "a" + strconv.FormatInt(f.ID, 10), Von: von, Name: name, Zeit: Zeit(f.CreatedAt), Anhaenge: []Anhang{f.Anhang()}})
	}
	slices.SortStableFunc(v, func(a, b Eintrag) int { return strings.Compare(a.Zeit, b.Zeit) })
	if n := len(v); n > 0 && v[n-1].Von != "du" && wahlen[v[n-1].ID] != nil {
		v[n-1].Wahl = wahlen[v[n-1].ID] // a comment's choices: only while nobody answered it
	}
	for i := len(v) - 1; k.Stand == "rueckfrage" && len(l.wahl) > 0 && i >= 0; i-- {
		if v[i].Von == "arbeiter" {
			v[i].Wahl = l.wahl
			break
		}
	}
	k.Verlauf = v
	k.Ruht = s.Steht()
	if k.Stand == "rueckfrage" && !k.Ruht && !fragt(v) { // stopped with a report, no question: not one to answer
		k.Stand = "blockiert"
	}
	return k
}

// fragt says whether the card's last word to him is a question: choices, or a question mark.
func fragt(v []Eintrag) bool {
	for i := len(v) - 1; i >= 0; i-- {
		if v[i].Von != "du" && strings.TrimSpace(v[i].Text) != "" {
			return len(v[i].Wahl) > 0 || strings.Contains(v[i].Text, "?")
		}
	}
	return true // nothing said yet: Hermes' block is a question
}

// summaryNach is how long after a run's end a comment of its lane still
// counts as the run's (the worker comments, then blocks; or blocks, then
// comments once more).
const summaryNach = 60

// gesagt says whether a comment on the card has these words already: the
// Werkstatt comments a failed run's sentence and blocks with it, so the run's
// summary is the same sentence under the lane's name (field bug 2026-12-08,
// t_37ba0950: each failure twice, as werkstatt and as Qwen 4).
func (s Show) gesagt(text string) bool {
	text = strings.TrimSpace(vorsatz.ReplaceAllString(text, ""))
	return slices.ContainsFunc(s.Comments, func(c Comment) bool {
		return strings.TrimSpace(vorsatz.ReplaceAllString(c.Body, "")) == text
	})
}

// kommentiert says whether r's lane commented on the card while r ran.
func (s Show) kommentiert(r Run) bool {
	lane := wert(r.Profile)
	ende := wert(r.EndedAt)
	if lane == "" || r.StartedAt <= 0 || ende <= 0 {
		return false
	}
	return slices.ContainsFunc(s.Comments, func(c Comment) bool {
		return c.Author == lane && c.CreatedAt >= r.StartedAt && c.CreatedAt <= ende+summaryNach
	})
}

// wahlZeile is a text's last line that names its choices (laib's
// werkstatt lane asks so in a comment): `wahl: ["A", "B"]`; vorsatz: Hermes' CLI writes a reason as „BLOCKED: …“ (upstream); the card says „Blockiert“ already (laib#1478).
var wahlZeile, vorsatz = regexp.MustCompile(`(?i)^\s*wahl:\s*(\[.*\])\s*$`), regexp.MustCompile(`^(BLOCKED|SCHEDULED|UNBLOCK): `)

// WahlAus takes the choices off a text whose last non-empty line is
// `wahl: [...]`, a JSON array of two to five non-empty strings: the text
// without that line, and the choices. Any other text comes back as it is,
// with no choices; a line that only looks like it stays in the text.
func WahlAus(text string) (string, []string) {
	lines := strings.Split(strings.TrimRight(text, " \t\r\n"), "\n")
	m := wahlZeile.FindStringSubmatch(lines[len(lines)-1])
	if m == nil {
		return text, nil
	}
	var wahl []string
	if json.Unmarshal([]byte(m[1]), &wahl) != nil || len(wahl) < 2 || len(wahl) > 5 {
		return text, nil
	}
	for i, w := range wahl {
		if wahl[i] = strings.TrimSpace(w); wahl[i] == "" {
			return text, nil
		}
	}
	return strings.TrimRight(strings.Join(lines[:len(lines)-1], "\n"), " \t\r\n"), wahl
}

// Anhang is the file as the contract names it.
func (f Attachment) Anhang() Anhang {
	return Anhang{ID: strconv.FormatInt(f.ID, 10), Name: f.Filename, Typ: wert(f.ContentType), Groesse: f.Size}
}

// skillTrenner is the line under the owner's words on a skill's card: below
// it the worker's instructions, opened by SkillZeile.
const skillTrenner = "\n\n---\n"

// SkillZeile is the first line under the separator on a card Homes made from
// a skill: „Skill: versionen“, „Skill: versionen · Probe“.
func SkillZeile(name string, probe bool) string {
	return "Skill: " + name + map[bool]string{true: " · Probe"}[probe]
}

// NeuerSkill is the line under the separator of „Neuer Skill“'s card: no skill yet.
const NeuerSkill = "Neuer Skill"

// SkillKarte is a skill card's body: his words, the separator, the skill's
// line („Neuer Skill“'s: name ""), the worker's part.
func SkillKarte(wunsch, name string, probe bool, auftrag string) string {
	zeile := NeuerSkill
	if name != "" {
		zeile = SkillZeile(name, probe)
	}
	return strings.TrimSpace(wunsch) + skillTrenner + zeile + "\n\n" + strings.TrimSpace(auftrag)
}

var skillZeile = regexp.MustCompile(`^Skill: ([a-z0-9][a-z0-9-]{0,63})( · Probe)?$`)

// SkillAus reads a skill card's body back: his words, and which skill.
func SkillAus(body string) (wunsch string, sk SkillVon, ok bool) {
	vor, nach, found := strings.Cut(body, skillTrenner)
	if !found {
		return "", sk, false
	}
	zeile, _, _ := strings.Cut(nach, "\n")
	if strings.TrimSpace(zeile) == NeuerSkill {
		return vor, sk, true
	}
	m := skillZeile.FindStringSubmatch(strings.TrimSpace(zeile))
	if m == nil {
		return "", sk, false
	}
	return vor, SkillVon{Name: m[1], Titel: SkillTitel(m[1]), Probe: m[2] != ""}, true
}

// SkillTitel is a skill's name as a title: „fuehre-mich“ → „Fuehre mich“.
func SkillTitel(name string) string {
	t := []rune(strings.ReplaceAll(name, "-", " "))
	if len(t) == 0 {
		return ""
	}
	return strings.ToUpper(string(t[:1])) + string(t[1:])
}
