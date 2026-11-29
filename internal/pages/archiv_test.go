package pages

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/plugin"
)

// archivV2 is anna's archive on contract 2: its report (zu or offen), its
// live rows while offen, and the decisions it got.
type archivV2 struct {
	mu        sync.Mutex
	offen     bool
	down      bool
	whatsapp  string
	text      string // the first row's text
	entschied []string
}

func (a *archivV2) bericht() string {
	if a.offen {
		return `{"version":1,"stand":"2026-11-12T09:00:00Z","offen":true,"offen_bis":"2026-11-12T22:40:00Z","zeilen":[{"id":"nachrichten.whatsapp","zahl":` + a.whatsapp + `,"text":"` + a.text + `","stand":"2026-11-12T08:00:00Z"},{"id":"vorschlaege","zahl":12,"text":"Vorschläge aus deinem Archiv","stand":"2026-11-12T09:00:00Z"}]}`
	}
	return `{"version":1,"stand":"2026-11-12T09:00:00Z","offen":false,"zeilen":[{"id":"nachrichten.whatsapp","zahl":` + a.whatsapp + `,"text":"` + a.text + `","stand":"2026-11-12T08:00:00Z"},{"id":"sicherung.signal","datum":"2026-11-11","text":"Signal-Sicherung für ein neues Handy","stand":"2026-11-11T03:00:00Z"}]}`
}

var archivZeilen = []string{
	`{"id":"bez1","art":"beziehung","x":{"name":"Thomas Roth","haushalt":"h-t"},"y":{"name":"Anna Roth","haushalt":"h-anna"},"rolle":"partner","quelle":"nachrichten","warum":"https://archiv.box.test/tresor/kante?a=1&b=2"}`,
	`{"id":"tel1","art":"telefonbuch","x":{"name":"Thomas Roth","handy":"p-t"},"gruppe":"Kita","quelle":"gruppe"}`,
	`{"id":"nah1","art":"naehe","x":{"name":"Kim Berg"},"stufe":"sehr nah"}`, `{"id":"nah2","art":"naehe","x":{"name":"Uwe Alt"},"stufe":"nah","zuletzt":"seit Jahren"}`}

func (a *archivV2) server(t *testing.T) plugin.Instance {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.down || r.Header.Get(plugin.Header) != "anna-geheim" {
			http.Error(w, "nein", http.StatusBadGateway)
			return
		}
		switch r.URL.Path {
		case plugin.Path2:
			b := a.bericht()
			m := hmac.New(sha256.New, []byte("anna-geheim"))
			m.Write([]byte("archiv-bericht-1." + b))
			w.Write([]byte(`{"vertrag":2,"name":"Dein Archiv","icon":"archiv","link":"https://archiv.box.test/tresor","bericht":` + b + `,"zeichen":"` + base64.RawURLEncoding.EncodeToString(m.Sum(nil)) + `"}`))
		case plugin.Path2 + "/vorschlaege":
			if !a.offen {
				w.WriteHeader(http.StatusLocked)
				return
			}
			var zs []string
			for _, z := range archivZeilen {
				if strings.Contains(z, `"art":"`+r.URL.Query().Get("art")+`"`) {
					zs = append(zs, z)
				}
			}
			w.Write([]byte(`{"zeilen":[` + strings.Join(zs, ",") + `]}`))
		case plugin.Path2 + "/entscheiden":
			raw, _ := base64.RawURLEncoding.DecodeString(r.PostFormValue("d"))
			a.entschied = append(a.entschied, string(raw))
			w.Write([]byte(`{"ergebnis":{}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return plugin.Instance{Plugin: "archiv", Person: "anna", URL: srv.URL, Key: "anna-geheim"}
}

func archivConfig(t *testing.T, a *archivV2) (StartConfig, *davfake.Server, string) {
	cfg, dav := werIstWerConfig(t)
	dir := t.TempDir()
	cfg.Plugins = plugin.Open([]plugin.Instance{a.server(t)}, filepath.Join(dir, "plugins.json"))
	cfg.Archive, cfg.ArchivURL, cfg.PublicURL = map[string]bool{"anna": true}, "https://archiv.box.test", "https://www.box.test"
	cfg.Antworten = &kontaktantwort.Store{Path: filepath.Join(dir, kontaktantwort.Datei)}
	cfg.Familie.Dir, cfg.Loc = dir, berlin(t)
	return cfg, dav, dir
}

// The archive card (ADR 0005 §8) per viewer: anna's closed archive says
// what it offers, each only while open, what it did with its date and
// „seit dem letzten Mal“, what works without it, and „Archiv öffnen“ to
// the archive's opening, which comes back here; a row naming one of her
// contacts is refused. Ben and Carla (an admin) see no archive of anna's.
func TestArchivKarteProBetrachter(t *testing.T) {
	a := &archivV2{whatsapp: "252105", text: "WhatsApp-Nachrichten gesichert"}
	cfg, _, _ := archivConfig(t, a)
	rec := as(Archiv, cfg, ArchivPath, "anna", "anna@box.test")
	body := rec.Body.String()
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("not no-store")
	}
	mustContain(t, body, "<h1>Dein Archiv</h1>", "Abgeschlossen · Stand:", "Was dein Archiv für dich getan hat", "<b>252.105</b> WhatsApp-Nachrichten gesichert",
		"Signal-Sicherung für ein neues Handy vom 11.11.", "Nur wenn das Archiv offen ist", "Steht nahe und Lange nichts gehört", "Vorschläge fürs Telefonbuch",
		"Geht immer, auch ohne Archiv", `<a href="/familie">Familie</a>`,
		`<form method=get action="https://archiv.box.test/tresor"><input type=hidden name=zurueck value="https://www.box.test/meine-daten/archiv"><button data-laeuft="Öffnet dein Archiv …">Archiv öffnen</button></form>`)
	mustNotContain(t, body, "seit dem letzten Mal")
	a.whatsapp = "253345"
	mustContain(t, as(Archiv, cfg, ArchivPath, "anna", "anna@box.test").Body.String(), "<b>253.345</b> WhatsApp-Nachrichten gesichert <span class=k>+1.240 seit dem letzten Mal</span>")
	mustContain(t, as(MeineDaten, cfg, MeineDatenPath, "anna", "anna@box.test").Body.String(), "Was dein Archiv für dich getan hat", "Archiv öffnen")
	a.text = "Thomas Roth hat geschrieben"
	mustNotContain(t, as(Archiv, cfg, ArchivPath, "anna", "anna@box.test").Body.String(), "Thomas Roth hat")
	for _, viewer := range []*httptest.ResponseRecorder{as(Archiv, cfg, ArchivPath, "ben", "ben@box.test"), asAdmin(Archiv, cfg, ArchivPath),
		as(MeineDaten, cfg, MeineDatenPath, "ben", "ben@box.test"), asAdmin(MeineDaten, cfg, MeineDatenPath)} {
		mustNotContain(t, viewer.Body.String(), "WhatsApp-Nachrichten", "Archiv öffnen")
	}
}

// Open, the card says until when, links the lock, and its live part
// (Steht nahe, Lange nichts gehört, the waiting suggestions) comes after
// the page; closed meanwhile it says so, down it says so. Nothing of a
// live row is kept by Homes.
func TestArchivLive(t *testing.T) {
	a := &archivV2{whatsapp: "1", text: "WhatsApp-Nachrichten gesichert", offen: true}
	cfg, _, dir := archivConfig(t, a)
	mustContain(t, as(Archiv, cfg, ArchivPath, "anna", "anna@box.test").Body.String(), `Offen bis 23:40 · <a href="https://archiv.box.test/tresor">schließen</a>`,
		`data-nachladen="/meine-daten/archiv/live"`, "Archiv wird gefragt …", "antwortet nicht")
	rec := as(Archiv, cfg, ArchivLivePath, "anna", "anna@box.test")
	mustContain(t, rec.Body.String(), "<h3>Steht dir nahe</h3>", "Kim Berg <span class=k>sehr nah</span>", "<h3>Lange nichts gehört</h3>", "Uwe Alt <span class=k>seit Jahren</span>",
		`<a href="/kontakte/wer-ist-wer">1 Vorschlag aus deinem Archiv ›</a>`, `<a href="/kontakte/telefonbuch">1 Vorschlag fürs Telefonbuch ›</a>`, "Homes speichert davon nichts.")
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("the live part is not no-store")
	}
	for _, v := range []*httptest.ResponseRecorder{as(Archiv, cfg, ArchivLivePath, "ben", "ben@box.test"), asAdmin(Archiv, cfg, ArchivLivePath)} {
		mustNotContain(t, v.Body.String(), "Kim", "Uwe")
	}
	a.offen = false
	mustContain(t, as(Archiv, cfg, ArchivLivePath, "anna", "anna@box.test").Body.String(), "Das Archiv ist noch zu")
	a.down = true
	mustContain(t, as(Archiv, cfg, ArchivLivePath, "anna", "anna@box.test").Body.String(), "Dein Archiv antwortet nicht.")
	archivNichtsGemerkt(t, dir, "Kim", "Uwe", "seit Jahren", "Kita", "bez1")
}

// archivNichtsGemerkt: no file Homes wrote holds a live row's words.
func archivNichtsGemerkt(t *testing.T, dir string, worte ...string) {
	t.Helper()
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(p)
			for _, w := range worte {
				if strings.Contains(string(b), w) {
					t.Errorf("%s keeps %q", p, w)
				}
			}
		}
		return nil
	})
}

// The archive's suggestion in Wer ist wer?'s list, per viewer: anna sees
// it marked, with its source class and „Warum?“; Ja writes the relation
// into both household cards and tells the archive; Nein is kept as its id
// only and the row is gone. Ben and Carla get none of hers.
func TestWerIstWerArchiv(t *testing.T) {
	a := &archivV2{whatsapp: "1", text: "WhatsApp-Nachrichten gesichert", offen: true}
	cfg, dav, dir := archivConfig(t, a)
	cfg.Plugins.Lesen(context.Background(), "anna")
	mustContain(t, as(WerIstWer, cfg, WerIstWerPath, "anna", "anna@box.test").Body.String(), `data-nachladen="/kontakte/wer-ist-wer/archiv"`)
	body := as(WerIstWerArchiv, cfg, WerIstWerArchivPath, "anna", "anna@box.test").Body.String()
	mustContain(t, body, "Vorschlag aus deinem Archiv · aus euren Nachrichten", "<h2>Ist Thomas Roth Partner/in von Anna Roth?</h2>", `name=id value="bez1"`,
		`<button name=antwort value=ja data-laeuft="Trägt ein …">Ja</button>`, "Weiß ich nicht", `<a href="https://archiv.box.test/tresor/kante?a=1&amp;b=2">Warum? Im Archiv ansehen ›</a>`)
	for _, v := range []*httptest.ResponseRecorder{as(WerIstWerArchiv, cfg, WerIstWerArchivPath, "ben", "ben@box.test"), asAdmin(WerIstWerArchiv, cfg, WerIstWerArchivPath)} {
		mustNotContain(t, v.Body.String(), "Thomas", "bez1")
	}
	mustNotContain(t, as(WerIstWer, cfg, WerIstWerPath, "ben", "ben@box.test").Body.String(), "wer-ist-wer/archiv")
	if rec := antworteBei(WerIstWerArchiv(cfg), WerIstWerArchivPath, "ben", url.Values{"id": {"bez1"}, "antwort": {"ja"}}); rec.Code != http.StatusNotFound {
		t.Fatalf("ben answers anna's: %d", rec.Code)
	}
	rec := antworteBei(WerIstWerArchiv(cfg), WerIstWerArchivPath, "anna", url.Values{"id": {"bez1"}, "antwort": {"ja"}})
	if rec.Header().Get("Location") != WerIstWerPath+"?archiv=ja" {
		t.Fatalf("ja: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if card := dav.Objects()["/homes/haushalt-kontakte/h-t.vcf"]; !strings.Contains(card, "RELATED") || !strings.Contains(card, "h-anna") {
		t.Fatalf("the relation is not on Thomas' card:\n%s", card)
	}
	if len(a.entschied) != 1 || !strings.Contains(a.entschied[0], `"id":"bez1","antwort":"ja"`) {
		t.Fatalf("the archive was not told: %v", a.entschied)
	}
	mustContain(t, as(WerIstWer, cfg, WerIstWerPath+"?archiv=ja", "anna", "anna@box.test").Body.String(), "Eingetragen. Homes hat die Beziehung in dein Adressbuch geschrieben.")
	if rec := antworteBei(WerIstWerArchiv(cfg), WerIstWerArchivPath, "anna", url.Values{"id": {"bez1"}, "antwort": {"nein"}}); rec.Header().Get("Location") != WerIstWerPath+"?archiv=nein" {
		t.Fatalf("nein: %s", rec.Header().Get("Location"))
	}
	mustContain(t, as(WerIstWerArchiv, cfg, WerIstWerArchivPath, "anna", "anna@box.test").Body.String(), "Gerade schlägt dein Archiv nichts vor.")
	a.offen = false
	mustContain(t, as(WerIstWerArchiv, cfg, WerIstWerArchivPath, "anna", "anna@box.test").Body.String(), "12 Vorschläge warten in deinem Archiv", "Öffne dein Archiv, dann siehst du sie hier.")
	archivNichtsGemerkt(t, dir, "Kim", "Uwe", "Kita", "partner")
}

// Fürs Telefonbuch, live: anna ticks a line and Homes keeps it as a
// correction for her phone, then tells the archive; ben has no page;
// closed, the page says how to open the archive.
func TestTelefonbuchLive(t *testing.T) {
	a := &archivV2{whatsapp: "1", text: "WhatsApp-Nachrichten gesichert", offen: true}
	cfg, _, dir := archivConfig(t, a)
	cfg.Plugins.Lesen(context.Background(), "anna")
	rec := as(Telefonbuch, cfg, TelefonbuchPath, "anna", "anna@box.test")
	mustContain(t, rec.Body.String(), "<h1>Fürs Telefonbuch</h1>", `name=id value="tel1"> Thomas Roth: in die Gruppe „Kita“ <span class=k>aus einer gemeinsamen Gruppe</span>`,
		`<button name=tu value=nehmen data-laeuft="Überträgt …">Übernehmen</button>`)
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("not no-store")
	}
	if rec := as(Telefonbuch, cfg, TelefonbuchPath, "ben", "ben@box.test"); rec.Code != http.StatusSeeOther {
		t.Fatalf("ben: %d", rec.Code)
	}
	mustContain(t, antworteBei(Telefonbuch(cfg), TelefonbuchPath, "anna", url.Values{"tu": {"nehmen"}}).Header().Get("Location"), "m=nichts")
	loc := antworteBei(Telefonbuch(cfg), TelefonbuchPath, "anna", url.Values{"tu": {"nehmen"}, "id": {"tel1"}}).Header().Get("Location")
	if !strings.Contains(loc, "m=nehmen") || !strings.Contains(loc, "n=1") {
		t.Fatalf("taken: %s", loc)
	}
	if fs := cfg.Antworten.FuersHandy("anna"); len(fs) != 1 || fs[0].UID != "p-t" {
		t.Fatalf("no correction for anna's phone: %+v", fs)
	}
	if len(a.entschied) != 1 || !strings.Contains(a.entschied[0], `"id":"tel1","antwort":"ja"`) {
		t.Fatalf("the archive was not told: %v", a.entschied)
	}
	mustContain(t, as(Telefonbuch, cfg, loc, "anna", "anna@box.test").Body.String(), "1 übernommen. Sie kommen beim nächsten Abgleich auf dein Handy.")
	a.offen = false
	mustContain(t, as(Telefonbuch, cfg, TelefonbuchPath, "anna", "anna@box.test").Body.String(), "Öffne dein Archiv, dann siehst du sie hier.",
		`name=zurueck value="https://www.box.test/kontakte/telefonbuch"`)
	archivNichtsGemerkt(t, filepath.Join(dir, "plugins.json"), "Kita", "Thomas")
}
