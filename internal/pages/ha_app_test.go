package pages

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/modul"
)

// On a bare Home Assistant an admin lets a browser in as a display, says where
// it stands and sends it away again; nobody else can.
func TestABrowserBecomesADisplayOnABareHomeAssistant(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	cfg.AlsHAApp, cfg.PublicURL = true, ""
	var err error
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: einrichten.OpenAdmins(t.TempDir())}
	panel := func(gruppen, body string) (l azListe, code int) {
		r := httptest.NewRequest("POST", "http://ha.test:8099/ha-app/displays", strings.NewReader(body))
		r.Header.Set("Remote-User", "anna")
		r.Header.Set("Remote-Groups", gruppen)
		w := httptest.NewRecorder()
		HADisplays(cfg)(w, r)
		json.Unmarshal(w.Body.Bytes(), &l)
		return l, w.Code
	}
	if _, c := panel("", `{"tun":"neu"}`); c != http.StatusForbidden {
		t.Fatalf("no admin, and a code all the same: %d", c)
	}
	l, c := panel("admins", `{"tun":"neu"}`)
	if c != 200 || len(l.Zahl) != 6 {
		t.Fatal(c, l)
	}
	browser := func(key, pfad, body, herkunft string) *httptest.ResponseRecorder {
		art := "GET"
		if body != "" {
			art = "POST"
		}
		r := httptest.NewRequest(art, "http://192.168.1.9:8650"+pfad, strings.NewReader(body))
		r.Header.Set("Origin", herkunft)
		r.Header.Set("X-Forwarded-For", "192.168.1.5")
		r.Header.Set("Authorization", "Bearer "+key)
		w := httptest.NewRecorder()
		Anzeige(cfg)(w, r)
		return w
	}
	const hier = "http://192.168.1.9:8650"
	if w := browser("", AnzeigePfad+"/koppeln", `{"code":"`+l.Zahl+`"}`, "http://boese.test"); w.Code != http.StatusForbidden {
		t.Fatalf("another site paired: %d", w.Code)
	}
	w := browser("", AnzeigePfad+"/koppeln", `{"code":"`+l.Zahl+`"}`, hier)
	var neu struct{ Token, ID string }
	if json.Unmarshal(w.Body.Bytes(), &neu); w.Code != 200 || neu.Token == "" {
		t.Fatal(w.Code, w.Body)
	}
	if l, c = panel("admins", `{"tun":"raum","id":"`+neu.ID+`","name":"`+l.Raeume[0]+`"}`); c != 200 || l.Anzeigen[0].Raum != l.Raeume[0] {
		t.Fatal(c, l)
	}
	w = browser(neu.Token, kinderBildPfad, "", hier)
	if m, err := png.Decode(bytes.NewReader(w.Body.Bytes())); err != nil || m.Bounds().Dx() < 600 {
		t.Fatal(w.Code, err)
	}
	cfg.AlsHAApp = false
	if w = browser(neu.Token, kinderBildPfad, "", hier); w.Code != http.StatusForbidden {
		t.Errorf("under Laib a browser is no display: %d", w.Code)
	}
	cfg.AlsHAApp = true
	panel("admins", `{"tun":"weg","id":"`+neu.ID+`"}`)
	if w = browser(neu.Token, kinderBildPfad, "", hier); w.Code != http.StatusUnauthorized {
		t.Errorf("sent away, and still in: %d", w.Code)
	}
}

// Everyone has the everyday pages; the guests and the displays are an admin's.
func TestTheMenuOffersEachPersonWhatTheyMay(t *testing.T) {
	for gruppen, admin := range map[string]bool{"": false, "admins": true} {
		r, w := httptest.NewRequest("GET", "/ha-app", nil), httptest.NewRecorder()
		r.Header.Set("Remote-User", "ben")
		r.Header.Set("Remote-Groups", gruppen)
		HAAlltag(map[string]bool{"#musik": true, "#raeume": true, "#fragen": true})(w, r)
		s := w.Body.String()
		if !strings.Contains(s, `href="#einkauf"`) || strings.Contains(s, `href="#gaeste"`) != admin || strings.Contains(s, `href="anzeigen"`) != admin ||
			strings.Contains(s, `href="#dienste"`) != admin || !strings.Contains(s, `href="#musik"`) || strings.Contains(s, `href="#kontakte"`) {
			t.Errorf("%q: %s", gruppen, s[strings.Index(s, "<nav"):strings.Index(s, "</nav>")])
		}
	}
}

// Who is there says a place by its name and never a position.
func TestWhoIsThereNamesNoPosition(t *testing.T) {
	fake, cfg, _ := gastHaus(t)
	fake.Set("person.anna", "home", map[string]any{"friendly_name": "Anna", "latitude": 1.234567})
	fake.Set("person.ben", "Schule", map[string]any{"friendly_name": "Ben"})
	fake.Set("person.carla", "unknown", map[string]any{"friendly_name": "Carla"})
	w := httptest.NewRecorder()
	HAWer(cfg)(w, httptest.NewRequest("GET", "/ha-app/wer", nil))
	s := w.Body.String()
	for _, want := range []string{`"name":"Anna","wo":"Zu Hause"`, `"name":"Ben","wo":"Schule"`, `"name":"Carla","wo":"Unbekannt`} {
		if !strings.Contains(s, want) {
			t.Errorf("%s misses %s", s, want)
		}
	}
	if strings.Contains(s, "1.2345") {
		t.Error("a position:", s)
	}
}

func TestTheCodeLeadsOnlyToADisplayInTheHouse(t *testing.T) {
	for q, want := range map[string]int{"wo=homeassistant.local&zahl=123456": 200, "wo=192.168.1.9&zahl=123456": 200,
		"wo=boese.test/x&zahl=123456": 400, "wo=&zahl=123456": 400, "wo=a&zahl=12345a": 400} {
		w := httptest.NewRecorder()
		HAQR(w, httptest.NewRequest("GET", "/ha-app/qr.png?"+q, nil))
		if w.Code != want {
			t.Errorf("%s: %d", q, w.Code)
		}
	}
}

// What every display may show is chosen from what Home Assistant has, and
// nothing else gets in.
func TestTheHouseholdChoosesWhatEveryDisplayShows(t *testing.T) {
	fake, cfg, _ := gastHaus(t)
	fake.Set("calendar.familie", "off", map[string]any{"friendly_name": "Familie"})
	fake.Set("todo.b", "0", map[string]any{"friendly_name": "Baumarkt"})
	fake.Set("todo.a", "0", map[string]any{"friendly_name": "Einkauf"})
	var err error
	if cfg.HAWahl, err = haapp.Oeffnen(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	frag := func(art, body string) (string, int) {
		w := httptest.NewRecorder()
		HAWahl(cfg)(w, httptest.NewRequest(art, "/ha-app/wahl", strings.NewReader(body)))
		return strings.TrimSpace(w.Body.String()), w.Code
	}
	if got, c := frag("GET", ""); c != 200 || got != `{"kalender":[{"id":"calendar.familie","name":"Familie","darin":false}],"listen":[{"id":"todo.a","name":"Einkauf","darin":true},{"id":"todo.b","name":"Baumarkt","darin":false}]}` {
		t.Error(c, got)
	}
	for _, falsch := range []string{`{"kalender":["light.kueche"]}`, `{"kalender":["calendar.fremd"]}`, `{"einkaufsliste":"light.kueche"}`, `{`} {
		if _, c := frag("POST", falsch); c != http.StatusBadRequest {
			t.Errorf("%s taken: %d", falsch, c)
		}
	}
	if _, c := frag("POST", `{"kalender":["calendar.familie"],"einkaufsliste":"todo.b"}`); c != 200 || cfg.HAWahl.Wahl().Einkaufsliste != "todo.b" || len(cfg.HAWahl.Wahl().Kalender) != 1 {
		t.Error(c, cfg.HAWahl.Wahl())
	}
}

// A question goes to the assistant the household chose in Home Assistant, at
// home only: it can switch.
func TestAQuestionGoesToTheHouseholdsAssistantAtHomeOnly(t *testing.T) {
	fake, cfg, _ := gastHaus(t)
	fake.SetIntent("Licht aus", hafake.Intent{Type: "action_done", Speech: "Licht ausgeschaltet", Entity: "light.kueche", Service: "turn_off"})
	frag := func(art, body, von string) (string, int) {
		w, r := httptest.NewRecorder(), httptest.NewRequest(art, "/ha-app/fragen", strings.NewReader(body))
		r.Header.Set("X-Forwarded-For", von)
		HAFragen(cfg)(w, r.WithContext(daheim.NachAdresse(r)))
		return w.Body.String(), w.Code
	}
	const hier, fern = "192.168.1.5", "203.0.113.9"
	if s, c := frag("POST", `{"text":"Licht aus"}`, hier); c != 409 || !strings.Contains(s, "eingerichtet") {
		t.Errorf("no assistant: %d %s", c, s)
	}
	fake.SetAssist([]hafake.Pipeline{{ID: "Zuhause"}})
	if s, c := frag("GET", "", fern); c != 200 || !strings.Contains(s, `"name":"Zuhause"`) {
		t.Error(c, s)
	}
	if s, c := frag("POST", `{"text":"Licht aus"}`, hier); c != 200 || !strings.Contains(s, `"antwort":"Licht ausgeschaltet"`) || !strings.Contains(s, `"gespraech":"c1"`) {
		t.Error(c, s)
	}
	n := len(fake.Said())
	if s, c := frag("POST", `{"text":"Licht aus"}`, fern); c != 409 || !strings.Contains(s, "zu Hause") || len(fake.Said()) != n {
		t.Errorf("from outside: %d %s, asked %d", c, s, len(fake.Said())-n)
	}
	for _, leer := range []string{`{"text":"  "}`, `{`, `{"text":"` + strings.Repeat("a", 5000) + `"}`} {
		if _, c := frag("POST", leer, hier); c != 400 {
			t.Errorf("%.20s: %d", leer, c)
		}
	}
}
