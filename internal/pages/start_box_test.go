package pages

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/warten"
)

// slowLaib answers laib_status after delay, every time, and counts those
// asks; anything else it refuses at once.
func slowLaib(t *testing.T, delay time.Duration, ready map[string]any, asked *atomic.Int32) *laib.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"laib_status"`) {
			http.Error(w, "nein", http.StatusInternalServerError)
			return
		}
		asked.Add(1)
		select {
		case <-time.After(delay):
		case <-r.Context().Done():
			return
		}
		b, _ := json.Marshal(map[string]any{"ready": ready, "services": []map[string]any{{"name": "immich", "state": "grün"}}})
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": string(b)}}}})
	}))
	t.Cleanup(srv.Close)
	return &laib.Client{URL: srv.URL, Token: "t"}
}

// ask is one request to the one Start handler h, as anna of groups.
func ask(h http.HandlerFunc, target string, groups ...string) *httptest.ResponseRecorder {
	return askAs(h, "anna", target, groups...)
}

// askAs is one request to h as user of groups.
func askAs(h http.HandlerFunc, user, target string, groups ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", target, nil)
	req.Header.Set("Remote-User", user)
	if len(groups) > 0 {
		req.Header.Set("Remote-Groups", groups[0])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// haus#67: Start opens as fast as the other tabs. laib's status takes a
// second; Start does not wait for it: the page comes at once with Deine
// Aufgaben's place, which fills from /start/box once laib has answered. The
// status is kept a while, so the next Start has it at once (the gear's
// warning) and laib is not asked again.
func TestStartDoesNotWaitForLaib(t *testing.T) {
	var asked atomic.Int32
	fake, hc := house(t)
	fake.Set("light.flur", "on", map[string]any{"friendly_name": "Flurlicht"})
	down := readyAt(t, time.Time{}, "fehlt") // never backed up: the gear is marked
	cfg := StartConfig{Laib: slowLaib(t, 800*time.Millisecond, down, &asked), HA: hc, Favorites: favorites(t, `{"anna": ["light.flur"]}`), Loc: berlin(t)}
	now := startNow(t)
	cfg.Now = func() time.Time { return now }
	h := Start(cfg)

	start := time.Now()
	rec := ask(h, "/start")
	if d := time.Since(start); d > 150*time.Millisecond { // owner 2026-11-03: not even briefly
		t.Fatalf("Start waited %s for laib", d)
	}
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("→ %d", rec.Code)
	}
	mustContain(t, body, "karte-deine-geraete", "Flurlicht", `<div data-nachladen="/start/box"`)
	mustNotContain(t, body, "kopf rad warn")
	before(t, body, `<div data-nachladen="/start/box"`, "karte-deine-geraete")

	// the place's fetch: the line and the claim once laib has answered — the same read
	rec = ask(h, StartBoxPath)
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("/start/box → %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	mustContain(t, rec.Body.String(), `<span hidden data-claim="`) // its words: TestTheClaimSaysGutOnlyWhenAllIsWell
	if n := asked.Load(); n != 1 {
		t.Fatalf("laib was asked %d times, want once for the page and its line", n)
	}

	// the next Start has the kept status at once and asks nobody
	start = time.Now()
	body = ask(h, "/start").Body.String()
	if d := time.Since(start); d > 300*time.Millisecond {
		t.Fatalf("the second Start took %s", d)
	}
	mustContain(t, body, `class="kopf rad warn"`)
	if n := asked.Load(); n != 1 {
		t.Fatalf("laib was asked %d times", n)
	}

	// fresh only statusFresh: then the kept status is shown at once and
	// laib is asked again behind the page
	fresh := statusFresh
	statusFresh = 0
	defer func() { statusFresh = fresh }()
	start = time.Now()
	body = ask(h, "/start").Body.String()
	if d := time.Since(start); d > 150*time.Millisecond {
		t.Fatalf("Start with a stale status took %s", d)
	}
	mustContain(t, body, `class="kopf rad warn"`)
	for deadline := time.Now().Add(2 * time.Second); asked.Load() < 2 && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	if n := asked.Load(); n != 2 {
		t.Fatalf("laib was asked %d times after the status went stale", n)
	}
}

// Laib not answering: never the error, and never „nichts zu tun“, with the
// neutral claim; that an admin's decisions could not be read is said where
// they are read (TestStartFuerDichZeile); nothing
// configured, nothing to fetch. Anything else under /start is a 404 in the
// family's frame.
func TestStartBoxLineWhenLaibDoesNotAnswer(t *testing.T) {
	h := Start(StartConfig{Laib: brokenLaib(t), Loc: berlin(t)})
	for _, g := range []string{"family", "admins"} {
		if rec := ask(h, StartBoxPath, g); rec.Code != 200 || !strings.HasSuffix(rec.Body.String(), `<span hidden data-claim="Dein Zuhause, klar im Blick."></span>`) || strings.Contains(rec.Body.String(), "nichts") ||
			strings.Contains(rec.Body.String(), "aufgaben-zeile") { // the neutral claim: Laib did not say all is well
			t.Fatalf("%s → %d %q", g, rec.Code, rec.Body.String())
		}
	}
	if rec := ask(Start(StartConfig{}), StartBoxPath); rec.Code != http.StatusNotFound {
		t.Fatalf("no laib: /start/box → %d", rec.Code)
	}
	if rec := ask(h, "/start/gibtsnicht"); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), saysNoSuchPage) {
		t.Fatalf("/start/gibtsnicht → %d", rec.Code)
	}
}

// owner 2026-11-27 and 2026-12-06: Für dich is the app's one row —
// the next open task as its line, the number open, orange while one is
// urgent (a key the box waits for), a tap to the list; none open, no row.
// What waits for an admin's yes is not a task: its own row „Wartet auf
// dich“ above, the badge's number (owner 2026-12-11). One test per viewer:
// the owner (an admin), another person, an admin who is not the owner.
func TestStartFuerDichZeile(t *testing.T) {
	ready := allGreen(t)
	more := map[string]string{
		"laib_inbox": `[{"id":412,"reason":"Immich: neue Version","status":"open"}]`,
		"laib_aufgabe": `{"offen":4,"aufgaben":[{"id":7,"titel":"Signal-Nummer eintragen","fuer":"person:anna","weg":{"seite":"/meine-daten"}},{"id":8,"titel":"Für alle","fuer":"alle"},` +
			`{"id":9,"titel":"Zweite Platte einbauen","fuer":"admins"},{"id":10,"titel":"Bens Sache","fuer":"person:ben"}]}`,
	}
	cfg := StartConfig{Laib: fakeLaibWith(t, ready, nil, more), LaibURL: "https://laib.box.test/", Loc: berlin(t)}
	cfg.Wartet = &warten.Quellen{Laib: cfg.Laib, LaibURL: cfg.LaibURL}
	now := startNow(t)
	cfg.Now = func() time.Time { return now }
	h := Start(cfg)
	zeile := func(user, groups string) string {
		b := askAs(h, user, StartBoxPath, groups).Body.String()
		if i := strings.Index(b, `<span hidden data-claim`); i >= 0 {
			b = b[:i]
		}
		return b
	}

	// the owner, an admin: what waits first, its own row; her own, the household's and the admins' tasks
	owner := zeile("anna", "family,admins")
	mustContain(t, owner, `<a class="karte aufgaben-zeile" href=/fuer-dich><span class=was><b>Für dich</b><span class=naechste>1 Freigabe</span></span><span class="zahl dringend" data-anzahl>1</span></a>`)
	mustNotContain(t, owner, "Bens Sache", "Für alle", "Signal-Nummer")

	// another person, the family: something for another day is no row
	if ben := zeile("ben", "family"); ben != "" {
		t.Errorf("nothing waits for ben: %q", ben)
	}

	// Laib silent: the admin is told, never a missing row over what was not read
	stumm := StartConfig{Laib: brokenLaib(t), Loc: berlin(t), Now: cfg.Now}
	stumm.Wartet = &warten.Quellen{Laib: stumm.Laib}
	mustContain(t, askAs(Start(stumm), "anna", StartBoxPath, "family,admins").Body.String(), "aufgaben-zeile", "nicht")
	mustContain(t, askAs(Start(stumm), "anna", "/start", "family,admins").Body.String(), "Die Aufgaben von der Box lassen sich gerade nicht lesen.")

	// an admin who is not the owner: the same number
	mustContain(t, zeile("carla", "family,admins"), "<span class=naechste>1 Freigabe</span>")

	// nothing at all: no row (owner 2026-12-23), the claim, and for an admin the Box row's empty line
	calm := Start(StartConfig{Laib: fakeLaib(t, allGreen(t), nil), Loc: berlin(t), Now: cfg.Now})
	for g, want := range map[string]string{"family": "", "family,admins": `<span hidden data-kachel="/box" data-zeile=""></span>`} {
		b := ask(calm, StartBoxPath, g).Body.String()
		if strings.Contains(b, "aufgaben-zeile") || !strings.HasSuffix(b, `<span hidden data-claim="Deinem Zuhause geht es gut."></span>`+want) {
			t.Errorf("%s, all well: %q", g, b)
		}
	}
}

// owner 2026-12-23: there is no Mehr — its pages are behind Start's gear, for
// who may see them (Box for admins, Meine Daten for who is signed in), and
// who is signed in and Abmelden are its last, quiet line. /mehr is a
// page Homes does not serve.
func TestStartTilesAndAccountFollowTheViewer(t *testing.T) {
	_, body := startPageAs(t, StartConfig{}, "anna", "family")
	mustContain(t, body, `href="/einstellungen" aria-label="Einstellungen"`)
	mustNotContain(t, body, "/mehr", "<nav class=tabs", "<nav class=zurueck", `href="/meine-daten"`, "class=konto")

	_, body = zahnradPageAs(t, StartConfig{Module: kalenderModule(t)}, "anna", "family")
	mustContain(t, body, `<a href="/meine-daten">`, `<a href="/fuer-dich"><b>Wenn du mal Zeit hast</b>`)
	mustNotContain(t, body, `href="/box"`, "Nur für Admins")
	mustContain(t, body, `<p class=konto>Angemeldet als <span class=wer>anna</span> · <a href=/abmelden>Abmelden</a></p>`)
	before(t, body, `href="/kalender"`, "class=konto")

	_, body = zahnradPageAs(t, StartConfig{}, "carla", "family,admins")
	mustContain(t, body, `<a href="/box">`, `<a href="/meine-daten">`)
	before(t, body, ">Nur für Admins</h2>", `<a href="/box">`)

	_, body = zahnradPageAs(t, StartConfig{Module: kalenderModule(t)}, "", "")
	mustContain(t, body, `<a href="/kalender">`)
	mustNotContain(t, body, `href="/meine-daten"`, `href="/box"`, `href="/fuer-dich"`, "class=konto", "Abmelden")

	if code, _, _ := familyPage(t, Elsewhere, StartConfig{}, "GET", "/mehr", "family"); code != http.StatusNotFound {
		t.Errorf("/mehr → %d, want 404", code)
	}
}

// owner 2026-11-27: „Deinem Zuhause geht es gut.“ never lies — only while
// the box is ready, without a problem, every service green; yellow, red,
// eingeschränkt, a problem or Laib silent keep the neutral claim, on the
// page and in StartBoxPath's answer that swaps it; in the reader's language.
func TestTheClaimSaysGutOnlyWhenAllIsWell(t *testing.T) {
	gruen := []map[string]any{{"name": "immich", "state": "grün"}}
	mit := func(k string, v any) map[string]any { r := allGreen(t); r[k] = v; return r }
	for name, c := range map[string]struct {
		ready map[string]any
		rows  []map[string]any
		gut   bool
	}{
		"all green":     {allGreen(t), gruen, true},
		"yellow":        {allGreen(t), []map[string]any{{"name": "immich", "state": "gelb"}}, false},
		"red":           {allGreen(t), []map[string]any{{"name": "immich", "state": "grün"}, {"name": "paperless", "state": "rot"}}, false},
		"eingeschränkt": {mit("state", "eingeschränkt"), gruen, false},
		"a problem":     {mit("problems", []any{map[string]any{"what": "backup"}}), gruen, false},
	} {
		lb := fakeLaib(t, c.ready, c.rows)
		want := map[bool]string{true: "Deinem Zuhause geht es gut.", false: "Dein Zuhause, klar im Blick."}[c.gut]
		_, body := startPageAs(t, StartConfig{Laib: lb}, "anna", "family")
		mustContain(t, body, "<p class=claim>"+want+"</p>")
		if b := ask(Start(StartConfig{Laib: lb, Loc: berlin(t)}), StartBoxPath, "family").Body.String(); !strings.Contains(b, `data-claim="`+want+`"`) {
			t.Errorf("%s: /start/box %q", name, b)
		}
	}
	// Laib silent: the page never waited, the swap says the neutral one
	_, body := startPageAs(t, StartConfig{Laib: brokenLaib(t)}, "anna", "family")
	mustContain(t, body, "<p class=claim>Dein Zuhause, klar im Blick.</p>")
	// in the reader's language, in the swap too
	lb := fakeLaib(t, allGreen(t), gruen)
	for accept, want := range map[string]string{"en": "Your home is doing fine.", "fr": "Ta maison va bien.", "es": "Tu hogar está bien."} {
		req := httptest.NewRequest("GET", StartBoxPath, nil)
		req.Header.Set("Remote-User", "anna")
		req.Header.Set("Accept-Language", accept)
		rec := httptest.NewRecorder()
		Start(StartConfig{Laib: lb, Loc: berlin(t)}).ServeHTTP(rec, req)
		if !strings.Contains(rec.Body.String(), `data-claim="`+want+`"`) {
			t.Errorf("%s: %q", accept, rec.Body.String())
		}
	}
}
