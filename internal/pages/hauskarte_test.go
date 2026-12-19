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
)

// hauskarteHaus is Robert in the Flur with the house's rooms Flur, Küche,
// Wohnzimmer; HA keeps no mapping of his rooms yet.
func hauskarteHaus(t *testing.T) (*hafake.HA, StartConfig) {
	t.Helper()
	fake, hc := house(t)
	fake.ApplyCalls(true)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur"}, {"area_id": "kueche", "name": "Küche"}, {"area_id": "wohnzimmer", "name": "Wohnzimmer"}}, nil, nil)
	fake.AddDeebot("flur", time.Date(2026, 10, 13, 14, 0, 0, 0, berlin(t)))
	return fake, StartConfig{HA: hc}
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
// everyone's: without a mapping the owner and an admin get the way to
// map it, anna (no admin) the sentence that an admin does; with one,
// everyone a button per room, which calls clean_area with that area and
// lands back.
func TestSaugerRaeume(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	for _, v := range []struct{ user, groups, want string }{
		{"mdopp", "family,admins", `<a href="/hauskarte?einrichten=1#zuordnen">Räume zuordnen</a>`},
		{"anna", "family", "Das macht einmal ein Admin auf der Hauskarte."},
		{"ben", "family,admins", `<a href="/hauskarte?einrichten=1#zuordnen">Räume zuordnen</a>`},
	} {
		_, body, _ := familyPageAs(t, Ding, cfg, "GET", "/raeume/"+robert, v.user, v.groups)
		mustContain(t, abschnitt(t, body, "raeume"), "Nur einen Raum saugen", "Die Räume, die Robert kennt, sind noch keinem Raum im Haus zugeordnet.", v.want)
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

// The Hauskarte: his map through Homes in a figure with room for layers,
// his rooms; for an admin the mapping with each of his rooms and the
// house's rooms in the setup, not on the map's page; for anna none of it.
// The page is under Räume while a map exists.
func TestHauskartePage(t *testing.T) {
	_, cfg := hauskarteHaus(t)
	_, admin, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "mdopp", "family,admins")
	mustContain(t, admin, "<h1>Hauskarte</h1>", "Die Karte, die Robert beim Saugen von der Wohnung gezeichnet hat.",
		`<figure class="hauskarte" data-karte="image.`+hafake.Deebot+`_karte"`, `<img src="/raeume/`+robert+`/karte?v=`,
		`<div class=ebenen><div class="ebene wlan" hidden></div><div class="ebene geraete"></div></div></figure>`, "Nur einen Raum saugen",
		`<a href="/hauskarte?einrichten=1">Einrichtung ansehen</a>`)
	mustNotContain(t, admin, "id=zuordnen", "<select")
	_, admin, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1", "mdopp", "family,admins")
	mustNotContain(t, admin, "<figure", "Nur einen Raum saugen")
	z := abschnitt(t, admin, "zuordnen")
	mustContain(t, z, "<h2>Räume zuordnen</h2>", `<form method=post action=/hauskarte>`, `<span>Küche</span><select name="seg.422199614_1"><option value="">– keiner –</option>`,
		`<option value="flur">Flur</option><option value="kueche">Küche</option><option value="wohnzimmer">Wohnzimmer</option>`, "<span>Bad</span>",
		`<button data-laeuft="Speichert …">Speichern</button>`)
	mustNotContain(t, z, "Erdgeschoss") // one group: not said
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	mustContain(t, anna, `<figure class="hauskarte"`, "Das macht einmal ein Admin auf der Hauskarte.")
	mustNotContain(t, anna, "id=zuordnen", "<select", "Einrichtung")
	_, anna, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1", "anna", "family")
	mustContain(t, anna, `<figure class="hauskarte"`) // another person's is the map
	mustNotContain(t, anna, "id=zuordnen", "<select", "Einrichtung")
	_, raeume, _ := familyPage(t, Raeume, cfg, "GET", "/raeume", "family")
	mustContain(t, raeume, `<a href=/hauskarte>Hauskarte</a>`)
	code, _, _ := familyPage(t, Hauskarte, cfg, "GET", "/hauskarte/x", "family")
	if code != http.StatusNotFound {
		t.Errorf("/hauskarte/x: %d", code)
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

// An admin's mapping is saved where HA's own dialog saves it, with his
// rooms of now as the ones seen; then the page says „Gespeichert.“ and
// shows the choice. Not an admin, not from Homes: 403, nothing saved; a
// room or an area that is not there: 409; HA refusing: 502, a sentence.
func TestHauskarteZuordnen(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	admin := map[string]string{"Remote-Groups": "family,admins"}
	form := url.Values{"geraet": {robert}, "seg.422199614_1": {"kueche"}, "seg.422199614_2": {"wohnzimmer"}, "seg.422199614_3": {"wohnzimmer"}, "seg.422199614_4": {""}}
	if rec := post(t, Hauskarte(cfg), HauskartePath, form, "anna", map[string]string{"Remote-Groups": "family"}); rec.Code != http.StatusForbidden || mapping(fake) != nil {
		t.Fatalf("not an admin: %d %v", rec.Code, mapping(fake))
	}
	if rec := post(t, Hauskarte(cfg), HauskartePath, form, "mdopp", map[string]string{"Remote-Groups": "family,admins", "Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Fatalf("from elsewhere: %d", rec.Code)
	}
	rec := post(t, Hauskarte(cfg), HauskartePath, form, "mdopp", admin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?einrichten=1&gespeichert="+robert+"#zuordnen" {
		t.Fatalf("saved: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	want := map[string]any{"kueche": []any{"422199614_1"}, "wohnzimmer": []any{"422199614_2", "422199614_3"}}
	if got := mapping(fake); !reflect.DeepEqual(got, want) {
		t.Errorf("mapping %#v", got)
	}
	opts := fake.Entity(robert)["options"].(map[string]any)["vacuum"].(map[string]any)
	if seen, _ := opts["last_seen_segments"].([]any); len(seen) != 4 {
		t.Errorf("seen %v", opts["last_seen_segments"])
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&gespeichert="+robert, "mdopp", "family,admins")
	mustContain(t, abschnitt(t, body, "zuordnen"), `<option value="kueche" selected>Küche</option>`, "Gespeichert.")
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "mdopp", "family,admins")
	mustContain(t, abschnitt(t, body, "raeume"), "Nur Küche saugen", "Nur Wohnzimmer saugen")

	for _, bad := range []url.Values{{"geraet": {robert}, "seg.99": {"kueche"}}, {"geraet": {robert}, "seg.422199614_1": {"keller"}}, {"geraet": {"vacuum.anderer"}}} {
		if rec := post(t, Hauskarte(cfg), HauskartePath, bad, "mdopp", admin); rec.Code != http.StatusConflict {
			t.Errorf("%v: %d", bad, rec.Code)
		}
	}
	fake.Set(robert, "docked", map[string]any{"friendly_name": "Robert", "supported_features": 13180.0}) // HA cannot (any more)
	if rec := post(t, Hauskarte(cfg), HauskartePath, form, "mdopp", map[string]string{"Remote-Groups": "family,admins", "X-Homes-Skript": "1"}); rec.Code != http.StatusBadGateway ||
		!strings.Contains(rec.Body.String(), "Das ließ sich nicht speichern") {
		t.Errorf("refused: %d %q", rec.Code, rec.Body)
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
