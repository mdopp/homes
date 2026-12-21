package pages

import (
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/rundgang/rundgangfake"
	"github.com/mdopp/homes/internal/sauger"
)

// hauskarteHaus is Robert in the Flur with the house's rooms Flur, Küche,
// Wohnzimmer, no floors; HA keeps no mapping of his rooms yet. The
// Rundgang keeps his one map, no device placed on it.
func hauskarteHaus(t *testing.T) (*hafake.HA, StartConfig) {
	t.Helper()
	fake, hc := house(t)
	fake.ApplyCalls(true)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur"}, {"area_id": "kueche", "name": "Küche"}, {"area_id": "wohnzimmer", "name": "Wohnzimmer"}}, nil, nil)
	fake.AddDeebot("flur", time.Date(2026, 10, 13, 14, 0, 0, 0, berlin(t)))
	cfg := StartConfig{HA: hc}
	rundgangMit(t, &cfg, rundgang.Haus{Etagen: []rundgang.Etage{{Karten: []rundgang.Karte{robertsKarte("422199614")}}}})
	return fake, cfg
}

// karteStand is when the Rundgang kept Robert's maps in the tests.
var karteStand = time.Date(2026, 12, 20, 9, 30, 0, 0, time.UTC)

// robertsKarte is Robert's map name as the Rundgang keeps it.
func robertsKarte(name string) rundgang.Karte {
	return rundgang.Karte{Sauger: robert, Karte: name, Typ: "image/svg+xml", Stand: karteStand, Px: [2]int{120, 80}, Bild: rundgangfake.Pfad(robert, name)}
}

// rundgangMit gives cfg a Rundgang that keeps h, each of its maps' pictures hafake's map.
func rundgangMit(t *testing.T, cfg *StartConfig, h rundgang.Haus) *rundgangfake.Server {
	t.Helper()
	rg := rundgangfake.New()
	t.Cleanup(rg.Close)
	rg.Setze(h)
	for _, e := range h.Etagen {
		for _, k := range e.Karten {
			rg.Legen(k.Sauger, k.Karte, rundgangfake.Bild{Typ: hafake.DeebotKarte.Typ, Daten: hafake.DeebotKarte.Daten})
		}
	}
	cfg.Rundgang = rg.Client()
	return rg
}

func mapping(fake *hafake.HA) any {
	opts, _ := fake.Entity(robert)["options"].(map[string]any)
	v, _ := opts["vacuum"].(map[string]any)
	return v["area_mapping"]
}

// The joystick on his page (owner 2026-12-15): five keys, Stopp in the
// middle, each with its words while held, and the script that holds and
// stops; out of reach none.
func TestSaugerJoystick(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	_, body, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	f := abschnitt(t, body, "fahren")
	mustContain(t, f, "<h2>Fahren</h2>", "Gedrückt halten: Robert fährt, solange du drückst",
		`data-fahrt=forward data-laeuft="fährt vorwärts …" aria-label="Vorwärts">▲</button>`,
		`data-fahrt=stop data-laeuft="hält an …" aria-label="Stopp">Stopp</button>`,
		`data-fahrt=turnLeft`, `data-fahrt=turnRight`, `data-fahrt=backward`, `data-geraet="`+robert+`"`,
		`data-fehler="Robert nimmt das Fahren gerade nicht an.`, `data-zulange="Robert antwortet nicht.`, `data-steht="steht"`)
	mustContain(t, body, "window.homesFahren", "visibilitychange", "pagehide", "keepalive", "},300)", "},250)")
	mustContain(t, body, `<a href=/hauskarte>Zur Hauskarte</a>`)
	setRobert(fake, "unavailable")
	_, body, _ = familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	mustNotContain(t, body, "data-fahrt")
}

// /schalten drives him: the act as send_command move; a repeat the same
// call; Stopp; an act or a command he does not take is refused and HA
// hears nothing; failed and timed out are a sentence for the script.
func TestSaugerFahrenSchalten(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	script := map[string]string{"X-Homes-Skript": "1"}
	for _, f := range []struct{ fahrt, wieder string }{{"forward", ""}, {"forward", "1"}, {"turnLeft", "1"}, {"stop", ""}, {"stop", "1"}} {
		rec := post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {robert}, "tun": {"vacuum.send_command"}, "fahrt": {f.fahrt}, "wieder": {f.wieder}, "zurueck": {"/raeume/" + robert}}, "anna", script)
		calls := fake.Calls()
		last := calls[len(calls)-1]
		if rec.Code != http.StatusSeeOther || last.Service != "send_command" || !reflect.DeepEqual(last.Data["params"], map[string]any{"act": f.fahrt}) || last.Data["command"] != "move" {
			t.Errorf("%v: %d %+v", f, rec.Code, last)
		}
	}
	n := len(fake.Calls())
	for _, form := range []url.Values{
		{"geraet": {robert}, "tun": {"vacuum.send_command"}, "fahrt": {"jump"}},
		{"geraet": {robert}, "tun": {"vacuum.send_command"}},
		{"geraet": {robert}, "tun": {"vacuum.send_command"}, "fahrt": {"forward"}, "wert": {"50"}},
		{"geraet": {robert}, "tun": {"vacuum.clean_area"}},
		{"geraet": {robert}, "tun": {"vacuum.clean_area"}, "raum": {"Küche!"}},
	} {
		if rec := post(t, Schalten(cfg), "/schalten", form, "anna", script); rec.Code != http.StatusBadRequest {
			t.Errorf("%v: %d", form, rec.Code)
		}
	}
	if len(fake.Calls()) != n {
		t.Errorf("a refused drive reached HA: %+v", fake.Calls()[n:])
	}
	fake.FailCalls(http.StatusServiceUnavailable)
	rec := post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {robert}, "tun": {"vacuum.send_command"}, "fahrt": {"forward"}}, "anna", script)
	if rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysSwitchFailed {
		t.Errorf("failed: %d %q", rec.Code, rec.Body)
	}
}

// „Nur einen Raum saugen“ on his page, per viewer as device pages are
// everyone's: without a mapping everyone, the owner, another person and
// an admin, the same sentence how Homes matches them (by name); with one,
// everyone a button per room, which calls clean_area with that area and
// lands back.
func TestSaugerRaeume(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	for _, v := range []struct{ user, groups, want string }{
		{"mdopp", "family,admins", ""}, {"anna", "family", ""}, {"ben", "family,admins", ""},
	} {
		_, body, _ := familyPageAs(t, Ding, cfg, "GET", "/raeume/"+robert, v.user, v.groups)
		mustContain(t, abschnitt(t, body, "raeume"), "Nur einen Raum saugen",
			"Die Räume, die Robert kennt, sind noch keinem Raum im Haus zugeordnet. Benenn die Räume in der App des Saugroboters so wie im Haus, dann ordnet Homes sie selbst zu.")
		mustNotContain(t, body, "#zuordnen", "Räume zuordnen")
	}
	if err := haVon(fake).SetzeRaumzuordnung(t.Context(), robert, map[string][]string{"kueche": {"422199614_1"}, "wohnzimmer": {"422199614_2", "422199614_3"}}, nil); err != nil {
		t.Fatal(err)
	}
	var seen []string
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "family,admins"}} {
		_, body, _ := familyPageAs(t, Ding, cfg, "GET", "/raeume/"+robert, v.user, v.groups)
		r := abschnitt(t, body, "raeume")
		mustContain(t, r, `<input type=hidden name=tun value=vacuum.clean_area><input type=hidden name=raum value="kueche">`,
			`<button data-laeuft="startet …">Nur Küche saugen</button>`, "Nur Wohnzimmer saugen")
		before(t, r, "Nur Küche", "Nur Wohnzimmer")
		seen = append(seen, r)
	}
	if seen[0] != seen[1] || seen[1] != seen[2] {
		t.Error("the owner, another person and an admin see different rooms")
	}
	rec := post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {robert}, "tun": {"vacuum.clean_area"}, "raum": {"kueche"}, "zurueck": {HauskartePath}}, "anna", nil)
	calls := fake.Calls()
	if last := calls[len(calls)-1]; rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath || last.Service != "clean_area" ||
		!reflect.DeepEqual(last.Data["cleaning_area_id"], []any{"kueche"}) {
		t.Errorf("clean_area: %d %s %+v", rec.Code, rec.Header().Get("Location"), last)
	}
	// HA without CLEAN_AREA (an older HA, or a robot that cannot): it says so, no buttons
	fake.Set(robert, "docked", map[string]any{"friendly_name": "Robert", "supported_features": 13180.0})
	_, body, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	mustContain(t, abschnitt(t, body, "raeume"), "Einzelne Räume kann Home Assistant mit Robert nicht saugen lassen")
	mustNotContain(t, abschnitt(t, body, "raeume"), "<form")
}

// The Hauskarte (owner 2026-12-19: „Die Karte ist die Bedienung“), per
// viewer — the owner, another person, an admin who is not the owner: the
// map through Homes in a figure with room for layers, no sentence above
// it, no bare link to Robert, no rooms' chips; a sheet per room and one
// for Robert, „Nur einen Raum saugen“ in his. Only an admin's view matches
// Robert's rooms to the house's by name (Küche, Wohnzimmer, Flur; Bad is
// none of the house's) and saves it; then everyone has „Nur hier saugen“
// in those rooms' sheets. No pencil without a store to place devices in,
// no „Im Haus ansehen“ without the apps' address. The page is under
// Räume while a map exists.
func TestHauskartePage(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	logs := logZeilen(t)
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	mustContain(t, anna, "<h1>Hauskarte</h1>", `<figure class="hauskarte" data-teil="karte-`+robert+`-343232313939363134"><img src="/raeume/`+robert+`/karte?v=`,
		`<div class=ebenen><div class="ebene wlan" hidden></div><div class="ebene geraete"></div><div class="ebene raeume"></div></div>`,
		`<div popover id="raum-kueche" class=blatt>`, `<div popover id="raum-flur" class=blatt>`, `<div popover id="blatt-`+robert+`" class=blatt>`,
		`<button type=button class=chip popovertarget="blatt-`+robert+`">Robert</button>`, "In diesem Raum ist noch kein Gerät.", "dann ordnet Homes sie selbst zu.")
	mustNotContain(t, anna, "beim Saugen von der Wohnung gezeichnet", "Räume auf dieser Etage", `<p><a href="/raeume/`, "einrichten", "Noch offen", "class=stift", "Im Haus ansehen", "class=haus-knoepfe", "Nur hier saugen", "<select")
	if mapping(fake) != nil {
		t.Fatalf("another person's view matched the rooms: %v", mapping(fake))
	}
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		_, admin, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		raeume := abschnitt(t, admin, "raeume")
		mustContain(t, raeume, "Nur Flur saugen", "Nur Küche saugen", "Nur Wohnzimmer saugen")
		mustContain(t, admin, `<input type=hidden name=raum value="kueche"><input type=hidden name=zurueck value="/hauskarte"><button data-laeuft="startet …">Nur hier saugen</button>`)
		mustNotContain(t, admin, "class=stift", "<select")
	}
	want := map[string]any{"flur": []any{"422199614_3"}, "kueche": []any{"422199614_1"}, "wohnzimmer": []any{"422199614_2"}}
	if got := mapping(fake); !reflect.DeepEqual(got, want) {
		t.Errorf("matched by name: %#v", got)
	}
	if l := logs(); strings.Count(l, "rooms matched by name by itself") != 1 {
		t.Errorf("logged: %s", l)
	}
	_, anna, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	mustContain(t, anna, "Nur hier saugen", "Nur Küche saugen")
	cfg.AppsURL = "https://apps.box.test"
	_, anna, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	mustContain(t, anna, `<p class=haus-knoepfe><a class=knopf href="https://apps.box.test/rundgang/">Im Haus ansehen</a></p>`)
	before(t, anna, "</figure>", "Im Haus ansehen")
	_, raeume, _ := familyPage(t, Raeume, cfg, "GET", "/raeume", "family")
	mustContain(t, raeume, `<a href=/hauskarte>Hauskarte</a>`)
	code, _, _ := familyPage(t, Hauskarte, cfg, "GET", "/hauskarte/x", "family")
	if code != http.StatusNotFound {
		t.Errorf("/hauskarte/x: %d", code)
	}
}

// Names are matched as a person reads them: case, umlauts written out,
// Bad ≈ Badezimmer, Wohnzimmer ≈ Wohnen; a name two rooms of the house
// share, a room matched already and a name of none stay to be asked.
func TestRaeumeErraten(t *testing.T) {
	namen := map[string]string{"kueche": "Küche", "bad": "Badezimmer", "wz": "Wohnzimmer", "k1": "Kinderzimmer", "k2": "kinderzimmer", "buero": "Büro"}
	z := sauger.Zuordnung{Segmente: []ha.Segment{{ID: "1", Name: "KUECHE"}, {ID: "2", Name: "Bad"}, {ID: "3", Name: "Wohnen"}, {ID: "4", Name: "Kinderzimmer"},
		{ID: "5", Name: "Büro"}, {ID: "6", Name: "Keller"}, {ID: "7", Name: ""}}, Area: map[string]string{"5": "kueche"}}
	got := raeumeErraten(z, namen)
	if want := map[string]string{"1": "kueche", "2": "bad", "3": "wz"}; !reflect.DeepEqual(got, want) {
		t.Errorf("matched %v, want %v", got, want)
	}
	if w := zuordnungMit(z, got); w["5"] != "kueche" || w["6"] != "" || w["1"] != "kueche" || len(w) != 7 {
		t.Errorf("with the rest: %v", w)
	}
}

// No robot vacuum: the page says so, and Räume has no link to it.
func TestHauskarteWithoutRobot(t *testing.T) {
	_, hc := house(t)
	cfg := StartConfig{HA: hc}
	_, body, _ := familyPage(t, Hauskarte, cfg, "GET", HauskartePath, "family")
	mustContain(t, body, "Noch kein Saugroboter hat eine Karte des Hauses gezeichnet.")
	_, raeume, _ := familyPage(t, Raeume, cfg, "GET", "/raeume", "family")
	mustNotContain(t, raeume, "/hauskarte")
}

// Robert's room no name matches (the Bad: none of the house's) is asked
// nowhere (owner 2026-12-20: five rows of „Default“, „Und was soll das
// sein?“): no list, no open step, for the owner and another admin; the
// rooms a name matches are saved by Homes itself. The old list's answer
// is no route any more and saves nothing.
func TestHauskarteFragtKeineListe(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1", v.user, v.groups)
		mustNotContain(t, body, "id=zuordnen", "<select", "– keiner –", "Welcher Raum ist das")
		_, view, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustNotContain(t, view, "Räume zuordnen", "#zuordnen")
	}
	want := map[string]any{"flur": []any{"422199614_3"}, "kueche": []any{"422199614_1"}, "wohnzimmer": []any{"422199614_2"}}
	if got := mapping(fake); !reflect.DeepEqual(got, want) {
		t.Errorf("matched by name %#v", got)
	}
	if rec := post(t, Hauskarte(cfg), HauskartePath, url.Values{"geraet": {robert}, "seg.422199614_4": {"flur"}}, "mdopp", map[string]string{"Remote-Groups": "family,admins"}); rec.Code != http.StatusMethodNotAllowed || !reflect.DeepEqual(mapping(fake), want) {
		t.Errorf("the old answer: %d %#v", rec.Code, mapping(fake))
	}
}

func haVon(fake *hafake.HA) *ha.Client { return &ha.Client{URL: fake.URL, Token: "ha-token"} }

// abschnitt is the section with id=<id>, up to its end.
func abschnitt(t *testing.T, body, id string) string {
	t.Helper()
	i := strings.Index(body, " id="+id+">")
	if i < 0 {
		i = strings.Index(body, " id="+id+" ")
	}
	if i < 0 {
		t.Fatalf("no %s on the page:\n%s", id, body)
	}
	rest := body[i:]
	if j := strings.Index(rest, "</section>"); j >= 0 {
		rest = rest[:j]
	}
	return rest
}

// blatt is the sheet with id, up to the next sheet.
func blatt(t *testing.T, body, id string) string {
	t.Helper()
	i := strings.Index(body, `<div popover id="`+id+`"`)
	if i < 0 {
		t.Fatalf("no sheet %s on the page:\n%s", id, body)
	}
	rest := body[i+1:]
	if j := strings.Index(rest, `<div popover id=`); j >= 0 {
		rest = rest[:j]
	}
	return rest
}
