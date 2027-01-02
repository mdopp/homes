package main

import (
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/bote/botefake"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/napi"
)

// hausHoert is alleSite with everything the house is told written down: what
// Home Assistant is asked beside readings, and what the Bote hears.
func hausHoert(t *testing.T) (site, func() []string) {
	t.Helper()
	s := alleSite(t)
	ziel, _ := url.Parse(s.napi.HA.URL)
	var mu sync.Mutex
	var gehoert []string
	weiter := httputil.NewSingleHostReverseProxy(ziel)
	vor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && !strings.HasPrefix(r.URL.Path, "/api/stt/") {
			mu.Lock()
			gehoert = append(gehoert, "HA "+r.URL.Path)
			mu.Unlock()
		}
		weiter.ServeHTTP(w, r)
	}))
	t.Cleanup(vor.Close)
	bf := botefake.New("k")
	t.Cleanup(bf.Close)
	*s.napi.HA = ha.Client{URL: vor.URL, Token: s.napi.HA.Token}
	s.bote = &bote.Client{URL: bf.Base(), Key: "k"}
	s.napi.Bote = s.bote
	s.napi.Tags.Bote = s.bote
	s.napi.Whoami = func(b string) (string, bool) { return "anna", b == "dev1" }
	s.napi.Validate = func(_ context.Context, b string) bool { return b == "dev1" }
	seen := 0
	return s, func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := gehoert
		gehoert = nil
		for range bf.Seen()[seen:] {
			out = append(out, "Bote")
		}
		seen = len(bf.Seen())
		return out
	}
}

// Owner 2026-12-22: „Alle Geräte sollten nur aus dem VPN, WLAN oder 2nd
// Factor geschaltet werden dürfen.“ (ADR 0009). Every /napi route there is,
// each asked with a body that fits any of them: from outside, with a valid
// device's token and whatever address it claims, the house hears nothing.
func TestNoDeviceSwitchesTheHouseFromOutside(t *testing.T) {
	s, gehoert := hausHoert(t)
	s.napi.Einrichtung.Admins = einrichten.OpenAdmins(t.TempDir())
	s.napi.Einrichtung.SahAdmin("anna", true) // an admin's change to the automations is written at once
	h := routes(s)
	const alles = `{"entity_id":"light.decke","service":"light.turn_off","confirmed":true,"art":"%s","tag":"homes-1","zustand":"an","ladeart":"kabel",
		"text":"Licht aus","satz":"Schalte abends das Licht aus","name":"Tür","automation":"x1","bestaetigt":true,"verfolgen":false}`
	ask := func(muster, art string, kopf ...string) *httptest.ResponseRecorder {
		req := beispiel(muster)
		if req.Method != http.MethodGet {
			req = httptest.NewRequest(req.Method, req.URL.Path, strings.NewReader(strings.Replace(alles, "%s", art, 1)))
		}
		ctx, cancel := context.WithTimeout(t.Context(), 300e6) // the stream ends
		defer cancel()
		req.Header.Set("Authorization", "Bearer dev1")
		for i := 0; i < len(kopf); i += 2 {
			req.Header.Set(kopf[i], kopf[i+1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req.WithContext(ctx))
		return rec
	}
	schaltet := map[string]bool{}
	for _, r := range napi.Routen(s.napi) {
		for _, art := range []string{"nfc", "laden"} {
			for _, kopf := range [][]string{nil, {"X-Forwarded-For", "203.0.113.9"}, {"X-Forwarded-For", "192.168.178.20, 203.0.113.9", "Forwarded", "for=192.168.178.20", "X-Real-IP", "192.168.178.20"},
				{"X-Forwarded-For", "2003:c0:1:2::20"}, {"X-Forwarded-For", "203.0.113.9", "Remote-User", "anna", "Remote-Groups", "admins"}} {
				rec := ask(r.Muster, art, kopf...)
				if g := gehoert(); len(g) > 0 {
					t.Errorf("%s (%s) from outside %v: the house heard %v", r.Muster, art, kopf, g)
				}
				if rec.Code == http.StatusConflict && strings.Contains(rec.Body.String(), `"grund":"draussen"`) {
					schaltet[r.Muster] = true
				}
			}
			ask(r.Muster, art, "X-Forwarded-For", "192.168.178.20")
			if len(gehoert()) > 0 && !schaltet[r.Muster] {
				t.Errorf("%s (%s) acts on the house at home, and from outside does not say why it does not", r.Muster, art)
			}
		}
	}
	want := []string{"POST /napi/ausloeser", "POST /napi/ausloeser/tag/{tag}/neu", "POST /napi/ha/call", "POST /napi/hoeren/lautsprecher", "POST /napi/hoeren/lautsprecher/holen", "POST /napi/hoeren/party", "POST /napi/sprechen"}
	for _, w := range want {
		if !schaltet[w] {
			t.Errorf("%s from outside is not refused in words", w)
		}
	}
	t.Logf("refused in words: %v", slices.Sorted(maps.Keys(schaltet)))
}

// The refusal is what every app reads: 409 (an app takes 403 for „wirklich
// öffnen?“), the sentence under each name the routes use, the reason, the
// page; also for a door, before anything is asked.
func TestTheRefusalFromOutside(t *testing.T) {
	s, gehoert := hausHoert(t)
	h := routes(s)
	for sprache, satz := range map[string]string{"de": "Unterwegs geht Schalten nur mit VPN oder im Browser, mit dem zweiten Faktor.", "en": "Away from home", "es": "Fuera de casa", "fr": "Hors de la maison"} {
		for _, body := range []string{`{"entity_id":"light.decke","service":"light.toggle"}`, `{"entity_id":"lock.tuer","service":"lock.unlock"}`, `{"entity_id":"lock.tuer","service":"lock.unlock","confirmed":true}`} {
			req := httptest.NewRequest("POST", "/napi/ha/call", strings.NewReader(body))
			req.Header.Set("Authorization", "Bearer dev1")
			req.Header.Set("Accept-Language", sprache)
			req.Header.Set("X-Forwarded-For", "203.0.113.9")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			var out map[string]any
			json.Unmarshal(rec.Body.Bytes(), &out)
			says, _ := out["error"].(string)
			if rec.Code != 409 || out["ok"] != false || out["grund"] != "draussen" || out["fehler"] != out["error"] || out["seite"] != "/raeume" || !strings.HasPrefix(says, satz) {
				t.Errorf("%s %s → %d %v", sprache, body, rec.Code, out)
			}
		}
	}
	// reading stays
	req := httptest.NewRequest("GET", "/napi/portal/state?entity_id=light.decke", nil)
	req.Header.Set("Authorization", "Bearer dev1")
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	rec := httptest.NewRecorder()
	if h.ServeHTTP(rec, req); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Deckenlampe") {
		t.Errorf("a state from outside: %d %s", rec.Code, rec.Body)
	}
	// a signed-in person's page switches from outside: Authelia asked her for the second factor there
	req = httptest.NewRequest("POST", "/schalten", strings.NewReader("geraet=light.decke&tun=light.turn_off"))
	for k, v := range map[string]string{"X-Homes-Proxy": s.proxySecret, "Remote-User": "anna", "Sec-Fetch-Site": "same-origin", "X-Forwarded-For": "203.0.113.9", "Content-Type": "application/x-www-form-urlencoded"} {
		req.Header.Set(k, v)
	}
	gehoert()
	rec = httptest.NewRecorder()
	if h.ServeHTTP(rec, req); rec.Code != 303 || !slices.Contains(gehoert(), "HA /api/services/light/turn_off") {
		t.Errorf("a page from outside: %d %s", rec.Code, rec.Body)
	}
}

// Owner 2026-12-22, on Signal and Sprechen: away from home the app's Sprechen
// answers, writes on the list and switches nothing (ADR 0009 §4). The sentence goes to the Hermes
// without a switch (laib's bote-unterwegs, whose test calls every switch against
// the real program); the Bote and Home Assistant hear nothing that acts.
func TestSprechenVonUnterwegsAntwortetUndSchaltetNichts(t *testing.T) {
	s, gehoert := hausHoert(t)
	fake := hafake.New("ha")
	t.Cleanup(fake.Close)
	fake.SetIntent("Mach das Flurlicht aus", hafake.Intent{Type: "action_done", Speech: "Ist aus.", Entity: "light.flur", Service: "turn_off"})
	fake.SetIntent("Wie warm ist es", hafake.Intent{Type: "query_answer", Speech: "20 Grad."})
	fake.SetIntent("Setz Milch auf die Liste", hafake.Intent{Type: "action_done", Speech: "Milch ist drauf.", Entity: "todo.einkauf", Service: "add_item"})
	*s.napi.HA = ha.Client{URL: fake.URL, Token: "ha"}
	lf := botefake.New("lesen")
	t.Cleanup(lf.Close)
	t.Setenv("HOMES_BOTE_URL", s.bote.URL)
	t.Setenv("HOMES_BOTE_KEY", "k")
	t.Setenv("HOMES_BOTE_UNTERWEGS_URL", lf.Base())
	t.Setenv("HOMES_BOTE_UNTERWEGS_KEY", "lesen")
	*s.bote = *bote.FromEnv()
	h := routes(s)
	ask := func(methode, pfad, body, von string) (int, map[string]any) {
		req := httptest.NewRequest(methode, pfad, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer dev1")
		req.Header.Set("X-Forwarded-For", von)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var out map[string]any
		json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	const draussen, satz = "203.0.113.9", "Unterwegs geht Schalten nur mit VPN oder im Browser, mit dem zweiten Faktor."

	lf.SetReply("Morgen ist Elternabend.")
	if code, out := ask("POST", "/napi/sprechen", `{"text":"Was ist morgen?"}`, draussen); code != 200 || out["antwort"] != "Morgen ist Elternabend." || out["grund"] != nil {
		t.Errorf("a question from outside: %d %v", code, out)
	}
	msgs := lf.Seen()[0].Messages()
	if !strings.Contains(msgs[0]["content"], "„anna“") || !strings.Contains(msgs[0]["content"], "nicht zu Hause") || lf.Seen()[0].SessionKey != "homes:anna" {
		t.Errorf("the Hermes without a switch is not told who asks and from where: %v", msgs)
	}
	// what HA answers itself at home, it is not asked outside: that call acts on what it understands
	if code, out := ask("POST", "/napi/sprechen", `{"text":"Wie warm ist es"}`, draussen); code != 200 || out["antwort"] != "Morgen ist Elternabend." {
		t.Errorf("a question HA knows, from outside: %d %v", code, out)
	}
	// HA has a list intent of its own: that is no switch
	if code, out := ask("POST", "/napi/sprechen", `{"text":"Setz Milch auf die Liste"}`, draussen); code != 200 || out["grund"] != nil || !strings.Contains(lf.Seen()[len(lf.Seen())-1].Messages()[1]["content"], "Milch") {
		t.Errorf("the list from outside: %d %v", code, out)
	}
	// a sentence HA would switch on: refused with the lamp's page, nobody else is asked
	vorher := len(lf.Seen())
	if code, out := ask("POST", "/napi/sprechen", `{"text":"Mach das Flurlicht aus","verfolgen":true}`, draussen); code != 409 || out["grund"] != "draussen" || out["fehler"] != satz || out["seite"] != "/raeume/light.flur" || len(lf.Seen()) != vorher {
		t.Errorf("a switch from outside: %d %v", code, out)
	}
	// one only the model understood: the same offer under its words, now and in a followed turn
	lf.SetReply("Das geht von hier nicht.\n[schalten]")
	pruefe := func(wo string, out map[string]any) {
		if out["antwort"] != "Das geht von hier nicht.\n\n"+satz || out["grund"] != "draussen" || out["seite"] != "/raeume" {
			t.Errorf("%s: %v", wo, out)
		}
	}
	_, out := ask("POST", "/napi/sprechen", `{"text":"Mach es gemütlich"}`, draussen)
	pruefe("asked to switch", out)
	code, zug := ask("POST", "/napi/sprechen", `{"text":"Mach es gemütlich","verfolgen":true}`, draussen)
	if code != 202 {
		t.Fatalf("a followed turn: %d %v", code, zug)
	}
	for range 200 {
		if _, out = ask("GET", "/napi/sprechen/zug/"+zug["zug"].(string), "", draussen); out["stand"] != "laeuft" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	pruefe("a followed turn", out)
	if g := gehoert(); len(g) > 0 || len(fake.Calls()) > 0 || len(fake.Said()) > 0 {
		t.Errorf("from outside the house heard %v %v %v", g, fake.Calls(), fake.Said())
	}
	// at home it is the Bote and HA, as before
	vorher = len(lf.Seen())
	if code, out := ask("POST", "/napi/sprechen", `{"text":"Mach das Flurlicht aus"}`, "192.168.178.20"); code != 200 || out["erledigt"] != true || len(fake.Calls()) != 1 {
		t.Errorf("a switch at home: %d %v", code, out)
	}
	ask("POST", "/napi/sprechen", `{"text":"Mach es gemütlich"}`, "192.168.178.20")
	if g := gehoert(); !slices.Equal(g, []string{"Bote"}) || len(lf.Seen()) != vorher {
		t.Errorf("at home the Bote is asked: %v", g)
	}
}

// Who gives the permission to act, all of them: a new one is a decision
// about the house's doors and shows here.
func TestWerSchaltenDarf(t *testing.T) {
	got := map[string]int{}
	filepath.WalkDir("../..", func(p string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, err := os.ReadFile(p)
		if n := strings.Count(string(b), "daheim.Erlaubt(") + strings.Count(string(b), "daheim.NachAdresse(") + strings.Count(string(b), "daheim.Unterwegs(") + strings.Count(string(b), "daheim.Alltag("); n > 0 {
			got[strings.TrimPrefix(filepath.ToSlash(p), "../../internal/")] = n
		}
		return err
	})
	want := map[string]int{
		"pages/proxy.go":           1, // a signed-in person's page: Authelia, from outside with a second factor
		"napi/napi.go":             1, // a device's token: by the address
		"napi/unterwegs.go":        2, // a phone's signature, by its key; the speakers, which open no door
		"schalter/schalter.go":     1, // an act the rule does not call sensitive: the five-minute key is enough
		"pages/anzeige_dose.go":    1, // a display's charger, on the plug an admin chose for it
		"pages/anzeige_app.go":     1, // a display, at home only: its own room's speaker and voice device; a child's the one speaker an admin chose, never louder than they allow (homes#647)
		"pages/gast.go":            1, // a guest's link, at home only
		"pages/gast_napi.go":       1, // the same guest's app, at home only
		"pages/rundgang_tun.go":    1, // the Rundgang's relay: its page is at home only (laib-apps' template: exposure internal)
		"player/schlaf.go":         1, // a speaker's sleep timer: set by somebody who may, for the one stop later
		"player/wieder.go":         1, // a station that failed laid on again: the same, on the same speaker, within a quarter of an hour
		"pages/anzeige_wecker.go":  1, // a child's alarm: set on the display at home, it sounds on that display's own speaker and nothing else
		"pages/ha_personen.go":     1, // a person in Home Assistant's app: by the address, a child held to their rooms (homes#702)
		"einkauf/homeassistant.go": 1, // the shopping list where it is Home Assistant's own (homes#702): todo.* only, no device; the owner decides before it is merged
		"telefon/telefon.go":       1, // a phone's registration in HA removed: nothing is switched
		"allein/allein.go":         1, // the first start on a NAS: Homes' own entry into the menu, with the key an admin just gave (homes#702)
		"ha/anmelden.go":           1, // that admin's sign-in: who it is and a key for Homes, no device
		"setup/setup.go":           1, // Homes Setup: an admin of Home Assistant, at home only (homes#702)
		"pages/ha_raeume.go":       1, // a person's page in Home Assistant's menu, at home only: what a guest may be given, no door, garage or lock (owner 2027-01-02)
	}
	if !maps.Equal(got, want) {
		t.Errorf("the permission to act on the house is given in %v, want %v", got, want)
	}
}
