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
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/sauger"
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
		{"mdopp", "family,admins", `<a href="/hauskarte?ordnen=1#zuordnen">Räume zuordnen</a>`},
		{"anna", "family", "Das macht einmal ein Admin auf der Hauskarte."},
		{"ben", "family,admins", `<a href="/hauskarte?ordnen=1#zuordnen">Räume zuordnen</a>`},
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

// The Hauskarte (owner 2026-12-19: „Die Karte ist die Bedienung“), per
// viewer — the owner, another person, an admin who is not the owner: the
// map through Homes in a figure with room for layers, no sentence above
// it, no bare link to Robert, no rooms' chips; a sheet per room and one
// for Robert, „Nur einen Raum saugen“ in his. Only an admin's view matches
// Robert's rooms to the house's by name (Küche, Wohnzimmer, Flur; Bad is
// none of the house's) and saves it; then everyone has „Nur hier saugen“
// in those rooms' sheets. No pencil without a store to place devices in,
// no „Durchs Haus gehen“ without the apps' address. The page is under
// Räume while a map exists.
func TestHauskartePage(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	logs := logZeilen(t)
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	mustContain(t, anna, "<h1>Hauskarte</h1>", `<figure class="hauskarte" data-karte="image.`+hafake.Deebot+`_karte"`, `<img src="/raeume/`+robert+`/karte?v=`,
		`<div class=ebenen><div class="ebene wlan" hidden></div><div class="ebene geraete"></div><div class="ebene raeume"></div></div>`,
		`<div popover id="raum-kueche" class=blatt>`, `<div popover id="raum-flur" class=blatt>`, `<div popover id="blatt-`+robert+`" class=blatt>`,
		`<button type=button class=chip popovertarget="blatt-`+robert+`">Robert</button>`, "In diesem Raum ist noch kein Gerät.", "Das macht einmal ein Admin auf der Hauskarte.")
	mustNotContain(t, anna, "beim Saugen von der Wohnung gezeichnet", "Räume auf dieser Etage", `<p><a href="/raeume/`, "einrichten", "Noch offen", "class=stift", "Durchs Haus gehen", "Nur hier saugen", "<select")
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
	mustContain(t, anna, `<p class=rundgang><a class=knopf href="https://apps.box.test/rundgang/">Durchs Haus gehen</a></p>`)
	before(t, anna, "</figure>", "Durchs Haus gehen")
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

// An admin's answer for the rooms Homes could not match is saved where
// HA's own dialog saves it, with his rooms of now as the ones seen and the
// rooms not asked keeping theirs; then the edit mode says „Gespeichert.“
// and asks no more. Not an admin, not from Homes: 403, nothing saved; a
// room or an area that is not there: 409; HA refusing: 502, a sentence.
func TestHauskarteZuordnen(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	cfg.Plaetze = plaetze.Open(t.TempDir())
	admin := map[string]string{"Remote-Groups": "family,admins"}
	form := url.Values{"geraet": {robert}, "seg.422199614_4": {"flur"}}
	if rec := post(t, Hauskarte(cfg), HauskartePath, form, "anna", map[string]string{"Remote-Groups": "family"}); rec.Code != http.StatusForbidden || mapping(fake) != nil {
		t.Fatalf("not an admin: %d %v", rec.Code, mapping(fake))
	}
	if rec := post(t, Hauskarte(cfg), HauskartePath, form, "mdopp", map[string]string{"Remote-Groups": "family,admins", "Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Fatalf("from elsewhere: %d", rec.Code)
	}
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} { // the owner and another admin are asked for the Bad alone
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1", v.user, v.groups)
		z := abschnitt(t, body, "zuordnen")
		mustContain(t, z, "<h2>Welcher Raum ist das bei Robert?</h2>", `<form method=post action="/hauskarte?">`, `<span>Bad</span><select name="seg.422199614_4"><option value="">– keiner –</option>`,
			`<option value="flur">Flur</option><option value="kueche">Küche</option><option value="wohnzimmer">Wohnzimmer</option>`, `<button data-laeuft="Speichert …">Speichern</button>`)
		mustNotContain(t, z, "<span>Küche</span>", "Erdgeschoss")
		_, view, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, view, `<p class=offen><a href="/hauskarte?ordnen=1#zuordnen">Noch offen: Räume zuordnen – jetzt einrichten</a></p>`)
	}
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1", "anna", "family")
	mustNotContain(t, anna, "id=zuordnen", "Noch offen", "Karte bearbeiten")
	rec := post(t, Hauskarte(cfg), HauskartePath, form, "mdopp", admin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?gespeichert="+url.QueryEscape(robert)+"&ordnen=1#zuordnen" {
		t.Fatalf("saved: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	want := map[string]any{"flur": []any{"422199614_3", "422199614_4"}, "kueche": []any{"422199614_1"}, "wohnzimmer": []any{"422199614_2"}}
	if got := mapping(fake); !reflect.DeepEqual(got, want) {
		t.Errorf("mapping %#v", got)
	}
	opts := fake.Entity(robert)["options"].(map[string]any)["vacuum"].(map[string]any)
	if seen, _ := opts["last_seen_segments"].([]any); len(seen) != 4 {
		t.Errorf("seen %v", opts["last_seen_segments"])
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&gespeichert="+robert, "mdopp", "family,admins")
	mustContain(t, body, `<p class=k role=status id=zuordnen>Gespeichert.</p>`)
	mustNotContain(t, body, "<select")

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
