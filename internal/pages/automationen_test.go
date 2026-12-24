package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha/hafake"
)

// autoHaus is the vacuum's house with automations: „Morgens saugen“ names
// the vacuum (the Flur's by its device), „Küche nachts“ the kitchen lamp in
// its condition (off, ran this morning), „Bad-Licht“ has the bath as its own
// area, „Aus YAML“ names nothing, „Kaputt“ HA does not reach.
func autoHaus(t *testing.T) (*hafake.HA, StartConfig) {
	t.Helper()
	fake, hc := house(t)
	fake.ApplyCalls(true)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur"}, {"area_id": "kueche", "name": "Küche"}, {"area_id": "bad", "name": "Bad"}}, nil,
		[]map[string]any{{"entity_id": "light.kueche", "area_id": "kueche"}, {"entity_id": "automation.bad_licht", "area_id": "bad"}})
	fake.AddDeebot("flur", time.Date(2026, 10, 13, 14, 0, 0, 0, berlin(t)))
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht"})
	fake.AddAutomation("morgens_saugen", "Morgens saugen", map[string]any{"actions": []any{map[string]any{"action": "vacuum.start", "target": map[string]any{"entity_id": robert}}}})
	fake.AddAutomation("kueche_nachts", "Küche nachts", map[string]any{"conditions": []any{map[string]any{"condition": "state", "entity_id": "light.kueche", "state": "on"}}})
	fake.AddAutomation("bad_licht", "Bad-Licht", map[string]any{"actions": []any{}})
	fake.Set("automation.kueche_nachts", "off", map[string]any{"id": "kueche_nachts", "friendly_name": "Küche nachts", "last_triggered": "2026-10-14T05:30:00+00:00"})
	fake.Set("automation.ohne_id", "on", map[string]any{"friendly_name": "Aus YAML", "last_triggered": "2026-10-13T19:00:00+00:00"})
	fake.Set("automation.weg", "unavailable", map[string]any{"friendly_name": "Kaputt"})
	return fake, StartConfig{HA: hc}
}

// Every device's page lists the automations that use it, each with when
// it last ran and its switch (owner 2026-12-15), and leads to all of them.
func TestDevicePageListsItsAutomations(t *testing.T) {
	_, cfg := autoHaus(t)
	_, body, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	a := section(t, body, "karte-automationen-mit-diesem-geraet")
	mustContain(t, a, "Morgens saugen", "noch nie gelaufen", `name=geraet value="automation.morgens_saugen"`, `name=tun value="automation.turn_off"`,
		`name=zurueck value="/raeume/`+robert+`"`, `role=switch aria-checked=true aria-label="Morgens saugen"`, `<a href="/automationen">Alle Automationen</a>`)
	mustNotContain(t, a, "Küche nachts", "Bad-Licht", "Aus YAML")

	_, body, _ = familyPage(t, Ding, cfg, "GET", "/raeume/light.kueche", "family")
	a = section(t, body, "karte-automationen-mit-diesem-geraet")
	mustContain(t, a, "Küche nachts", "ausgeschaltet · zuletzt heute 07:30", `name=tun value="automation.turn_on"`, `role=switch aria-checked=false aria-label="Küche nachts"`)
	mustNotContain(t, a, "Morgens saugen")
}

// HA not saying which automations use it is said, never „none“; the rest of the page stays.
func TestDevicePageAutomationsUnsaid(t *testing.T) {
	fake, cfg := autoHaus(t)
	fake.AssistAdmin(false) // HA's search refuses a token that is no administrator's
	_, body, _ := familyPage(t, Ding, cfg, "GET", "/raeume/light.kueche", "family")
	a := section(t, body, "karte-automationen-mit-diesem-geraet")
	mustContain(t, a, "Welche Automationen dieses Gerät nutzen, sagt Home Assistant gerade nicht.", "Alle Automationen")
	mustNotContain(t, a, "Keine Automation nutzt", "role=switch")
	mustContain(t, body, "<h1>Küchenlicht</h1>", `>Ausschalten</button>`) // the lamp's own button stays
	// the Automationen page without search: every automation, by its own area only
	_, body, _ = familyPage(t, Automationen, cfg, "GET", "/automationen", "family")
	mustContain(t, section(t, body, "karte-bad"), "Bad-Licht")
	mustContain(t, section(t, body, "karte-im-ganzen-haus"), "Morgens saugen", "Küche nachts")
}

// The page Automationen: one card per room, „Im ganzen Haus“ last; each
// with its switch and last run, off ones said so, one HA does not reach
// without a switch; how a new one comes; the same for every viewer — the
// owner, another person, an admin who is not the owner — as a device's
// page is everyone's.
func TestAutomationenPage(t *testing.T) {
	_, cfg := autoHaus(t)
	var seen []string
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "family,admins"}} {
		code, body, _ := familyPageAs(t, Automationen, cfg, "GET", "/automationen", v.user, v.groups)
		if code != 200 {
			t.Fatalf("%s: %d", v.user, code)
		}
		mustContain(t, body, "<h1>Automationen</h1>", "Der Schalter schaltet eine Automation an oder aus.",
			"Eine neue Automation? Sag Homes, was passieren soll", `<a href=/sprechen>Sag es Homes</a>`)
		bad, flur, kueche, haus := section(t, body, "karte-bad"), section(t, body, "karte-flur"), section(t, body, "karte-kueche"), section(t, body, "karte-im-ganzen-haus")
		mustContain(t, bad, "Bad-Licht", "noch nie gelaufen", `name=zurueck value="/automationen#karte-bad"`)
		mustContain(t, flur, "Morgens saugen", `name=tun value="automation.turn_off"`)
		mustContain(t, kueche, "Küche nachts", "ausgeschaltet · zuletzt heute 07:30", `name=tun value="automation.turn_on"`)
		mustContain(t, haus, "Aus YAML", "zuletzt gestern 21:00", "Kaputt", "nicht erreichbar")
		mustNotContain(t, haus, `value="automation.weg"`)
		before(t, body, "karte-bad", "karte-flur")
		before(t, body, "karte-kueche", "karte-im-ganzen-haus")
		seen = append(seen, body[strings.Index(body, "<h1>"):])
	}
	if seen[0] != seen[1] || seen[1] != seen[2] {
		t.Error("the owner, another person and an admin see different automations")
	}
}

// HA silent: one sentence, no list; HA without automations says so.
func TestAutomationenPageUnsaid(t *testing.T) {
	fake, cfg := autoHaus(t)
	fake.Down(true)
	_, body, _ := familyPage(t, Automationen, cfg, "GET", "/automationen", "family")
	mustContain(t, body, "Welche Automationen es gibt, sagt Home Assistant gerade nicht.")
	mustNotContain(t, body, "role=switch")
	_, hc := house(t)
	_, body, _ = familyPage(t, Automationen, StartConfig{HA: hc}, "GET", "/automationen", "family")
	mustContain(t, body, "Im Haus gibt es noch keine Automation.")
	if code, _, _ := familyPage(t, Automationen, cfg, "GET", "/automationen/x", "family"); code != http.StatusNotFound {
		t.Errorf("a path under it: %d", code)
	}
}

// Switching one: done lands back on its room's card (or the device's
// page) and HA turned it off; failed and timed out are one sentence; a
// refused service never reaches HA.
func TestAutomationSwitch(t *testing.T) {
	fake, cfg := autoHaus(t)
	rec := post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {"automation.morgens_saugen"}, "tun": {"automation.turn_off"}, "zurueck": {"/automationen#karte-flur"}}, "anna", nil)
	calls := fake.Calls()
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/automationen#karte-flur" || calls[len(calls)-1].Service != "turn_off" {
		t.Fatalf("%d %s %+v", rec.Code, rec.Header().Get("Location"), calls)
	}
	_, body, _ := familyPage(t, Automationen, cfg, "GET", "/automationen", "family")
	mustContain(t, section(t, body, "karte-flur"), "ausgeschaltet · noch nie gelaufen", `role=switch aria-checked=false aria-label="Morgens saugen"`)
	rec = post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {"automation.morgens_saugen"}, "tun": {"automation.turn_on"}, "zurueck": {"/raeume/" + robert}}, "anna", nil)
	if rec.Header().Get("Location") != "/raeume/"+robert {
		t.Errorf("back to the device: %s", rec.Header().Get("Location"))
	}
	script := map[string]string{"X-Homes-Skript": "1"}
	fake.FailCalls(http.StatusInternalServerError)
	rec = post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {"automation.morgens_saugen"}, "tun": {"automation.turn_off"}, "zurueck": {"/automationen"}}, "anna", script)
	if rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysSwitchFailed {
		t.Errorf("failed: %d %q", rec.Code, rec.Body)
	}
	fake.FailCalls(0)
	n := len(fake.Calls())
	for _, do := range []string{"automation.trigger", "automation.toggle", "automation.reload"} {
		post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {"automation.morgens_saugen"}, "tun": {do}, "zurueck": {"/automationen"}}, "anna", script)
	}
	if len(fake.Calls()) != n {
		t.Errorf("refused, yet HA got %+v", fake.Calls()[n:])
	}
	if got := backTo("/automationen#karte-im-ganzen-haus"); got != "/automationen#karte-im-ganzen-haus" {
		t.Errorf("back to a room on Automationen: %s", got)
	}
	if got := backTo("/automationen/../box"); got != "/start" {
		t.Errorf("elsewhere: %s", got)
	}
}

// TestAlleAutomationenOnThePhone (owner 2026-12-24): from Geräte an Android phone opens the app's own screen, with the tags;
// without it, or on a computer, the page.
func TestAlleAutomationenOnThePhone(t *testing.T) {
	_, cfg := autoHaus(t)
	seite := func(agent string) string {
		req := httptest.NewRequest("GET", "/raeume", nil)
		req.Header.Set("User-Agent", agent)
		rec := httptest.NewRecorder()
		Raeume(cfg).ServeHTTP(rec, req)
		return rec.Body.String()
	}
	mustContain(t, seite("Mozilla/5.0 (Linux; Android 16; SM-F966B)"), `<a href="intent://automationen#Intent;scheme=cloud.dopp.homes;`, "%2Fautomationen;end")
	mustContain(t, seite("Mozilla/5.0 (X11; Linux x86_64)"), `<a href="/automationen">Alle Automationen</a>`)
}
