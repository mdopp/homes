package napi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
)

// inboxEintraege are Laib's entries as `laib inbox <n>` answers them: #12 a
// service's value, #13 a choice card, #14 a person's Signal number.
func inboxEintraege() []map[string]any {
	return []map[string]any{
		{"id": 12, "actor": "claude", "reason": "Jellyfin braucht mehr Speicher", "status": "open", "tier": "apply", "files": []string{"services/jellyfin/values.yml"},
			"changes": []map[string]any{{"op": "~", "service": "jellyfin", "key": "MEMORY", "old": "2g", "new": "4g"}},
			"card": map[string]any{"summary": "Jellyfin bekommt 4 GB statt 2 GB Speicher", "changes": []map[string]any{{"op": "→", "text": "Speicher für Jellyfin: 2 GB → 4 GB"}},
				"impact": []string{"Filme starten schneller; der Box bleibt weniger Speicher für anderes."}, "reversible": "Ja, mit Zurücknehmen.",
				"why": "claude: „Jellyfin braucht mehr Speicher“", "risk": "gering", "riskWhy": "Ein Wert eines Dienstes."}},
		{"id": 13, "actor": "ops", "reason": "Updates", "status": "open", "files": []string{"box.yml"}, "empfehlung": "Jetzt",
			"wahl": []map[string]any{{"label": "Jetzt", "folge": "Die Box startet heute Nacht neu.", "vorschlag": 15}, {"label": "Später", "folge": "Alles bleibt eine Woche wie es ist.", "vorschlag": 16}},
			"card": map[string]any{"summary": "Wann die Box ihre Updates holt", "risk": "mittel"}},
		{"id": 14, "actor": "homes", "reason": "Signal-Nummer für anna", "status": "open", "files": []string{"box.yml"},
			"changes": []map[string]any{{"op": "+", "path": "people.anna.signal", "new": "+49 170 1234567"}},
			"card": map[string]any{"summary": "anna bekommt eine Signal-Nummer", "changes": []map[string]any{{"op": "+", "text": "Signal: +49 170 1234567"}},
				"impact": []string{"Der Bote schreibt anna an +49 170 1234567, Mail an anna@example.org"}, "why": "homes: „Signal-Nummer für anna“"}},
	}
}

// inboxHaus is the Aufträge with Laib's Inbox read by the homes hand.
func inboxHaus(t *testing.T, tune func(*Config)) (*brettfake.Brett, http.Handler) {
	t.Helper()
	lf := laibfake.New()
	lsrv := lf.Server()
	t.Cleanup(lsrv.Close)
	lf.Offen = inboxEintraege()
	bf, _, h := brettHaus(t, func(c *Config) {
		c.Laib = &laib.Client{URL: lsrv.URL, Token: "homes"}
		c.LaibURL = "https://laib.example.org/"
		if tune != nil {
			tune(c)
		}
	})
	return bf, h
}

func besprochen(t *testing.T, h http.Handler, dev, body string) (int, map[string]any) {
	t.Helper()
	code, out := raw(t, h, "POST", "/napi/auftraege/besprechen", dev, body)
	return code, reply(t, out)
}

// laib#1429, Ablauf L-110: the owner and another admin tap „Mit der Box
// besprechen“ on entry #12; one card is filed, ready for the box's lane,
// with the entry's context and the ask to explain — and the second tap,
// by either of them, opens the same card. Another person gets the
// admins' sentence and the board is not asked.
func TestBesprechenPerViewer(t *testing.T) {
	bf, h := inboxHaus(t, nil)
	if code, out := besprochen(t, h, "dev1", `{"inbox":12}`); code != http.StatusForbidden || out["fehler"] != saysNurAdmins {
		t.Fatalf("anna: %d %v", code, out)
	}
	if n := bf.Anfragen(); len(n) != 0 {
		t.Fatalf("the board was asked for a non-admin: %v", n)
	}
	code, out := besprochen(t, h, "devM", `{"inbox":12}`)
	id, _ := out["id"].(string)
	if code != 200 || !brett.GueltigeID(id) {
		t.Fatalf("the owner: %d %v", code, out)
	}
	for _, dev := range []string{"devM", "devP"} {
		if code, again := besprochen(t, h, dev, `{"inbox":12}`); code != 200 || again["id"] != id {
			t.Errorf("%s tapped again: %d %v, want the card %s", dev, code, again, id)
		}
	}
	task := bf.Show(id)["task"].(map[string]any)
	body, _ := task["body"].(string)
	if task["status"] != "ready" || task["assignee"] != "qwen" || task["title"] != "Besprechen: #12 · Jellyfin bekommt 4 GB statt 2 GB Speicher" {
		t.Errorf("the card: %v", task)
	}
	b, ok := brett.BriefAus(body)
	if !ok {
		t.Fatalf("the body is no brief:\n%s", body)
	}
	for _, want := range []string{"Vorschlag #12", "zum ersten Mal", "was hier entschieden wird", "Freigeben oder Ablehnen", "Speicher für Jellyfin: 2 GB → 4 GB",
		"Filme starten schneller", "gering", "Ja, mit Zurücknehmen.", "services/jellyfin/values.yml", "vorgeschlagen von claude"} {
		if !strings.Contains(b.Was, want) {
			t.Errorf("„Was“ lacks %q:\n%s", want, b.Was)
		}
	}
	if !strings.Contains(b.FertigWenn, "[Zur Entscheidung](https://laib.example.org/inbox#12)") || !strings.Contains(b.FertigWenn, "Rückfrage") {
		t.Errorf("„Fertig, wenn“ lacks the way back or the question at the end: %s", b.FertigWenn)
	}
	for _, want := range []string{"nicht freigeben, nicht ablehnen", "nur in der Inbox", "fuehre-mich", "laib inbox 12"} {
		if !strings.Contains(b.Grenzen, want) {
			t.Errorf("„Grenzen“ lacks %q: %s", want, b.Grenzen)
		}
	}
	posts := 0
	for _, a := range bf.Anfragen() {
		if strings.HasPrefix(a, "POST /api/plugins/kanban/tasks") {
			posts++
		}
		if strings.Contains(a, "/comments") || strings.HasPrefix(a, "PATCH") {
			t.Errorf("besprechen wrote more than the card: %s", a)
		}
	}
	if posts != 3 {
		t.Errorf("%d creates for three taps", posts)
	}
}

// A choice card's ways go on the card with what each leads to and Laib's
// pick; an archived talk is followed by a fresh card on the next tap.
func TestBesprechenEineWahl(t *testing.T) {
	bf, h := inboxHaus(t, nil)
	_, out := besprochen(t, h, "devM", `{"inbox":13}`)
	id := out["id"].(string)
	body := bf.Show(id)["task"].(map[string]any)["body"].(string)
	for _, want := range []string{"jeden der Wege", "Weg „Jetzt“: Die Box startet heute Nacht neu. · (Laib empfiehlt diesen Weg)", "Weg „Später“: Alles bleibt eine Woche wie es ist."} {
		if !strings.Contains(body, want) {
			t.Errorf("the card lacks %q:\n%s", want, body)
		}
	}
	bf.Archiviere(id)
	if _, again := besprochen(t, h, "devM", `{"inbox":13}`); again["id"] == id || again["id"] == nil {
		t.Errorf("after the card was archived: %v, want a new card", again)
	}
}

// A person's values never go on the card (ADR 0032, laib DATA.md row 37):
// the entry that gives anna a Signal number is explained without it.
func TestBesprechenOhneDatenEinerPerson(t *testing.T) {
	bf, h := inboxHaus(t, nil)
	_, out := besprochen(t, h, "devM", `{"inbox":14}`)
	task := bf.Show(out["id"].(string))["task"].(map[string]any)
	all := task["title"].(string) + "\n" + task["body"].(string)
	for _, secret := range []string{"1234567", "+49", "anna@example.org"} {
		if strings.Contains(all, secret) {
			t.Errorf("the card carries %q:\n%s", secret, all)
		}
	}
	if !strings.Contains(all, "stehen nur in der Inbox") || !strings.Contains(all, "anna bekommt eine Signal-Nummer") {
		t.Errorf("the card does not say where the values are, or lost its headline:\n%s", all)
	}
}

// Every way it can fail ends in a German sentence with the next step, and
// files no card: an entry Laib does not have, a body that names none, Laib
// silent or slow, the board refusing or slow.
func TestBesprechenScheitertInWorten(t *testing.T) {
	stumm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(300 * time.Millisecond) }))
	t.Cleanup(stumm.Close)
	alt := auftragWait
	t.Cleanup(func() { auftragWait = alt })
	auftragWait = 150 * time.Millisecond
	for _, c := range []struct {
		name, body string
		tune       func(*Config)
		brett      func(*brettfake.Brett)
		code       int
		says       string
	}{
		{"unknown entry", `{"inbox":99}`, nil, nil, 404, saysEintragWeg},
		{"no number", `{"inbox":0}`, nil, nil, 400, saysEintragFalsch},
		{"not JSON", `inbox=12`, nil, nil, 400, saysEintragFalsch},
		{"laib down", `{"inbox":12}`, func(c *Config) { c.Laib = &laib.Client{URL: "http://127.0.0.1:1", Token: "homes"} }, nil, 502, saysInboxStumm},
		{"laib slow", `{"inbox":12}`, func(c *Config) { c.Laib = &laib.Client{URL: stumm.URL, Token: "homes"} }, nil, 504, saysInboxStumm},
		{"board down", `{"inbox":12}`, nil, func(b *brettfake.Brett) { b.Status = 503 }, 502, saysBrettWeg},
		{"board slow", `{"inbox":12}`, nil, func(b *brettfake.Brett) { b.Langsam = 300 * time.Millisecond }, 504, saysBrettLangsam},
	} {
		bf, h := inboxHaus(t, c.tune)
		if c.brett != nil {
			c.brett(bf)
		}
		code, out := besprochen(t, h, "devM", c.body)
		if code != c.code || out["fehler"] != c.says {
			t.Errorf("%s: %d %v, want %d %q", c.name, code, out, c.code, c.says)
		}
		if c.brett == nil {
			for _, a := range bf.Anfragen() {
				if strings.HasPrefix(a, "POST") {
					t.Errorf("%s: a card was filed: %s", c.name, a)
				}
			}
		}
	}
}
