package main

import (
	"context"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/party"
)

// alleSite is a box with everything set, so every route is there.
func alleSite(t *testing.T) site {
	t.Helper()
	s, _ := switched(t, leafSite(t), "")
	s.rundgangToken, s.archive = "rundgang", map[string]napi.ArchivIntern{"anna": {URL: "http://127.0.0.1:1", Secret: "archiv"}}
	s.antworten, s.kontaktURL = &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), "k.json")}, "https://kontakt.box.test"
	s.zuordnen = openZuordnen(filepath.Join(t.TempDir(), "zuordnen.json"), "bote")
	s.napi.AppsURL = "https://apps.box.test"
	s.napi.Party = &party.Client{URL: "http://127.0.0.1:1", Key: "k"}
	s.hh.Wuensche.Regale = &discogs.Regale{App: &discogs.App{Key: "k", Secret: "s"}, Dir: t.TempDir()}
	s.dataDir = t.TempDir()
	s.anzeigen = anzeigenOf(s.dataDir) // a display's own door (homes#637)
	s.fotosTuer = "https://photos.x.home"
	s.zertifikate = zertifikateOf(s.dataDir, s.fotosTuer) // the photos from anywhere (ADR 0013)
	s.napi.Tags = tagDienst(s.napi.HA, s.ops, nil, s.dataDir)
	t.Setenv("HOMES_MESSEN_TOKEN", "messen")
	messenAnschliessen(&s)
	s.haPublic = "https://home.box.test"
	t.Setenv("HOMES_SETUP", "on") // ADR 0016
	return s
}

// familyMux is the pages' routes without their guard: which pattern answers.
func familyMux(s site) *http.ServeMux {
	mux := http.NewServeMux()
	for _, r := range seiten(s) {
		mux.Handle(r.Muster, r.Handler)
	}
	return mux
}

// Every route Homes serves, by class (tabelle, napi.Routen), and each class
// kept on each of its routes: asked wrongly, a route refuses before its
// handler. A new route, or one whose class changed, differs from the golden
// file until it is written again (UPDATE_GOLDEN=1): the pull request shows
// who may ask it. „offen“ is what anyone reaches: keep it short.
func TestEveryRouteKeepsItsClass(t *testing.T) {
	s := alleSite(t)
	h, all := routes(s), append(tabelle(s), napi.Routen(s.napi)...)
	var lines []string
	ask := func(muster, method string, hdr ...string) int {
		req := beispiel(muster)
		if method != "" {
			req = httptest.NewRequest(method, req.URL.Path, strings.NewReader(""))
		}
		for i := 0; i < len(hdr); i += 2 {
			req.Header.Set(hdr[i], hdr[i+1])
		}
		rec := httptest.NewRecorder()
		ctx, cancel := context.WithTimeout(t.Context(), time.Second) // a stream let through ends, and is seen
		defer cancel()
		h.ServeHTTP(rec, req.WithContext(ctx))
		return rec.Code
	}
	caddy := []string{"X-Homes-Proxy", s.proxySecret, "Remote-User", "anna", "Remote-Groups", "family"}
	admin := append(slices.Clone(caddy[:4]), "Remote-Groups", "family,admins")
	for _, r := range all {
		lines = append(lines, string(r.Klasse)+" "+r.Muster)
		is := func(what string, got int, want ...int) {
			if !slices.Contains(want, got) {
				t.Errorf("%s %s: %s → %d, want %v", r.Klasse, r.Muster, what, got, want)
			}
		}
		switch r.Klasse {
		case modul.Person, modul.Admin:
			for _, m := range []string{"GET", "POST"} {
				is(m+" without the proxy secret", ask(r.Muster, m, "Remote-User", "anna", "Remote-Groups", "admins", "Sec-Fetch-Site", "same-origin"), 403)
				is(m+" by nobody", ask(r.Muster, m, "X-Homes-Proxy", s.proxySecret, "Sec-Fetch-Site", "same-origin"), 403)
			}
			for _, site := range []string{"cross-site", "same-site", "none"} {
				is("a change from "+site, ask(r.Muster, "POST", append(admin, "Sec-Fetch-Site", site)...), 403)
			}
			if r.Klasse == modul.Admin {
				is("a family member looks", ask(r.Muster, "GET", caddy...), http.StatusSeeOther)
				is("a family member changes", ask(r.Muster, "POST", append(caddy, "Sec-Fetch-Site", "same-origin")...), 403)
			} else if strings.HasPrefix(r.Muster, "/box") {
				t.Errorf("%s is the Box's: the admins'", r.Muster)
			}
		case modul.Geraet:
			is("without a device", ask(r.Muster, ""), 401)
			is("with an unknown one", ask(r.Muster, "", "Authorization", "Bearer homes_device_x"), 401)
			is("signed in through Caddy", ask(r.Muster, "", admin...), 401)
		case modul.Intern:
			for _, x := range [][]string{{"X-Homes-Proxy", s.proxySecret}, {"X-Forwarded-For", "192.168.1.5"}, {"X-Forwarded-Host", "www.box.test"}, {"Remote-User", "anna"}} {
				is("through the public route: "+x[0], ask(r.Muster, "POST", append(x, "Authorization", "Bearer bote")...), 403)
			}
			is("without its key", ask(r.Muster, "POST"), 401)
		case modul.Offen:
		default:
			t.Errorf("%s has no class", r.Muster)
		}
	}
	slices.Sort(lines)
	golden(t, "testdata/routen_klassen.golden", strings.Join(lines, "\n")+"\n")
}

// A route registered anywhere but in the places that mount the tables would
// have no guard and no line in the golden file. The third is a guest's list
// (gastWege), below their link only: TestGastHatNurSeineWege holds it. The last
// is a child's list, which serves nothing (kindMux).
func TestRoutesAreMountedInOnePlace(t *testing.T) {
	re, got := regexp.MustCompile(`\.Handle(Func)?\(`), map[string]int{}
	for _, dir := range []string{".", "../../internal"} {
		filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || strings.Contains(p, "fake/") {
				return err
			}
			b, err := os.ReadFile(p)
			if n := len(re.FindAll(b, -1)); n > 0 {
				got[filepath.ToSlash(p)] = n
			}
			return err
		})
	}
	if want := map[string]int{"main.go": 1, "../../internal/napi/napi.go": 1, "../../internal/pages/gast_napi.go": 2, "../../internal/pages/kind.go": 1}; !maps.Equal(got, want) {
		t.Errorf("routes are mounted in %v, want only %v: a route belongs in tabelle, seiten, or a module's Gruppen", got, want)
	}
}

// napiProben are a request for each /napi pattern Homes has ever served,
// and some it never did.
var napiProben = []string{
	"GET /napi/assistent", "GET /napi/app", "GET /napi/persona", "GET /napi/box/home", "GET /napi/box/services",
	"GET /napi/box/approvals", "GET /napi/box/upgrades", "POST /napi/box/services/homes/operate",
	"POST /napi/box/approvals/1/approve", "POST /napi/box/approvals/1/deny", "GET /napi/kann", "POST /napi/kann/anfordern",
	"GET /napi/whoami", "GET /napi/portal/events", "POST /napi/portal/watch", "POST /napi/ha/call", "GET /napi/portal/state",
	"GET /napi/portal/entity-history", "GET /napi/portal/active", "GET /napi/portal/camera/camera.tuer/snapshot",
	"GET /napi/portal/start/addable", "GET /napi/portal/favorites", "GET /napi/portal/energy", "GET /napi/defs/tool",
	"POST /napi/action-callback", "GET /napi/portal/tasks", "GET /napi/portal/contacts",
	"POST /napi/upload", "POST /napi/musik", "GET /napi/sicherung/stand", "POST /napi/sicherung/fehlend",
	"POST /napi/sicherung/uploads", "HEAD /napi/sicherung/uploads/x1", "PATCH /napi/sicherung/uploads/x1",
	"GET /napi/sicherung/schluessel", "GET /napi/sicherung/letzte", "GET /napi/sicherung/letzte/whatsapp/a/b.jpg",
	"HEAD /napi/sicherung/letzte/whatsapp/a/b.jpg", "POST /napi/merken", "POST /napi/kontakte", "GET /napi/gemeinsam/kontakte",
	"GET /napi/gemeinsam/kalender", "GET /napi/standort", "POST /napi/standort", "POST /napi/standort/import",
	"HEAD /napi/standort/import/x1", "PATCH /napi/standort/import/x1", "GET /napi/standort/import/x1",
	"GET /napi/auftraege", "POST /napi/auftraege", "POST /napi/auftraege/diktat", "GET /napi/auftraege/t_1",
	"POST /napi/auftraege/t_1/nachricht", "POST /napi/auftraege/t_1/anhang", "GET /napi/auftraege/t_1/anhang/a1",
	"POST /napi/auftraege/t_1/los", "POST /napi/auftraege/t_1/anhalten", "POST /napi/auftraege/t_1/brief", "DELETE /napi/auftraege/t_1",
	"POST /napi/sprechen", "POST /napi/sprechen/hoeren", "GET /napi/sprechen",
	"POST /napi/netzlaufwerk", "GET /napi/einkauf", "POST /napi/einkauf", "GET /napi/rezepte", "POST /napi/wuensche", "GET /napi/musik", "POST /napi/musik/datei", "GET /napi/gesehen", "POST /napi/gesehen",
	"GET /napi/discogs", "POST /napi/discogs", "POST /napi/platte", "POST /napi/platte/dazu", "GET /napi/platte/bild",
	"GET /napi/gibtsnicht", "DELETE /napi/kann", "GET /napi/upload", "GET /napi/ha/call",
}

// routeTable is, for each probe, the pattern a mux answers it with ("-":
// none).
func routeTable(mux *http.ServeMux, proben []string) string {
	var b strings.Builder
	for _, p := range proben {
		method, path, _ := strings.Cut(p, " ")
		_, pattern := mux.Handler(httptest.NewRequest(method, path, nil))
		if pattern == "" {
			pattern = "-"
		}
		b.WriteString(p + " → " + pattern + "\n")
	}
	return b.String()
}

// routeBoxes are the boxes the route tables are taken on: every module,
// each module off in turn, fullSite, a box with nothing, and one without a
// music inbox but with Discogs.
func routeBoxes(t *testing.T) ([]string, []site) {
	t.Helper()
	full, _, _ := fullSite(t)
	full.napi.AppsURL = "https://apps.box.test" // the area „apps“ (laib Ablauf L-164): /apps on this box only
	ohne := leafSite(t)
	ohne.musik = ""
	ohne.hh.Wuensche.Regale = &discogs.Regale{App: &discogs.App{Key: "k", Secret: "s"}, Dir: t.TempDir()}
	ohne.napi.Haushalt.Wuensche = ohne.hh.Wuensche
	names, boxes := []string{"alles", "fullSite", "nichts", "ohne-eingang"}, []site{leafSite(t), full, testSite(t), ohne}
	for _, m := range katalog(leafSite(t)) {
		names, boxes = append(names, "ohne "+m.Name), append(boxes, leafSite(t))
	}
	for i := range boxes {
		aus := ""
		if n, ok := strings.CutPrefix(names[i], "ohne "); ok {
			aus = n
		}
		boxes[i], _ = switched(t, boxes[i], aus)
	}
	return names, boxes
}

// TestTheNapiRoutesAreAsTheyWere locks which pattern answers each /napi
// request on each box (homes#243: the route groups must not change it).
// UPDATE_GOLDEN=1 writes the file.
func TestTheNapiRoutesAreAsTheyWere(t *testing.T) {
	names, boxes := routeBoxes(t)
	var b strings.Builder
	for i, s := range boxes {
		b.WriteString("== " + names[i] + "\n" + routeTable(napi.Handler(s.napi).(*http.ServeMux), napiProben))
	}
	golden(t, "testdata/routen_napi.golden", b.String())
}

// golden compares got with the file, UPDATE_GOLDEN=1 writes it.
func golden(t *testing.T, file, got string) {
	t.Helper()
	if os.Getenv("UPDATE_GOLDEN") != "" {
		os.WriteFile(file, []byte(got), 0o644)
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s differs:\n%s", file, lineDiff(string(want), got))
	}
}

// beispiel is a request for a pattern: its method (GET without one) and
// its path with each wildcard a word.
func beispiel(muster string) *http.Request {
	method, path, ok := strings.Cut(muster, " ")
	if !ok {
		method, path = "GET", muster
	}
	path = regexp.MustCompile(`\{[^}]*\}`).ReplaceAllString(path, "x1")
	return httptest.NewRequest(method, path, nil)
}

// ADR 0001 §8: every route a module declares is served, under its own
// pattern, with everything on; each group is a module of the catalog;
// the modules with /napi paths (§7) have them; and a module off keeps
// only the answers released apps rely on (§4: sicherung, standort,
// konto, kontakte answer 503), or nothing.
func TestEveryDeclaredNapiRouteIsServed(t *testing.T) {
	s, l := switched(t, leafSite(t), "")
	mux := napi.Handler(s.napi).(*http.ServeMux)
	gs := napi.Gruppen(s.napi)
	for name, rs := range gs {
		if !l.An(name) {
			t.Errorf("group %q is no module that is on", name)
		}
		for _, r := range rs {
			if _, p := mux.Handler(beispiel(r.Muster)); p != r.Muster {
				t.Errorf("%s declares %q, served as %q", name, r.Muster, p)
			}
		}
	}
	for _, name := range []string{"geraete", "energie", "kontakte", "konto", "notizen", "dokumente", "sicherung", "standort"} {
		if len(gs[name]) == 0 {
			t.Errorf("%s has no /napi route", name)
		}
	}
	// a module off keeps the paths released apps read an answer from: 503
	// in words (sicherung, standort, konto, kontakte) or Merken's 404 sentence
	aus := map[string][]string{"sicherung": nil, "standort": nil, "konto": nil, "kontakte": {"POST /napi/kontakte"}, "notizen": {"POST /napi/merken"}}
	for name := range gs {
		off, _ := switched(t, leafSite(t), name)
		var got []string
		for _, r := range napi.Gruppen(off.napi)[name] {
			got = append(got, r.Muster)
		}
		want, ok := aus[name]
		if want == nil && ok {
			for _, r := range gs[name] {
				want = append(want, r.Muster)
			}
		}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s off declares %v, want %v", name, got, want)
		}
	}
}

// seitenProben are a request for each page pattern Homes has ever served,
// and some it never did.
var seitenProben = []string{
	"/start", "/start/box", "/start/spuren", "/start/anfordern", "/mehr", "/module/podcasts", "/fuer-dich", "/aufgaben", "/wartet",
	"/live", "/willkommen", "/adresse", "/adresse/vorschlagen", "/abmelden", "/schrift/geist.woff2", "/symbol/icon.svg",
	"/box", "/box/einladen", "/box/aufgaben", "/box/geraete", "/box/module", "/pair-device", "/healthz", "/",
	"/raeume", "/raeume/light.flur", "/medien", "/medien/radio", "/schalten", "/aktivierungswort", "/energie", "/energie/heute",
	"/kalender", "/kalender/verwalten", "/kalender/hinzufuegen", "/kalender/aendern", "/kalender/erinnerung/x1",
	"/kontakte/x1", "/notizen", "/notizen/x1.md", "/dokumente", "/dokumente/x1", "/scannen", "/scannen/trennblatt",
	"/einkauf", "/einkauf/rezepte", "/musik", "/discogs", "/discogs/zurueck", "/platte",
	"/platte/bild", "/podcasts", "/gesehen", "/musik-fuer-dich", "/musik-fuer-dich/bild", "/daten-sichern", "/nachrichten-sichern", "/standort", "/netzlaufwerk",
	"/sprechen", "/sprechen/hoeren", "/box/gaeste", "/gast/x1", "/gibtsnicht", "/kalender/gibtsnicht", "/auftraege/t_1", "/auftraege", "/apps",
}

// TestThePageRoutesAreAsTheyWere locks which pattern answers each page
// request on each box (homes#243). UPDATE_GOLDEN=1 writes the file.
func TestThePageRoutesAreAsTheyWere(t *testing.T) {
	names, boxes := routeBoxes(t)
	var b strings.Builder
	for i, s := range boxes {
		proben := make([]string, len(seitenProben))
		for j, p := range seitenProben {
			proben[j] = "GET " + p
		}
		b.WriteString("== " + names[i] + "\n" + routeTable(familyMux(s), proben))
	}
	golden(t, "testdata/routen_seiten.golden", b.String())
}

// ADR 0001 §8 for the pages: every page a module declares is served
// under its own pattern, each group is a module that is on, the modules
// with pages (§7) have them, and an off module's group is no more than
// what it serves while on (a page that says it is not set up, or nothing).
func TestEveryDeclaredPageIsServed(t *testing.T) {
	for _, box := range []string{"alles", "ohne-eingang"} {
		s, l := switched(t, leafSite(t), "")
		if box == "ohne-eingang" {
			s.musik = ""
			s.hh.Wuensche.Regale = &discogs.Regale{App: &discogs.App{Key: "k", Secret: "s"}, Dir: t.TempDir()}
		}
		mux, gs := familyMux(s), pages.Gruppen(familyOf(s))
		for name, rs := range gs {
			if !l.An(name) {
				t.Errorf("%s: group %q is no module that is on", box, name)
			}
			for _, r := range rs {
				if _, p := mux.Handler(beispiel(r.Muster)); p != r.Muster {
					t.Errorf("%s: %s declares %q, served as %q", box, name, r.Muster, p)
				}
			}
		}
		for _, name := range []string{"geraete", "energie", "sprechen", "kalender", "kontakte", "einkauf", "notizen", "dokumente",
			"gesehen", "sicherung", "standort", "netzlaufwerk"} {
			if len(gs[name]) == 0 {
				t.Errorf("%s: %s has no page", box, name)
			}
		}
	}
	on := pages.Gruppen(familyOf(leafSite(t)))
	for name := range on {
		off, _ := switched(t, leafSite(t), name)
		was := map[string]bool{}
		for _, r := range on[name] {
			was[r.Muster] = true
		}
		for _, r := range pages.Gruppen(familyOf(off))[name] {
			if !was[r.Muster] {
				t.Errorf("%s off declares %q, which it does not while on", name, r.Muster)
			}
		}
	}
}

// Apps (laib Ablauf L-164): /apps, the area an app without apps_url opens,
// leads to Laib's list at once; a box without the list does not serve it.
func TestAppsLeadsToLaibsList(t *testing.T) {
	s := leafSite(t)
	s.napi.AppsURL = "https://apps.box.test"
	req := httptest.NewRequest("GET", "/apps", nil)
	req.Header.Set("Remote-User", "anna")
	rec := httptest.NewRecorder()
	familyMux(s).ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "https://apps.box.test/" {
		t.Fatalf("/apps: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if _, p := familyMux(leafSite(t)).Handler(req); p == "/apps" {
		t.Fatal("/apps served without the list")
	}
}
