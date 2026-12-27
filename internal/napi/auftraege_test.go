package napi

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/texte"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
	"github.com/mdopp/homes/internal/modul"
)

// saysNurAdmins is what anyone but an admin reads, and what to do.
var saysNurAdmins = texte.T("auftraege.nur-admins")

// laib ADR 0038 §4, the app's Aufträge, against the board's door (brettfake:
// Hermes' own answers, the door's nine routes): dev1 anna (another person),
// devM michael (the owner, an admin), devP petra (an admin who is not the owner).
// Laib has an open Box-Aufgabe and an open proposal, which are not cards.
func brettHaus(t *testing.T, tune func(*Config)) (*brettfake.Brett, *hafake.HA, http.Handler) {
	t.Helper()
	bf := brettfake.New()
	bsrv := bf.Server()
	t.Cleanup(bsrv.Close)
	lf := laibfake.New()
	lsrv := lf.Server()
	t.Cleanup(lsrv.Close)
	lf.Aufgaben([]map[string]any{
		{"id": 4, "titel": "Strato-Eintrag für apps anlegen", "seit": "2026-12-05", "fuer": "admins"},
		{"id": 5, "titel": "Später", "seit": "2026-12-01", "erinnern": "2099-01-01", "fuer": "admins"},
		{"id": 6, "titel": "Schon erledigt", "seit": "2026-12-01", "erledigt": map[string]any{"am": "2026-12-02", "von": "michael"}},
	}, nil)
	lf.Offen = []map[string]any{{"id": 7, "actor": "claude", "reason": "Seite weltraum veröffentlichen", "tier": "apply", "status": "open", "created": "2026-12-06T08:00:00Z", "class": "values"}}
	q := &einrichten.Quellen{Admins: einrichten.OpenAdmins(t.TempDir())}
	q.SahAdmin("michael", true)
	q.SahAdmin("petra", true)
	q.SahAdmin("anna", false)
	fake, h := houseWith(t, func(c *Config) {
		c.Brett = &brett.Client{URL: bsrv.URL, Key: brettfake.Key}
		c.Laib = &laib.Client{URL: lsrv.URL, Token: "homes"}
		c.Einrichtung = q
		c.STT = ha.STT{Provider: "stt.faster_whisper"}
		c.Whoami = func(b string) (string, bool) {
			p, ok := map[string]string{"dev1": "anna", "devM": "michael", "devP": "petra"}[b]
			return p, ok
		}
		c.Validate = StaticValidator([]string{"dev1", "devM", "devP"})
		if tune != nil {
			tune(c)
		}
	})
	return bf, fake, h
}

var auftragWege = []struct{ method, path, body string }{
	{"GET", "/napi/auftraege", ""},
	{"POST", "/napi/auftraege", `{"titel":"Neu","text":"x"}`},
	{"GET", "/napi/auftraege/" + brettfake.Frage, ""},
	{"POST", "/napi/auftraege/" + brettfake.Frage + "/nachricht", `{"text":"Blau bitte"}`},
	{"POST", "/napi/auftraege/" + brettfake.Frage + "/anhang", ""},
	{"GET", "/napi/auftraege/" + brettfake.Frage + "/anhang/1", ""},
	{"POST", "/napi/auftraege/" + brettfake.Besprechung + "/los", ""},
	{"POST", "/napi/auftraege/" + brettfake.Frage + "/anhalten", ""},
	{"POST", "/napi/auftraege/" + brettfake.Besprechung + "/brief", `{"was":"Ein Spiel"}`},
	{"POST", "/napi/auftraege/diktat", ""},
	{"GET", "/napi/auftraege/modelle", ""},
	{"POST", "/napi/auftraege/" + brettfake.Frage + "/modell", `{"modell":"claude"}`},
	{"DELETE", "/napi/auftraege/" + brettfake.Frage, ""},
}

// Per viewer: another person gets 403 in words on every path and the
// board is never asked; a stranger's device 401.
func TestAuftraegeOnlyForAdmins(t *testing.T) {
	bf, _, h := brettHaus(t, nil)
	for _, p := range auftragWege {
		if code, body := raw(t, h, p.method, p.path, "dev1", p.body); code != http.StatusForbidden || reply(t, body)["fehler"] != saysNurAdmins {
			t.Errorf("anna %s %s: %d %s", p.method, p.path, code, body)
		}
		if code, _ := raw(t, h, p.method, p.path, "", p.body); code != http.StatusUnauthorized {
			t.Errorf("no device %s %s: %d", p.method, p.path, code)
		}
	}
	if n := bf.Anfragen(); len(n) != 0 {
		t.Errorf("the board was asked for a non-admin: %v", n)
	}
}

func karten(t *testing.T, body string) map[string]map[string]any {
	t.Helper()
	var out struct{ Karten []map[string]any }
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("not the list: %s", body)
	}
	m := map[string]map[string]any{}
	for _, k := range out.Karten {
		m[k["id"].(string)] = k
	}
	return m
}

// The owner and another admin see the board in the app's words: Hermes'
// blocked card with choices is a question, the Claude card that said
// „gescheitert“ is blocked, the done one finished; each with its gauge
// and its worker; newest first. Laib's open Box-Aufgabe and proposal are
// not in it (owner 2026-12-06: „Es bleibt getrennt.“): the Box page shows
// them, Laib's inbox decides them. A model test's card, archived
// after scoring, is listed as archiviert (the app's „Erledigt (n)“, owner
// bug 2026-12-06), read from the board alone.
func TestAuftraegeListe(t *testing.T) {
	for _, admin := range []string{"devM", "devP"} {
		bf, _, h := brettHaus(t, nil)
		code, body := raw(t, h, "GET", "/napi/auftraege", admin, "")
		if code != 200 {
			t.Fatalf("%s: %d %s", admin, code, body)
		}
		k := karten(t, body)
		frage, kaputt, fertig := k[brettfake.Frage], k[brettfake.Gescheitert], k[brettfake.Fertig]
		if frage["stand"] != "rueckfrage" || frage["arbeiter"] != "qwen" || frage["art"] != "auftrag" || frage["titel"] != "Bau ein Weltraumspiel" {
			t.Errorf("%s the question: %v", admin, frage)
		}
		if g := frage["kontext"].(map[string]any); g["benutzt"] != 12000.0 || g["fenster"] != 32000.0 || g["verdichtet_um"] != nil {
			t.Errorf("%s the gauge: %v", admin, g)
		}
		if kaputt["stand"] != "blockiert" || kaputt["arbeiter"] != "claude" || kaputt["kontext"].(map[string]any)["verdichtet_um"] != "2026-12-04T10:00:00Z" {
			t.Errorf("%s the failed card: %v", admin, kaputt)
		}
		if fertig["stand"] != "fertig" || strings.Contains(body, `"verlauf"`) {
			t.Errorf("%s the finished card or a thread in the list: %v", admin, fertig)
		}
		for id, c := range k {
			if c["art"] != "auftrag" {
				t.Errorf("%s a row that is not the board's, %s: %v", admin, id, c)
			}
		}
		if strings.Contains(body, `"link"`) || strings.Contains(body, "Strato-Eintrag") || strings.Contains(body, "Seite weltraum") {
			t.Errorf("%s Laib's Box-Aufgabe or proposal in the list: %s", admin, body)
		}
		if b := k[brettfake.Besprechung]; b["stand"] != "besprechung" || b["brief"].(map[string]any)["fertig_wenn"] != "es unter apps.example.org/space läuft." || b["antwortet"] != false {
			t.Errorf("%s the card in Besprechung: %v", admin, b)
		}
		if a := k[brettfake.Archiviert]; a["stand"] != "archiviert" || a["titel"] != "Modelltest: frisch" || a["arbeiter"] != "qwen" || a["art"] != "auftrag" {
			t.Errorf("%s the model test's archived card: %v", admin, a)
		}
		if i, j := strings.Index(body, `"`+brettfake.Archiviert+`"`), strings.Index(body, `"`+brettfake.Fertig+`"`); i < 0 || j < i {
			t.Errorf("%s the done cards not newest first: %s", admin, body)
		}
		if slices.Contains(bf.Anfragen(), "GET /api/plugins/kanban/tasks/"+brettfake.Archiviert) {
			t.Errorf("%s an archived card was read whole for the list: %v", admin, bf.Anfragen())
		}
		if len(k) != 5 {
			t.Errorf("%s: %d entries: %s", admin, len(k), body)
		}
	}
}

// Without Laib, or when it does not answer, the list is the same: Laib
// is not asked for it.
func TestAuftraegeListeOhneLaib(t *testing.T) {
	for _, l := range []*laib.Client{nil, {URL: "http://127.0.0.1:1", Token: "homes"}} {
		_, _, h := brettHaus(t, func(c *Config) { c.Laib = l })
		code, body := raw(t, h, "GET", "/napi/auftraege", "devM", "")
		if k := karten(t, body); code != 200 || len(k) != 5 || k[brettfake.Frage] == nil {
			t.Errorf("laib %v: %d %s", l, code, body)
		}
	}
}

func verlauf(t *testing.T, body string) (map[string]any, []map[string]any) {
	t.Helper()
	var k map[string]any
	if err := json.Unmarshal([]byte(body), &k); err != nil {
		t.Fatalf("not a card: %s", body)
	}
	var v []map[string]any
	for _, e := range k["verlauf"].([]any) {
		v = append(v, e.(map[string]any))
	}
	return k, v
}

// A card's thread from Hermes' own answer, as it came: the wish, the
// worker's question with its choices, the sketch the admin sent after it.
func TestAuftraegeZeige(t *testing.T) {
	_, _, h := brettHaus(t, nil)
	code, body := raw(t, h, "GET", "/napi/auftraege/"+brettfake.Frage, "devP", "")
	k, v := verlauf(t, body)
	if code != 200 || k["stand"] != "rueckfrage" || len(v) != 3 {
		t.Fatalf("the question: %d %s", code, body)
	}
	if v[0]["von"] != "du" || v[0]["text"] != "mit Sternen und Asteroiden" || v[0]["zeit"] != brett.Zeit(int64(brettfake.Probe("task-frage")["task"].(map[string]any)["created_at"].(float64))) {
		t.Errorf("the wish: %v", v[0])
	}
	if v[1]["von"] != "arbeiter" || v[1]["name"] != "Qwen 4" || v[1]["text"] != "Welche Farbe sollen die Sterne haben?" || len(v[1]["wahl"].([]any)) != 2 {
		t.Errorf("the question's line: %v", v[1])
	}
	an := v[2]["anhaenge"].([]any)[0].(map[string]any)
	if v[2]["von"] != "du" || v[2]["wahl"] != nil || an["name"] != "skizze.png" || an["typ"] != "image/png" || an["id"] != "1" || an["groesse"] != 12.0 {
		t.Errorf("the sketch sent after it: %v", v[2])
	}
	_, body = raw(t, h, "GET", "/napi/auftraege/"+brettfake.Gescheitert, "devM", "")
	k, v = verlauf(t, body)
	if k["stand"] != "blockiert" || len(v) != 3 || v[1]["von"] != "du" || v[2]["name"] != "Claude" || v[2]["id"] != "k2" || v[2]["wahl"] != nil {
		t.Errorf("the failed card: %s", body)
	}
	_, body = raw(t, h, "GET", "/napi/auftraege/"+brettfake.Fertig, "devM", "")
	k, v = verlauf(t, body)
	if k["stand"] != "fertig" || v[len(v)-1]["text"] != "Die Liste liegt im Drucker." || k["kontext"].(map[string]any)["benutzt"] != 3000.0 {
		t.Errorf("the finished card: %s", body)
	}
}

// A running card says what its worker does now (laib Ablauf L-111): the
// list and the card carry `jetzt` from the open run's `stand`, each look
// the newest step; nothing before the first step, nothing once the run
// ended done or failed.
func TestAuftraegeJetzt(t *testing.T) {
	bf, _, h := brettHaus(t, nil)
	jetzt := func(where string) any {
		if where == "liste" {
			_, body := raw(t, h, "GET", "/napi/auftraege", "devM", "")
			return karten(t, body)[brettfake.Frage]["jetzt"]
		}
		_, body := raw(t, h, "GET", "/napi/auftraege/"+brettfake.Frage, "devM", "")
		k, _ := verlauf(t, body)
		return k["jetzt"]
	}
	for _, where := range []string{"liste", "karte"} {
		if j := jetzt(where); j != nil { // idle: a question, no run open
			t.Errorf("%s, a card that does not run: %v", where, j)
		}
	}
	bf.Arbeitet(brettfake.Frage, 1796418500, nil)
	if j := jetzt("karte"); j != nil {
		t.Errorf("before the first step: %v", j)
	}
	bf.Arbeitet(brettfake.Frage, 1796418500, map[string]any{"text": "liest die Logs von werkstatt", "seit": "2026-12-04T21:14:00Z", "schritte": 6})
	for _, where := range []string{"liste", "karte"} {
		j, _ := jetzt(where).(map[string]any)
		if j["text"] != "liest die Logs von werkstatt" || j["schritte"] != 6.0 || j["seit"] != "2026-12-04T21:14:00Z" || j["lauf_seit"] != "2026-12-04T21:08:20Z" {
			t.Errorf("%s, running: %v", where, j)
		}
	}
	bf.Arbeitet(brettfake.Frage, 1796418500, map[string]any{"text": "lässt die Tests laufen", "seit": "2026-12-04T21:40:00Z", "schritte": 58})
	if j, _ := jetzt("karte").(map[string]any); j["text"] != "lässt die Tests laufen" || j["schritte"] != 58.0 {
		t.Errorf("running long, the newest step: %v", j)
	}
	for _, wie := range []string{"fertig", "gescheitert"} {
		bf.Arbeitet(brettfake.Frage, 1796418500, map[string]any{"text": "schreibt den Vorschlag", "schritte": 3})
		bf.Ende(brettfake.Frage, wie, 1796419000)
		for _, where := range []string{"liste", "karte"} {
			if j := jetzt(where); j != nil {
				t.Errorf("%s, %s: %v", where, wie, j)
			}
		}
	}
}

// A new card, a line and a choice reach the board as the admin gave them;
// an answered question goes back to its worker, a card that did not ask
// keeps its place; the other lane says what it means.
func TestAuftraegeSchreiben(t *testing.T) {
	bf, _, h := brettHaus(t, nil)
	code, body := raw(t, h, "POST", "/napi/auftraege", "devM", `{"titel":"  Druckerseite \n bitte ","text":"Eine Seite für den Drucker"}`)
	id, _ := reply(t, body)["id"].(string)
	if code != 200 || bf.Show(id) == nil {
		t.Fatalf("neu: %d %s", code, body)
	}
	// in Besprechung (laib ADR 0038, amendment 2026-12-05): his words the brief's „Was“ and his first line
	if tk := bf.Show(id)["task"].(map[string]any); tk["title"] != "Druckerseite bitte" || tk["assignee"] != "qwen" || tk["body"] != "Was: Eine Seite für den Drucker" || tk["status"] != "triage" {
		t.Errorf("the new card: %v", tk)
	}
	if c := bf.Show(id)["comments"].([]any); len(c) < 1 || c[0].(map[string]any)["author"] != "du" || c[0].(map[string]any)["body"] != "Eine Seite für den Drucker" {
		t.Errorf("his wish is not his first line: %v", c)
	}
	code, body = raw(t, h, "POST", "/napi/auftraege", "devP", `{"titel":"Drucker","text":"Druck die Seite","sofort":true}`)
	sofort, _ := reply(t, body)["id"].(string)
	if tk := bf.Show(sofort)["task"].(map[string]any); code != 200 || tk["status"] != "ready" || tk["body"] != "Druck die Seite" {
		t.Errorf("sofort: %d %s %v", code, body, tk)
	}
	code, body = raw(t, h, "POST", "/napi/auftraege/"+brettfake.Frage+"/nachricht", "devM", `{"wahl":"Blau"}`)
	if r := reply(t, body); code != 200 || r["geweckt"] != true {
		t.Fatalf("wahl: %d %s", code, body)
	}
	s := bf.Show(brettfake.Frage)
	if c := s["comments"].([]any); len(c) != 1 || c[0].(map[string]any)["body"] != "Blau" || c[0].(map[string]any)["author"] != "du" || s["task"].(map[string]any)["status"] != "ready" {
		t.Errorf("the answer on the card: %v", s)
	}
	code, body = raw(t, h, "POST", "/napi/auftraege/"+brettfake.Fertig+"/nachricht", "devP", `{"text":"Danke!"}`)
	if r := reply(t, body); code != 200 || r["geweckt"] != false {
		t.Errorf("a line on a finished card: %d %s", code, body)
	}
	if st := bf.Show(brettfake.Fertig)["task"].(map[string]any)["status"]; st != "done" {
		t.Errorf("a line moved a finished card: %v", st)
	}
	if code, _ := raw(t, h, "POST", "/napi/auftraege/"+brettfake.Frage+"/arbeiter", "devM", `{"auf":"claude"}`); code != http.StatusNotFound {
		t.Errorf("the unused /arbeiter is still there: %d", code)
	}
}

// Nothing empty, too long or of an unknown worker goes to the board; an id
// that cannot be the board's is „gibt es nicht“ without asking.
func TestAuftraegeRefuseInWords(t *testing.T) {
	bf, _, h := brettHaus(t, nil)
	for _, p := range []struct {
		method, path, body string
		code               int
	}{
		{"POST", "/napi/auftraege", `{"titel":" ","text":"x"}`, 400},
		{"POST", "/napi/auftraege", `kein json`, 400},
		{"POST", "/napi/auftraege", `{"titel":"` + strings.Repeat("x", 201) + `"}`, 400},
		{"POST", "/napi/auftraege/" + brettfake.Frage + "/nachricht", `{"text":"  "}`, 400},
		{"POST", "/napi/auftraege/" + brettfake.Frage + "/nachricht", `{"text":"` + strings.Repeat("x", 20001) + `"}`, 400},
		{"POST", "/napi/auftraege/" + brettfake.Besprechung + "/brief", `{"was":" ","grenzen":"keine"}`, 400},
		{"POST", "/napi/auftraege/" + brettfake.Besprechung + "/brief", `{"was":"` + strings.Repeat("x", 20001) + `"}`, 400},
		{"GET", "/napi/auftraege/t.1", "", 404},
		{"POST", "/napi/auftraege/" + url.PathEscape("../boards") + "/nachricht", `{"text":"x"}`, 404},
	} {
		if code, body := raw(t, h, p.method, p.path, "devM", p.body); code != p.code || reply(t, body)["fehler"] == "" {
			t.Errorf("%s %s %.40s: %d %s", p.method, p.path, p.body, code, body)
		}
	}
	if n := bf.Anfragen(); len(n) != 0 {
		t.Errorf("a refused call reached the board: %v", n)
	}
}

// Every way the board can fail is a German sentence with the next step,
// never Hermes' own words: unreachable, too slow, an error of Hermes, the
// key refused, the board not made yet, a card that is gone.
func TestAuftraegeBrettFehler(t *testing.T) {
	cases := []struct {
		name  string
		cfg   func(*Config)
		board func(*brettfake.Brett)
		path  string
		code  int
		satz  string
	}{
		{"unreachable", func(c *Config) { c.Brett.URL = "http://127.0.0.1:1" }, nil, "/napi/auftraege", 502, saysBrettWeg},
		{"hermes 500", nil, func(b *brettfake.Brett) { b.Status = 500 }, "/napi/auftraege", 502, saysBrettWeg},
		{"hermes 500 card", nil, func(b *brettfake.Brett) { b.Status = 500 }, "/napi/auftraege/" + brettfake.Frage, 502, saysBrettWeg},
		{"hermes 400", nil, func(b *brettfake.Brett) { b.Status = 400 }, "/napi/auftraege/" + brettfake.Frage, 409, saysBrettNein},
		{"key refused", func(c *Config) { c.Brett.Key = "alt" }, nil, "/napi/auftraege", 502, saysBrettZu},
		{"no board yet", nil, func(b *brettfake.Brett) { b.OhneHaus = true }, "/napi/auftraege", 503, saysKeinBrett},
		{"card gone", nil, nil, "/napi/auftraege/t_weg", 404, saysAuftragWeg},
		{"file gone", nil, nil, "/napi/auftraege/" + brettfake.Frage + "/anhang/99", 404, saysAnhangWeg},
	}
	for _, c := range cases {
		bf, _, h := brettHaus(t, c.cfg)
		if c.board != nil {
			c.board(bf)
		}
		code, body := raw(t, h, "GET", c.path, "devM", "")
		if code != c.code || reply(t, body)["fehler"] != c.satz {
			t.Errorf("%s: %d %s", c.name, code, body)
		}
		if strings.Contains(body, "Hermes") || strings.Contains(body, "not found") || strings.Contains(body, "detail") {
			t.Errorf("%s: raw words reached the app: %s", c.name, body)
		}
	}
	bf, _, h := brettHaus(t, nil)
	bf.Langsam = 300 * time.Millisecond
	old := auftragWait
	auftragWait = 50 * time.Millisecond
	t.Cleanup(func() { auftragWait = old })
	for _, p := range auftragWege[:4] {
		if code, body := raw(t, h, p.method, p.path, "devM", p.body); code != http.StatusGatewayTimeout || reply(t, body)["fehler"] != saysBrettLangsam {
			t.Errorf("slow %s %s: %d %s", p.method, p.path, code, body)
		}
	}
}

// Homes asks the door only what the door has: whatever the app sends,
// every request is one of its nine routes, on the board haus.
func TestAuftraegeNurDieWegeDerTuer(t *testing.T) {
	bf, _, h := brettHaus(t, nil)
	for _, id := range []string{brettfake.Frage, brettfake.Gescheitert, "t_weg", url.PathEscape("t_1/../../dispatch"), url.PathEscape("t_1?board=anders"), "t_1%3Fboard%3Danders"} {
		for _, p := range auftragWege {
			raw(t, h, p.method, strings.ReplaceAll(p.path, brettfake.Frage, id), "devM", p.body)
		}
		for _, aid := range []string{"1", "99", "1%3Fboard%3Danders", url.PathEscape("../tasks")} {
			raw(t, h, "GET", "/napi/auftraege/"+id+"/anhang/"+aid, "devM", "")
		}
	}
	anhangHoch(t, h, "/napi/auftraege/"+brettfake.Frage+"/anhang", "a.txt", "text/plain", []byte("x"))
	erlaubt := regexp.MustCompile(`^(GET /api/plugins/kanban/board|GET /api/plugins/kanban/tasks/[A-Za-z0-9_-]+(/attachments)?|POST /api/plugins/kanban/tasks(/[A-Za-z0-9_-]+/(comments|attachments))?|PATCH /api/plugins/kanban/tasks/[A-Za-z0-9_-]+|GET /api/plugins/kanban/attachments/[0-9]+)$`)
	asked := bf.Anfragen()
	if len(asked) < 20 {
		t.Fatalf("the board was hardly asked: %v", asked)
	}
	for _, a := range asked {
		if !erlaubt.MatchString(a) {
			t.Errorf("not a route of the door: %s", a)
		}
	}
	if f := bf.Fremd(); len(f) != 0 {
		t.Errorf("the door refused routes Homes asked: %v", f)
	}
}

// An attachment goes onto the card as the file was, and comes back as the
// board holds it, its type kept (an SVG stays an SVG); a file of another
// card is not this card's.
func TestAuftraegeAttachments(t *testing.T) {
	bf, _, h := brettHaus(t, nil)
	svg := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="4" height="4"/></svg>`
	code, body := anhangHoch(t, h, "/napi/auftraege/"+brettfake.Gescheitert+"/anhang", "skizze.svg", "image/svg+xml", []byte(svg))
	r := reply(t, body)
	if code != 200 || r["name"] != "skizze.svg" || r["typ"] != "image/svg+xml" || r["groesse"] != float64(len(svg)) {
		t.Fatalf("haenge-an: %d %s", code, body)
	}
	aid := r["id"].(string)
	got := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Authorization", "Bearer devM")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	rec := got("/napi/auftraege/" + brettfake.Gescheitert + "/anhang/" + aid)
	if rec.Code != 200 || rec.Body.String() != svg || rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("anhang: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
	if rec := got("/napi/auftraege/" + brettfake.Frage + "/anhang/" + aid); rec.Code != http.StatusNotFound || reply(t, rec.Body.String())["fehler"] != saysAnhangWeg {
		t.Errorf("another card's file: %d %s", rec.Code, rec.Body)
	}
	if rec := got("/napi/auftraege/" + brettfake.Frage + "/anhang/1"); rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" {
		t.Errorf("the pinned sketch: %d %v", rec.Code, rec.Header())
	}
	if code, body := anhangHoch(t, h, "/napi/auftraege/"+brettfake.Frage+"/anhang", "", "", nil); code != http.StatusBadRequest || reply(t, body)["fehler"] != saysAnhangFehlt {
		t.Errorf("no file: %d %s", code, body)
	}
	if code, body := anhangHoch(t, h, "/napi/auftraege/"+brettfake.Frage+"/anhang", "gross.bin", "application/octet-stream", make([]byte, maxAnhang+1)); code != http.StatusRequestEntityTooLarge || reply(t, body)["fehler"] != saysAnhangZuGross {
		t.Errorf("too big: %d %s", code, body)
	}
	if n := len(bf.Show(brettfake.Frage)["attachments"].([]any)); n != 1 {
		t.Errorf("a refused file reached the card: %d", n)
	}
}

func anhangHoch(t *testing.T, h http.Handler, path, name, typ string, data []byte) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if name != "" {
		hdr := map[string][]string{"Content-Disposition": {`form-data; name="datei"; filename="` + name + `"`}, "Content-Type": {typ}}
		part, _ := mw.CreatePart(hdr)
		part.Write(data)
	}
	mw.Close()
	req := httptest.NewRequest("POST", path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer devM")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

// wavOf is a recording as the app makes it: 16 kHz, 16 bit, mono.
func wavOf(samples int) []byte {
	b := make([]byte, 44+samples*2)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+samples*2))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], 16000)
	binary.LittleEndian.PutUint32(b[28:], 32000)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(samples*2))
	return b
}

// The dictation: Whisper on the box through HA, the words back; nothing
// heard, an unreadable recording, no speech-to-text: each a sentence.
func TestAuftraegeDiktat(t *testing.T) {
	bf, fake, h := brettHaus(t, nil)
	fake.SetSTT("stt.faster_whisper", "Mach den Hintergrund blau")
	code, body := raw(t, h, "POST", "/napi/auftraege/diktat", "devP", string(wavOf(1600)))
	if code != 200 || reply(t, body)["text"] != "Mach den Hintergrund blau" {
		t.Fatalf("diktat: %d %s", code, body)
	}
	if heard := fake.Heard(); len(heard) != 1 || !strings.Contains(heard[0].Content, "sample_rate=16000") || !strings.Contains(heard[0].Content, "language=de") {
		t.Errorf("what HA heard: %+v", heard)
	}
	if code, body = raw(t, h, "POST", "/napi/auftraege/diktat", "devM", "kein wav"); code != http.StatusBadRequest || reply(t, body)["fehler"] != saysDiktatUnlesbar {
		t.Errorf("not a WAV: %d %s", code, body)
	}
	fake.SetSTT("stt.faster_whisper", "")
	if code, body = raw(t, h, "POST", "/napi/auftraege/diktat", "devM", string(wavOf(1600))); code != http.StatusUnprocessableEntity || reply(t, body)["fehler"] != saysDiktatLeer {
		t.Errorf("nothing heard: %d %s", code, body)
	}
	if n := bf.Anfragen(); len(n) != 0 {
		t.Errorf("the dictation went to the board: %v", n)
	}
	_, _, h = brettHaus(t, func(c *Config) { c.STT = ha.STT{} })
	if code, body = raw(t, h, "POST", "/napi/auftraege/diktat", "devM", string(wavOf(1600))); code != http.StatusServiceUnavailable || reply(t, body)["fehler"] != saysKeinDiktat {
		t.Errorf("no speech-to-text: %d %s", code, body)
	}
}

// /napi/kann offers the Aufträge to an admin's device only; switched off,
// to nobody, and the paths are the surface's 404.
func TestAuftraegeInKannPerViewer(t *testing.T) {
	for _, aus := range []bool{false, true} {
		_, _, h := brettHaus(t, func(c *Config) { c.Module = kannListe(t); c.OhneAuftraege = aus })
		for dev, want := range map[string]bool{"devM": !aus, "devP": !aus, "dev1": false} {
			_, body := raw(t, h, "GET", "/napi/kann", dev, "")
			var k modul.Kann
			json.Unmarshal([]byte(body), &k)
			if got := slices.Contains(k.App.Mehr, "auftraege") && slices.ContainsFunc(k.Bereiche, func(b modul.BereichJSON) bool { return b.ID == "auftraege" }); got != want {
				t.Errorf("aus %v, %s: auftraege offered %v: %s", aus, dev, got, body)
			}
		}
		if code, _ := raw(t, h, "GET", "/napi/auftraege", "devM", ""); aus && code != http.StatusNotFound {
			t.Errorf("off: %d", code)
		}
	}
}

func kannListe(t *testing.T) *modul.Liste {
	t.Helper()
	l, err := modul.Bauen([]modul.Modul{{Name: "auftraege", Titel: "Aufträge", Admins: true}})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// A waiting card says what it waits behind (the field report 2026-12-07:
// „Qwen 4 arbeitet …“ under a card that only waited behind a model test):
// `vor` counts its lane's running card and the cards waiting longer, in
// the list and on the card; a card that does not wait carries none.
func TestAuftraegeVor(t *testing.T) {
	bf, _, h := brettHaus(t, nil)
	neu := func(titel string) string {
		_, body := raw(t, h, "POST", "/napi/auftraege", "devM", `{"titel":"`+titel+`","text":"x","sofort":true}`)
		var out map[string]string
		json.Unmarshal([]byte(body), &out)
		return out["id"]
	}
	vor := func(id string) (liste, karte any) {
		_, body := raw(t, h, "GET", "/napi/auftraege", "devM", "")
		liste = karten(t, body)[id]["vor"]
		_, body = raw(t, h, "GET", "/napi/auftraege/"+id, "devM", "")
		k, _ := verlauf(t, body)
		return liste, k["vor"]
	}
	erste := neu("Erste")
	if l, k := vor(erste); l != nil || k != nil { // nothing ahead: no field at all
		t.Errorf("alone in its lane: %v %v", l, k)
	}
	bf.Arbeitet(brettfake.Frage, 1796418500, nil) // the lane's worker is busy with another card
	zweite := neu("Zweite")
	if l, k := vor(erste); l != 1.0 || k != 1.0 {
		t.Errorf("the first, behind the running card: %v %v", l, k)
	}
	if l, k := vor(zweite); l != 2.0 || k != 2.0 {
		t.Errorf("the second, behind the running card and the first: %v %v", l, k)
	}
	if l, k := vor(brettfake.Frage); l != nil || k != nil {
		t.Errorf("the running card waits for nothing: %v %v", l, k)
	}
}
