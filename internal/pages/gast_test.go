package pages

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// gastHaus is a house with an invitation for Oma: the whole Küche, the
// Flur's lamp, and — named, but never a guest's — the garage door and
// the front door's lock. The Bad's lamp and the Flur's other lamp are not
// hers.
func gastHaus(t *testing.T) (*hafake.HA, StartConfig, string) {
	t.Helper()
	fake, hc := house(t)
	fake.ApplyCalls(true)
	fake.SetRegistries([]map[string]any{{"area_id": "kueche", "name": "Küche"}, {"area_id": "flur", "name": "Flur"}, {"area_id": "bad", "name": "Bad"},
		{"area_id": "wohnzimmer", "name": "Wohnzimmer"}, {"area_id": "garage", "name": "Garage"}}, nil,
		[]map[string]any{{"entity_id": "light.kueche", "area_id": "kueche"}, {"entity_id": "switch.kaffee", "area_id": "kueche"}, {"entity_id": "media_player.radio", "area_id": "kueche"},
			{"entity_id": "cover.kueche", "area_id": "kueche"}, {"entity_id": "light.versteckt", "area_id": "kueche", "hidden_by": "user"}, {"entity_id": "automation.kueche", "area_id": "kueche"},
			{"entity_id": "light.flur", "area_id": "flur"}, {"entity_id": "light.flur2", "area_id": "flur"}, {"entity_id": "lock.haustuer", "area_id": "flur"},
			{"entity_id": "light.bad", "area_id": "bad"}, {"entity_id": "cover.garage", "area_id": "garage"}})
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht"})
	fake.Set("switch.kaffee", "off", map[string]any{"friendly_name": "Kaffeemaschine"})
	fake.Set("media_player.radio", "playing", map[string]any{"friendly_name": "Radio", "media_title": "Geheimes Lied", "supported_features": 1.0 + 4 + 16384})
	fake.Set("cover.kueche", "open", map[string]any{"friendly_name": "Küchenrollo", "device_class": "shutter", "supported_features": 11.0})
	fake.Set("light.versteckt", "off", map[string]any{"friendly_name": "Versteckte Lampe"})
	fake.Set("automation.kueche", "on", map[string]any{"friendly_name": "Küchenautomatik"})
	fake.Set("light.flur", "off", map[string]any{"friendly_name": "Flurlicht"})
	fake.Set("light.flur2", "off", map[string]any{"friendly_name": "Flurlampe oben"})
	fake.Set("lock.haustuer", "locked", map[string]any{"friendly_name": "Haustür"})
	fake.Set("light.bad", "off", map[string]any{"friendly_name": "Badlicht"})
	fake.Set("cover.garage", "closed", map[string]any{"friendly_name": "Garagentor", "device_class": "garage", "supported_features": 3.0})
	g := gast.Oeffnen(t.TempDir())
	token, _, err := g.Neu("anna", "Oma", []string{"Küche"}, []string{"light.flur", "cover.garage", "lock.haustuer"}, gast.Musik{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := StartConfig{HA: hc, Gaeste: g}
	gastDrin(t, cfg, token, "Oma")
	return fake, cfg, token
}

// gastReq is a request as Caddy hands it on: the client's address in
// X-Forwarded-For, no proxy secret, no person; hdr adds or ("" ) removes headers.
func gastReq(t *testing.T, h http.HandlerFunc, method, path, ip string, form url.Values, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Host = "www.box.test"
	req.Header.Set("X-Forwarded-For", ip)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	}
	for k, v := range hdr {
		if v == "" {
			req.Header.Del(k)
		} else {
			req.Header.Set(k, v)
		}
	}
	if token, _, _ := strings.Cut(strings.TrimPrefix(req.URL.Path, GastPrefix), "/"); req.Header.Get("Cookie") == "" && gastKekse[token] != "" {
		req.Header.Set("Cookie", gastKekse[token])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// gastKekse are the cookies of who signed in, by the link's token: gastReq sends them.
var gastKekse = map[string]string{}

// gastDrin signs name in with the link token, as the guest's form does, and lets them in.
func gastDrin(t *testing.T, cfg StartConfig, token, name string) string {
	t.Helper()
	rec := gastReq(t, Gast(cfg), "POST", GastPrefix+token, zuhauseIP, url.Values{"name": {name}}, nil)
	cs := rec.Result().Cookies()
	if rec.Code != http.StatusSeeOther || len(cs) != 1 || !cs[0].HttpOnly || !cs[0].Secure || cs[0].Path != GastPrefix {
		t.Fatalf("signing in: %d %v\n%s", rec.Code, cs, rec.Body)
	}
	if _, p, _ := cfg.Gaeste.Gast(cs[0].Value); true { // an admin says yes
		alle, _ := cfg.Gaeste.Alle()
		for _, e := range alle {
			cfg.Gaeste.Herein(e.ID, p.ID)
		}
	}
	gastKekse[token] = cs[0].Name + "=" + cs[0].Value
	return gastKekse[token]
}

const zuhauseIP, draussenIP = "192.168.178.23", "203.0.113.9"

// Im WLAN zeigt der Link genau, was die Einladung nennt: die Küche ganz,
// das Flurlicht; nicht das Badlicht, nicht die andere Flurlampe, nichts
// Verstecktes, keine Automation — und auch genannt nie das Garagentor
// oder die Haustür. Kein Weg in die Seiten der Familie, kein ☆, kein
// Titel, der gerade läuft.
func TestGastSiehtGenauSeineDinge(t *testing.T) {
	_, cfg, token := gastHaus(t)
	rec := gastReq(t, Gast(cfg), "GET", GastPrefix+token, zuhauseIP, nil, map[string]string{"Accept-Language": "de"})
	head, body, _ := strings.Cut(rec.Body.String(), "<h1>") // the style and the script name every class; the page is after them
	if rec.Code != http.StatusOK || !strings.Contains(head, `<script nonce="`) || !strings.Contains(head, `<header class="head large">`) {
		t.Fatalf("%d\n%s", rec.Code, rec.Body)
	}
	for _, want := range []string{"Hallo Oma", "Du bist zu Gast bei Zuhause.", "Küchenlicht", "Kaffeemaschine", "Radio", "Küchenrollo", "Flurlicht",
		`action=` + GastPrefix + token + `>`, "role=switch", `aria-label="Radio: Pause"`, `aria-label="Küchenrollo: Hoch"`, `aria-label="Küchenrollo: Runter"`, "class=kachel", "data-auffrischen=15"} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q", want)
		}
	}
	for _, not := range []string{"Badlicht", "Flurlampe oben", "Versteckte Lampe", "Küchenautomatik", "Garagentor", "Haustür", "Geheimes Lied",
		"/raeume", "/schalten", "anheften", "/start", "data-seite", "<a ", "data-live"} {
		if strings.Contains(body, not) {
			t.Errorf("the guest sees %q", not)
		}
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'nonce-") || rec.Header().Get("Referrer-Policy") != "no-referrer" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("headers: %v", rec.Header())
	}
}

// Draußen sagt der Link nur, dass er im WLAN geht — auch ein falscher
// Link sagt draußen nichts anderes, und Home Assistant hört nichts.
func TestGastNurImWLAN(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	h := Gast(cfg)
	for _, path := range []string{GastPrefix + token, GastPrefix + strings.Repeat("x", 43)} {
		rec := gastReq(t, h, "GET", path, draussenIP, nil, nil)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "Dieser Link funktioniert nur im WLAN des Hauses.") || strings.Contains(rec.Body.String(), "Küchenlicht") {
			t.Errorf("%s from outside: %d\n%s", path, rec.Code, rec.Body)
		}
	}
	rec := gastReq(t, h, "POST", GastPrefix+token, draussenIP, url.Values{"geraet": {"light.flur"}, "tun": {"light.turn_on"}}, nil)
	if rec.Code != http.StatusForbidden || len(fake.Calls()) != 0 {
		t.Fatalf("a switch from outside: %d, calls %v", rec.Code, calls(fake))
	}
	for _, ip := range []string{"10.8.0.2", "fd00::23", "127.0.0.1", draussenIP + ", " + zuhauseIP} { // WireGuard, IPv6 ULA, the box itself; Caddy's own value is the last
		if rec := gastReq(t, h, "GET", GastPrefix+token, ip, nil, nil); rec.Code != http.StatusOK {
			t.Errorf("from %s: %d", ip, rec.Code)
		}
	}
	if rec := gastReq(t, h, "GET", GastPrefix+token, zuhauseIP+", "+draussenIP, nil, nil); rec.Code != http.StatusForbidden {
		t.Errorf("a client's own X-Forwarded-For before Caddy's: %d", rec.Code)
	}
}

// Beendet, abgelaufen oder nie da: „Diese Einladung ist abgelaufen.“, die
// gleiche Seite für alle drei; ein Pfad hinter dem Token oder eine Query auch.
func TestGastAbgelaufen(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	now := time.Now()
	cfg.Gaeste.Now = func() time.Time { return now }
	kurz, _, _ := cfg.Gaeste.Neu("anna", "Paul", []string{"Küche"}, nil, gast.Musik{}, now.Add(time.Hour))
	h := Gast(cfg)
	all, _ := cfg.Gaeste.Alle()
	for _, e := range all {
		if e.Name == "Oma" {
			cfg.Gaeste.Beenden(e.ID)
		}
	}
	now = now.Add(2 * time.Hour)
	for _, path := range []string{GastPrefix + token, GastPrefix + kurz, GastPrefix + strings.Repeat("A", 43), GastPrefix, GastPrefix + kurz + "/x", GastPrefix + kurz + "?a=1"} {
		rec := gastReq(t, h, "GET", path, zuhauseIP, nil, nil)
		if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Diese Einladung ist abgelaufen.") || strings.Contains(rec.Body.String(), "Küchenlicht") {
			t.Errorf("%s: %d\n%s", path, rec.Code, rec.Body)
		}
	}
	if rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, url.Values{"geraet": {"light.flur"}, "tun": {"light.turn_on"}}, nil); rec.Code != http.StatusNotFound || len(fake.Calls()) != 0 {
		t.Fatalf("an ended invitation switched: %d %v", rec.Code, calls(fake))
	}
	if rec := gastReq(t, h, "GET", GastPrefix+kurz, zuhauseIP, nil, map[string]string{"Accept-Language": "en"}); !strings.Contains(rec.Body.String(), "This invitation has expired.") {
		t.Errorf("in English: %s", rec.Body)
	}
}

// Ein erlaubter Druck schaltet, landet wieder auf der Seite (303), wird
// geloggt (ohne den Namen des Gasts) und an der Einladung gezählt; ein gekippter
// Rollladen fährt richtig herum.
func TestGastSchaltet(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	cfg.Inverted = map[string]bool{"cover.kueche": true}
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	h := Gast(cfg)
	for _, c := range [][2]string{{"light.flur", "light.turn_on"}, {"switch.kaffee", "switch.turn_on"}, {"media_player.radio", "media_player.media_pause"},
		{"media_player.radio", "media_player.volume_up"}, {"cover.kueche", "cover.open_cover"}} {
		rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, url.Values{"geraet": {c[0]}, "tun": {c[1]}, "zurueck": {"/start"}}, nil)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != GastPrefix+token {
			t.Errorf("%v: %d %s", c, rec.Code, rec.Body)
		}
	}
	want := "light.turn_on light.flur,switch.turn_on switch.kaffee,media_player.media_pause media_player.radio,media_player.volume_up media_player.radio,cover.close_cover cover.kueche"
	if got := strings.Join(calls(fake), ","); got != want {
		t.Fatalf("calls\n got %s\nwant %s", got, want)
	}
	if !strings.Contains(logs.String(), " switched light.turn_on on #") || strings.Contains(logs.String(), "Oma") {
		t.Errorf("the log: %s", logs.String())
	}
	if !strings.Contains(logs.String(), "ha person=#") {
		t.Errorf("no witness line: %s", logs.String())
	}
	all, _ := cfg.Gaeste.Alle()
	if all[0].Mal != 5 || all[0].Zuletzt.IsZero() {
		t.Errorf("counted %d", all[0].Mal)
	}
}

// Eine Lampe lässt sich auf der Seite dimmen und färben, ein Rollladen auf eine Höhe
// stellen, mit denselben Blättern wie bei der Familie; 0 schaltet aus.
func TestGastStelltStufeUndFarbe(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht", "brightness": 128.0, "supported_color_modes": []any{"hs"}})
	fake.Set("cover.kueche", "open", map[string]any{"friendly_name": "Küchenrollo", "device_class": "shutter", "supported_features": 15.0, "current_position": 30.0})
	h := Gast(cfg)
	_, body, _ := strings.Cut(gastReq(t, h, "GET", GastPrefix+token, zuhauseIP, nil, map[string]string{"Accept-Language": "de"}).Body.String(), "<h1>")
	mustContain(t, body, ">50 %</button>", "type=range", `class=farbchip`, "Warmweiß", ">½</button>")
	mustNotContain(t, body, "action=/schalten", "onchange", "oninput") // the page's CSP runs no script in an attribute
	for _, f := range []url.Values{{"geraet": {"light.kueche"}, "tun": {"light.turn_on"}, "wert": {"25"}}, {"geraet": {"light.kueche"}, "tun": {"light.turn_on"}, "farbe": {"rot"}},
		{"geraet": {"light.kueche"}, "tun": {"light.turn_on"}, "wert": {"0"}}, {"geraet": {"cover.kueche"}, "tun": {"cover.set_cover_position"}, "wert": {"50"}}} {
		if rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, f, nil); rec.Code != http.StatusSeeOther {
			t.Errorf("%v: %d", f, rec.Code)
		}
	}
	c := fake.Calls()
	if got := strings.Join(calls(fake), ","); got != "light.turn_on light.kueche,light.turn_on light.kueche,light.turn_off light.kueche,cover.set_cover_position cover.kueche" {
		t.Fatalf("%s", got)
	}
	if fmt.Sprint(c[0].Data["brightness_pct"], c[1].Data["rgb_color"], c[3].Data["position"]) != "25 [255 0 0] 50" {
		t.Errorf("%+v", c)
	}
}

// Alles andere lehnt der Server ab, was immer die Seite schickt: ein Ding
// außerhalb der Einladung, das genannte Tor (auch nur „zu“), die Haustür,
// was versteckt ist, ein Wert, der nicht passt, eine Automation, ein
// Dienst, der nicht zum Ding passt, eine fremde Seite. Home Assistant
// hört nichts; mit Skript bleibt die Seite und der Satz kommt als Text.
func TestGastDarfNichtMehr(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	h := Gast(cfg)
	skript := map[string]string{"X-Homes-Skript": "1"}
	for _, c := range []struct {
		form url.Values
		hdr  map[string]string
		code int
	}{
		{url.Values{"geraet": {"light.bad"}, "tun": {"light.turn_on"}}, skript, http.StatusForbidden},
		{url.Values{"geraet": {"light.flur2"}, "tun": {"light.turn_on"}}, skript, http.StatusForbidden},
		{url.Values{"geraet": {"cover.garage"}, "tun": {"cover.close_cover"}}, skript, http.StatusForbidden},
		{url.Values{"geraet": {"cover.garage"}, "tun": {"cover.open_cover"}, "bestaetigt": {"ja"}}, skript, http.StatusForbidden},
		{url.Values{"geraet": {"lock.haustuer"}, "tun": {"lock.unlock"}}, skript, http.StatusBadRequest},
		{url.Values{"geraet": {"light.versteckt"}, "tun": {"light.turn_on"}}, skript, http.StatusForbidden},
		{url.Values{"geraet": {"light.kueche"}, "tun": {"light.turn_on"}, "farbe": {"rot"}, "wert": {"5"}}, skript, http.StatusBadRequest}, // a level or a colour, one
		{url.Values{"geraet": {"light.kueche"}, "tun": {"light.turn_on"}, "farbe": {"kariert"}}, skript, http.StatusBadRequest},
		{url.Values{"geraet": {"light.kueche"}, "tun": {"light.turn_on"}, "wert": {"500"}}, skript, http.StatusBadRequest},
		{url.Values{"geraet": {"light.kueche"}, "tun": {"light.turn_off"}, "wert": {"5"}}, skript, http.StatusBadRequest},
		{url.Values{"geraet": {"light.bad"}, "tun": {"light.turn_on"}, "wert": {"5"}}, skript, http.StatusForbidden},
		{url.Values{"geraet": {"cover.garage"}, "tun": {"cover.set_cover_position"}, "wert": {"10"}}, skript, http.StatusForbidden},
		{url.Values{"geraet": {"cover.kueche"}, "tun": {"cover.set_cover_position"}}, skript, http.StatusBadRequest},
		{url.Values{"geraet": {"automation.kueche"}, "tun": {"automation.turn_off"}}, skript, http.StatusBadRequest},
		{url.Values{"geraet": {"light.kueche"}, "tun": {"switch.turn_off"}}, skript, http.StatusBadRequest},
		{url.Values{"geraet": {"light.kueche"}, "tun": {"light.toggle"}}, skript, http.StatusBadRequest},
		{url.Values{"geraet": {"light.kueche"}, "tun": {"light.turn_off"}}, map[string]string{"X-Homes-Skript": "1", "Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
	} {
		rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, c.form, c.hdr)
		if rec.Code != c.code || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain") || !strings.Contains(rec.Body.String(), "Das darfst du hier nicht schalten.") {
			t.Errorf("%v: %d %q %s", c.form, rec.Code, rec.Header().Get("Content-Type"), rec.Body)
		}
	}
	if got := strings.Join(calls(fake), ","); got != "" {
		t.Fatalf("Home Assistant heard %s", got)
	}
	// without script: the page again, the sentence on it
	rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, url.Values{"geraet": {"light.bad"}, "tun": {"light.turn_on"}}, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "role=alert><p>Das darfst du hier nicht schalten.") || !strings.Contains(rec.Body.String(), "Küchenlicht") {
		t.Fatalf("without script: %d\n%s", rec.Code, rec.Body)
	}
}

// Antwortet Home Assistant nicht, sagt die Seite es in einem Satz; ein
// Druck, der nicht durchgeht, auch (502); die Seite bleibt.
func TestGastHausAntwortetNicht(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	h := Gast(cfg)
	fake.FailCalls(http.StatusServiceUnavailable)
	rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, url.Values{"geraet": {"light.flur"}, "tun": {"light.turn_on"}}, map[string]string{"X-Homes-Skript": "1"})
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "Das hat nicht geklappt") {
		t.Fatalf("a failed switch: %d %s", rec.Code, rec.Body)
	}
	fake.Down(true)
	rec = gastReq(t, h, "GET", GastPrefix+token, zuhauseIP, nil, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Licht und Geräte antworten gerade nicht.") {
		t.Fatalf("HA down: %d %s", rec.Code, rec.Body)
	}
}

// Zu viele Drücke einer Einladung kurz hintereinander: 429 mit einem
// Satz, danach geht es wieder; zu viele Anfragen einer Adresse auch.
func TestGastGedrosselt(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	now := time.Now()
	cfg.Now = func() time.Time { return now }
	h := Gast(cfg)
	form := url.Values{"geraet": {"light.flur"}, "tun": {"light.turn_on"}}
	for i := range gastSchaltPro {
		if rec := gastReq(t, h, "POST", GastPrefix+token, "192.168.178.30", form, nil); rec.Code != http.StatusSeeOther {
			t.Fatalf("switch %d: %d", i, rec.Code)
		}
	}
	rec := gastReq(t, h, "POST", GastPrefix+token, "192.168.178.31", form, map[string]string{"X-Homes-Skript": "1"}) // another phone, the same invitation
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "zu viel auf einmal") || len(fake.Calls()) != gastSchaltPro {
		t.Fatalf("one more: %d %s, %d calls", rec.Code, rec.Body, len(fake.Calls()))
	}
	now = now.Add(gastSchaltTakt)
	if rec := gastReq(t, h, "POST", GastPrefix+token, "192.168.178.31", form, nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("after a while: %d", rec.Code)
	}
	refused := 0 // the address's share is gastPro, a few more refilled while the test ran
	for range gastPro {
		if rec := gastReq(t, h, "GET", GastPrefix+token, "192.168.178.30", nil, nil); rec.Code == http.StatusTooManyRequests && rec.Header().Get("Retry-After") != "" {
			refused++
		}
	}
	if refused == 0 || refused > gastSchaltPro+3 {
		t.Fatalf("an address over its share: %d refused", refused)
	}
}

// Thrown out, the same browser is asked its name again once the invitation has a new QR code (field report 2026-12-26).
func TestGastAfterANewCode(t *testing.T) {
	_, cfg, token := gastHaus(t)
	all, err := cfg.Gaeste.Alle()
	if err != nil {
		t.Fatal(err)
	}
	e := all[0]
	eigen, p, err := cfg.Gaeste.Anmelden(e.ID, "Paul")
	if err != nil {
		t.Fatal(err)
	}
	keks := map[string]string{"Cookie": gastCookie + e.ID + "=" + eigen}
	cfg.Gaeste.Hinaus(e.ID, p.ID)
	if rec := gastReq(t, Gast(cfg), "GET", GastPrefix+token, zuhauseIP, nil, keks); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "neuen QR-Code") {
		t.Errorf("thrown out: %d %s", rec.Code, rec.Body)
	}
	neu, _, err := cfg.Gaeste.Neuer(e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rec := gastReq(t, Gast(cfg), "GET", GastPrefix+neu, zuhauseIP, nil, keks); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "name=name") {
		t.Errorf("with the new code: %d %s", rec.Code, rec.Body)
	}
}
