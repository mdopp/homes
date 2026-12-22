package pages

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/sauger"
)

// logZeilen catches Homes' log for the test; each call is what it said since the last.
func logZeilen(t *testing.T) func() string {
	var mu sync.Mutex
	var b strings.Builder
	log.SetOutput(schreiber(func(p []byte) { mu.Lock(); b.Write(p); mu.Unlock() }))
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		s := b.String()
		b.Reset()
		return s
	}
}

type schreiber func([]byte)

func (f schreiber) Write(p []byte) (int, error) { f(p); return len(p), nil }

// raeumeHaus is Robert in the Flur with the house's rooms Flur, Küche,
// Wohnzimmer, no floors; HA keeps no mapping of his rooms yet.
func raeumeHaus(t *testing.T) (*hafake.HA, StartConfig) {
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
	fake, cfg := raeumeHaus(t)
	_, body, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	f := abschnitt(t, body, "fahren")
	mustContain(t, f, "<h2>Fahren</h2>", "Gedrückt halten: Robert fährt, solange du drückst",
		`data-fahrt=forward data-laeuft="fährt vorwärts …" aria-label="Vorwärts">▲</button>`,
		`data-fahrt=stop data-laeuft="hält an …" aria-label="Stopp">Stopp</button>`,
		`data-fahrt=turnLeft`, `data-fahrt=turnRight`, `data-fahrt=backward`, `data-geraet="`+robert+`"`,
		`data-fehler="Robert nimmt das Fahren gerade nicht an.`, `data-zulange="Robert antwortet nicht.`, `data-steht="steht"`)
	mustContain(t, body, "window.homesFahren", "visibilitychange", "pagehide", "keepalive", "},300)", "},250)")
	mustNotContain(t, body, "/hauskarte") // no map without the Rundgang
	cfg.AppsURL, cfg.Rundgang = "https://apps.box.test", true
	_, body, _ = familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	mustContain(t, body, `<a href=/hauskarte>Zur Hauskarte</a>`)
	setRobert(fake, "unavailable")
	_, body, _ = familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	mustNotContain(t, body, "data-fahrt")
}

// /schalten drives him: the act as send_command move; a repeat the same
// call; Stopp; an act or a command he does not take is refused and HA
// hears nothing; failed and timed out are a sentence for the script.
func TestSaugerFahrenSchalten(t *testing.T) {
	fake, cfg := raeumeHaus(t)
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
// everyone's: without a mapping (and no room of the house a name of his
// says) everyone, the owner, another person and an admin, the same
// sentence how Homes matches them (by name); with one, everyone a button
// per room, which calls clean_area with that area and lands back on his
// page.
func TestSaugerRaeume(t *testing.T) {
	keiner, hc := house(t)
	keiner.SetRegistries([]map[string]any{{"area_id": "dach", "name": "Dachboden"}}, nil, nil)
	keiner.AddDeebot("dach", time.Date(2026, 10, 13, 14, 0, 0, 0, berlin(t)))
	cfg := StartConfig{HA: hc}
	for _, v := range []struct{ user, groups, want string }{
		{"mdopp", "family,admins", ""}, {"anna", "family", ""}, {"ben", "family,admins", ""},
	} {
		_, body, _ := familyPageAs(t, Ding, cfg, "GET", "/raeume/"+robert, v.user, v.groups)
		mustContain(t, abschnitt(t, body, "raeume"), "Nur einen Raum saugen",
			"Die Räume, die Robert kennt, sind noch keinem Raum im Haus zugeordnet. Benenn die Räume in der App des Saugroboters so wie im Haus, dann ordnet Homes sie selbst zu.")
		mustNotContain(t, body, "#zuordnen", "Räume zuordnen")
	}
	if mapping(keiner) != nil {
		t.Fatalf("matched with no name to match: %v", mapping(keiner))
	}
	fake, cfg := raeumeHaus(t)
	if err := haVon(fake).SetzeRaumzuordnung(daheim.Erlaubt(t.Context()), robert, map[string][]string{"kueche": {"422199614_1"}, "wohnzimmer": {"422199614_2", "422199614_3"}}, nil); err != nil {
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
	rec := post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {robert}, "tun": {"vacuum.clean_area"}, "raum": {"kueche"}, "zurueck": {cards.ThingPage(robert)}}, "anna", nil)
	calls := fake.Calls()
	if last := calls[len(calls)-1]; rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != cards.ThingPage(robert) || last.Service != "clean_area" ||
		!reflect.DeepEqual(last.Data["cleaning_area_id"], []any{"kueche"}) {
		t.Errorf("clean_area: %d %s %+v", rec.Code, rec.Header().Get("Location"), last)
	}
	// HA without CLEAN_AREA (an older HA, or a robot that cannot): it says so, no buttons
	fake.Set(robert, "docked", map[string]any{"friendly_name": "Robert", "supported_features": 13180.0})
	_, body, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	mustContain(t, abschnitt(t, body, "raeume"), "Einzelne Räume kann Home Assistant mit Robert nicht saugen lassen")
	mustNotContain(t, abschnitt(t, body, "raeume"), "<form")
}

// Only an admin's view of his page (the owner's, another admin's) matches
// Robert's rooms to the house's by name (Küche, Wohnzimmer, Flur; Bad is
// none of the house's) and saves it, once and logged; another person's
// matches nothing. Nothing is asked as a list (owner 2026-12-20). Then
// everyone has „Nur Küche saugen“.
func TestSaugerRaeumeNachNamen(t *testing.T) {
	fake, cfg := raeumeHaus(t)
	logs := logZeilen(t)
	_, anna, _ := familyPageAs(t, Ding, cfg, "GET", "/raeume/"+robert, "anna", "family")
	mustContain(t, abschnitt(t, anna, "raeume"), "dann ordnet Homes sie selbst zu.")
	if mapping(fake) != nil {
		t.Fatalf("another person's view matched the rooms: %v", mapping(fake))
	}
	want := map[string]any{"flur": []any{"422199614_3"}, "kueche": []any{"422199614_1"}, "wohnzimmer": []any{"422199614_2"}}
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		_, admin, _ := familyPageAs(t, Ding, cfg, "GET", "/raeume/"+robert, v.user, v.groups)
		mustContain(t, abschnitt(t, admin, "raeume"), "Nur Flur saugen", "Nur Küche saugen", "Nur Wohnzimmer saugen")
		mustNotContain(t, admin, "id=zuordnen", "<select", "– keiner –", "Welcher Raum ist das", "Räume zuordnen")
		if got := mapping(fake); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: matched by name %#v", v.user, got)
		}
	}
	if l := logs(); strings.Count(l, "rooms matched by name by itself") != 1 {
		t.Errorf("logged: %s", l)
	}
	_, anna, _ = familyPageAs(t, Ding, cfg, "GET", "/raeume/"+robert, "anna", "family")
	mustContain(t, abschnitt(t, anna, "raeume"), "Nur Küche saugen")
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
