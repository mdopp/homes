package brett

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/brett/brettfake"
)

// probe decodes one of Hermes' own answers (brettfake/testdata, written by
// the door against Hermes v0.22.2) into Homes' reading of it.
func probe(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile("brettfake/testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// The board's columns become the list's cards in the contract's words.
func TestKartenFromHermesBoard(t *testing.T) {
	var b Board
	probe(t, "board", &b)
	k := b.Karten()
	if len(k) != 3 {
		t.Fatalf("cards: %+v", k)
	}
	got := map[string]Karte{}
	for _, c := range k {
		got[c.ID] = c
	}
	if c := got[brettfake.Frage]; c.Stand != "rueckfrage" || *c.Arbeiter != "qwen" || c.Art != "auftrag" || c.Titel != "Bau ein Weltraumspiel" || c.Kontext != nil {
		t.Errorf("the question in the list: %+v", c)
	}
	if c := got[brettfake.Gescheitert]; c.Stand != "rueckfrage" || *c.Arbeiter != "claude" {
		t.Errorf("the failed card as the board alone says it (its run says gescheitert): %+v", c)
	}
	if c := got[brettfake.Fertig]; c.Stand != "fertig" || c.Aktualisiert == "" {
		t.Errorf("the finished card: %+v", c)
	}
}

// The door's board with its archived column (laib Ablauf L-102): the done
// card and the model test's archived one are cards of the list, in the
// app's words for „Erledigt (n)“.
func TestKartenWithTheArchive(t *testing.T) {
	var b Board
	probe(t, "board-erledigt", &b)
	got := map[string]string{}
	for _, c := range b.Karten() {
		got[c.Titel] = c.Stand
	}
	want := map[string]string{"Offen": "bereit", "Fertig": "fertig", "Modelltest: frisch": "archiviert"}
	if !maps.Equal(got, want) {
		t.Errorf("the board with its archive: %v, want %v", got, want)
	}
}

// Every Hermes status has its word; a dispatcher's failure is blockiert.
func TestStand(t *testing.T) {
	fail := "spawn failed"
	for status, want := range map[string]string{"triage": "besprechung", "todo": "bereit", "scheduled": "bereit", "ready": "bereit", "running": "laeuft",
		"blocked": "rueckfrage", "review": "pruefung", "done": "fertig", "archived": "archiviert", "neu-in-hermes": "bereit"} {
		if got := stand(Task{Status: status}); got != want {
			t.Errorf("%s: %s, want %s", status, got, want)
		}
	}
	if got := stand(Task{Status: "blocked", LastFailureError: &fail}); got != "blockiert" {
		t.Errorf("a dispatcher's block: %s", got)
	}
	other := "default"
	if k := Aus(Task{ID: "t_1", Status: "ready", Assignee: &other}); k.Arbeiter != nil {
		t.Errorf("a lane the contract does not know: %v", *k.Arbeiter)
	}
}

// A card's thread from Hermes' answer: the question's choices on the
// worker's line, the failure the Claude lane said, the finished summary;
// the gauge from the last run that reported one.
func TestKarteFromHermesTask(t *testing.T) {
	var s Show
	probe(t, "task-frage", &s)
	k := s.Karte()
	if k.Stand != "rueckfrage" || k.Kontext == nil || k.Kontext.Benutzt != 12000 || k.Kontext.Fenster != 32000 || k.Kontext.VerdichtetUm != nil {
		t.Fatalf("the question: %+v", k)
	}
	v := k.Verlauf
	if len(v) != 3 || v[0].Von != "du" || v[0].Text != "mit Sternen und Asteroiden" || v[0].Zeit != Zeit(s.Task.CreatedAt) {
		t.Fatalf("the thread: %+v", v)
	}
	if v[1].Von != "arbeiter" || v[1].Name != "Qwen 4" || !slices.Equal(v[1].Wahl, []string{"Blau", "Rot"}) {
		t.Errorf("the question's line: %+v", v[1])
	}
	if v[2].Von != "du" || len(v[2].Anhaenge) != 1 || v[2].Anhaenge[0] != (Anhang{ID: "1", Name: "skizze.png", Typ: "image/png", Groesse: 12}) || v[2].Wahl != nil {
		t.Errorf("the sketch: %+v", v[2])
	}
	for _, e := range v {
		if e.Anhaenge == nil {
			t.Errorf("anhaenge must be a list, not null: %+v", e)
		}
	}

	probe(t, "task-gescheitert", &s)
	k = s.Karte()
	if k.Stand != "blockiert" || *k.Arbeiter != "claude" || k.Kontext.Fenster != 200000 || *k.Kontext.VerdichtetUm != "2026-12-04T10:00:00Z" {
		t.Errorf("the failed card: %+v", k)
	}
	// the Claude lane commented the reason, then blocked with it: the reason once, the comment's
	if ids := idsOf(k.Verlauf); !slices.Equal(ids, []string{"w", "k1", "k2"}) || k.Verlauf[1].Name != "Du" || k.Verlauf[2].Name != "Claude" || k.Verlauf[2].Wahl != nil {
		t.Errorf("the failed card's thread: %+v", k.Verlauf)
	}

	probe(t, "task-fertig", &s)
	k = s.Karte()
	if last := k.Verlauf[len(k.Verlauf)-1]; k.Stand != "fertig" || last.Text != "Die Liste liegt im Drucker." || last.Name != "Qwen 4" || last.ID != "l3" || k.Kontext.Benutzt != 3000 {
		t.Errorf("the finished card: %+v", k)
	}
	// the contract's JSON: verlauf on a card, never on a list's card
	b, _ := json.Marshal(Aus(s.Task))
	var m map[string]any
	json.Unmarshal(b, &m)
	if _, ok := m["verlauf"]; ok || m["kontext"] != nil {
		t.Errorf("a list card: %s", b)
	}
	if _, ok := m["link"]; ok { // a card of the board opens itself; Laib's rows are not cards (owner 2026-12-06)
		t.Errorf("a card with a link: %s", b)
	}
}

// A worker that blocked after a question with another run that failed:
// only the last run's word counts.
func TestLetzterLaufZaehlt(t *testing.T) {
	q, f := json.RawMessage(`{"ergebnis":"frage","wahl":["A","B"]}`), json.RawMessage(`{"ergebnis":"gescheitert"}`)
	s := Show{Task: Task{ID: "t_1", Status: "blocked"}, Runs: []Run{{ID: 2, Metadata: f}, {ID: 1, Metadata: q}}}
	if k := s.Karte(); k.Stand != "blockiert" {
		t.Errorf("the later run failed: %s", k.Stand)
	}
	s.Runs = []Run{{ID: 1, Metadata: f}, {ID: 2, Metadata: json.RawMessage(`null`)}}
	if k := s.Karte(); k.Stand != "rueckfrage" {
		t.Errorf("a run that said nothing: %s", k.Stand)
	}
}

func TestWer(t *testing.T) {
	for author, want := range map[string][2]string{"du": {"du", "Du"}, "dashboard": {"du", "Du"}, "": {"du", "Du"}, "bote": {"bote", "Bote"},
		"laib": {"laib", "Laib"}, "hausmodell": {"hausmodell", "Homes"}, "qwen": {"arbeiter", "Qwen 4"}, "claude": {"arbeiter", "Claude"}, "default": {"arbeiter", "default"}} {
		if von, name := Wer(author); von != want[0] || name != want[1] {
			t.Errorf("%q: %s %s", author, von, name)
		}
	}
}

// The client against the door: what it sends, what a refusal is, and an id
// that cannot be the board's is never sent.
func TestClient(t *testing.T) {
	bf := brettfake.New()
	srv := bf.Server()
	defer srv.Close()
	c := &Client{URL: srv.URL, Key: brettfake.Key}
	ctx := context.Background()
	if _, err := c.Task(ctx, "t_weg"); Status(err) != http.StatusNotFound || KeinBrett(err) {
		t.Errorf("a card that is gone: %v", err)
	}
	if ok, err := c.Stand(ctx, brettfake.Fertig, "ready"); ok || err != nil {
		t.Errorf("a finished card is not woken: %v %v", ok, err)
	}
	if ok, err := c.Stand(ctx, brettfake.Frage, "ready"); !ok || err != nil {
		t.Errorf("a question is woken: %v %v", ok, err)
	}
	for _, id := range []string{"../boards", "t_1?board=x", "", "t_1/comments"} {
		if _, err := c.Task(ctx, id); !errors.Is(err, ErrID) {
			t.Errorf("%q: %v", id, err)
		}
	}
	if _, err := c.Datei(ctx, "1?board=x"); !errors.Is(err, ErrID) {
		t.Errorf("a file id: %v", err)
	}
	a, err := c.Haenge(ctx, brettfake.Frage, "zei\"le\n.txt", "text/plain", []byte("x"))
	if err != nil || a.Filename != "zei_le_.txt" {
		t.Errorf("a name on one line: %+v %v", a, err)
	}
	bf.OhneHaus = true
	if _, err := c.Board(ctx); !KeinBrett(err) {
		t.Errorf("no board yet: %v", err)
	}
	c.Key = "alt"
	if _, err := c.Board(ctx); Status(err) != http.StatusUnauthorized {
		t.Errorf("a refused key: %v", err)
	}
	if f := bf.Fremd(); len(f) != 0 {
		t.Errorf("routes the door does not have: %v", f)
	}
}

func TestFromEnv(t *testing.T) {
	for _, c := range []struct {
		url, key string
		on       bool
	}{
		{"http://host.containers.internal:8647", "k", true},
		{"http://host.containers.internal:8647/", "k", true},
		{"http://host.containers.internal:8647", "", false},
		{"", "k", false},
		{"host:8647", "k", false},
	} {
		t.Setenv("HOMES_BRETT_URL", c.url)
		t.Setenv("HOMES_BRETT_KEY", c.key)
		if got := FromEnv(); (got != nil) != c.on || got != nil && got.URL != "http://host.containers.internal:8647" {
			t.Errorf("%q %q: %+v", c.url, c.key, got)
		}
	}
}

// The brief is the card's body in three labelled parts (laib ADR 0038,
// amendment „Besprechung“): read back as written, a part over several
// lines, an empty part left out; a body that is no brief is none.
func TestBrief(t *testing.T) {
	b := Brief{Was: "Ein Weltraumspiel.\nMit Sternen.", FertigWenn: "es unter apps.example.org/space läuft.", Grenzen: ""}
	text := b.Text()
	if text != "Was: Ein Weltraumspiel.\nMit Sternen.\nFertig, wenn: es unter apps.example.org/space läuft." {
		t.Errorf("the body: %q", text)
	}
	if got, ok := BriefAus(text); !ok || got != b {
		t.Errorf("read back: %+v %v", got, ok)
	}
	for _, body := range []string{"", "Bau ein Weltraumspiel\n\nWas: nicht oben", "(von michael über Signal)"} {
		if _, ok := BriefAus(body); ok {
			t.Errorf("%q is no brief", body)
		}
	}
}

// A card in Besprechung (Hermes' triage, the door's pinned answer): its
// brief above the thread, not a line of it; the owner's wish and the
// household model's line in the thread; a card filed „sofort“ keeps its
// body as the owner's first line and has no brief.
func TestBesprechung(t *testing.T) {
	var s Show
	raw, _ := json.Marshal(brettfake.Probe("task-besprechung"))
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	k := s.Karte()
	if k.Stand != "besprechung" || k.Brief == nil || k.Brief.Was != "Ein Weltraumspiel mit Sternen." || k.Brief.Grenzen != "keine Werbung." {
		t.Fatalf("the card: %s %+v", k.Stand, k.Brief)
	}
	if len(k.Verlauf) != 2 || k.Verlauf[0].Von != "du" || k.Verlauf[1].Von != Hausmodell || k.Verlauf[1].Name != "Homes" {
		t.Errorf("the thread: %+v", k.Verlauf)
	}
	s.Task.Body, s.Task.Status = new("Bau ein Weltraumspiel"), "ready"
	if k := s.Karte(); k.Brief != nil || k.Stand != "bereit" || k.Verlauf[0].Text != "Bau ein Weltraumspiel" {
		t.Errorf("a card filed sofort: %+v", k)
	}
}

func idsOf(v []Eintrag) []string {
	var ids []string
	for _, e := range v {
		ids = append(ids, e.ID)
	}
	return ids
}

// Each line keeps its id from one look to the next (the app merges by it),
// and the same card read twice gives the same ids.
func TestEintragIDsSindStabil(t *testing.T) {
	var s Show
	probe(t, "task-frage", &s)
	a, b := s.Karte(), s.Karte()
	if !slices.Equal(idsOf(a.Verlauf), idsOf(b.Verlauf)) || !slices.Equal(idsOf(a.Verlauf), []string{"w", "l1", "a1"}) {
		t.Errorf("ids: %v %v", idsOf(a.Verlauf), idsOf(b.Verlauf))
	}
	for _, e := range a.Verlauf {
		if e.ID == "" {
			t.Errorf("a line without id: %+v", e)
		}
	}
}

// The field test's card t_191a2533 (2026-12-06), shortened: the worker
// commented, blocked with the same words and commented again; another run
// completed with a summary of its comments. Each said once; a run that did
// not comment keeps its summary.
func TestSummaryNurOhneKommentar(t *testing.T) {
	qwen := "qwen"
	sum := func(s string) *string { return &s }
	end := func(n int64) *int64 { return &n }
	s := Show{
		Task: Task{ID: "t_191a2533", Title: "Werkstatt", Status: "done", CreatedAt: 1000},
		Comments: []Comment{
			{ID: 34, Author: "qwen", Body: "Die Session läuft bereits.", CreatedAt: 1100},
			{ID: 35, Author: "qwen", Body: "Die Session läuft bereits seit 21:08.", CreatedAt: 1130},
			{ID: 36, Author: "du", Body: "Welche Apps?", CreatedAt: 1200},
			{ID: 38, Author: "qwen", Body: "Apps: …", CreatedAt: 1300},
		},
		Runs: []Run{
			{ID: 257, Profile: &qwen, Summary: sum("Die Session läuft bereits (blockiert)."), StartedAt: 1050, EndedAt: end(1120)},
			{ID: 258, Profile: &qwen, Summary: sum("Die Werkstatt läuft; Apps genannt."), StartedAt: 1210, EndedAt: end(1305)},
			{ID: 259, Profile: &qwen, Summary: sum("Fertig ohne Kommentar."), StartedAt: 1400, EndedAt: end(1410)},
		},
	}
	if ids := idsOf(s.Karte().Verlauf); !slices.Equal(ids, []string{"w", "k34", "k35", "k36", "k38", "l259"}) {
		t.Errorf("the thread: %v", ids)
	}
	// another lane's comment does not hide a run's summary
	s.Runs = s.Runs[2:]
	s.Comments = append(s.Comments, Comment{ID: 40, Author: "claude", Body: "x", CreatedAt: 1405})
	if ids := idsOf(s.Karte().Verlauf); !slices.Contains(ids, "l259") {
		t.Errorf("claude's comment hid qwen's summary: %v", ids)
	}
}

// The field bug of 2026-12-08, card t_37ba0950 shortened: the Werkstatt
// comments a failed run's sentence and blocks with it; the run's summary is
// that sentence again, under the lane's name. Said once, by one author; the
// card is blockiert („Fehler“ in the app) with that sentence as its grund.
// laib Ablauf L-158
func TestFehlerEinmalMitGrund(t *testing.T) {
	qwen := "qwen"
	satz := "Gemma 4 E4B kann keine Aufträge bearbeiten – sein Gedächtnis ist zu klein (33k, ein Auftrag braucht 64k)."
	end := func(n int64) *int64 { return &n }
	meta := json.RawMessage(`{"ergebnis":"gescheitert","fehler":{"art":"fenster","modell":"gemma-4-e4b","satz":"` + satz + `"}}`)
	s := Show{
		Task:     Task{ID: "t_37ba0950", Title: "Elektroauto", Status: "blocked", CreatedAt: 1000},
		Comments: []Comment{{ID: 93, Author: "werkstatt", Body: satz, CreatedAt: 1518}, {ID: 94, Author: "du", Body: "weiter", CreatedAt: 1600}},
		Runs: []Run{
			{ID: 508, Profile: &qwen, Summary: &satz, StartedAt: 1502, EndedAt: end(1518), Metadata: meta},
			{ID: 510, Profile: &qwen, Summary: &satz, StartedAt: 1683, EndedAt: end(1756), Metadata: meta},
		},
	}
	k := s.Karte()
	if ids := idsOf(k.Verlauf); !slices.Equal(ids, []string{"w", "k93", "k94"}) {
		t.Errorf("the sentence more than once: %v", ids)
	}
	if k.Stand != "blockiert" || k.Grund == nil || *k.Grund != satz {
		t.Errorf("not failed with its sentence: %s %v", k.Stand, k.Grund)
	}
	// a question is not a failure: no grund
	s.Runs = []Run{{ID: 511, Profile: &qwen, Summary: new("Welche Farbe?"), StartedAt: 1700, EndedAt: end(1710), Metadata: json.RawMessage(`{"ergebnis":"frage"}`)}}
	if k := s.Karte(); k.Stand != "rueckfrage" || k.Grund != nil {
		t.Errorf("a question: %s %v", k.Stand, k.Grund)
	}
	// a failed run of the Claude lane without the Werkstatt's sentence: its summary is the grund
	s.Runs = []Run{{ID: 512, Profile: &qwen, Summary: new("BLOCKED: Kein Zugang."), StartedAt: 1700, EndedAt: end(1710), Metadata: json.RawMessage(`{"ergebnis":"gescheitert"}`)}}
	if k := s.Karte(); k.Grund == nil || *k.Grund != "Kein Zugang." {
		t.Errorf("the summary as grund: %v", k.Grund)
	}
}

// laib ADR 0040: the Werkstatt's routing writes who works on the card and why
// as each choice's run's modellwahl.satz; the card carries the newest as
// modell_grund, also while a later run (on the next model) has none yet.
// laib Ablauf L-159
func TestModellGrundIstDieNeuesteWahl(t *testing.T) {
	qwen := "qwen"
	end := func(n int64) *int64 { return &n }
	erste := "Bonsai 27B arbeitet daran (Recherche). Kommt es nicht weiter, übernimmt Qwen 4 Q3."
	hop := "An Qwen 4 Q3 übergeben: Recherche – Bonsai 27B kam nach 12 Schritten nicht weiter."
	s := Show{Task: Task{ID: "t_1", Title: "Preise", Status: "running", CreatedAt: 1000}}
	if k := s.Karte(); k.ModellGrund != "" {
		t.Errorf("a card without routing has a reason: %q", k.ModellGrund)
	}
	s.Runs = []Run{{ID: 1, Profile: &qwen, StartedAt: 1100, Metadata: json.RawMessage(`{"modellwahl":{"art":"einteilung","nach":"bonsai-27b","satz":"` + erste + `"}}`)}}
	if k := s.Karte(); k.ModellGrund != erste {
		t.Errorf("the first choice: %v", k.ModellGrund)
	}
	s.Runs = []Run{
		{ID: 1, Profile: &qwen, StartedAt: 1100, EndedAt: end(1200), Metadata: json.RawMessage(`{"modellwahl":{"art":"weitergabe","von":"bonsai-27b","nach":"qwen4-q3","satz":"` + hop + `"}}`)},
		{ID: 2, Profile: &qwen, StartedAt: 1300, Metadata: json.RawMessage(`{"stand":{"text":"sucht im Netz","seit":"2026-12-08T10:00:00Z","schritte":1}}`)},
	}
	k := s.Karte()
	if k.ModellGrund != hop {
		t.Errorf("the hop is not said while the next model works: %v", k.ModellGrund)
	}
	if b, _ := json.Marshal(Karte{}); strings.Contains(string(b), "modell_grund") {
		t.Errorf("the field is not additive: %s", b)
	}
}

// A comment's choices come from its last line `wahl: [...]`, which leaves
// the text; only on the thread's last line, and only while not answered.
func TestWahlAusKommentar(t *testing.T) {
	for _, c := range []struct {
		in, text string
		wahl     []string
	}{
		{"Was soll ich tun?\nwahl: [\"Speicher untersuchen\", \"Nur den Zustand\"]", "Was soll ich tun?", []string{"Speicher untersuchen", "Nur den Zustand"}},
		{"Frage?\n\nWAHL: [\"A\",\"B\",\"C\"]  \n", "Frage?", []string{"A", "B", "C"}},
		{"Frage?\nwahl: [\"nur eins\"]", "Frage?\nwahl: [\"nur eins\"]", nil},
		{"Frage?\nwahl: [\"A\", \" \"]", "Frage?\nwahl: [\"A\", \" \"]", nil},
		{"Frage?\nwahl: kaputt", "Frage?\nwahl: kaputt", nil},
		{"wahl: [\"A\", \"B\"]\nund dann Text", "wahl: [\"A\", \"B\"]\nund dann Text", nil},
		{"Ohne Wahl.", "Ohne Wahl.", nil},
	} {
		text, wahl := WahlAus(c.in)
		if text != c.text || !slices.Equal(wahl, c.wahl) {
			t.Errorf("%q: %q %v, want %q %v", c.in, text, wahl, c.text, c.wahl)
		}
	}
	s := Show{
		Task:     Task{ID: "t_1", Title: "x", Status: "running", CreatedAt: 1000},
		Comments: []Comment{{ID: 1, Author: "qwen", Body: "Weiter?\nwahl: [\"Ja\", \"Nein\"]", CreatedAt: 1100}},
	}
	v := s.Karte().Verlauf
	if last := v[len(v)-1]; last.Text != "Weiter?" || !slices.Equal(last.Wahl, []string{"Ja", "Nein"}) {
		t.Errorf("the question's line: %+v", last)
	}
	s.Comments = append(s.Comments, Comment{ID: 2, Author: "du", Body: "Ja", CreatedAt: 1200})
	v = s.Karte().Verlauf
	if v[1].Text != "Weiter?" || v[1].Wahl != nil {
		t.Errorf("an answered question keeps its choices: %+v", v[1])
	}
}

// Hermes' CLI writes a block's reason as „BLOCKED: …“ (upstream); the card
// says „Blockiert“ already, so the line shows the reason alone (laib#1478).
func TestBlockVorsatzWeg(t *testing.T) {
	s := Show{
		Task: Task{ID: "t_1", Title: "x", Status: "blocked", CreatedAt: 1000},
		Comments: []Comment{
			{ID: 1, Author: "claude", Body: "BLOCKED: Die Fotos sichern sich nicht.\nwahl: [\"Beheben\", \"Egal\"]", CreatedAt: 1100},
			{ID: 2, Author: "claude", Body: "UNBLOCK: weiter", CreatedAt: 1200},
			{ID: 3, Author: "qwen", Body: "Ein Satz über BLOCKED: bleibt.", CreatedAt: 1300},
		},
	}
	v := s.Karte().Verlauf
	if v[1].Text != "Die Fotos sichern sich nicht." || v[2].Text != "weiter" || v[3].Text != "Ein Satz über BLOCKED: bleibt." {
		t.Errorf("the lines: %q %q %q", v[1].Text, v[2].Text, v[3].Text)
	}
}

// A running card's live line (laib Ablauf L-111): the open run's `stand`
// while the card runs, nothing before the first step, when the run ended
// (done, failed), or on a card that does not run; a long step is cut to
// one short line; a line of another shape loses nothing else.
func TestJetztOnlyWhileTheCardRuns(t *testing.T) {
	open := func(meta string) Show {
		var s Show
		probe(t, "task-frage", &s)
		s.Task.Status = "running"
		s.Runs = append(s.Runs, Run{ID: 9, Profile: new("qwen"), StartedAt: 1796418500, Metadata: json.RawMessage(meta)})
		return s
	}
	gauge := `"kontext":{"benutzt":9000,"fenster":32000,"verdichtet_um":null}`

	// idle: running, no step yet
	if k := open(`{` + gauge + `}`).Karte(); k.Stand != "laeuft" || k.Jetzt != nil || k.Kontext.Benutzt != 9000 {
		t.Errorf("before the first step: %+v", k.Jetzt)
	}
	// running with a step
	k := open(`{` + gauge + `,"stand":{"text":"liest die Logs von werkstatt","seit":"2026-12-04T16:05:00Z","schritte":6}}`).Karte()
	if k.Jetzt == nil || *k.Jetzt != (Jetzt{Text: "liest die Logs von werkstatt", Seit: "2026-12-04T16:05:00Z", Schritte: 6, LaufSeit: Zeit(1796418500)}) {
		t.Errorf("the step: %+v", k.Jetzt)
	}
	b, _ := json.Marshal(k)
	var m map[string]any
	json.Unmarshal(b, &m)
	if j := m["jetzt"].(map[string]any); j["text"] != "liest die Logs von werkstatt" || j["schritte"] != 6.0 || j["lauf_seit"] != "2026-12-04T21:08:20Z" || m["stand"] != "laeuft" {
		t.Errorf("the contract's JSON: %s", b)
	}
	// running long: many steps, a long text cut to one line, a time that is none dropped
	long := strings.Repeat("schreibt ", 20) + "\nzweite Zeile"
	k = open(`{"stand":{"text":` + strconv.Quote(long) + `,"seit":"gestern","schritte":412}}`).Karte()
	if k.Jetzt == nil || len([]rune(k.Jetzt.Text)) != jetztText || !strings.HasSuffix(k.Jetzt.Text, "…") || strings.Contains(k.Jetzt.Text, "\n") ||
		k.Jetzt.Seit != "" || k.Jetzt.Schritte != 412 {
		t.Errorf("a long run: %+v", k.Jetzt)
	}
	// a line of another shape: no line, the gauge stays
	if k := open(`{` + gauge + `,"stand":{"text":7,"schritte":"viele"}}`).Karte(); k.Jetzt != nil || k.Kontext == nil {
		t.Errorf("another shape: %+v %+v", k.Jetzt, k.Kontext)
	}
	if k := open(`{"stand":{"text":"   "}}`).Karte(); k.Jetzt != nil {
		t.Errorf("an empty step: %+v", k.Jetzt)
	}
	// done and failed: the run ended (Hermes replaced its metadata, or not): no line
	for _, st := range []string{"done", "blocked"} {
		s := open(`{"stand":{"text":"liest die Logs","schritte":2}}`)
		s.Task.Status = st
		s.Runs[len(s.Runs)-1].EndedAt = new(int64(1796418900))
		if k := s.Karte(); k.Jetzt != nil {
			t.Errorf("%s: %+v", st, k.Jetzt)
		}
	}
	// a card that does not run shows no line, even with an open run's (the dispatcher between states)
	s := open(`{"stand":{"text":"liest die Logs","schritte":2}}`)
	s.Task.Status = "triage"
	if k := s.Karte(); k.Jetzt != nil || k.Stand != "besprechung" {
		t.Errorf("Anhalten: %+v", k.Jetzt)
	}
}

// The tile „Werkstatt“ says only what happens there (owner 2026-12-22):
// what runs and what waits for its start, in German singular or plural;
// a card that needs him is „Für dich“'s, never counted here.
func TestOffen(t *testing.T) {
	for want, status := range map[string][]string{
		"Gerade nichts in Arbeit":           {},
		"Gerade nichts in Arbeit ":          {"done", "archived", "triage"},
		"Gerade nichts in Arbeit  ":         {"blocked", "review"},
		"1 läuft":                           {"running", "done", "blocked"},
		"2 laufen · 1 wartet auf den Start": {"running", "running", "ready"},
		"1 läuft · 3 warten auf den Start":  {"running", "blocked", "triage", "todo", "ready", "scheduled"},
	} {
		var b Board
		b.Columns = append(b.Columns, struct {
			Name  string `json:"name"`
			Tasks []Task `json:"tasks"`
		}{Name: "alle"})
		for i, s := range status {
			b.Columns[0].Tasks = append(b.Columns[0].Tasks, Task{ID: "t_" + strconv.Itoa(i), Status: s})
		}
		if got := b.Offen(); got != strings.TrimSpace(want) {
			t.Errorf("%v: got %q, want %q", status, got, want)
		}
	}
}

// The standing card „Wissen“ (Hermes' key werkstatt-wissen) asks him
// exactly while the Werkstatt's newest line on it ends with chips (laib
// werkstatt/wissen.py karte, #1558): not before its first question, not
// after the round's last line, not for a lone chip; a worker's answer or
// his own line leaves its question open. Another card never just stands.
func TestWissenSteht(t *testing.T) {
	key, other := WissenKey, "inbox-3"
	frage := "1 von 2 · Neu gelernt\nSoll sich jeder Arbeiter das merken: „Kurze Antworten.“?\nwahl: [\"Übernehmen\", \"Weglassen\", \"Ändern …\", \"Später weiter\"]"
	s, andere := Show{Task: Task{IdempotencyKey: &key}}, Show{Task: Task{IdempotencyKey: &other}}
	for _, c := range []struct {
		author, body string
		steht        bool
	}{
		{"", "", true},
		{"qwen", "Dass du kurze Antworten magst.", true},
		{"werkstatt", frage, false},
		{"qwen", "Das heißt: kurz.", false},
		{"du", "Was heißt das?", false},
		{"werkstatt", "Gut, ich warte hier.\nwahl: [\"Weiter\", \"Später weiter\"]", false},
		{"werkstatt", "Gut, ich warte hier.\nwahl: [\"Weiter\"]", true}, // one chip is none, as the app reads it
		{"werkstatt", "Übernommen: „Kurze Antworten.“.\nFertig, es ist nichts mehr offen.", true},
	} {
		if c.author != "" {
			s.Comments = append(s.Comments, Comment{ID: int64(len(s.Comments) + 1), Author: c.author, Body: c.body})
		}
		if andere.Comments = s.Comments; s.Steht() != c.steht || andere.Steht() {
			t.Errorf("after %s %q: Steht %v, another card's %v", c.author, c.body, s.Steht(), andere.Steht())
		}
	}
}

// TestSkillsUeberAlleLaeufe: what the order was given and what its workers
// opened (laib Ablauf L-219), each title once over all runs; another shape
// loses nothing else of the run.
func TestSkillsUeberAlleLaeufe(t *testing.T) {
	s := Show{Task: Task{ID: "t_1", Status: "done"}, Runs: []Run{{ID: 1, Metadata: json.RawMessage(`{"ergebnis":"frage"}`)}}}
	if k := s.Karte(); k.Skills != nil {
		t.Errorf("a card without a record has skills: %v", k.Skills)
	}
	s.Runs = append(s.Runs,
		Run{ID: 2, Metadata: json.RawMessage(`{"skills":{"gegeben":[{"name":"a","titel":"Schreiben für Menschen"}],"geoeffnet":[]}}`)},
		Run{ID: 3, Metadata: json.RawMessage(`{"skills":{"gegeben":[{"name":"a","titel":"Schreiben für Menschen"}],"geoeffnet":[{"name":"b","titel":"Geräte im Haus finden"},{"name":"b","titel":"Geräte im Haus finden"}]}}`)},
		Run{ID: 4, Metadata: json.RawMessage(`{"skills":"x","modellwahl":{"satz":"Qwen 4 arbeitet."}}`)})
	k := s.Karte()
	got, _ := json.Marshal(k.Skills)
	if string(got) != `{"gegeben":["Schreiben für Menschen"],"geoeffnet":["Geräte im Haus finden"]}` {
		t.Errorf("skills = %s", got)
	}
	if k.ModellGrund != "Qwen 4 arbeitet." {
		t.Errorf("a record of another shape lost the run's rest: %q", k.ModellGrund)
	}
}
