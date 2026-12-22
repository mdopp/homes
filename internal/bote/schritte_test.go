package bote

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/bote/botefake"
	"github.com/mdopp/homes/internal/daheim"
)

// owner 2026-12-07: a research question ran minutes and he saw only
// waiting. Each tool call Hermes streams is a short German step, counted;
// the search's words are shown back, never a tool's raw name or JSON.
func TestZugFollowsTheSteps(t *testing.T) {
	fake := botefake.New("k")
	defer fake.Close()
	fake.Reply = "Der K2 ist 8611 m hoch."
	fake.Werkzeuge = []botefake.Werkzeug{
		{Tool: "mcp__ha__GetLiveContext", Label: "mcp__ha__GetLiveContext"},
		{Tool: "mcp__frage__frage", Label: "Höhe des K2"},
		{Tool: "web_extract", Label: "https://example.org/a"},
		{Tool: "web_extract", Label: "https://example.org/b"},
		{Tool: "web_extract", Label: "https://example.org/c"},
		{Tool: "mcp__frage__frage", Label: "mcp__frage__frage"},
		{Tool: "mcp__irgendwas__geheim", Label: `{"x":1}`},
	}
	fake.Gap = 30 * time.Millisecond
	fake.Denkt = true
	c := &Client{URL: fake.Base(), Key: fake.Key}
	v := NeuerVerlauf()
	var mu sync.Mutex
	var seen []string
	stop := make(chan struct{})
	go func() { // what a reader polls while it runs
		for {
			select {
			case <-stop:
				return
			case <-time.After(5 * time.Millisecond):
			}
			if j := v.Stand().Jetzt; j != "" {
				mu.Lock()
				if len(seen) == 0 || seen[len(seen)-1] != j {
					seen = append(seen, j)
				}
				mu.Unlock()
			}
		}
	}()
	reply, aus := c.Zug(daheim.Erlaubt(context.Background()), Person{User: "anna"}, "Wie hoch ist der K2?", time.Second, time.Minute, v, nil)
	close(stop)
	if aus != Ganz || reply != "Der K2 ist 8611 m hoch." {
		t.Fatalf("%q %v", reply, aus)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"Schaut in Home Assistant nach", "Sucht im Netz: „Höhe des K2“", "Liest eine Seite", "Liest 2 Seiten", "Liest 3 Seiten", "Sucht im Netz", "Arbeitet daran", "Schreibt die Antwort"}
	if strings.Join(seen, "|") != strings.Join(want, "|") {
		t.Fatalf("steps\n%q\nwant\n%q", seen, want)
	}
	st := v.Stand()
	if st.Schritt != 7 || st.Jetzt != "Schreibt die Antwort" || strings.Join(st.Zuletzt, "|") != "Liest 3 Seiten|Sucht im Netz|Arbeitet daran" {
		t.Fatalf("stand %+v", st)
	}
	for _, s := range append(seen, st.Zuletzt...) {
		if strings.Contains(s, "mcp__") || strings.Contains(s, "{") || strings.Contains(s, "http") {
			t.Fatalf("raw tool name, JSON or address shown: %q", s)
		}
	}
}

// A turn that works with tools for longer than the first-word wait is not
// slow: a tool call is the Bote's sign of life (the research ran minutes
// before its first word).
func TestZugToolsCountAsLife(t *testing.T) {
	fake := botefake.New("k")
	defer fake.Close()
	fake.Werkzeuge = []botefake.Werkzeug{{Tool: "mcp__frage__frage", Label: "a"}, {Tool: "mcp__frage__frage", Label: "b"}, {Tool: "mcp__frage__frage", Label: "c"}}
	fake.Gap = 60 * time.Millisecond
	c := &Client{URL: fake.Base(), Key: fake.Key}
	reply, aus := c.Zug(daheim.Erlaubt(context.Background()), Person{User: "anna"}, "x", 100*time.Millisecond, time.Minute, nil, nil)
	if aus != Ganz || reply == "" {
		t.Fatalf("%q %v: a working turn was cut as slow", reply, aus)
	}
	// silent all along: still slow, as before
	fake.Werkzeuge, fake.Hang = nil, 300*time.Millisecond
	if _, aus := c.Zug(daheim.Erlaubt(context.Background()), Person{User: "anna"}, "x", 100*time.Millisecond, time.Minute, nil, nil); aus != Langsam {
		t.Fatalf("%v, want Langsam", aus)
	}
}

// Before the Bote's first sign: the model being loaded (the lease says
// so) is said as such; otherwise the turn only waits for the model.
func TestZugSaysTheModelLoads(t *testing.T) {
	old := stillFuer
	stillFuer = 20 * time.Millisecond
	defer func() { stillFuer = old }()
	for _, tc := range []struct {
		laedt bool
		want  string
	}{{true, "Lädt das Sprachmodell (ca. 20 s) …"}, {false, "Wartet auf das Sprachmodell …"}} {
		fake := botefake.New("k")
		fake.Hang = 150 * time.Millisecond
		laedt := tc.laedt
		c := &Client{URL: fake.Base(), Key: fake.Key, Laedt: func(context.Context) bool { return laedt }}
		v := NeuerVerlauf()
		done := make(chan struct{})
		var mid Stand
		go func() {
			time.Sleep(100 * time.Millisecond)
			mid = v.Stand()
			close(done)
		}()
		if _, aus := c.Zug(daheim.Erlaubt(context.Background()), Person{User: "anna"}, "x", time.Second, time.Minute, v, nil); aus != Ganz {
			t.Fatalf("%v", aus)
		}
		<-done
		fake.Close()
		if mid.Jetzt != tc.want || mid.Schritt != 0 {
			t.Fatalf("loading %v: %+v, want %q", tc.laedt, mid, tc.want)
		}
		if got := v.Stand(); got.Jetzt != "Schreibt die Antwort" || len(got.Zuletzt) != 1 || got.Zuletzt[0] != tc.want {
			t.Fatalf("after: %+v", got)
		}
	}
}

// A status Hermes sends while it compresses the conversation is a step in
// words; any other status' text never shows.
func TestStatusOnlyInWords(t *testing.T) {
	v := NeuerVerlauf()
	v.hermesEreignis("hermes.status", `{"kind":"lifecycle","text":"⚠️ provider 503, retrying in 5s"}`)
	if v.Stand().Jetzt != "" {
		t.Fatalf("raw status shown: %+v", v.Stand())
	}
	v.hermesEreignis("hermes.status", `{"kind":"lifecycle","text":"🗜️ Compacting — summarizing earlier conversation so I can continue..."}`)
	if v.Stand().Jetzt != "Fasst das bisherige Gespräch zusammen" {
		t.Fatalf("%+v", v.Stand())
	}
	v.hermesEreignis("hermes.tool.progress", `kein json`)
	if v.Stand().Schritt != 0 {
		t.Fatal("a broken event counted")
	}
	var nilV *Verlauf
	nilV.hermesEreignis("hermes.tool.progress", `{"tool":"memory","status":"running"}`)
	if nilV.Stand().Schritt != 0 {
		t.Fatal("nil Verlauf")
	}
}

func TestLongSearchIsCut(t *testing.T) {
	q := strings.Repeat("sehr ", 30)
	got := werkzeugSatz(artNetz, "mcp__frage__frage", q, 1)
	if r := []rune(got); len(r) > 100 || !strings.HasSuffix(got, "…“") {
		t.Fatalf("%q", got)
	}
}
