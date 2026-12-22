package pages

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/laib"
)

// a Laib whose status takes as long as slow says; the rest answers "[]"
func slowStatusLaib(t *testing.T, slow time.Duration) *laib.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		text := "[]"
		if req.Params.Name == "laib_befunde" { // diag ran, found nothing
			text = `{"at":"2026-11-06T10:00:00Z","findings":[]}`
		}
		if req.Params.Name == "laib_status" {
			select {
			case <-time.After(slow):
			case <-r.Context().Done():
				return
			}
			b, _ := json.Marshal(map[string]any{"ready": allGreen(t), "services": []map[string]any{{"name": "paperless", "state": "grün", "detail": "läuft"}}})
			text = string(b)
		}
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": text}}}})
	}))
	t.Cleanup(srv.Close)
	return &laib.Client{URL: srv.URL, Token: "t"}
}

func boxAt(h http.HandlerFunc, target, groups string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", target, nil)
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Remote-Groups", groups)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// haus#81: Box comes at once — the frame, each part's place with its
// heading and „lädt …“ — and its script fetches every part at the same
// time from /box/teil; laib's status taking its time holds up nothing.
// Without script the page goes to /box?ganz=1, read whole.
func TestBoxComesAtOnceAndFillsItsParts(t *testing.T) {
	c := slowStatusLaib(t, 800*time.Millisecond)
	h := BoxPage(BoxConfig{Laib: c, LaibURL: "https://laib.box.test"})
	t0 := time.Now()
	rec := boxAt(h, "/box", "admins")
	if d := time.Since(t0); d > 400*time.Millisecond {
		t.Fatalf("the frame took %v", d)
	}
	body := rec.Body.String()
	mustContain(t, body, `<div id=box-stand data-teil=stand aria-busy=true><h1>Box</h1><p class=k>lädt …</p></div>`,
		`["stand"].forEach`, "fetch('/box/teil?was='+was", `<noscript><meta http-equiv=refresh content="0;url=/box?ganz=1"></noscript>`, saysPartFailed,
		`<nav class=unter aria-label=Box><a href=/box aria-current=page>Übersicht</a><a href=/box/haushalt>Haushalt</a></nav>`)
	mustNotContain(t, body, "Was wird genutzt", "Werkstatt", "box-dienste", "box-journal", "box-einladen", "box-aufgaben", ">Nutzung</a>", ">Personen</a>", "box-operator", ">Auslastung</a>")
	// two tabs (owner 2026-11-06); Haushalt's rows are pages of their own, Haushalt marked
	for page, want := range map[string]string{"/box/haushalt": "<h1>Haushalt</h1>", "/box/personen": "<h1>Personen</h1>"} {
		rec := boxAt(h, page, "admins")
		mustContain(t, rec.Body.String(), want, `href=/box/haushalt aria-current=page>`)
	}
	if rec := boxAt(h, "/box/nutzung", "admins"); rec.Code != http.StatusNotFound { // nothing counted on this box
		t.Errorf("Nutzung without counting → %d", rec.Code)
	}
	if rec := boxAt(h, "/box/gibtsnicht", "admins"); rec.Code != http.StatusNotFound {
		t.Errorf("no such page → %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control %q", rec.Header().Get("Cache-Control"))
	}

	// a part: its places as JSON, the slow one too, once it came
	parts := func(was string) map[string]string {
		t.Helper()
		rec := boxAt(h, "/box/teil?was="+was, "admins")
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("%s: %d %q", was, rec.Code, rec.Header().Get("Content-Type"))
		}
		var got map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	got := parts("stand")
	mustContain(t, got["box-stand"], "<h1>Box</h1>", "Alles in Ordnung.", "auf der Laib-Seite")
	for _, gone := range []string{"inbox", "bericht", "journal", "operator", "auslastung"} {
		if rec := boxAt(h, "/box/teil?was="+gone, "admins"); rec.Code != http.StatusNotFound {
			t.Errorf("part %s → %d", gone, rec.Code)
		}
	}

	// a part that does not come in time says so in its place
	old := boxPartWait
	boxPartWait = 100 * time.Millisecond
	defer func() { boxPartWait = old }()
	got = parts("stand")
	mustContain(t, got["box-stand"], "<h1>Box</h1><p class=rot>"+saysLaibSilent)

	// no such part; the family gets no part
	if rec := boxAt(h, "/box/teil?was=geheim", "admins"); rec.Code != http.StatusNotFound {
		t.Errorf("unknown part → %d", rec.Code)
	}
	if rec := boxAt(bewachtAdmin(h), "/box/teil?was=stand", "family"); rec.Code != http.StatusSeeOther || strings.Contains(rec.Body.String(), "Inbox") {
		t.Errorf("family → %d", rec.Code)
	}
}

// ?ganz=1 reads every part at the same time and comes whole, no script.
func TestBoxWholeReadsThePartsTogether(t *testing.T) {
	h := BoxPage(BoxConfig{Laib: slowStatusLaib(t, 300*time.Millisecond), LaibURL: "https://laib.box.test"})
	rec := boxAt(h, "/box?ganz=1", "admins")
	body := rec.Body.String()
	mustContain(t, body, "<div id=box-stand data-teil=stand aria-busy=false>", "Alles in Ordnung.")
	mustNotContain(t, body, "fetch('/box/teil", saysPartLoading)
}
