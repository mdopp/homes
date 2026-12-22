package pages

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/werkstatt"
)

// tuer is the Werkstatt's door for its Claude login (laib#1561) as the
// tests need it: its state, a start's link, a code's answer, or silence.
type tuer struct {
	stand          werkstatt.AnmeldeStand
	start, code    werkstatt.Antwort
	schweigt       bool
	codes, starts  int
	gotCode, token string
}

func (d *tuer) serve(t *testing.T) *werkstatt.Anmeldung {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.token = r.Header.Get("Authorization")
		if d.schweigt {
			http.Error(w, "x", http.StatusBadGateway)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /anmeldung":
			json.NewEncoder(w).Encode(d.stand)
		case "POST /anmeldung":
			d.starts++
			json.NewEncoder(w).Encode(d.start)
		case "POST /anmeldung/code":
			d.codes++
			var b struct{ Code string }
			json.NewDecoder(r.Body).Decode(&b)
			d.gotCode = b.Code
			if !d.code.OK {
				w.WriteHeader(http.StatusConflict)
			}
			json.NewEncoder(w).Encode(d.code)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return &werkstatt.Anmeldung{URL: srv.URL, Token: "anm-1561"}
}

func claudeCall(t *testing.T, cfg BoxConfig, method, target string, form url.Values, groups string) *httptest.ResponseRecorder {
	t.Helper()
	var body *strings.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	} else {
		body = strings.NewReader("")
	}
	req := httptest.NewRequest(method, target, body)
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Remote-Groups", groups)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	rec := httptest.NewRecorder()
	bewachtAdmin(ClaudeAnmelden(cfg))(rec, req)
	return rec
}

// Ablauf L-173 (laib): idle, running, done, failed, timed out — and the link
// and the code pass through, nothing logs them.
func TestClaudeAnmeldenEachState(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	d := &tuer{stand: werkstatt.AnmeldeStand{Abgelaufen: true, Sitzungen: 2}}
	cfg := BoxConfig{Anmeldung: d.serve(t)}

	// idle: ended, with the button that starts it
	rec := claudeCall(t, cfg, "GET", ClaudePath, nil, "admins")
	if got := rec.Body.String(); rec.Code != 200 || !strings.Contains(got, "ist abgelaufen") || !strings.Contains(got, `data-laeuft="Startet die Anmeldung …"`) {
		t.Fatalf("idle %d: %s", rec.Code, got)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || d.token != "Bearer anm-1561" {
		t.Errorf("cache %q, bearer %q", rec.Header().Get("Cache-Control"), d.token)
	}

	// running: the link for this admin, the field for the code
	d.start = werkstatt.Antwort{OK: true, Link: "https://claude.ai/oauth/authorize?geheim1561"}
	rec = claudeCall(t, cfg, "POST", ClaudePath, url.Values{"was": {"starten"}}, "admins")
	got := rec.Body.String()
	for _, want := range []string{`href="https://claude.ai/oauth/authorize?geheim1561"`, `rel="noopener noreferrer"`, `name=code`, `data-laeuft="Meldet an …"`, "Kopier ihn ganz"} {
		if !strings.Contains(got, want) {
			t.Errorf("running: missing %q in %s", want, got)
		}
	}
	if rec.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Error("the link's page must not leak as a referrer")
	}

	// failed: the door's sentence, and a way to start again
	d.code = werkstatt.Antwort{Satz: "Das war ein anderes Claude-Konto als das, mit dem die Werkstatt läuft."}
	rec = claudeCall(t, cfg, "POST", ClaudePath, url.Values{"was": {"code"}, "code": {"code-1561#geheim"}}, "admins")
	if got := rec.Body.String(); !strings.Contains(got, "anderes Claude-Konto") || !strings.Contains(got, "Neu anfangen") {
		t.Errorf("failed: %s", got)
	}
	if d.gotCode != "code-1561#geheim" {
		t.Errorf("the door got %q", d.gotCode)
	}

	// done: to the state, which follows the sessions back
	d.code = werkstatt.Antwort{OK: true, Satz: "Die Werkstatt ist wieder bei Claude angemeldet."}
	rec = claudeCall(t, cfg, "POST", ClaudePath, url.Values{"was": {"code"}, "code": {"code-1561#geheim"}}, "admins")
	loc := rec.Header().Get("Location")
	if rec.Code != http.StatusSeeOther || !strings.HasPrefix(loc, ClaudePath+"?neu=") {
		t.Fatalf("done: %d %q", rec.Code, loc)
	}
	d.stand = werkstatt.AnmeldeStand{Angemeldet: true, BisText: "Montag, 11. Januar um 03:00", Erreichbar: 0, Sitzungen: 2}
	got = claudeCall(t, cfg, "GET", loc, nil, "admins").Body.String()
	for _, want := range []string{"Angemeldet bis Montag, 11. Januar um 03:00", "Die Sitzungen starten neu: 0 von 2", "data-auffrischen=5"} {
		if !strings.Contains(got, want) {
			t.Errorf("following: missing %q in %s", want, got)
		}
	}
	d.stand.Erreichbar = 2
	if got := claudeCall(t, cfg, "GET", loc, nil, "admins").Body.String(); !strings.Contains(got, "Fertig: 2 von 2") || strings.Contains(got, "<div hidden data-auffrischen=5>") {
		t.Errorf("all back: %s", got)
	}

	// timed out: the sessions not back after three minutes, said, no endless refresh
	d.stand.Erreichbar = 1
	alt := ClaudePath + "?neu=" + strconv.FormatInt(time.Now().Add(-4*time.Minute).Unix(), 10)
	if got := claudeCall(t, cfg, "GET", alt, nil, "admins").Body.String(); !strings.Contains(got, "Nach drei Minuten sind erst 1 von 2") || strings.Contains(got, "<div hidden data-auffrischen=5>") {
		t.Errorf("after three minutes: %s", got)
	}

	// the door silent: said in a sentence, on the page and on its start
	d.schweigt = true
	for _, rec := range []*httptest.ResponseRecorder{claudeCall(t, cfg, "GET", ClaudePath, nil, "admins"),
		claudeCall(t, cfg, "POST", ClaudePath, url.Values{"was": {"starten"}}, "admins")} {
		if !strings.Contains(rec.Body.String(), saysClaudeSchweigt) {
			t.Errorf("silent: %s", rec.Body.String())
		}
	}
	if strings.Contains(logged.String(), "geheim") || strings.Contains(logged.String(), "1561") {
		t.Errorf("the log has the link or the code: %s", logged.String())
	}
}

// The admins' page: anyone else goes to Start, a POST from elsewhere is refused.
func TestClaudeAnmeldenOnlyAdminsFromHomes(t *testing.T) {
	d := &tuer{start: werkstatt.Antwort{OK: true, Link: "https://claude.ai/oauth/authorize?x"}}
	cfg := BoxConfig{Anmeldung: d.serve(t)}
	for method, want := range map[string]int{"GET": http.StatusSeeOther, "POST": http.StatusForbidden} {
		if rec := claudeCall(t, cfg, method, ClaudePath, url.Values{"was": {"starten"}}, "family"); rec.Code != want {
			t.Errorf("%s by family: %d", method, rec.Code)
		}
	}
	req := httptest.NewRequest("POST", ClaudePath, strings.NewReader("was=starten"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Remote-Groups", "admins")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	bewacht(ClaudeAnmelden(cfg)).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || d.starts != 0 {
		t.Errorf("cross-site: %d, %d starts", rec.Code, d.starts)
	}
	if rec := claudeCall(t, BoxConfig{}, "GET", ClaudePath, nil, "admins"); rec.Code != http.StatusNotFound {
		t.Errorf("no Werkstatt: %d", rec.Code)
	}
}

// The Übersicht's line: until when, or that it ended with the way back.
func TestClaudeCardOnTheUebersicht(t *testing.T) {
	d := &tuer{stand: werkstatt.AnmeldeStand{Angemeldet: true, BisText: "Montag, 11. Januar um 03:00"}}
	a := d.serve(t)
	if got := claudeCard(t.Context(), a); !strings.Contains(got, "Angemeldet bis Montag, 11. Januar um 03:00") {
		t.Error(got)
	}
	d.stand = werkstatt.AnmeldeStand{Abgelaufen: true}
	if got := claudeCard(t.Context(), a); !strings.Contains(got, "Nicht angemeldet") || !strings.Contains(got, `href=`+ClaudePath) {
		t.Error(got)
	}
	slots := boxSlotsOn(BoxConfig{Anmeldung: a}, "/box")
	if len(slots) != 2 || slots[1].part != "claude" {
		t.Errorf("slots %v", slots)
	}
}
