package napi

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
)

// The Skills area (laib ADR 0039 §6): Laib's list as `laib skill list`
// answers it today (recorded from the box, 2026-12-06: source builtin, the
// skill.yml triggers, the prompt) and with the fields laib adds (kind,
// source laib|box, hand, body, trigger_text, last_run, next_run).
var skillsHeute = []map[string]any{
	{"name": "aktualisierung", "source": "builtin", "description": "Einmal pro Woche — neuere Patch-Versionen der festgelegten Images als Vorschläge, mit Grund.",
		"trigger": map[string]any{"weekly": "Sa 10:00"}, "tools": []string{"updates", "propose", "note", "inbox", "diag"},
		"prompt": "Auslöser: Wochenblick auf Aktualisierungen.\nZum Schluss note mit kind watch.\n", "status": "active", "granted": []string{"updates", "propose"}},
	{"name": "vorfall", "source": "builtin", "description": "Wenn etwas rot wird — nachsehen.", "trigger": map[string]any{"event": "red"},
		"tools": []string{"diag"}, "prompt": "Schau dir den Dienst an.", "status": "active"},
	{"name": "morgenbericht", "source": "builtin", "description": "Jeden Morgen ein Bericht.", "trigger": map[string]any{"daily": "${REPORT_AT}"}, "tools": []string{"note"}, "prompt": "Bericht.", "status": "active"},
	{"name": "routineblick", "source": "builtin", "description": "Alle zehn Minuten.", "trigger": map[string]any{"every": "${TICK}"}, "tools": []string{"status"}, "prompt": "Blick.", "status": "paused"},
	{"name": "durchsicht", "source": "builtin", "description": "Jeden Morgen.", "trigger": map[string]any{"daily": "06:30"}, "tools": []string{"logs"}, "prompt": "Muster.", "status": "active"},
}

var skillsNeu = []map[string]any{
	{"name": "am-i-right-and-am-i-done", "kind": "grundsatz", "source": "laib", "description": "Bin ich richtig, und bin ich fertig?", "body": "# Fünf Prüfungen\n\n- woher\n- zweiter Weg", "trigger": nil},
	{"name": "giessen", "kind": "pflicht", "source": "box", "hand": "notiz", "description": "Samstags an die Pflanzen erinnern.", "trigger": map[string]any{"pflicht": "0 10 * * 6"},
		"tools": []string{"note"}, "body": "Erinnere an die Pflanzen.", "status": "active",
		"last_run": map[string]any{"at": "2026-12-05T10:00:00+01:00", "result": "eine Notiz"}, "next_run": "2026-12-12T10:00:00+01:00"},
	{"name": "aktualisierung", "kind": "pflicht", "source": "laib", "hand": "vorschlag", "description": "Einmal pro Woche.", "trigger": map[string]any{"pflicht": "0 10 * * 6"},
		"trigger_text": "jeden Samstag um 10 Uhr", "tools": []string{"updates"}, "body": "Neuer Text.", "prompt": "Alter Text.", "status": "active"},
	{"name": "../böse", "kind": "pflicht", "description": "kein Name eines Skills"},
}

// skillHaus is brettHaus with Laib listing skills (nil: a Laib whose homes hand may not call laib_skill).
func skillHaus(t *testing.T, skills []map[string]any, tune func(*Config)) (*brettfake.Brett, *laibfake.Laib, http.Handler) {
	t.Helper()
	lf := laibfake.New()
	lf.Skills = skills
	lsrv := lf.Server()
	t.Cleanup(lsrv.Close)
	bf, _, h := brettHaus(t, func(c *Config) {
		c.Laib = &laib.Client{URL: lsrv.URL, Token: "homes"}
		c.Now = func() time.Time { return time.Date(2026, 12, 6, 22, 0, 0, 0, time.UTC) }
		c.Haushalt.Loc = time.FixedZone("CET", 3600)
		if tune != nil {
			tune(c)
		}
	})
	return bf, lf, h
}

func skillListe(t *testing.T, body string) ([]map[string]any, map[string]map[string]any) {
	t.Helper()
	var out struct{ Skills []map[string]any }
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("not the list: %s", body)
	}
	m := map[string]map[string]any{}
	for _, s := range out.Skills {
		m[s["name"].(string)] = s
	}
	return out.Skills, m
}

var skillWege = []struct{ method, path, body string }{
	{"GET", "/napi/skills", ""},
	{"POST", "/napi/skills/neu", `{}`},
	{"POST", "/napi/skills/aktualisierung/bearbeiten", `{}`},
	{"POST", "/napi/skills/aktualisierung/ausprobieren", `{}`},
}

// Per viewer: the owner and another admin read the skills; another person
// gets 403 in words on every path, and neither Laib's list nor the board
// is asked for her.
func TestSkillsOnlyForAdmins(t *testing.T) {
	bf, _, h := skillHaus(t, skillsHeute, nil)
	for _, p := range skillWege {
		if code, body := raw(t, h, p.method, p.path, "dev1", p.body); code != http.StatusForbidden || reply(t, body)["fehler"] != saysNurAdmins {
			t.Errorf("anna %s %s: %d %s", p.method, p.path, code, body)
		}
	}
	if n := bf.Anfragen(); len(n) != 0 {
		t.Errorf("the board was asked for a non-admin: %v", n)
	}
	for _, admin := range []string{"devM", "devP"} {
		if code, body := raw(t, h, "GET", "/napi/skills", admin, ""); code != 200 || !strings.Contains(body, `"aktualisierung"`) {
			t.Errorf("%s: %d %s", admin, code, body)
		}
	}
}

// Today's Laib: every skill a Pflicht of Laib's under ops, its trigger in
// words, its prompt as the text; a paused one says so in its head line.
func TestSkillsListeHeute(t *testing.T) {
	_, _, h := skillHaus(t, skillsHeute, nil)
	code, body := raw(t, h, "GET", "/napi/skills", "devM", "")
	if code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	_, m := skillListe(t, body)
	a := m["aktualisierung"]
	if a["titel"] != "Aktualisierung" || a["art"] != "pflicht" || a["quelle"] != "laib" || a["hand"] != "ops" || a["ausloeser"] != "samstags 10:00" ||
		a["kopf"] != "Pflicht · samstags 10:00 · Hand: ops" || a["text"] != "Auslöser: Wochenblick auf Aktualisierungen.\nZum Schluss note mit kind watch." ||
		a["status"] != "aktiv" || a["zuletzt"] != "" || a["naechstes"] != "" || len(a["werkzeuge"].([]any)) != 5 {
		t.Errorf("aktualisierung: %v", a)
	}
	for name, want := range map[string]string{"vorfall": "wenn etwas rot wird", "morgenbericht": "zum Morgenbericht", "routineblick": "bei jedem Durchgang", "durchsicht": "täglich 06:30"} {
		if m[name]["ausloeser"] != want {
			t.Errorf("%s: %q, want %q", name, m[name]["ausloeser"], want)
		}
	}
	if r := m["routineblick"]; r["status"] != "ruht" || r["kopf"] != "Pflicht · bei jedem Durchgang · Hand: ops · ruht" {
		t.Errorf("the paused one: %v", r)
	}
	if strings.Contains(body, "granted") || strings.Contains(body, "prompt") || strings.Contains(body, "builtin") {
		t.Errorf("Laib's own keys reached the app: %s", body)
	}
}

// Laib's new fields win where it sends them: kind, source, hand, body,
// trigger_text, the last and next run; the groups in their order, each by
// title; a name that cannot be a skill's is left out.
func TestSkillsListeNeueFelder(t *testing.T) {
	bf, _, h := skillHaus(t, skillsNeu, nil)
	bf.Wissen() // the Werkstatt's knowledge is the text of its card, not Laib's to pass on (laib#1462)
	_, body := raw(t, h, "GET", "/napi/skills", "devM", "")
	list, m := skillListe(t, body)
	var order []string
	for _, s := range list {
		order = append(order, s["name"].(string))
	}
	if strings.Join(order, " ") != "aktualisierung giessen am-i-right-and-am-i-done wissen" {
		t.Errorf("order: %v", order)
	}
	if g := m["am-i-right-and-am-i-done"]; g["art"] != "grundsatz" || g["hand"] != "" || g["kopf"] != "Grundsatz · Werkstatt" ||
		g["ausloeser"] != "wenn die Beschreibung zur Aufgabe passt" || len(g["werkzeuge"].([]any)) != 0 || !strings.HasPrefix(g["text"].(string), "# Fünf") || g["titel"] != "Am i right and am i done" {
		t.Errorf("grundsatz: %v", g)
	}
	if w := m["wissen"]; !strings.HasPrefix(w["text"].(string), "## Wie der Besitzer arbeitet") || w["art"] != "wissen" || w["quelle"] != "box" || w["kopf"] != "Wissen · eigener Skill der Box" {
		t.Errorf("wissen: %v", w)
	}
	if p := m["giessen"]; p["kopf"] != "Pflicht · samstags 10:00 · Hand: notiz · eigener Skill der Box" || p["zuletzt"] != "Zuletzt gestern 10:00: eine Notiz" ||
		p["naechstes"] != "Nächstes Mal Samstag, 12.12., 10:00" {
		t.Errorf("the box's Pflicht: %v", p)
	}
	if a := m["aktualisierung"]; a["ausloeser"] != "jeden Samstag um 10 Uhr" || a["text"] != "Neuer Text." || a["hand"] != "vorschlag" {
		t.Errorf("Laib's words did not win: %v", a)
	}
	if strings.Contains(body, "böse") {
		t.Errorf("a name that is no skill's: %s", body)
	}
}

// What goes wrong is said in words: no Laib for Homes, a Laib that does
// not give Homes the verb yet, a Laib that fails or is too slow.
func TestSkillsLaibFehler(t *testing.T) {
	cases := []struct {
		name   string
		skills []map[string]any
		tune   func(*Config)
		lf     func(*laibfake.Laib)
		code   int
		satz   string
	}{
		{"no laib", skillsHeute, func(c *Config) { c.Laib = nil }, nil, 503, saysKeinLaibSkills},
		{"older laib", nil, nil, nil, 503, saysLaibOhneSkills},
		{"refused", skillsHeute, nil, func(f *laibfake.Laib) { f.SkillsAus = "homes may not call skill" }, 503, saysLaibOhneSkills},
		{"broken", skillsHeute, nil, func(f *laibfake.Laib) { f.SkillsAus = "state repo kaputt" }, 502, saysLaibWeg},
		{"unreachable", skillsHeute, func(c *Config) { c.Laib = &laib.Client{URL: "http://127.0.0.1:1", Token: "homes"} }, nil, 502, saysLaibWeg},
	}
	for _, c := range cases {
		bf, lf, h := skillHaus(t, c.skills, c.tune)
		if c.lf != nil {
			c.lf(lf)
		}
		for _, p := range skillWege {
			code, body := raw(t, h, p.method, p.path, "devM", p.body)
			if code != c.code || reply(t, body)["fehler"] != c.satz {
				t.Errorf("%s %s %s: %d %s", c.name, p.method, p.path, code, body)
			}
		}
		if n := bf.Anfragen(); len(n) != 0 {
			t.Errorf("%s: a card without the skill: %v", c.name, n)
		}
	}
	_, lf, h := skillHaus(t, skillsHeute, nil)
	lf.Warte = 300 * time.Millisecond
	old := skillWait
	skillWait = 50 * time.Millisecond
	t.Cleanup(func() { skillWait = old })
	if code, body := raw(t, h, "GET", "/napi/skills", "devM", ""); code != http.StatusGatewayTimeout || reply(t, body)["fehler"] != saysLaibLangsam {
		t.Errorf("slow: %d %s", code, body)
	}
}

// neueKarte is the card a skill route made: its id, and Hermes' task.
func neueKarte(t *testing.T, bf *brettfake.Brett, code int, body string) (string, map[string]any) {
	t.Helper()
	id, _ := reply(t, body)["id"].(string)
	if code != 200 || id == "" {
		t.Fatalf("no card: %d %s", code, body)
	}
	return id, bf.Show(id)["task"].(map[string]any)
}

// Bearbeiten: a card „Skill bearbeiten: X“, ready for the box's lane, his
// words its first line, the skill's text and the way to the one proposal
// under them for the worker; the guide skill fuehre-mich where Laib lists
// it, its way in words where not. The card says which skill it is from.
func TestSkillBearbeiten(t *testing.T) {
	for _, mitFuehrung := range []bool{false, true} {
		skills := append([]map[string]any{}, skillsHeute...)
		if mitFuehrung {
			skills = append(skills, map[string]any{"name": "fuehre-mich", "kind": "grundsatz", "source": "laib", "description": "Eine Frage nach der anderen.", "body": "…"})
		}
		bf, _, h := skillHaus(t, skills, nil)
		code, body := raw(t, h, "POST", "/napi/skills/aktualisierung/bearbeiten", "devM", `{}`)
		id, task := neueKarte(t, bf, code, body)
		text := task["body"].(string)
		if task["title"] != "Skill bearbeiten: Aktualisierung" || task["status"] != "ready" || task["assignee"] != "qwen" ||
			!strings.HasPrefix(text, "Ich möchte den Skill „Aktualisierung“ ändern.\n\n---\nSkill: aktualisierung\n") ||
			!strings.Contains(text, "Auslöser: Wochenblick auf Aktualisierungen.") || !strings.Contains(text, "genau ein Vorschlag") ||
			!strings.Contains(text, "skills/aktualisierung/SKILL.md") || !strings.Contains(text, "Inbox") {
			t.Errorf("fuehrung %v: the card: %v", mitFuehrung, task)
		}
		if mitFuehrung != strings.Contains(text, "mit dem Skill fuehre-mich") || mitFuehrung == strings.Contains(text, "noch nicht da") {
			t.Errorf("fuehrung %v: the guide skill: %s", mitFuehrung, text)
		}
		_, kbody := raw(t, h, "GET", "/napi/auftraege/"+id, "devM", "")
		k, v := verlauf(t, kbody)
		if sk, _ := k["skill"].(map[string]any); sk["name"] != "aktualisierung" || sk["titel"] != "Aktualisierung" || sk["probe"] != false {
			t.Errorf("the card's skill: %v", k["skill"])
		}
		if len(v) != 1 || v[0]["text"] != "Ich möchte den Skill „Aktualisierung“ ändern." {
			t.Errorf("the worker's part shown as his line: %v", v)
		}
	}
}

// Ausprobieren: a card „Probe: X“ with the skill loaded, which asks for no
// proposal; with a door that keeps metadata it carries {"probe": true},
// with today's door (422 on the field) it goes without and is still a trial.
func TestSkillAusprobieren(t *testing.T) {
	for _, meta := range []bool{false, true} {
		bf, _, h := skillHaus(t, skillsHeute, nil)
		bf.Metadaten = meta
		code, body := raw(t, h, "POST", "/napi/skills/aktualisierung/ausprobieren", "devM", ``)
		id, task := neueKarte(t, bf, code, body)
		text := task["body"].(string)
		if task["title"] != "Probe: Aktualisierung" || task["status"] != "ready" || !strings.Contains(text, "\n---\nSkill: aktualisierung · Probe\n") ||
			!strings.Contains(text, "lege keinen Vorschlag an") || !strings.Contains(text, "Auslöser: Wochenblick") {
			t.Errorf("meta %v: the trial: %v", meta, task)
		}
		if m, _ := task["metadata"].(map[string]any); meta != (m["probe"] == true) {
			t.Errorf("meta %v: the probe flag: %v", meta, task["metadata"])
		}
		_, kbody := raw(t, h, "GET", "/napi/auftraege", "devM", "")
		if sk, _ := karten(t, kbody)[id]["skill"].(map[string]any); sk["probe"] != true || sk["name"] != "aktualisierung" {
			t.Errorf("meta %v: the list's card: %v", meta, sk)
		}
	}
}

// „Was davon in den Skill übernehmen?“: an edit card that names the trial
// and carries what its worker found; a trial that is not on the board is
// said, and no card is made.
func TestSkillBearbeitenAusProbe(t *testing.T) {
	bf, _, h := skillHaus(t, skillsHeute, nil)
	code, body := raw(t, h, "POST", "/napi/skills/aktualisierung/ausprobieren", "devM", ``)
	probe, _ := neueKarte(t, bf, code, body)
	code, body = raw(t, h, "POST", "/napi/skills/aktualisierung/bearbeiten", "devM", `{"probe":"`+probe+`"}`)
	_, task := neueKarte(t, bf, code, body)
	text := task["body"].(string)
	if !strings.HasPrefix(text, "Ich möchte in den Skill „Aktualisierung“ übernehmen, was die Probe gezeigt hat.") || !strings.Contains(text, "Karte "+probe) ||
		!strings.Contains(text, "\n---\nSkill: aktualisierung\n") {
		t.Errorf("from the trial: %s", text)
	}
	for _, c := range []struct {
		probe string
		code  int
		satz  string
	}{{"t_weg", 404, saysAuftragWeg}, {"../x", 404, saysProbeWeg}} {
		vorher := len(bf.Anfragen())
		code, body := raw(t, h, "POST", "/napi/skills/aktualisierung/bearbeiten", "devM", `{"probe":"`+c.probe+`"}`)
		if code != c.code || reply(t, body)["fehler"] != c.satz {
			t.Errorf("probe %q: %d %s", c.probe, code, body)
		}
		for _, a := range bf.Anfragen()[vorher:] {
			if strings.HasPrefix(a, "POST") {
				t.Errorf("probe %q: a card was made: %v", c.probe, a)
			}
		}
	}
}

// What the trial's worker wrote goes onto the edit card, his own lines not;
// a long answer keeps its end.
func TestProbeErgebnis(t *testing.T) {
	body := "Spiel durch.\n\n---\nSkill: versionen · Probe\n\nAuftrag"
	s := brett.Show{Task: brett.Task{ID: "t_1", Body: &body, Status: "blocked"}, Comments: []brett.Comment{
		{ID: 1, Author: "qwen", Body: "postgres wäre NORMAL geworden (Probe).", CreatedAt: 10},
		{ID: 2, Author: "du", Body: "Warum?", CreatedAt: 11},
		{ID: 3, Author: "qwen", Body: "Der Skill sagt nichts zu Datenbanken.", CreatedAt: 12},
	}}
	if got := probeErgebnis(s); got != "postgres wäre NORMAL geworden (Probe).\n\nDer Skill sagt nichts zu Datenbanken." {
		t.Errorf("got %q", got)
	}
	lang := strings.Repeat("x", maxProbeText+50) + "ENDE"
	s.Comments = []brett.Comment{{ID: 1, Author: "qwen", Body: lang, CreatedAt: 10}}
	if got := probeErgebnis(s); !strings.HasSuffix(got, "ENDE") || len([]rune(got)) != maxProbeText+2 {
		t.Errorf("long: %d", len([]rune(got)))
	}
}

// Neuer Skill: a card that asks the owner one question at a time and ends
// with one proposal, the folder and its hand; it is from no skill.
func TestSkillNeu(t *testing.T) {
	bf, _, h := skillHaus(t, skillsHeute, nil)
	code, body := raw(t, h, "POST", "/napi/skills/neu", "devM", `{}`)
	id, task := neueKarte(t, bf, code, body)
	text := task["body"].(string)
	if task["title"] != "Neuer Skill" || task["status"] != "ready" || !strings.HasPrefix(text, "Ich möchte einen neuen Skill anlegen.\n\n---\nNeuer Skill\n") ||
		!strings.Contains(text, "policy.yml") || !strings.Contains(text, "skills/<name>/") || !strings.Contains(text, "aktualisierung, vorfall") {
		t.Errorf("the card: %v", task)
	}
	_, kbody := raw(t, h, "GET", "/napi/auftraege/"+id, "devM", "")
	k, v := verlauf(t, kbody)
	if _, has := k["skill"]; has || len(v) != 1 || v[0]["text"] != "Ich möchte einen neuen Skill anlegen." {
		t.Errorf("the new card: %v %v", k, v)
	}
}

// A skill Laib does not list, or a name that cannot be one, is „gibt es
// nicht“; the board's refusal is the board's sentence.
func TestSkillWegUndBrettFehler(t *testing.T) {
	bf, _, h := skillHaus(t, skillsHeute, nil)
	for _, p := range []string{"/napi/skills/gibtsnicht/bearbeiten", "/napi/skills/Gross/ausprobieren"} {
		if code, body := raw(t, h, "POST", p, "devM", `{}`); code != 404 || reply(t, body)["fehler"] != saysSkillWeg {
			t.Errorf("%s: %d %s", p, code, body)
		}
	}
	// read for the knowledge (its card), nothing filed
	if n := bf.Anfragen(); slices.ContainsFunc(n, func(s string) bool { return !strings.HasPrefix(s, "GET ") }) {
		t.Errorf("the board was written to: %v", n)
	}
	bf.OhneHaus = true
	for _, p := range skillWege[1:] {
		if code, body := raw(t, h, p.method, p.path, "devM", p.body); code != 503 || reply(t, body)["fehler"] != saysKeinBrett {
			t.Errorf("no board %s: %d %s", p.path, code, body)
		}
	}
	bf.OhneHaus = false
	bf.Langsam = 300 * time.Millisecond
	old := auftragWait
	auftragWait = 50 * time.Millisecond
	t.Cleanup(func() { auftragWait = old })
	if code, body := raw(t, h, "POST", "/napi/skills/aktualisierung/ausprobieren", "devM", ``); code != http.StatusGatewayTimeout || reply(t, body)["fehler"] != saysBrettLangsam {
		t.Errorf("slow board: %d %s", code, body)
	}
}

// A Pflicht's time (laib ADR 0039 §2) in words; any other line as it is.
func TestCronWorte(t *testing.T) {
	for in, want := range map[string]string{
		"0 10 * * 6": "samstags 10:00", "30 5 * * *": "täglich 05:30", "0 8 * * 1": "montags 08:00", "0 5 * * 0": "sonntags 05:00",
		"0 5 * * 7": "sonntags 05:00", "15 7 * * 1-5": "werktags 07:15", "*/15 * * * *": "alle 15 Minuten", "takt": "bei jedem Durchgang",
		"ereignis: rot": "wenn etwas rot wird", "ereignis: durchgang-rot": "wenn „durchgang-rot“ geschieht",
		"0 10 1 * *": "nach dem Zeitplan „0 10 1 * *“", "0 10 * * 1,3": "nach dem Zeitplan „0 10 * * 1,3“", "x y * * *": "nach dem Zeitplan „x y * * *“",
	} {
		if got := cronWorte(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestWann(t *testing.T) {
	loc := time.FixedZone("CET", 3600)
	now := time.Date(2026, 12, 6, 22, 0, 0, 0, loc)
	for _, c := range []struct {
		at   time.Time
		want string
	}{
		{time.Date(2026, 12, 6, 5, 30, 0, 0, loc), "heute 05:30"},
		{time.Date(2026, 12, 5, 23, 59, 0, 0, loc), "gestern 23:59"},
		{time.Date(2026, 12, 7, 0, 1, 0, 0, loc), "morgen 00:01"},
		{time.Date(2026, 12, 12, 10, 0, 0, 0, loc), "Samstag, 12.12., 10:00"},
		{time.Date(2026, 12, 6, 23, 30, 0, 0, time.UTC), "morgen 00:30"},
	} {
		if got := wann(c.at, now, loc); got != c.want {
			t.Errorf("%v: %q, want %q", c.at, got, c.want)
		}
	}
}
