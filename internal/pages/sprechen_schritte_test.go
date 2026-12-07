package pages

import (
	"context"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/bote/botefake"
	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/notify/notifyfake"
)

// owner 2026-12-07: a research question ran minutes, „Aber auch eine
// gewisse Transparenz zum User hilft.“ The page's stream carries each step
// of the turn in words with its count and the steps before, and past half
// a minute that the page may be left; never a raw tool name.
func TestSprechenStreamsTheSteps(t *testing.T) {
	named(t, "Ada")
	step, lang := stepEvery, langAfter
	t.Cleanup(func() { stepEvery, langAfter = step, lang })
	stepEvery, langAfter = 10*time.Millisecond, 200*time.Millisecond
	fake, bc := fakeBote(t)
	fake.Reply = "Der K2 ist 8611 m hoch."
	fake.Werkzeuge = []botefake.Werkzeug{{Tool: "mcp__frage__frage", Label: "Höhe K2"}, {Tool: "web_extract", Label: "a"}, {Tool: "web_extract", Label: "b"}, {Tool: "mcp__laib__laib_status", Label: "mcp__laib__laib_status"}}
	fake.Gap = 80 * time.Millisecond
	nf := notifyfake.New("k")
	t.Cleanup(nf.Close)
	h := Sprechen(StartConfig{Bote: bc, Notify: &notify.Client{URL: nf.URL(), Key: nf.Key}})
	_, evs := streamSay(t, h, "anna", "Wie hoch ist der K2?")
	var jetzt []string
	var letzte map[string]any
	for _, ev := range evs {
		if s, ok := ev["schritt"].(map[string]any); ok {
			if j := s["jetzt"].(string); len(jetzt) == 0 || jetzt[len(jetzt)-1] != j { // sent again when it turns long
				jetzt = append(jetzt, j)
			}
			letzte = s
		}
	}
	want := "Sucht im Netz: „Höhe K2“|Liest eine Seite|Liest 2 Seiten|Fragt die Box|Schreibt die Antwort"
	if strings.Join(jetzt, "|") != want {
		t.Fatalf("steps %q, want %q", jetzt, want)
	}
	if letzte["schritt"] != float64(4) || letzte["lang"] != assistent.Lang(true) {
		t.Errorf("the last step: %v", letzte)
	}
	if z, _ := letzte["zuletzt"].([]any); len(z) != 3 || z[2] != "Fragt die Box" {
		t.Errorf("the steps before: %v", letzte["zuletzt"])
	}
	done := fertig(t, evs)
	mustContain(t, done, "Der K2 ist 8611 m hoch.")
	for _, ev := range evs {
		for _, v := range ev {
			if s, _ := v.(string); strings.Contains(s, "mcp__") {
				t.Fatalf("a raw tool name: %v", ev)
			}
		}
	}
	if len(nf.Sent()) != 0 {
		t.Errorf("the page stayed, yet a message went: %v", nf.Sent())
	}
	mustContain(t, sprechenScript, "Letzte Schritte", "j.schritt")
}

// A page left during a long turn: the answer goes to the person's chat
// (bote-notify), and is on the page when they come back; a short one left
// sends nothing.
func TestSprechenLeftLongTellsTheAnswer(t *testing.T) {
	named(t, "Ada")
	lang := langAfter
	t.Cleanup(func() { langAfter = lang })
	langAfter = 150 * time.Millisecond
	fake, bc := fakeBote(t)
	fake.Reply = "Die Recherche ergab drei Punkte."
	fake.Werkzeuge, fake.Gap = []botefake.Werkzeug{{Tool: "mcp__frage__frage", Label: "a"}, {Tool: "mcp__frage__frage", Label: "b"}, {Tool: "mcp__frage__frage", Label: "c"}}, 80*time.Millisecond
	nf := notifyfake.New("k")
	t.Cleanup(nf.Close)
	h := Sprechen(StartConfig{Bote: bc, Notify: &notify.Client{URL: nf.URL(), Key: nf.Key}})
	leave := func(text string) {
		ctx, cancel := context.WithCancel(context.Background())
		req := httptest.NewRequestWithContext(ctx, "POST", "/sprechen", strings.NewReader(url.Values{"nachricht": {text}}.Encode()))
		req.Host = "homes.box.test"
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Accept", "text/event-stream")
		req.Header.Set("Remote-User", "anna")
		time.AfterFunc(30*time.Millisecond, cancel)
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	leave("Recherchier das")
	if s := nf.Sent(); len(s) != 1 || s[0] != "anna: "+assistent.Nachgereicht("Ada", "Recherchier das", "Die Recherche ergab drei Punkte.") {
		t.Fatalf("the message: %q", s)
	}
	_, body, _ := talkPage(t, h, "anna")
	mustContain(t, body, "Die Recherche ergab drei Punkte.")
	fake.Tune(func(s *botefake.Server) { s.Werkzeuge, s.Gap = nil, 0 })
	leave("Kurz")
	if len(nf.Sent()) != 1 {
		t.Errorf("a short turn left sent a message: %q", nf.Sent())
	}
}

// The message with an answer fits bote-notify: a long one is cut and says
// where the rest is.
func TestNachgereichtFits(t *testing.T) {
	s := assistent.Nachgereicht("Ada", strings.Repeat("f", 300), strings.Repeat("a", 2000))
	if r := []rune(s); len(r) > notify.MaxText || !strings.HasSuffix(s, "unter Sprechen.") || !strings.Contains(s, "…“") {
		t.Fatalf("%d runes: %.80q … %q", len([]rune(s)), s, s[len(s)-60:])
	}
}
