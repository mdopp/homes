package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/kontaktantwort"
)

// familieConfig is werIstWerConfig with the phone's corrections.
func familieConfig(t *testing.T) StartConfig {
	t.Helper()
	cfg, _ := werIstWerConfig(t)
	cfg.Familie.Handy = &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	return cfg
}

// folgen is the page a post redirected to, as its viewer sees it.
func folgen(t *testing.T, cfg StartConfig, page func(StartConfig) http.HandlerFunc, rec interface{ Result() *http.Response }, user string) string {
	t.Helper()
	res := rec.Result()
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("no redirect: %d", res.StatusCode)
	}
	return as(page, cfg, res.Header.Get("Location"), user, user+"@box.test").Body.String()
}

// Familie per viewer (owner: anna; another person: ben; an admin who is
// not the owner: carla): Anna says which card is hers, then her tree
// grows from the sheet — Thomas her Geschwister (two household cards: the
// household book), Uroma Erna, someone new, her Großeltern (her book
// „Familie“) — each said on the page. Ben and Carla see none of it and
// are asked which card is theirs; Ben cannot open Anna's Erna.
func TestFamilieProBetrachter(t *testing.T) {
	cfg := familieConfig(t)
	body := as(Familie, cfg, FamiliePath, "anna", "anna@box.test").Body.String()
	mustContain(t, body, "<h1>Familie</h1>", "Welche Karte bist du?", `<a href="/kontakte/wer-ist-wer">Wer ist wer? Offene Fragen: 2 ›</a>`,
		`<option value="haushalt/h-anna">Anna Roth (Familien-Adressbuch, anna@box.test)</option>`, `data-laeuft="Speichert …">Das bin ich</button>`)
	body = antworteBei(Familie(cfg), FamiliePath, "anna", url.Values{"k": {"haushalt/h-anna"}}).Body.String()
	mustContain(t, body, "Gespeichert: von dir aus zeigt Homes jetzt deine Familie.", `<a class="mensch ich"`, "<span>Du</span>",
		"Noch steht niemand hier.")
	rec := antworteBei(FamiliePerson(cfg), FamiliePersonPath+"?k=haushalt/h-t", "anna", url.Values{"tu": {"setzen"}, "art": {"geschwister"}})
	mustContain(t, folgen(t, cfg, FamiliePerson, rec, "anna"), "<h1>Thomas Roth</h1>", "Für dich: Geschwister", "Gespeichert: im Adressbuch der Familie (alle sehen es).")
	body = as(FamiliePerson, cfg, FamiliePersonPath+"?neu=Uroma+Erna", "anna", "anna@box.test").Body.String()
	mustContain(t, body, "<h1>Uroma Erna</h1>", "Wie steht Uroma Erna zu …")
	ich := body[strings.Index(body, `<select name=y>`):]
	ich = ich[strings.Index(ich, `<option value="familie/`)+15:]
	ich = ich[:strings.Index(ich, `"`)]
	rec = antworteBei(FamiliePerson(cfg), FamiliePersonPath+"?neu=Uroma+Erna", "anna", url.Values{"tu": {"setzen"}, "art_mehr": {"grosseltern"}, "y": {ich}})
	erna := rec.Result().Header.Get("Location")
	mustContain(t, folgen(t, cfg, FamiliePerson, rec, "anna"), "<h1>Uroma Erna</h1>", "Für dich: Großeltern", "in deinem Adressbuch „Familie“, nur für dich.")
	body = as(Familie, cfg, FamiliePath, "anna", "anna@box.test").Body.String()
	mustContain(t, body, "<h2>Großeltern</h2>", "<b>Uroma Erna</b><span>Großeltern</span>", "<h2>Deine Generation</h2>", "<b>Thomas Roth</b><span>Geschwister</span>",
		"Alle Beziehungen (2)")
	for _, b := range []string{as(Familie, cfg, FamiliePath, "ben", "ben@box.test").Body.String(), asAdmin(Familie, cfg, FamiliePath).Body.String()} {
		mustContain(t, b, "Welche Karte bist du? Wähl dich einmal aus: Von dir aus zeichnet Homes deine Familie") // the why in one sentence (onboarding 2026-11-30)
		mustNotContain(t, b, "Uroma Erna", "Für dich")
	}
	mustContain(t, as(FamiliePerson, cfg, erna, "ben", "ben@box.test").Body.String(), "Diese Person gibt es in deinen Adressbüchern nicht mehr.")
	mustNotContain(t, as(FamiliePerson, cfg, erna, "ben", "ben@box.test").Body.String(), "Uroma Erna")
}

// The sheet's states: idle (every button says what runs when pressed, the
// modifiers and her words with where they go), refused (a modifier that
// does not fit, said in German, nothing written), Weiß ich nicht said,
// Radicale not reached said, a post from elsewhere refused; a contact's
// page leads to it.
func TestFamilieBogenZustaende(t *testing.T) {
	cfg := familieConfig(t)
	antworteBei(Familie(cfg), FamiliePath, "anna", url.Values{"k": {"haushalt/h-anna"}})
	pfad := FamiliePersonPath + "?k=haushalt/h-t"
	body := as(FamiliePerson, cfg, pfad, "anna", "anna@box.test").Body.String()
	mustContain(t, body, `<label class=chip><input type=radio name=art value=partner> Partner/in</label>`, `name=stief value=1`, "Deine eigenen Worte kommen nur auf dein Handy",
		`<button data-laeuft="Speichert …">Speichern</button>`, `value=weissnicht class=leise data-laeuft="Speichert …">Weiß ich nicht</button>`,
		`value=spaeter class=leise data-laeuft="Speichert …">Später</button>`, "Thomas Roth ist … von jemand anderem")
	rec := antworteBei(FamiliePerson(cfg), pfad, "anna", url.Values{"tu": {"setzen"}, "art": {"partner"}, "stief": {"1"}})
	mustContain(t, rec.Body.String(), "Das passt nicht zusammen: „früher“ gibt es für Partner/in")
	mustNotContain(t, rec.Body.String(), "Für dich:")
	rec = antworteBei(FamiliePerson(cfg), pfad, "anna", url.Values{"tu": {"setzen"}})
	mustContain(t, rec.Body.String(), "Wähle eine Beziehung")
	rec = antworteBei(FamiliePerson(cfg), pfad, "anna", url.Values{"tu": {"weissnicht"}})
	mustContain(t, folgen(t, cfg, FamiliePerson, rec, "anna"), "Du hast gesagt: Weiß ich nicht.")
	req := antwortVon(pfad, "anna", url.Values{"tu": {"setzen"}, "art": {"freund"}})
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	if rec := serveReq(FamiliePerson(cfg), req); rec.Code != http.StatusForbidden {
		t.Fatalf("a post from elsewhere: %d", rec.Code)
	}
	mustContain(t, as(Kontakt, cfg, "/kontakte/h-t", "anna", "anna@box.test").Body.String(), `<a href="/familie/person?k=haushalt%2Fh-t">Beziehung eintragen</a>`)
	cfg.Familie.Dav.URL = "http://127.0.0.1:1"
	mustContain(t, as(FamiliePerson, cfg, pfad, "anna", "anna@box.test").Body.String(), "Homes kann deine Adressbücher gerade nicht lesen.")
	mustContain(t, as(Familie, cfg, FamiliePath, "anna", "anna@box.test").Body.String(), "Homes kann deine Adressbücher gerade nicht lesen.")
	mustContain(t, antworteBei(FamiliePerson(cfg), pfad, "anna", url.Values{"tu": {"setzen"}, "art": {"freund"}}).Body.String(), "Das konnte Homes gerade nicht speichern")
}

// antwortVon is antworteBei's request, to change before it is served.
func antwortVon(pfad, user string, form url.Values) *http.Request {
	req := httptest.NewRequest("POST", pfad, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", user)
	req.Header.Set("Remote-Email", user+"@box.test")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	return req
}

func serveReq(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
