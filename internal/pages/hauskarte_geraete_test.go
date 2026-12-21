package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/plaetze"
)

var karteID = "image." + hafake.Deebot + "_karte"

// geraeteHaus is the Hauskarte's house with devices to place and a store
// where the kitchen lamp (on), the living room's blind (open), the
// bathroom window (open) and Robert sit; the hall lamp and the door lock
// are not placed yet; a temperature sensor never can be.
func geraeteHaus(t *testing.T) (*hafake.HA, StartConfig, *plaetze.Store) {
	t.Helper()
	fake, cfg := hauskarteHaus(t)
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht"})
	fake.Set("light.flur", "off", map[string]any{"friendly_name": "Flurlicht"})
	fake.Set("cover.wohnzimmer", "open", map[string]any{"friendly_name": "Wohnzimmerrollo", "device_class": "shutter"})
	fake.Set("binary_sensor.bad_fenster", "on", map[string]any{"friendly_name": "Badfenster", "device_class": "window"})
	fake.Set("binary_sensor.bewegung", "on", map[string]any{"friendly_name": "Bewegung", "device_class": "motion"})
	fake.Set("lock.haustuer", "locked", map[string]any{"friendly_name": "Haustür"})
	fake.Set("sensor.temperatur", "21", map[string]any{"friendly_name": "Temperatur"})
	store := plaetze.Open(t.TempDir())
	for id, p := range map[string][2]float64{"light.kueche": {0.25, 0.5}, "cover.wohnzimmer": {0.75, 0.4}, "binary_sensor.bad_fenster": {0.1, 0.9}, robert: {0.5, 0.5}, "sensor.temperatur": {0.3, 0.3}} {
		if err := store.Setze(id, plaetze.Platz{X: p[0], Y: p[1], Karte: karteID}); err != nil {
			t.Fatal(err)
		}
	}
	cfg.Plaetze = store
	return fake, cfg, store
}

// Live, the same for every viewer (owner 2026-12-16): each placed device
// where it sits; the lamp that is on glows and a tap switches it off,
// landing back on the map; the blind open, the window open, the robot,
// whose tap opens his sheet; each one's page on a long press; the sensor
// not, though it has a place; the Wi-Fi slot is there and empty; the
// layers' switch has „Geräte“ alone, a tap hides them. The page follows
// HA live. Only an admin has the pencil.
func TestHauskarteLive(t *testing.T) {
	_, cfg, _ := geraeteHaus(t)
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
		mustNotContain(t, body, "sensor.temperatur", "light.flur", "id=ablage", "data-platz=", `<button type=button class=chip popovertarget="blatt-`)
		if admin := v.groups != "family"; admin != strings.Contains(body, `<a class=stift href="/hauskarte?ordnen=1"`) {
			t.Errorf("%s: the pencil %v", v.user, !admin)
		}
		_, aus, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?geraete=aus", v.user, v.groups)
		mustContain(t, aus, `<div class="ebene geraete" hidden>`, `<form method=get action=/hauskarte><button aria-pressed=false data-laeuft="Geräte …">Geräte</button></form>`)
	}
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1", "anna", "family")
	mustNotContain(t, anna, "?ordnen=1", "id=ablage", "<script>(function(){var f=document.querySelector('figure.hauskarte.ordnen')")
}

// The edit mode, an admin's: the placed ones as handles (no tap, no long
// press), the tray with the rooms not placed and the rest by room — never
// the sensor or a motion detector —, the line for what happens, Fertig;
// no live refresh under the finger.
func TestHauskarteOrdnen(t *testing.T) {
	fake, cfg, _ := geraeteHaus(t)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur"}}, nil, []map[string]any{{"entity_id": "light.flur", "area_id": "flur"}})
	fake.AddDeebot("flur", time.Now())
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1", "mdopp", "family,admins")
	mustContain(t, body, `<figure class="hauskarte ordnen" data-karte="`+karteID+`"`, `<h2>Karte bearbeiten</h2>`,
		`<div class="platz schaltbar an" style="left:25.00%;top:50.00%"><button type=button class=punkt data-platz="light.kueche" aria-label="Küchenlicht"></button>`,
		`<p class=platz-stand id=platz-stand role=status aria-live=polite></p>`, `<p class=k>Noch nicht auf der Karte</p><div class=ablage-reihe>`,
		`<button type=button class=ablage-ding data-platz="light.flur" data-gewaehlt="Flurlicht: tipp jetzt auf seinen Platz auf der Karte.">Flurlicht<span class=k>Flur</span></button>`,
		`data-platz="lock.haustuer"`, `<a class=knopf href="/hauskarte">Fertig</a>`, "figure.hauskarte.ordnen",
		`<div class="platz raum" style="left:50.00%;top:50.00%"><button type=button class=punkt data-platz="area.flur">Flur</button></div>`)
	mustNotContain(t, body, "data-live=", `data-platz="sensor.temperatur"`, `data-platz="binary_sensor.bewegung"`, `data-seite=`, "Nur einen Raum saugen")
	before(t, body, "Karte bearbeiten", "<figure")
	before(t, body, `data-platz="light.flur"`, `data-platz="lock.haustuer"`) // a room first, none last
}

// Placing, from Homes' own page and an admin's alone: a spot saved (204
// for the script), moved, taken away; a spot off the map, a device that
// cannot sit there or does not exist, refused with a sentence and the
// file as it was.
func TestHauskartePlatzSetzen(t *testing.T) {
	_, cfg, store := geraeteHaus(t)
	postAs := func(form url.Values, user, groups string) *httptest.ResponseRecorder {
		return post(t, Hauskarte(cfg), HauskartePath, form, user, map[string]string{"Remote-Groups": groups, "X-Homes-Skript": "1"})
	}
	place := url.Values{"tun": {"platz"}, "geraet": {"light.flur"}, "x": {"0.4"}, "y": {"0.6"}, "karte": {karteID}}
	if rec := postAs(place, "mdopp", "family,admins"); rec.Code != http.StatusNoContent {
		t.Fatalf("placed: %d %s", rec.Code, rec.Body)
	}
	ps, _ := store.Auf(karteID, "", true)
	if p := ps["light.flur"]; p.X != 0.4 || p.Y != 0.6 {
		t.Errorf("stored %+v", p)
	}
	for _, c := range []struct {
		form         url.Values
		user, groups string
		code         int
		say          string
	}{
		{place, "anna", "family", http.StatusForbidden, "Die Geräte platziert ein Admin"},
		{url.Values{"tun": {"platz"}, "geraet": {"light.flur"}, "x": {"1.4"}, "y": {"0.6"}, "karte": {karteID}}, "mdopp", "family,admins", http.StatusBadRequest, "Dieser Platz liegt nicht auf der Karte."},
		{url.Values{"tun": {"platz"}, "geraet": {"light.flur"}, "x": {"zwei"}, "y": {"0.6"}, "karte": {karteID}}, "mdopp", "family,admins", http.StatusBadRequest, "lässt sich nicht auf die Karte legen"},
		{url.Values{"tun": {"platz"}, "geraet": {"sensor.temperatur"}, "x": {"0.5"}, "y": {"0.5"}, "karte": {karteID}}, "mdopp", "family,admins", http.StatusBadRequest, "lässt sich nicht auf die Karte legen"},
		{url.Values{"tun": {"platz"}, "geraet": {"light.gibtsnicht"}, "x": {"0.5"}, "y": {"0.5"}, "karte": {karteID}}, "mdopp", "family,admins", http.StatusBadRequest, "lässt sich nicht auf die Karte legen"},
	} {
		rec := postAs(c.form, c.user, c.groups)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.say) {
			t.Errorf("%v as %s: %d %q", c.form, c.user, rec.Code, rec.Body)
		}
	}
	if ps, _ := store.Auf(karteID, "", true); ps["light.flur"].X != 0.4 {
		t.Errorf("a refused place changed the file: %+v", ps["light.flur"])
	}
	if rec := postAs(url.Values{"tun": {"weg"}, "geraet": {"light.flur"}}, "mdopp", "family,admins"); rec.Code != http.StatusNoContent {
		t.Errorf("taken away: %d", rec.Code)
	}
	if ps, _ := store.Auf(karteID, "", true); len(ps) != 5 || ps["light.flur"] != (plaetze.Platz{}) {
		t.Errorf("after taking away: %+v", ps)
	}
	if rec := post(t, Hauskarte(cfg), HauskartePath, place, "mdopp", map[string]string{"Remote-Groups": "family,admins", "Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Errorf("from elsewhere: %d", rec.Code)
	}
	rec := post(t, Hauskarte(cfg), HauskartePath, place, "mdopp", map[string]string{"Remote-Groups": "family,admins"})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?ordnen=1" {
		t.Errorf("without script: %d %v", rec.Code, rec.Header())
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
