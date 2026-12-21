package pages

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/rundgang"
)

var karteID = "image." + hafake.Deebot + "_karte"

// geraeteHaus is the Hauskarte's house whose Rundgang has placed the
// kitchen lamp (on), the living room's blind (open), the bathroom window
// (open), Robert and a temperature sensor on his map, and a lamp off any
// map; the hall lamp and the door lock have no place.
func geraeteHaus(t *testing.T) (*hafake.HA, StartConfig) {
	t.Helper()
	fake, cfg := hauskarteHaus(t)
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht"})
	fake.Set("light.flur", "off", map[string]any{"friendly_name": "Flurlicht"})
	fake.Set("cover.wohnzimmer", "open", map[string]any{"friendly_name": "Wohnzimmerrollo", "device_class": "shutter"})
	fake.Set("binary_sensor.bad_fenster", "on", map[string]any{"friendly_name": "Badfenster", "device_class": "window"})
	fake.Set("binary_sensor.bewegung", "on", map[string]any{"friendly_name": "Bewegung", "device_class": "motion"})
	fake.Set("lock.haustuer", "locked", map[string]any{"friendly_name": "Haustür"})
	fake.Set("sensor.temperatur", "21", map[string]any{"friendly_name": "Temperatur"})
	ps := map[string]rundgang.Platz{"light.flur": {X: 1.5, Y: 0.5, Karte: "422199614"}}
	for id, p := range map[string][2]float64{"light.kueche": {0.25, 0.5}, "cover.wohnzimmer": {0.75, 0.4}, "binary_sensor.bad_fenster": {0.1, 0.9}, robert: {0.5, 0.5}, "sensor.temperatur": {0.3, 0.3}} {
		ps[id] = rundgang.Platz{X: p[0], Y: p[1], Karte: "422199614"}
	}
	rundgangMit(t, &cfg, rundgang.Haus{Etagen: []rundgang.Etage{{Karten: []rundgang.Karte{robertsKarte("422199614")}, Plaetze: ps}}})
	return fake, cfg
}

// Live, the same for every viewer (owner 2026-12-16): each placed device
// where it sits; the lamp that is on glows and a tap switches it off,
// landing back on the map; the blind open, the window open, the robot,
// whose tap opens his sheet; each one's page on a long press; the sensor
// not, though it has a place; the Wi-Fi slot is there and empty; the
// layers' switch has „Geräte“ alone, a tap hides them. The page follows
// HA live. No one has a pencil: the places are the Rundgang's.
func TestHauskarteLive(t *testing.T) {
	_, cfg := geraeteHaus(t)
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "admins"}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, body, `data-live=seite`, `<div class="ebene wlan" hidden></div>`,
			`<div class="platz schaltbar an" style="left:25.00%;top:50.00%" data-seite="/raeume/light.kueche"><form method=post action=/schalten><input type=hidden name=geraet value="light.kueche"><input type=hidden name=tun value="light.turn_off"><input type=hidden name=zurueck value="/hauskarte"><button data-laeuft="" class=punkt aria-label="Küchenlicht: an`,
			`<span class=platz-name>Küchenlicht</span>`,
			`<div class="platz rollo offen" style="left:75.00%;top:40.00%" data-seite="/raeume/cover.wohnzimmer"><a class=punkt href="/raeume/cover.wohnzimmer" aria-label="Wohnzimmerrollo: `,
			`<div class="platz fenster offen" style="left:10.00%;top:90.00%" data-seite="/raeume/binary_sensor.bad_fenster">`,
			`<div class="platz sauger aus" style="left:50.00%;top:50.00%" data-seite="/raeume/`+robert+`"><button type=button class=punkt popovertarget="blatt-`+robert+`" aria-label="Robert: `,
			`<div class=ebenen-wahl role=group aria-label="Was die Karte zeigt"><form method=get action=/hauskarte><input type=hidden name=geraete value="aus"><button aria-pressed=true data-laeuft="Geräte …">Geräte</button></form></div>`,
			`<button type=button class=raum-marke popovertarget="raum-flur" style="left:50.00%;top:50.00%" data-x="0.5" data-y="0.5">Flur</button>`) // amid its devices: Robert in the Flur
		mustNotContain(t, body, "sensor.temperatur", `data-seite="/raeume/light.flur"`, "id=ablage", "data-platz=", `<button type=button class=chip popovertarget="blatt-`, "class=stift", "ordnen=1")
		_, aus, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?geraete=aus", v.user, v.groups)
		mustContain(t, aus, `<div class="ebene geraete" hidden>`, `<form method=get action=/hauskarte><button aria-pressed=false data-laeuft="Geräte …">Geräte</button></form>`)
	}
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1", "anna", "family")
	mustNotContain(t, anna, "?ordnen=1", "id=ablage", "<script>(function(){var f=document.querySelector('figure.hauskarte.ordnen')")
}

// Placing a device is the Rundgang's (owner 2026-12-21, ADR 0008): the
// edit mode's address shows the live map, its tray and handles are gone,
// and the old POST of a place is refused with nothing written.
func TestHauskartePlatzIstWeg(t *testing.T) {
	_, cfg := geraeteHaus(t)
	dir := t.TempDir()
	cfg.Plaetze = plaetze.Open(dir)
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1", "mdopp", "family,admins")
	mustContain(t, body, `<figure class="hauskarte" data-teil=`, "data-live=seite")
	mustNotContain(t, body, "id=ablage", "data-platz=", "ordnen", "Fertig")
	place := url.Values{"tun": {"platz"}, "geraet": {"light.flur"}, "x": {"0.4"}, "y": {"0.6"}, "karte": {karteID}}
	if rec := post(t, Hauskarte(cfg), HauskartePath, place, "mdopp", map[string]string{"Remote-Groups": "family,admins", "X-Homes-Skript": "1"}); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("a place posted: %d %s", rec.Code, rec.Body)
	}
	if _, err := os.Stat(filepath.Join(dir, plaetze.File)); !os.IsNotExist(err) {
		t.Errorf("plaetze.json written: %v", err)
	}
}

// A room's sheet (owner 2026-12-19: „Was zu einem Raum gehört“), the same
// devices for every viewer: its lamp with its switch, landing back on the
// floor as shown; its ×; a switch done lands there, one HA refuses or does
// not take is a sentence for the script, the sheet staying. Only an admin
// has „Im Haus einrichten“ in it.
func TestHauskarteRaumBlatt(t *testing.T) {
	fake, cfg, _ := etagenHaus(t)
	cfg.AppsURL = "https://apps.box.test"
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "admins"}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&wlan=1", v.user, v.groups)
		k := blatt(t, body, "raum-kueche")
		mustContain(t, k, `id="raum-kueche" class=blatt><button type=button class=zu popovertarget="raum-kueche" popovertargetaction=hide aria-label="Schließen">×</button>`,
			`<h2 id=karte-kueche>Küche</h2>`, `<input type=hidden name=geraet value="light.kueche"><input type=hidden name=tun value="light.turn_off"><input type=hidden name=zurueck value="/hauskarte?etage=eg&amp;wlan=1">`,
			`role=switch aria-checked=true`, "Küchenlicht")
		mustNotContain(t, k, "Flurlicht", "data-offen")
		if admin := v.groups != "family"; admin != strings.Contains(k, "<p class=im-haus>") {
			t.Errorf("%s: „Im Haus einrichten“ %v", v.user, !admin)
		}
	}
	form := url.Values{"geraet": {"light.kueche"}, "tun": {"light.turn_off"}, "zurueck": {"/hauskarte?etage=eg"}}
	script := map[string]string{"X-Homes-Skript": "1"}
	if rec := post(t, Schalten(cfg), "/schalten", form, "anna", script); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/hauskarte?etage=eg" {
		t.Errorf("done: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	fake.FailCalls(http.StatusServiceUnavailable)
	if rec := post(t, Schalten(cfg), "/schalten", form, "anna", script); rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysSwitchFailed {
		t.Errorf("failed: %d %q", rec.Code, rec.Body)
	}
}

// Where a button on the Hauskarte lands: the page with its floor, layers
// and open sheet; nothing that leaves it.
func TestBackToHauskarte(t *testing.T) {
	for in, want := range map[string]string{"/hauskarte": "/hauskarte", "/hauskarte?etage=eg&wlan=1": "/hauskarte?etage=eg&wlan=1",
		"/hauskarte?sauger=vacuum.x&gewechselt=filter": "/hauskarte?sauger=vacuum.x&gewechselt=filter", "/hauskarte/../box": "/start",
		"/hauskarte?x=//evil.example": "/start", "/hauskartex": "/start", "/hauskarte#a": "/start"} {
		if got := backTo(in); got != want {
			t.Errorf("%s: %s, not %s", in, got, want)
		}
	}
}
