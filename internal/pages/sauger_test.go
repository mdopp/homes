package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

const robert = "vacuum." + hafake.Deebot

// saugerHaus is a house with the box's Deebot „Robert“ in the Flur (its
// last run ended yesterday 14:00 by Start's clock), pinned on Anna's Start.
func saugerHaus(t *testing.T) (*hafake.HA, StartConfig) {
	t.Helper()
	fake, hc := house(t)
	fake.ApplyCalls(true)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur"}}, nil, nil)
	fake.AddDeebot("flur", time.Date(2026, 10, 13, 14, 0, 0, 0, berlin(t)))
	return fake, StartConfig{HA: hc, Favorites: favorites(t, `{"anna": ["`+robert+`"]}`)}
}

func setRobert(fake *hafake.HA, state string) {
	fake.Set(robert, state, map[string]any{"friendly_name": "Robert"})
}

// The tile on Start (owner 2026-12-15): its name, its state in one word
// with the battery from its device, the round vacuum; a tap starts it
// („startet …“), while it cleans sends it home („fährt heim …“) with this
// run's area; stuck in red; out of reach, no tap at all.
func TestSaugerTileOnStart(t *testing.T) {
	fake, cfg := saugerHaus(t)
	_, body := startPage(t, cfg, "family")
	k := tileOf(t, section(t, body, "karte-deine-geraete"), robert)
	mustContain(t, k, `style="--farbe:var(--muted)"`, `>Robert</a>`, `<span class=worte>lädt · 46 %</span>`, bilder["vacuum"],
		`<input type=hidden name=geraet value="`+robert+`"><input type=hidden name=tun value="vacuum.start"><input type=hidden name=zurueck value="/start"><button data-laeuft="" class=tippen aria-label="Robert: Saugen"></button>`,
		`<span class=schaltet>startet …</span>`)

	setRobert(fake, "cleaning")
	_, body = startPage(t, cfg, "family")
	k = tileOf(t, section(t, body, "karte-deine-geraete"), robert)
	mustContain(t, k, `<li class="kachel aktiv`, `style="--farbe:var(--warn)"`, `<span class=worte>saugt · 12,5 m²</span>`,
		`name=tun value="vacuum.return_to_base"`, `aria-label="Robert: Zur Station"`, `<span class=schaltet>fährt heim …</span>`)

	setRobert(fake, "error")
	_, body = startPage(t, cfg, "family")
	k = tileOf(t, section(t, body, "karte-deine-geraete"), robert)
	mustContain(t, k, `style="--farbe:var(--bad)"`, `<span class=worte>steckt fest</span>`, `name=tun value="vacuum.start"`)

	setRobert(fake, "unavailable")
	_, body = startPage(t, cfg, "family")
	k = tileOf(t, section(t, body, "karte-deine-geraete"), robert)
	mustContain(t, k, `style="--farbe:var(--faint)"`, `<span class=worte>nicht erreichbar</span>`)
	mustNotContain(t, k, "<form", "name=tun")
}

// In its room on Räume: its row with its line and its tap's button, landing back on the room.
func TestSaugerInItsRoom(t *testing.T) {
	_, cfg := saugerHaus(t)
	_, body, _ := familyPage(t, Raeume, cfg, "GET", "/raeume", "family")
	flur := section(t, body, "karte-flur")
	mustContain(t, flur, "Robert", "lädt · 46 %", `name=tun value="vacuum.start"`, `name=zurueck value="/raeume#karte-flur"`,
		`<button data-laeuft="startet …">Saugen</button>`, `href="/raeume/`+robert+`"`)
	mustNotContain(t, flur, "Batterie", "Lebensdauer", "Karte</") // its device's entities are not things of their own here
}

// Its own page (a long press): Jetzt with state, battery, this run's area
// and time, the mop; the four buttons, each with its pressed words; the
// map through Homes; Pflege's bars, the filter „bald tauschen“ in words
// and colour; Letzte Reinigung; then the automations, ☆ and the way back.
func TestSaugerPage(t *testing.T) {
	fake, cfg := saugerHaus(t)
	code, body, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	if code != 200 {
		t.Fatalf("status %d", code)
	}
	mustContain(t, body, "<h1>Robert</h1>", "<h2 id=karte-jetzt>Jetzt</h2>", "lädt · 46 %", "46 %", "Akku", "12,5 m²", "Fläche dieser Reinigung",
		"23 min", "Dauer", "nicht angebracht", "Wischmopp",
		`name=tun value="vacuum.start"><input type=hidden name=zurueck value="/raeume/`+robert+`"><button data-laeuft="startet …">Saugen</button>`,
		`name=tun value="vacuum.pause"><input type=hidden name=zurueck value="/raeume/`+robert+`"><button data-laeuft="hält an …">Pause</button>`,
		`name=tun value="vacuum.return_to_base"><input type=hidden name=zurueck value="/raeume/`+robert+`"><button data-laeuft="fährt heim …">Zur Station</button>`,
		`name=tun value="vacuum.locate"><input type=hidden name=zurueck value="/raeume/`+robert+`"><button data-laeuft="piept …">Finden</button>`,
		`<img src="/raeume/`+robert+`/karte?v=2026-12-15T09%3A12%3A00%2B00%3A00" alt="Karte der Wohnung, wie Robert sie kennt" loading=lazy>`, // a new picture, a new address
		`<div hidden data-auffrischen=120 data-live=seite>`, // docked: the page's own pace
		`<h2>Pflege</h2>`, `<li class=bald><span class=teil>Filter</span><span class=wert>12 % · bald tauschen</span>`,
		`aria-valuenow=12 aria-label="Filter"><span style="width:12%">`,
		`<li><span class=teil>Hauptbürste</span><span class=wert>63 %</span>`, `<span class=teil>Seitenbürste</span><span class=wert>41 %</span>`,
		`<span class=teil>Pflegeeinheit</span><span class=wert>88 %</span>`,
		"<h2 id=karte-letzte-reinigung>Letzte Reinigung</h2>", "gestern 14:00", "fertig",
		"<h2 id=karte-automationen-mit-diesem-geraet>Automationen mit diesem Gerät</h2>", "Keine Automation nutzt dieses Gerät.",
		"★ Von Start nehmen", "<a href=/raeume>Alle Räume</a>")
	before(t, body, "Jetzt", "Pflege")
	before(t, body, "Pflege", "Letzte Reinigung")
	before(t, body, "Letzte Reinigung", "Automationen mit diesem Gerät")
	mustNotContain(t, body, "Verlegen", hafake.Deebot+"_karte") // its relocate button, the image's id: not the family's (its water select is a setting now, einstellungen_test.go)
	// in English
	req := httptest.NewRequest("GET", "/raeume/"+robert, nil)
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Accept-Language", "en")
	rec := httptest.NewRecorder()
	Ding(cfg).ServeHTTP(rec, req)
	mustContain(t, rec.Body.String(), "charging · 46 %", ">Clean</button>", ">Return to base</button>", "12 % · replace soon", "Main brush")
	// while it drives, the page and its map follow every few seconds (owner 2026-12-16: „aktualisiert sich nicht“)
	fake.Set(robert, "cleaning", map[string]any{"friendly_name": "Robert"})
	_, fahrend, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	mustContain(t, fahrend, `<div hidden data-auffrischen=5 data-live=seite>`)
}

// Out of reach: its line says so, no button but the sentence why; HA's
// device not read: what its own state says, still its page.
func TestSaugerPageOutOfReach(t *testing.T) {
	fake, cfg := saugerHaus(t)
	setRobert(fake, "unavailable")
	_, body, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	mustContain(t, body, "nicht erreichbar", "Home Assistant erreicht Robert gerade nicht: die Knöpfe gehen wieder, sobald er sich meldet.")
	mustNotContain(t, body, "vacuum.start", "vacuum.locate")

	fake.Set("vacuum.allein", "docked", map[string]any{"friendly_name": "Rudi", "battery_level": 70.0})
	_, body, _ = familyPage(t, Ding, cfg, "GET", "/raeume/vacuum.allein", "family")
	mustContain(t, body, "<h1>Rudi</h1>", "lädt · 70 %", ">Saugen</button>", "Rudi hat noch keine Karte: sie entsteht bei der ersten Reinigung.", "Noch keine Reinigung bekannt.")
	mustNotContain(t, body, "<h2>Pflege</h2>", "<img")
}

// The map comes through Homes from its device's image entity, served so
// nothing in the SVG runs; no other image goes out this way, and HA
// without the picture is said.
func TestSaugerKarte(t *testing.T) {
	fake, cfg := saugerHaus(t)
	req := httptest.NewRequest("GET", "/raeume/"+robert+"/karte", nil)
	req.Header.Set("Remote-User", "anna")
	rec := httptest.NewRecorder()
	Ding(cfg).ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/svg+xml" || rec.Body.String() != string(hafake.DeebotKarte.Daten) ||
		!strings.Contains(rec.Header().Get("Content-Security-Policy"), "sandbox") || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("map: %d %v %q", rec.Code, rec.Header(), rec.Body)
	}
	fake.SetBild("image.kamera", hafake.Bild{Typ: "image/jpeg", Daten: []byte("jpeg")})
	for _, p := range []string{"/raeume/image.kamera/karte", "/raeume/light.flur/karte", "/raeume/vacuum.keiner/karte", "/raeume/" + robert + "/karte/../x"} {
		req := httptest.NewRequest("GET", "/raeume/x", nil)
		req.URL.Path = p
		req.Header.Set("Remote-User", "anna")
		rec := httptest.NewRecorder()
		Ding(cfg).ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "jpeg") {
			t.Errorf("%s: %d %q", p, rec.Code, rec.Body)
		}
	}
	fake.SetBild("image."+hafake.Deebot+"_karte", hafake.Bild{Typ: "text/html", Daten: []byte("<script>")})
	rec = httptest.NewRecorder()
	Ding(cfg).ServeHTTP(rec, req2(robert))
	if rec.Code != http.StatusBadGateway || strings.Contains(rec.Body.String(), "<script>") || !strings.Contains(rec.Body.String(), "Robert hat noch keine Karte") {
		t.Errorf("no picture: %d %q", rec.Code, rec.Body)
	}
}

func req2(id string) *http.Request {
	req := httptest.NewRequest("GET", "/raeume/"+id+"/karte", nil)
	req.Header.Set("Remote-User", "anna")
	return req
}

// Its buttons through /schalten: done lands back on its page and HA got
// the call; failed and timed out (the script's request) are one sentence;
// what is no vacuum's button is refused.
func TestSaugerSchalten(t *testing.T) {
	fake, cfg := saugerHaus(t)
	for _, do := range []string{"vacuum.start", "vacuum.pause", "vacuum.return_to_base", "vacuum.locate"} {
		rec := post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {robert}, "tun": {do}, "zurueck": {"/raeume/" + robert}}, "anna", nil)
		calls := fake.Calls()
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/raeume/"+robert || calls[len(calls)-1].Domain+"."+calls[len(calls)-1].Service != do {
			t.Errorf("%s: %d %s %+v", do, rec.Code, rec.Header().Get("Location"), calls[len(calls)-1])
		}
	}
	if got, _ := (&ha.Client{URL: fake.URL, Token: "ha-token"}).State(t.Context(), robert); got.State != "returning" {
		t.Errorf("after Zur Station: %q", got.State) // the fake follows like HA
	}
	script := map[string]string{"X-Homes-Skript": "1"}
	form := url.Values{"geraet": {robert}, "tun": {"vacuum.start"}, "zurueck": {"/start"}}
	fake.FailCalls(http.StatusServiceUnavailable)
	if rec := post(t, Schalten(cfg), "/schalten", form, "anna", script); rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysSwitchFailed {
		t.Errorf("failed: %d %q", rec.Code, rec.Body)
	}
	fake.FailCalls(0)
	slow := cfg
	slow.HA = &ha.Client{URL: fake.URL, Token: "ha-token", HTTP: &http.Client{Timeout: time.Nanosecond}}
	if rec := post(t, Schalten(slow), "/schalten", form, "anna", script); rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysSwitchFailed {
		t.Errorf("timed out: %d %q", rec.Code, rec.Body)
	}
	n := len(fake.Calls())
	for _, do := range []string{"vacuum.send_command", "vacuum.set_fan_speed", "vacuum.clean_spot"} {
		post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {robert}, "tun": {do}, "zurueck": {"/start"}}, "anna", script)
	}
	if len(fake.Calls()) != n {
		t.Errorf("a refused command reached HA: %+v", fake.Calls()[n:])
	}
}
