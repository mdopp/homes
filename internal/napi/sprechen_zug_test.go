package napi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/bote/botefake"
	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/notify/notifyfake"
)

// zugHaus is sprechenHaus with bote-notify, and dev2 is ben's phone.
func zugHaus(t *testing.T) (*botefake.Server, *notifyfake.Fake, http.Handler) {
	t.Helper()
	nf := notifyfake.New("k-notify")
	t.Cleanup(nf.Close)
	bf, _, h := sprechenHaus(t, func(c *Config) {
		c.HA = nil // the Bote's turn, not Home Assistant's intents
		c.Notify = &notify.Client{URL: nf.URL(), Key: nf.Key}
		c.Whoami = func(b string) (string, bool) {
			p := map[string]string{"dev1": "anna", "dev2": "ben"}[b]
			return p, p != ""
		}
	})
	return bf, nf, h
}

func starte(t *testing.T, h http.Handler, text string) string {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"text": text, "verfolgen": true})
	code, body := raw(t, h, "POST", "/napi/sprechen", "dev1", string(b))
	r := reply(t, body)
	if code != http.StatusAccepted || r["stand"] != "laeuft" || r["zug"] == "" {
		t.Fatalf("start: %d %s", code, body)
	}
	return r["zug"].(string)
}

// warte polls the turn as the sheet does until ok says so.
func warte(t *testing.T, h http.Handler, id string, ok func(map[string]any) bool) map[string]any {
	t.Helper()
	var r map[string]any
	for range 200 {
		code, body := raw(t, h, "GET", "/napi/sprechen/zug/"+id, "dev1", "")
		if code != 200 {
			t.Fatalf("poll: %d %s", code, body)
		}
		if r = reply(t, body); ok(r) {
			return r
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("never: %v", r)
	return nil
}

// owner 2026-12-07: a research question ran minutes and he saw only
// waiting. A followed turn answers at once with its id; polled, it says
// the step now in words with the count and the seconds, the steps before
// it, and at the end the answer as POST /napi/sprechen gives it.
func TestSprechenZugSchritte(t *testing.T) {
	bf, nf, h := zugHaus(t)
	bf.Reply = "Der K2 ist 8611 m hoch.\nwahl: [\"Mehr\", \"Danke\"]"
	bf.Werkzeuge = []botefake.Werkzeug{{Tool: "mcp__ha__GetLiveContext", Label: "mcp__ha__GetLiveContext"}, {Tool: "mcp__frage__frage", Label: "Höhe K2"},
		{Tool: "web_extract", Label: "x"}, {Tool: "web_extract", Label: "y"}}
	bf.Gap = 80 * time.Millisecond
	id := starte(t, h, "Wie hoch ist der K2?")
	// idle → running with steps
	mitte := warte(t, h, id, func(r map[string]any) bool { return r["jetzt"] == "Liest eine Seite" })
	if mitte["stand"] != "laeuft" || mitte["schritt"] != float64(3) || mitte["antwort"] != nil {
		t.Fatalf("running: %v", mitte)
	}
	if z, _ := mitte["zuletzt"].([]any); len(z) != 2 || z[0] != "Schaut in Home Assistant nach" || z[1] != "Sucht im Netz: „Höhe K2“" {
		t.Fatalf("the steps before: %v", mitte["zuletzt"])
	}
	if mitte["lang"] != nil {
		t.Errorf("a short turn said it was long: %v", mitte)
	}
	// done
	end := warte(t, h, id, func(r map[string]any) bool { return r["stand"] != "laeuft" })
	if end["stand"] != "fertig" || end["antwort"] != "Der K2 ist 8611 m hoch." || end["schritt"] != float64(4) || end["jetzt"] != "Schreibt die Antwort" {
		t.Fatalf("done: %v", end)
	}
	if w, _ := end["wahl"].([]any); len(w) != 2 {
		t.Errorf("the choices: %v", end["wahl"])
	}
	body, _ := json.Marshal(end)
	if strings.Contains(string(body), "mcp__") || strings.Contains(string(body), "web_extract") {
		t.Errorf("a raw tool name: %s", body)
	}
	if len(nf.Sent()) != 0 {
		t.Errorf("the sheet was open, yet a message went: %v", nf.Sent())
	}
	// only the one who asked
	if code, body := raw(t, h, "GET", "/napi/sprechen/zug/"+id, "dev2", ""); code != http.StatusNotFound || reply(t, body)["fehler"] != saysZugWeg {
		t.Errorf("ben read anna's turn: %d %s", code, body)
	}
	if code, _ := raw(t, h, "GET", "/napi/sprechen/zug/"+id, "", ""); code != http.StatusUnauthorized {
		t.Errorf("unpaired: %d", code)
	}
	if code, body := raw(t, h, "GET", "/napi/sprechen/zug/gibtsnicht", "dev1", ""); code != http.StatusNotFound || reply(t, body)["fehler"] != saysZugWeg {
		t.Errorf("unknown: %d %s", code, body)
	}
}

// Failed and timed out end in a sentence, never silence: the Bote down,
// no sign of life in time, and working past the whole wait.
func TestSprechenZugFehler(t *testing.T) {
	bf, _, h := zugHaus(t)
	bf.Status = http.StatusBadGateway
	r := warte(t, h, starte(t, h, "Hallo"), func(r map[string]any) bool { return r["stand"] != "laeuft" })
	if r["stand"] != "fehler" || r["fehler"] != assistent.Stumm(assistent.Name()) {
		t.Fatalf("failed: %v", r)
	}
	wait, turn := sprechenWait, sprechenTurn
	t.Cleanup(func() { sprechenWait, sprechenTurn = wait, turn })
	sprechenWait = 50 * time.Millisecond
	bf.Tune(func(s *botefake.Server) { s.Status, s.Hang = 0, 400*time.Millisecond })
	r = warte(t, h, starte(t, h, "Hallo"), func(r map[string]any) bool { return r["stand"] != "laeuft" })
	if r["stand"] != "fehler" || r["fehler"] != assistent.Langsam(assistent.Name()) {
		t.Fatalf("no first sign: %v", r)
	}
	sprechenWait, sprechenTurn = time.Second, 200*time.Millisecond
	bf.Tune(func(s *botefake.Server) {
		s.Hang, s.Gap = 0, 100*time.Millisecond
		s.Werkzeuge = []botefake.Werkzeug{{Tool: "mcp__frage__frage", Label: "a"}, {Tool: "mcp__frage__frage", Label: "b"}, {Tool: "mcp__frage__frage", Label: "c"}}
	})
	r = warte(t, h, starte(t, h, "Recherchier"), func(r map[string]any) bool { return r["stand"] != "laeuft" })
	if r["stand"] != "fehler" || r["fehler"] != assistent.ZuLange(assistent.Name()) || r["jetzt"] == nil {
		t.Fatalf("timed out while working: %v", r)
	}
}

// A long turn: past half a minute the sheet says it may be left; left (no
// poll), its answer goes to the person's chat once, and still waits in the
// app; one the person watched to its end sends nothing.
func TestSprechenZugLangUndVerlassen(t *testing.T) {
	bf, nf, h := zugHaus(t)
	lang, weg := zugLang, zugWeg
	t.Cleanup(func() { zugLang, zugWeg = lang, weg })
	zugLang, zugWeg = 100*time.Millisecond, 150*time.Millisecond
	bf.Reply = "Ausführliche Antwort."
	bf.Werkzeuge, bf.Gap = []botefake.Werkzeug{{Tool: "mcp__frage__frage", Label: "a"}, {Tool: "mcp__frage__frage", Label: "b"}, {Tool: "mcp__frage__frage", Label: "c"}, {Tool: "mcp__frage__frage", Label: "d"}}, 100*time.Millisecond
	id := starte(t, h, "Recherchier das")
	r := warte(t, h, id, func(r map[string]any) bool { return r["lang"] != nil })
	if r["lang"] != assistent.Lang(true) || r["stand"] != "laeuft" {
		t.Fatalf("long: %v", r)
	}
	// the sheet closes: no more polls
	deadline := time.Now().Add(3 * time.Second)
	for len(nf.Sent()) == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if s := nf.Sent(); len(s) != 1 || s[0] != "anna: "+assistent.Nachgereicht(assistent.Name(), "Recherchier das", "Ausführliche Antwort.") {
		t.Fatalf("the message: %q", s)
	}
	if r := warte(t, h, id, func(r map[string]any) bool { return true }); r["stand"] != "fertig" || r["antwort"] != "Ausführliche Antwort." || r["lang"] != nil {
		t.Errorf("the answer still in the app: %v", r)
	}
	// watched to the end: nothing sent
	id = starte(t, h, "Noch eine")
	warte(t, h, id, func(r map[string]any) bool { return r["stand"] == "fertig" })
	time.Sleep(50 * time.Millisecond)
	if len(nf.Sent()) != 1 {
		t.Errorf("a watched turn sent a message: %q", nf.Sent())
	}
}

// Without verfolgen the tile's POST waits for the answer as before; three
// followed turns at once are enough for one person.
func TestSprechenZugGrenzen(t *testing.T) {
	bf, _, h := zugHaus(t)
	bf.Hang = 300 * time.Millisecond
	for range 3 {
		starte(t, h, "x")
	}
	if code, body := raw(t, h, "POST", "/napi/sprechen", "dev1", `{"text":"x","verfolgen":true}`); code != http.StatusTooManyRequests || reply(t, body)["fehler"] != saysZugViele {
		t.Errorf("a fourth: %d %s", code, body)
	}
	if code, body := raw(t, h, "POST", "/napi/sprechen", "dev2", `{"text":"x","verfolgen":true}`); code != http.StatusAccepted {
		t.Errorf("ben's first: %d %s", code, body)
	}
	bf.Tune(func(s *botefake.Server) { s.Hang = 0 })
	if code, body := raw(t, h, "POST", "/napi/sprechen", "dev1", `{"text":"x"}`); code != 200 || reply(t, body)["antwort"] == nil {
		t.Errorf("waiting as before: %d %s", code, body)
	}
}
