package pages

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha/hafake"
)

// Robert's page (owner 2026-12-16): titled with his own name, not his
// device's in front; „Einstellungen“ with his suction power as chips (the
// one he has now pressed, „stellt …“ while it runs), the water amount in
// the reader's words, the active map, the carpet boost as a switch, the
// number of passes with its field — the same for every viewer, as a
// device's page is everyone's.
func TestEinstellungenOnRobertsPage(t *testing.T) {
	_, cfg := hauskarteHaus(t)
	for _, v := range []struct{ user, groups string }{{"michael", "family,admins"}, {"anna", "family"}, {"admin", "admins"}} {
		_, body, _ := familyPageAs(t, Ding, cfg, "GET", "/raeume/"+robert, v.user, v.groups)
		mustContain(t, body, "<h1>Robert</h1>", "<title>Robert · Homes</title>")
		mustNotContain(t, body, "<h1>"+hafake.DeebotGeraet)
		e := abschnitt(t, body, "einstellungen")
		form := func(entity, tun string) string {
			return `<input type=hidden name=geraet value="` + entity + `"><input type=hidden name=tun value="` + tun + `"><input type=hidden name=zurueck value="/raeume/` + robert + `">`
		}
		mustContain(t, e, "<h2>Einstellungen</h2>", "<span class=einst-name>Saugkraft</span>",
			form(robert, "vacuum.set_fan_speed")+`<input type=hidden name=wahl value="normal"><button class=chip aria-pressed=true data-laeuft="stellt …">Normal</button>`,
			`<input type=hidden name=wahl value="max+"><button class=chip aria-pressed=false data-laeuft="stellt …">Maximal</button>`,
			"<span class=einst-name>Wasserdurchfluss</span>", form("select."+hafake.Deebot+"_wasserdurchfluss", "select.select_option")+`<input type=hidden name=wahl value="ultrahigh"><button class=chip aria-pressed=false data-laeuft="stellt …">Sehr viel</button>`,
			"<span class=einst-name>Aktive Karte</span>", `>422199614</button>`,
			"<span class=einst-name>Teppich-Boost</span>", form("switch."+hafake.Deebot+"_teppich_boost", "switch.turn_off")+`<button class=schalter role=switch aria-checked=true aria-label="Teppich-Boost">`,
			"<span class=einst-name>Reinigungsdurchgänge</span>", form("number."+hafake.Deebot+"_reinigungsdurchgange", "number.set_value")+`<span class=zahl><input type=number name=wahl inputmode=decimal min=1 max=4 step=1 value="1" aria-label="Reinigungsdurchgänge">`)
		before(t, e, "Saugkraft", "Aktive Karte")
		before(t, e, "Reinigungsdurchgänge", "Wasserdurchfluss")
	}
}

// A setting posts its one value and lands back: the suction power as
// fan_speed, an option as option, a number as a number; the switch as
// every switch. Without a value, or with a slider's beside it, refused and
// HA hears nothing; HA refusing is said in a sentence.
func TestEinstellungenSchalten(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	script := map[string]string{"X-Homes-Skript": "1"}
	back := "/raeume/" + robert
	for _, c := range []struct {
		entity, tun, wahl, key string
		want                   any
	}{
		{robert, "vacuum.set_fan_speed", "max", "fan_speed", "max"},
		{"select." + hafake.Deebot + "_wasserdurchfluss", "select.select_option", "high", "option", "high"},
		{"number." + hafake.Deebot + "_reinigungsdurchgange", "number.set_value", "3", "value", 3.0},
		{"number." + hafake.Deebot + "_reinigungsdurchgange", "number.set_value", "2,5", "value", 2.5},
		{"switch." + hafake.Deebot + "_teppich_boost", "switch.turn_off", "", "", nil},
	} {
		rec := post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {c.entity}, "tun": {c.tun}, "wahl": {c.wahl}, "zurueck": {back}}, "anna", script)
		calls := fake.Calls()
		last := calls[len(calls)-1]
		if rec.Code != http.StatusSeeOther || last.Domain+"."+last.Service != c.tun || last.Data["entity_id"] != c.entity || c.key != "" && last.Data[c.key] != c.want {
			t.Errorf("%s %s: %d %+v", c.tun, c.wahl, rec.Code, last)
		}
	}
	n := len(fake.Calls())
	for _, form := range []url.Values{
		{"geraet": {robert}, "tun": {"vacuum.set_fan_speed"}},
		{"geraet": {robert}, "tun": {"vacuum.set_fan_speed"}, "wahl": {"max"}, "wert": {"50"}},
		{"geraet": {"number." + hafake.Deebot + "_reinigungsdurchgange"}, "tun": {"number.set_value"}, "wahl": {"viele"}},
		{"geraet": {"select." + hafake.Deebot + "_wasserdurchfluss"}, "tun": {"select.select_next"}},
	} {
		if rec := post(t, Schalten(cfg), "/schalten", form, "anna", script); rec.Code != http.StatusBadRequest {
			t.Errorf("%v: %d", form, rec.Code)
		}
	}
	if len(fake.Calls()) != n {
		t.Errorf("a refused setting reached HA: %+v", fake.Calls()[n:])
	}
	fake.FailCalls(http.StatusServiceUnavailable)
	rec := post(t, Schalten(cfg), "/schalten", url.Values{"geraet": {robert}, "tun": {"vacuum.set_fan_speed"}, "wahl": {"quiet"}}, "anna", script)
	if rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysSwitchFailed {
		t.Errorf("failed: %d %q", rec.Code, rec.Body)
	}
}

// A thing whose device has nothing to set has no card; HA's fan speeds
// reaching it later show it then.
func TestNoEinstellungenWithoutAny(t *testing.T) {
	fake, cfg := hauskarteHaus(t)
	fake.Set("light.flur", "on", map[string]any{"friendly_name": "Flur"})
	_, body, _ := familyPageAs(t, Ding, cfg, "GET", "/raeume/light.flur", "anna", "family")
	mustNotContain(t, body, "id=einstellungen")
}
