package pages

import (
	"github.com/mdopp/homes/internal/ha"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/rundgang"
)

var karteID = "image." + hafake.Deebot + "_karte"

// geraeteHaus is etagenHaus whose Erdgeschoss plan has the kitchen lamp
// (on), the living room's blind (open), the bathroom window (open), Robert,
// a temperature sensor and a motion sensor on it; the hall lamp is not on
// the plan, the door lock is on it twice.
func geraeteHaus(t *testing.T) (*hafake.HA, StartConfig) {
	t.Helper()
	fake, cfg, rg := etagenHaus(t)
	fake.Set("cover.wohnzimmer", "open", map[string]any{"friendly_name": "Wohnzimmerrollo", "device_class": "shutter"})
	fake.Set("binary_sensor.bad_fenster", "on", map[string]any{"friendly_name": "Badfenster", "device_class": "window"})
	fake.Set("binary_sensor.bewegung", "on", map[string]any{"friendly_name": "Bewegung", "device_class": "motion"})
	fake.Set("lock.haustuer", "locked", map[string]any{"friendly_name": "Haustür"})
	fake.Set("sensor.temperatur", "21", map[string]any{"friendly_name": "Temperatur"})
	h := etagenModell()
	z := h.Etagen[1].Zeichnung
	z.Geraete = nil
	for id, p := range map[string][2]float64{"light.kueche": {3, 4}, "cover.wohnzimmer": {9, 4.8}, "binary_sensor.bad_fenster": {1.2, 0.8}, robert: {6, 4},
		"sensor.temperatur": {3.6, 5.6}, "binary_sensor.bewegung": {2, 2}, "lock.haustuer": {11, 1}} {
		z.Geraete = append(z.Geraete, rundgang.ZGeraet{Entity: id, X: p[0], Y: p[1], AX: p[0], AY: p[1]})
	}
	z.Geraete = append(z.Geraete, rundgang.ZGeraet{Entity: "lock.haustuer", X: 1, Y: 1, AX: 1, AY: 1})
	rg.Setze(h)
	return fake, cfg
}

// Live, the same for every viewer (owner 2026-12-16): each device of the
// plan where it sits, as its kind's symbol (the list names none here: by
// HA's domain, a window or a lock a sensor's), no name written; the lamp that is on glows and a tap switches it off,
// landing back on the plan; the blind open, the window open, the robot,
// whose tap opens his sheet, the lock a link to its page; each one's page
// on a long press; no sensor, though the plan has them; a device twice on
// the plan once. The layers' switch has „Geräte“, a tap hides them. The
// page follows HA live.
func TestHauskarteLive(t *testing.T) {
	_, cfg := geraeteHaus(t)
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "admins"}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, body, `data-live=seite`,
			`<div class="platz art-licht schaltbar an" style="left:25.00%;top:50.00%" title="Küchenlicht" data-seite="/raeume/light.kueche"><svg class=symbol`,
			`<path d="M-2 6.5L2 6.5"/></g></svg><form method=post action=/schalten><input type=hidden name=geraet value="light.kueche"><input type=hidden name=tun value="light.turn_off"><input type=hidden name=zurueck value="/hauskarte"><button data-laeuft="" class=punkt aria-label="Küchenlicht: an`,
			`<div class="platz art-rollo rollo offen" style="left:75.00%;top:40.00%" title="Wohnzimmerrollo" data-seite="/raeume/cover.wohnzimmer"><svg class=symbol viewBox="-13 -13 26 26" aria-hidden=true><circle class=ring r=13 /><g><rect x="-6" y="-6" width="12" height="12"/><path d="M-6 -4L6 -4"/></g></svg><a class=punkt href="/raeume/cover.wohnzimmer" aria-label="Wohnzimmerrollo: `,
			`<div class="platz art-sensor fenster offen" style="left:10.00%;top:90.00%" title="Badfenster" data-seite="/raeume/binary_sensor.bad_fenster"><svg class=symbol`,
			`<div class="platz art-sauger sauger aus" style="left:50.00%;top:50.00%" title="Robert" data-seite="/raeume/`+robert+`"><svg class=symbol`,
			`</svg><button type=button class=punkt popovertarget="blatt-`+robert+`" aria-label="Robert: `,
			`<div class="platz art-sensor ding" style="left:91.67%;top:87.50%" title="Haustür" data-seite="/raeume/lock.haustuer"><svg class=symbol`,
			`</svg><a class=punkt href="/raeume/lock.haustuer"`,
			`<form method=get action=/hauskarte><input type=hidden name=etage value="eg"><input type=hidden name=geraete value="aus"><button aria-pressed=true data-laeuft="Geräte …">Geräte</button></form>`)
		mustNotContain(t, body, "class=platz-name", "sensor.temperatur", "binary_sensor.bewegung", `data-seite="/raeume/light.flur"`, `<button type=button class=chip popovertarget="blatt-`, "class=stift", "ordnen=1")
		if n := strings.Count(body, `data-seite="/raeume/lock.haustuer"`); n != 1 {
			t.Errorf("the lock %d times", n)
		}
		_, aus, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?geraete=aus", v.user, v.groups)
		mustContain(t, aus, `<div class="ebene geraete" hidden>`, `<form method=get action=/hauskarte><input type=hidden name=etage value="eg"><button aria-pressed=false data-laeuft="Geräte …">Geräte</button></form>`)
	}
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1", "anna", "family")
	mustNotContain(t, anna, "?ordnen=1", "id=ablage")
}

// Placing a device is the Rundgang's (owner 2026-12-21, ADR 0008): the
// edit mode's address shows the live map, its tray and handles are gone,
// and the old POST of a place is refused with nothing written.
func TestHauskartePlatzIstWeg(t *testing.T) {
	_, cfg := geraeteHaus(t)
	cfg.Daten = t.TempDir()
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1", "mdopp", "family,admins")
	mustContain(t, body, `<figure class=hauskarte data-teil=`, "data-live=seite")
	mustNotContain(t, body, "id=ablage", "data-platz=", "ordnen", "Fertig")
	place := url.Values{"tun": {"platz"}, "geraet": {"light.flur"}, "x": {"0.4"}, "y": {"0.6"}, "karte": {karteID}}
	if rec := post(t, Hauskarte(cfg), HauskartePath, place, "mdopp", map[string]string{"Remote-Groups": "family,admins", "X-Homes-Skript": "1"}); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("a place posted: %d %s", rec.Code, rec.Body)
	}
	if es, err := os.ReadDir(cfg.Daten); err != nil || len(es) != 0 {
		t.Errorf("a place written: %v %v", es, err)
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

// Each kind wears the Rundgang's symbol (geraete.js symbolMalen): a bulb, a
// screen, a speaker, a blind's slats (one up while open, three down while
// shut), a switch's knob (up while on), a radiator, the robot, a sensor; a
// kind the list does not name by HA's domain, else a sensor's.
func TestHauskarteSymbole(t *testing.T) {
	st := func(id, state string) ha.State { return ha.State{EntityID: id, State: state} }
	for _, c := range []struct {
		art   string
		s     ha.State
		want  string
		nicht string
	}{
		{"licht", st("light.a", "off"), `<circle cx="0" cy="-2" r="5"/><path d="M-2.5 4L2.5 4"/><path d="M-2 6.5L2 6.5"/>`, ""},
		{"tv", st("media_player.tv", "off"), `<rect x="-7" y="-5" width="14" height="9"/><path d="M-3 7L3 7"/>`, ""},
		{"lautsprecher", st("media_player.box", "off"), `<rect x="-5" y="-7" width="10" height="14"/><circle cx="0" cy="2" r="2.5"/><circle cx="0" cy="-4" r="1" class=voll/>`, ""},
		{"rollo", st("cover.a", "open"), `<rect x="-6" y="-6" width="12" height="12"/><path d="M-6 -4L6 -4"/></g>`, `M-6 -2`},
		{"rollo", st("cover.a", "closed"), `<path d="M-6 -2L6 -2"/><path d="M-6 1L6 1"/><path d="M-6 4L6 4"/></g>`, `M-6 -4`},
		{"schalter", st("switch.a", "on"), `<rect x="-4" y="-7" width="8" height="14"/><circle cx="0" cy="-3" r="2" class=voll/>`, ""},
		{"schalter", st("switch.a", "off"), `<circle cx="0" cy="3" r="2" class=voll/>`, ""},
		{"heizung", st("climate.a", "heat"), `<path d="M-5 -6L-5 6"/><path d="M-1.7 -6L-1.7 6"/><path d="M1.7 -6L1.7 6"/><path d="M5 -6L5 6"/>`, ""},
		{"sauger", st("vacuum.a", "docked"), `<circle cx="0" cy="0" r="6"/><circle cx="0" cy="-2" r="1.5" class=voll/>`, ""},
		{"sensor", st("binary_sensor.a", "on"), `<circle cx="0" cy="0" r="2" class=voll/><path d="M4.18 -4.3A6 6 0 0 1 4.18 4.3"/>`, ""},
	} {
		got := symbol(c.art, c.s)
		if !strings.HasPrefix(got, `<svg class=symbol viewBox="-13 -13 26 26" aria-hidden=true><circle class=ring r=13 /><g>`) || !strings.Contains(got, c.want) || (c.nicht != "" && strings.Contains(got, c.nicht)) {
			t.Errorf("%s %s: %s", c.art, c.s.State, got)
		}
	}
	for _, c := range []struct{ art, id, want string }{
		{"tv", "media_player.a", "tv"}, {"", "light.a", "licht"}, {"lampe", "light.a", "licht"}, {"", "switch.a", "schalter"}, {"", "cover.a", "rollo"},
		{"", "media_player.a", "lautsprecher"}, {"", "vacuum.a", "sauger"}, {"", "climate.a", "heizung"}, {"", "lock.a", "sensor"}, {"", "binary_sensor.a", "sensor"},
	} {
		if got := symbolArt(c.art, ha.State{EntityID: c.id}); got != c.want {
			t.Errorf("symbolArt(%q, %s) = %s, want %s", c.art, c.id, got, c.want)
		}
	}
}

// Live as the Rundgang draws it: a lamp that is on in its colour (its
// nearest chip's), one in white without; a player that plays ringed, one
// that is off not.
func TestHauskarteSymbolZustand(t *testing.T) {
	fake, cfg, rg := etagenHaus(t)
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht", "color_mode": "hs", "rgb_color": []any{250, 10, 5}})
	fake.Set("media_player.tv", "playing", map[string]any{"friendly_name": "TV"})
	fake.Set("media_player.box", "off", map[string]any{"friendly_name": "Box"})
	h := etagenModell()
	z := h.Etagen[1].Zeichnung
	z.Geraete = append(z.Geraete, rundgang.ZGeraet{Entity: "media_player.tv", Art: "tv", X: 6, Y: 6, AX: 6, AY: 6}, rundgang.ZGeraet{Entity: "media_player.box", Art: "lautsprecher", X: 3, Y: 3, AX: 3, AY: 3})
	rg.Setze(h)
	cfg.HA = haVon(fake)
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	mustContain(t, body, `<div class="platz art-licht schaltbar an" style="--farbe:#ff0000;left:25.00%;`, `<div class="platz art-tv ding spielt" style="left:50.00%;top:25.00%" title="TV"`,
		`<div class="platz art-lautsprecher ding" style="left:25.00%;top:62.50%" title="Box"`, `.platz.art-licht.an .ring{fill:var(--farbe,var(--warn))}`, `.platz.spielt .ring{stroke:var(--ok);stroke-width:3}`)
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht"})
	cfg.HA = haVon(fake) // past the registry's cache
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	mustContain(t, body, `<div class="platz art-licht schaltbar an" style="left:25.00%;`)
	mustNotContain(t, body, "--farbe:#")
}
