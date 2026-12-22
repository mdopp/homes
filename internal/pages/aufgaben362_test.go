package pages

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/plugin"
	"github.com/mdopp/homes/internal/warten"
)

// laib362 is a Laib after laib#1195: the tasks with the keys the box waits
// for, two decisions waiting. old: a Laib before it, no schluessel.
func laib362(t *testing.T, old bool) *laib.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params struct {
				Name string         `json:"name"`
				Args map[string]any `json:"arguments"`
			} `json:"params"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		text := "[]"
		switch req.Params.Name {
		case "laib_aufgabe":
			text = `{"offen":6,"faellig":0,"aufgaben":[
 {"id":20,"titel":"Zweite Festplatte einbauen","warum":"Anleitung: https://laib.box.test/hilfe/platte.","fuer":"admins"},
 {"id":21,"titel":"Post-Passwort eintragen","fuer":"admins","weg":{"schluessel":"WHO_MAIL","link":"https://laib.box.test/schluessel?name=WHO_MAIL"}},
 {"id":22,"titel":"Später erst","fuer":"admins","erinnern":"2099-01-01"},
 {"id":23,"titel":"Für alle","fuer":"alle"},
 {"id":24,"titel":"Bens Sache","fuer":"person:ben","weg":{"seite":"/netzlaufwerk"}},
 {"id":25,"titel":"Discogs-Schlüssel","fuer":"person:ben","weg":{"schluessel":"DISCOGS","link":"https://laib.box.test/schluessel?name=DISCOGS"}}]`
			if !old {
				text += `,"schluessel":[{"name":"WHO_MAIL","dienst":"whoami","label":"Whoami: Post","warum":"Damit whoami Post liest.","link":"https://laib.box.test/schluessel?name=WHO_MAIL","aufgabe":21},
 {"name":"ARCHIV_IMAP","dienst":"archiv-anna","label":"Archiv: Postfach","link":"https://laib.box.test/schluessel?name=ARCHIV_IMAP"}]`
			}
			text += "}"
		case "laib_inbox":
			text = `[{"id":1,"status":"open"},{"id":2,"status":"open"}]`
		}
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": text}}}})
	}))
	t.Cleanup(srv.Close)
	return &laib.Client{URL: srv.URL, Token: "t"}
}

// archiv362 is anna's archive as a plugin (homes ADR 0003): its contract
// at /homes/v1 for her key and her name alone, answer its JSON; old: an
// archive before the contract (404). It counts who asked.
func archiv362(t *testing.T, old bool, answer *string) (plugin.Instance, *int) {
	t.Helper()
	asked := new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == plugin.Path2 { // a contract-1 archive: Homes falls back to v1
			http.NotFound(w, r)
			return
		}
		*asked++
		if old || r.URL.Path != plugin.Path || r.Header.Get(plugin.Header) != "anna-geheim" || r.URL.Query().Get("person") != "anna" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(*answer))
	}))
	t.Cleanup(srv.Close)
	return plugin.Instance{Plugin: "archiv", Person: "anna", URL: srv.URL, Key: "anna-geheim"}, asked
}

// fragen362 is the archive's answer with its vault open: three questions as one row.
const fragen362 = `{"vertrag":1,"name":"Archiv","icon":"archiv","link":"https://archiv.box.test/tresor","aufgaben":[` +
	`{"id":"fragen","titel":"Im Archiv: 3 Fragen offen","warum":"Wer zu wem gehört: dein Archiv fragt nach.","link":"https://archiv.box.test/tresor"}]}`

// cfg362 is a box where anna's and clara's archives are registered;
// clara's does not answer.
func cfg362(t *testing.T, old bool) StartConfig {
	answer := fragen362
	anna, _ := archiv362(t, old, &answer)
	l := laib362(t, old)
	return StartConfig{Laib: l, LaibURL: "https://laib.box.test", PublicURL: "https://www.box.test",
		Wartet:  &warten.Quellen{Laib: l, LaibURL: "https://laib.box.test", HomesURL: "https://www.box.test"},
		Plugins: plugin.Open([]plugin.Instance{anna, {Plugin: "archiv", Person: "clara", URL: "http://127.0.0.1:1", Key: "clara-geheim"}}, "")}
}

// zeitTeil is „Wenn du mal Zeit hast“ of the page, "" without it.
func zeitTeil(body string) string {
	i := strings.Index(body, `<details class="karte zeit">`)
	if i < 0 {
		return ""
	}
	s, _, _ := strings.Cut(body[i:], "<details class=weggelegt>")
	return s
}

// Owner 2026-12-22: „nur noch eine Stelle, ‚Für dich‘“. Per viewer: what
// waits for a decision with the one number, the rest folded, without a
// number, what protects the data first, three at once and the others
// behind „Alle anzeigen“. The owner (an admin, with an archive) sees all of
// it; an admin who is not the owner the box's but not anna's archive;
// another person only theirs and the household's. A key leads to its form
// on Laib's page and back; a task that waits for a key is one row with it;
// Laib's addresses are links; what was put off lies under „Weggelegt“.
func TestFuerDichPerViewer(t *testing.T) {
	cfg := cfg362(t, false)
	_, owner, _ := familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, "anna", "family,admins")
	mustContain(t, section(t, owner, "entscheiden"), "Entscheiden <span class=orange data-anzahl>2</span>", `href="https://laib.box.test/inbox#1">Entscheiden</a>`)
	zeit := zeitTeil(owner)
	back := "&amp;zurueck=https%3A%2F%2Fwww.box.test%2Ffuer-dich"
	mustContain(t, zeit, `<b>Whoami: Post</b><p>Damit whoami Post liest.</p>`, `<a class=haupt href="https://laib.box.test/schluessel?name=WHO_MAIL`+back+`">Schlüssel eintragen</a>`,
		`<b>Archiv: Postfach</b><p>Ohne ihn wartet archiv-anna.</p>`, `<a class=haupt href="https://archiv.box.test/tresor">Archiv öffnen</a>`,
		` id=aufgabe-20><b>Zweite Festplatte einbauen</b><p>Anleitung: <a href="https://laib.box.test/hilfe/platte">https://laib.box.test/hilfe/platte</a>.</p>`, ` id=aufgabe-23><b>Für alle</b>`)
	mustNotContain(t, zeit, "Post-Passwort eintragen", "Später erst", "data-anzahl", "orange")
	mustNotContain(t, owner, "Bens Sache", "Discogs-Schlüssel")
	oben, alle, _ := strings.Cut(zeit, "<details class=alle><summary>Alle anzeigen</summary>")
	if strings.Count(oben, "<li ") != 3 || strings.Count(alle, "<li ") != 2 {
		t.Errorf("three at once, the rest behind Alle anzeigen:\n%s", zeit)
	}
	before(t, zeit, "Zweite Festplatte", "Whoami") // what protects the data first
	before(t, zeit, "Whoami", "Im Archiv")
	before(t, zeit, "Im Archiv", "Für alle")
	_, weg, _ := strings.Cut(owner, "<details class=weggelegt>")
	mustContain(t, weg, "<span>Später erst</span>", "Zurückholen</button>")

	_, admin, _ := familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, "clara", "family,admins")
	mustContain(t, admin, "Whoami: Post", "Zweite Festplatte einbauen", "Für alle", "data-anzahl>2<") // her own archive never answered: no row, no line
	mustNotContain(t, admin, "3 Fragen offen", "Im Archiv", "Bens Sache")

	_, ben, _ := familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, "ben", "family")
	mustContain(t, ben, "Gerade gibt es nichts zu entscheiden.", `<a class=haupt href="/netzlaufwerk">Ansehen</a>`, "Für alle", "<b>Discogs-Schlüssel</b>")
	mustNotContain(t, ben, "data-anzahl", "Whoami", "Archiv: Postfach", "Im Archiv", "Zweite Festplatte", "Später erst")
	before(t, ben, "Discogs-Schlüssel", "Bens Sache") // a key before setup

	// Start: the one row, its number the decisions' alone
	for _, p := range []string{"anna", "clara"} {
		_, start, _ := familyPageAs(t, Start, cfg, "GET", StartBoxPath, p, "family,admins")
		mustContain(t, start, `<a class="karte aufgaben-zeile" href=/fuer-dich><span class=was><b>Für dich</b><span class=naechste>2 Freigaben</span></span><span class="zahl dringend" data-anzahl>2</span></a>`)
		mustNotContain(t, start, "Zweite Festplatte", "Whoami", "Aufgaben offen", "Wartet auf dich")
	}
	_, start, _ := familyPageAs(t, Start, cfg, "GET", StartBoxPath, "ben", "family")
	mustContain(t, start, `<span class=naechste>Nichts zu entscheiden</span></span></a>`)
	mustNotContain(t, start, "data-anzahl", "Freigabe")
}

// „Erledigt“ is there only where nobody can measure it: a task Laib checks
// itself (fertig_wenn) leads there instead; a setup and a page lead there.
func TestErledigtNurWoNiemandMisst(t *testing.T) {
	knopf := func(a aufgabe) string { return zeitZeilen(func(id string) string { return id }, []aufgabe{a}) }
	mustContain(t, knopf(aufgabe{titel: "Platte einstecken", laib: 4}), "<button class=haupt data-laeuft=\"erledigt.laeuft\">erledigt</button>")
	mustNotContain(t, knopf(aufgabe{titel: "Platte einstecken", laib: 4, fertigWenn: "status platte"}), "erledigt")
	b := knopf(aufgabe{titel: "Platte einstecken", laib: 4, fertigWenn: "status platte", href: "https://laib.box.test/#aufgabe-4", extern: "In Laib öffnen"})
	mustContain(t, b, `<a class=haupt href="https://laib.box.test/#aufgabe-4">In Laib öffnen</a>`)
	mustNotContain(t, b, "erledigt")
}

// A Laib before laib#1195 (the box's v2.24.0) and an archive before the
// plugin contract: no key rows, no tasks, no quiet line, no error.
func TestFuerDichWithAnOlderLaib(t *testing.T) {
	cfg := cfg362(t, true)
	_, body, _ := familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, "anna", "family,admins")
	mustContain(t, body, "Zweite Festplatte einbauen")
	mustNotContain(t, body, "Archiv: Postfach", "Im Archiv", "Archiv", "lassen sich gerade nicht lesen", "Whoami", "antwortet gerade nicht")
	_, start, _ := familyPageAs(t, Start, cfg, "GET", StartBoxPath, "anna", "family,admins")
	mustNotContain(t, start, "Archiv: Postfach")
	mustContain(t, start, "2 Freigaben")
}

// /napi/einrichtung carries the same rows (homes#362): each with its whole
// address, what protects the data, keys and questions before the rest, none urgent; an admin's
// rows for whom Homes saw among the admins, another person's own only.
func TestAppListeIsThePageList(t *testing.T) {
	cfg := cfg362(t, false)
	cfg.Einrichtung = &einrichten.Quellen{Module: modulListe(t), Admins: einrichten.OpenAdmins(t.TempDir())}
	liste := AppListe(cfg)
	names := func(zs []einrichten.Zeile) (out []string) {
		for _, z := range zs {
			out = append(out, z.Name)
		}
		return out
	}
	if got := names(liste(context.Background(), "anna")); strings.Contains(strings.Join(got, " "), "schluessel-WHO_MAIL") {
		t.Fatalf("anna not seen as an admin yet: %v", got)
	}
	familyPageAs(t, Start, cfg, "GET", "/start", "anna", "family,admins") // a page seen with Authelia's admins
	zs := liste(context.Background(), "anna")
	if got := strings.Join(names(zs), " "); got != "aufgabe-20 schluessel-WHO_MAIL schluessel-ARCHIV_IMAP plugin-archiv-fragen aufgabe-23" {
		t.Fatalf("the owner's rows: %s", got)
	}
	if z := zs[1]; !strings.HasPrefix(z.Link, "https://laib.box.test/schluessel?name=WHO_MAIL") || !z.Vorn || z.Titel != "Whoami: Post" {
		t.Errorf("%+v", z)
	}
	if z := zs[4]; z.Link != "https://www.box.test/fuer-dich#aufgabe-23" || z.Vorn {
		t.Errorf("%+v", z)
	}
	for _, z := range zs { // orange is what waits for a decision, never one of these (owner 2026-12-22)
		if z.Dringend {
			t.Errorf("%s: dringend", z.Name)
		}
	}
	if got := strings.Join(names(liste(context.Background(), "ben")), " "); got != "aufgabe-25 aufgabe-23 aufgabe-24" {
		t.Errorf("ben's rows: %s", got)
	}
	familyPageAs(t, Start, cfg, "GET", "/start", "anna", "family") // no longer an admin
	if got := names(liste(context.Background(), "anna")); strings.Contains(strings.Join(got, " "), "schluessel-WHO_MAIL") {
		t.Errorf("anna's admin rows stayed: %v", got)
	}
}

// The orphans have a way in (homes#362): Scannen and, for an admin while
// there are any, Scans zuordnen on Dokumente; the answers on Kontakte.
func TestDokumenteLeadsToScannenAndZuordnen(t *testing.T) {
	body := scanPage(t, &scanLaib{status: map[string]any{"zustand": "bereit", "scanner": true}}, "family")
	mustContain(t, body, `<a class=knopf href=#scannen>Scannen</a>`, `id=scannen`)
	before(t, body, "href=#scannen", "id=scannen")
	mustNotContain(t, scanPage(t, &scanLaib{unset: true}, "family"), "href=#scannen")

	_, cfg := zuordnenCfg()
	cfg.DocumentsMail = "dokumente@box.test"
	_, admin, _ := familyPage(t, Dokumente, cfg, "GET", DokumentePath, "family,admins")
	mustContain(t, admin, `<a class=knopf href=/dokumente/zuordnen>Scans zuordnen (1)</a>`)
	_, fam, _ := familyPage(t, Dokumente, cfg, "GET", DokumentePath, "family")
	mustNotContain(t, fam, "zuordnen")
}

// archiv ADR 0001 §4, homes ADR 0003: the archive's tasks are its owner's
// only. Handed over while her vault was open, they stay with their text
// while it is locked („Stand: gestern“), on „Für dich“ and in
// the app; a key among the keys, the questions among the questions. ben
// (family) and clara (an admin) never see them, and Homes does not even
// ask anna's archive for them. The archive silent: the same rows and one
// quiet line.
func TestPluginAufgabenOnlyForItsPerson(t *testing.T) {
	gestern := time.Date(2026, 11, 11, 20, 0, 0, 0, time.UTC)
	jetzt := gestern
	answer := `{"vertrag":1,"name":"Archiv","icon":"archiv","link":"https://archiv.box.test/tresor","aufgaben":[` +
		`{"id":"schluessel","titel":"Im Archiv fehlt ein Schlüssel","warum":"Ohne ihn kommt nicht alles in dein Archiv.","link":"https://archiv.box.test/tresor/quellen","art":"schluessel"},` +
		`{"id":"frage-1a2b","titel":"Wie steht Ben zu Clara?","warum":"Vorschlag, weil beide denselben Nachnamen haben."},` +
		`{"id":"pflege","titel":"4 Dinge zum Aufräumen im Archiv","link":"https://archiv.box.test/tresor/pflege"}]}`
	anna, asked := archiv362(t, false, &answer)
	cfg := cfg362(t, false)
	cfg.Plugins = plugin.Open([]plugin.Instance{anna}, filepath.Join(t.TempDir(), "plugins.json"))
	cfg.Plugins.Now = func() time.Time { return jetzt }
	cfg.Now, cfg.Loc = func() time.Time { return gestern.Add(14 * time.Hour) }, time.UTC
	cfg.Plugins.Lesen(context.Background(), "anna")                                                  // handed over yesterday, the vault open
	answer = `{"vertrag":1,"name":"Archiv","icon":"archiv","link":"https://archiv.box.test/tresor"}` // locked now: no tasks to say
	jetzt = gestern.Add(14 * time.Hour)

	_, page, _ := familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, "anna", "family")
	offen := zeitTeil(page)
	mustContain(t, offen, "<b>Im Archiv fehlt ein Schlüssel</b>", `href="https://archiv.box.test/tresor/quellen"`,
		"<b>Wie steht Ben zu Clara?</b>", "Stand: gestern · Vorschlag, weil",
		"<b>4 Dinge zum Aufräumen im Archiv</b>", `href="https://archiv.box.test/tresor/pflege"`)
	mustNotContain(t, page, "antwortet gerade nicht")
	before(t, offen, "fehlt ein Schlüssel", "Wie steht Ben")
	before(t, offen, "Wie steht Ben", "Für alle")
	_, start, _ := familyPageAs(t, Start, cfg, "GET", StartBoxPath, "anna", "family")
	mustContain(t, start, "Nichts zu entscheiden")
	if *asked != 3 {
		t.Fatalf("anna's archive asked %d times for one hand-over and anna's two pages", *asked)
	}
	_, mehr, _ := familyPageAs(t, Start, cfg, "GET", "/start", "anna", "family")
	mustContain(t, mehr, `href="https://archiv.box.test/tresor"`, ">Archiv<")

	for _, v := range [][2]string{{"ben", "family"}, {"clara", "family,admins"}} {
		_, page, _ := familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, v[0], v[1])
		_, start, _ := familyPageAs(t, Start, cfg, "GET", StartBoxPath, v[0], v[1])
		_, mehr, _ := familyPageAs(t, Start, cfg, "GET", "/start", v[0], v[1])
		mustNotContain(t, page+start+mehr, "Im Archiv", "Aufräumen", "/tresor", "Wie steht", ">Archiv<")
	}
	cfg.Einrichtung = &einrichten.Quellen{Module: modulListe(t), Admins: einrichten.OpenAdmins(t.TempDir())}
	for _, z := range AppListe(cfg)(context.Background(), "ben") {
		if strings.HasPrefix(z.Name, "plugin-") {
			t.Errorf("ben's app has anna's %+v", z)
		}
	}
	if *asked != 3 {
		t.Errorf("anna's archive asked for another viewer: %d", *asked)
	}

	answer = "kaputt" // the archive breaks: what it handed over stays, one quiet line, nothing breaks
	_, page, _ = familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, "anna", "family")
	mustContain(t, page, "<p class=gelb role=status>Archiv antwortet gerade nicht.</p>", "Wie steht Ben zu Clara?", "Stand: gestern")
	_, mehr, _ = familyPageAs(t, Start, cfg, "GET", "/start", "anna", "family")
	mustContain(t, mehr, "Archiv antwortet gerade nicht.")
}
