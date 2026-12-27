package pages

import (
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/modul"
)

// modulListe is a box's module list with these modules on and their
// entries in the family's selection (ADR 0001 H6), as the catalog gives
// them: "musik" with Musik, a box with a music inbox; "musik:ohne-eingang"
// with Platte erfassen and Discogs on their own.
func modulListe(t *testing.T, names ...string) *modul.Liste {
	t.Helper()
	var ms []modul.Modul
	for _, n := range names {
		ms = append(ms, modul.Modul{Name: n, Nav: Nav(n)})
	}
	l, err := modul.Bauen(ms)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// familyPage asks one of the family's pages, with Start's test clock.
func familyPage(t *testing.T, page func(StartConfig) http.HandlerFunc, cfg StartConfig, method, target, groups string) (int, string, http.Header) {
	t.Helper()
	if cfg.Loc == nil {
		cfg.Loc = berlin(t)
	}
	if cfg.Now == nil {
		now := startNow(t)
		cfg.Now = func() time.Time { return now }
	}
	req := httptest.NewRequest(method, target, nil)
	req.Header.Set("Remote-User", "anna")
	if groups != "" {
		req.Header.Set("Remote-Groups", groups)
	}
	rec := httptest.NewRecorder()
	page(cfg).ServeHTTP(rec, req)
	return rec.Code, rec.Body.String(), rec.Header()
}

// before says a comes before b in body, both present.
func before(t *testing.T, body, a, b string) {
	t.Helper()
	i, j := strings.Index(body, a), strings.Index(body, b)
	if i < 0 || j < 0 || i > j {
		t.Errorf("%q (%d) should come before %q (%d):\n%s", a, i, b, j, body)
	}
}

// From 900 px the cards stand in two columns, Deine Geräte, Jetzt and the
// tiles across both; there is no list on the right any more.
func TestFamilyPagesOnAWideWindow(t *testing.T) {
	_, body, _ := familyPage(t, Start, StartConfig{}, "GET", "/start", "family")
	mustContain(t, body, "@media (min-width:900px){", "grid-template-columns:repeat(2,minmax(0,32rem))", "body>.karte{grid-column:auto}",
		"body>.karte:is(.geraete,.bereiche,.jetzt){grid-column:1/-1}")
	mustNotContain(t, body, ".tabs", "15rem")
}

// Homes' own icon (owner, 2026-11-02): each size rendered from the master,
// served with its type, and the manifest that puts Homes on a home screen;
// nothing else under /symbol/.
func TestHomesServesItsIcon(t *testing.T) {
	get := func(method, p string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		Symbol().ServeHTTP(rec, httptest.NewRequest(method, p, nil))
		return rec
	}
	for name, side := range map[string]int{"favicon-32.png": 32, "apple-touch-icon.png": 180, "icon-192.png": 192, "icon-512.png": 512, "icon-maskable-512.png": 512} {
		rec := get("GET", SymbolPath+name)
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" {
			t.Fatalf("%s: %d %q", name, rec.Code, rec.Header().Get("Content-Type"))
		}
		cfg, err := png.DecodeConfig(rec.Body)
		if err != nil || cfg.Width != side || cfg.Height != side {
			t.Fatalf("%s: %v %dx%d, want %d", name, err, cfg.Width, cfg.Height, side)
		}
	}
	rec := get("GET", SymbolPath+"favicon.svg")
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(rec.Body.String(), "#3ddc84") ||
		!strings.Contains(rec.Body.String(), "#0c120e") || strings.Contains(rec.Body.String(), "<script") {
		t.Fatalf("favicon.svg: %d %q %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
	rec = get("GET", SymbolPath+"homes.webmanifest")
	var m struct {
		Name     string
		StartURL string `json:"start_url"`
		Icons    []struct{ Src, Purpose string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil || rec.Header().Get("Content-Type") != "application/manifest+json" || m.StartURL != "/start" {
		t.Fatalf("manifest: %v %q %s", err, rec.Header().Get("Content-Type"), rec.Body.String())
	}
	for _, i := range m.Icons {
		if c := get("GET", i.Src).Code; c != 200 {
			t.Fatalf("the manifest names %s, which answers %d", i.Src, c)
		}
	}
	if !strings.Contains(rec.Body.String(), `"purpose":"maskable"`) {
		t.Fatalf("no maskable icon: %s", rec.Body.String())
	}
	for _, p := range []string{SymbolPath + "icon.svg", SymbolPath + "andere.png", SymbolPath + "sub/favicon.svg", SymbolPath} {
		if c := get("GET", p).Code; c != http.StatusNotFound {
			t.Fatalf("%s → %d", p, c)
		}
	}
	if c := get("POST", SymbolPath+"favicon.svg").Code; c != http.StatusMethodNotAllowed {
		t.Fatalf("POST → %d", c)
	}
}

// A backend that hangs is waited for backendWait, then left out: the page
// still comes, with what the others had.
func TestFamilyPagesDoNotWaitForAHangingBackend(t *testing.T) {
	old := backendWait
	backendWait = 200 * time.Millisecond
	defer func() { backendWait = old }()
	release := make(chan struct{})
	hang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer hang.Close()
	defer close(release)
	cal := &caldav.Client{URL: hang.URL, User: "homes", Password: "pw", Loc: berlin(t)}
	nd := notesDir(t, map[string]time.Duration{"Einkaufsliste": time.Hour})
	for _, p := range []struct {
		page func(StartConfig) http.HandlerFunc
		path string
		want string
		says string
	}{{Kalender, "/kalender", "<h1>Kalender</h1>", "Der Kalender antwortet gerade nicht."}} {
		began := time.Now()
		code, body, _ := familyPage(t, p.page, StartConfig{Calendar: cal, Notes: nd, Module: kalenderModule(t)}, "GET", p.path, "")
		if took := time.Since(began); took > 3*time.Second || code != 200 {
			t.Fatalf("%s: %d after %v", p.path, code, took)
		}
		mustContain(t, body, p.want)
		mustNotContain(t, body, "keine Termine", "Keine Termine", "Erinnerungen")
		// haus#12, haus#33: each page says it, once, in a plain line
		if n := strings.Count(body, p.says); n != 1 {
			t.Fatalf("%s: the calendar said %d times:\n%s", p.path, n, body)
		}
	}
}

// mustNotLeak: a backend that does not answer is never named on a family
// page, nor is its error or where it lives (laib ADR 0021). The log has
// them.
func mustNotLeak(t *testing.T, body string, extra ...string) {
	t.Helper()
	mustNotContain(t, body, append([]string{"boom", "HA 500", "500", "401", "Anmeldung abgelehnt", "HTTP", "class=rot",
		"connection refused", "no such file", "openat", "Home Assistant", "Radicale", "CalDAV", "CardDAV", "WebSocket",
		"127.0.0.1", "localhost", "registry"}, extra...)...)
}

// host is a backend's host and port, from its URL.
func host(u string) string { return strings.TrimPrefix(u, "http://") }

// named sets the assistant's name for one test, as Laib's HOMES_ASSISTANT would.
func named(t *testing.T, name string) {
	t.Helper()
	assistent.Set(name, "")
	t.Cleanup(func() { assistent.Set("", "") })
}
