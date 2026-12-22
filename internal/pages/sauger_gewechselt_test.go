package pages

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

const filterSensor = "sensor." + hafake.Deebot + "_lebensdauer_des_filters"

func gewechseltForm(teil string) url.Values {
	return url.Values{"geraet": {robert}, "tun": {"vacuum.send_command"}, "teil": {teil}, "zurueck": {"/raeume/" + robert}}
}

// Pflege (owner 2026-12-16: „wie sage ich dem System, dass die Filter und
// Bürsten und co gewechselt sind?“): each of the four parts has its small
// „Gewechselt“, which opens its one question with the part's own words, and
// the yes posts the part's type to /schalten, pressed „setzt zurück …“; for
// everyone who may start Robert — a person, an admin who is not the owner,
// the owner. Out of reach: no button.
func TestSaugerGewechseltPerViewer(t *testing.T) {
	fake, cfg := saugerHaus(t)
	for _, v := range []struct{ user, groups string }{{"anna", "family"}, {"ben", "admins"}, {"mdopp", "family,admins"}} {
		_, body, _ := familyPageAs(t, Ding, cfg, "GET", "/raeume/"+robert, v.user, v.groups)
		mustContain(t, body, `<section class="karte sauger-pflege" id=pflege>`, `Hast du eins getauscht, tipp daneben auf „Gewechselt“.`,
			`<button type=button class="klappt zweit" aria-expanded=false aria-controls=gewechselt-heap>Gewechselt</button><div id=gewechselt-heap class=klappe hidden>`+
				`<p>Neuen Filter eingesetzt? Robert zählt dann wieder ab 100 %.</p><form method=post action=/schalten><input type=hidden name=geraet value="`+robert+
				`"><input type=hidden name=tun value=vacuum.send_command><input type=hidden name=teil value=heap><input type=hidden name=zurueck value="/raeume/`+robert+
				`"><button data-laeuft="setzt zurück …">Ja, eingesetzt</button></form></div>`,
			`<p>Neue Hauptbürste eingesetzt? Robert zählt dann wieder ab 100 %.</p>`, `name=teil value=brush>`,
			`<p>Neue Seitenbürste eingesetzt? Robert zählt dann wieder ab 100 %.</p>`, `name=teil value=sideBrush>`,
			`<p>Neue Pflegeeinheit eingesetzt? Robert zählt dann wieder ab 100 %.</p>`, `name=teil value=unitCare>`)
		mustNotContain(t, body, "Ecovacs-App")
		rec := post(t, Schalten(cfg), "/schalten", gewechseltForm("brush"), v.user, map[string]string{"Remote-Groups": v.groups})
		if rec.Code != http.StatusSeeOther {
			t.Errorf("%s: %d %q", v.user, rec.Code, rec.Body)
		}
	}
	req := httptest.NewRequest("GET", "/raeume/"+robert, nil)
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Accept-Language", "en")
	rec := httptest.NewRecorder()
	Ding(cfg).ServeHTTP(rec, req)
	mustContain(t, rec.Body.String(), ">Replaced</button>", "Put in a new filter? Robert then counts from 100 % again.", "Yes, it&#39;s new", "resetting …")

	setRobert(fake, "unavailable")
	_, body, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert, "family")
	mustContain(t, body, `<h2>Pflege</h2>`)
	mustNotContain(t, body, "Gewechselt</button>", "name=teil")
}

// Yes: the one command goes to HA — send_command resetLifeSpan with the
// part's type — and the page comes back at Pflege, marked: that part says
// „gewechselt“ and that it is set to 100 % shortly, not „bald tauschen“,
// the others stay. Once HA shows the part at 100 %, the bar says so, the
// note goes.
func TestSaugerGewechseltJa(t *testing.T) {
	fake, cfg := saugerHaus(t)
	rec := post(t, Schalten(cfg), "/schalten", gewechseltForm("heap"), "anna", nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/raeume/"+robert+"?gewechselt=heap#pflege" {
		t.Fatalf("yes: %d %s %q", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	calls := fake.Calls()
	if len(calls) != 1 || calls[0].Domain != "vacuum" || calls[0].Service != "send_command" ||
		fmt.Sprint(calls[0].Data) != "map[command:resetLifeSpan entity_id:"+robert+" params:map[type:heap]]" {
		t.Fatalf("calls %+v", calls)
	}
	_, body, _ := familyPage(t, Ding, cfg, "GET", "/raeume/"+robert+"?gewechselt=heap", "family")
	mustContain(t, body, `<li><span class=teil>Filter</span><span class=wert>gewechselt</span>`,
		`<p class=gleich role=status>Wird gleich auf 100 % gesetzt: Robert zeigt es an, sobald er seinen Stand das nächste Mal meldet.</p>`,
		`<span class=teil>Hauptbürste</span><span class=wert>63 %</span>`)
	mustNotContain(t, body, "12 % · bald tauschen", "aria-controls=gewechselt-heap") // done: its question closes
	mustContain(t, body, "aria-controls=gewechselt-brush")
	mustContain(t, body, `<div hidden data-auffrischen=15 data-live=seite>`) // a sensor's change is no push: the page asks every 15 s while it waits

	fake.Set(filterSensor, "100", map[string]any{"friendly_name": "Robert Lebensdauer des Filters", "unit_of_measurement": "%"})
	_, body, _ = familyPage(t, Ding, cfg, "GET", "/raeume/"+robert+"?gewechselt=heap", "family")
	mustContain(t, body, `<li><span class=teil>Filter</span><span class=wert>100 %</span>`)
	mustNotContain(t, body, "gleich role=status", ">gewechselt<")
	mustContain(t, body, `<div hidden data-auffrischen=120 data-live=seite>`)

	// a mark of another part, or none, changes nothing
	fake.Set(filterSensor, "12", map[string]any{"friendly_name": "Robert Lebensdauer des Filters", "unit_of_measurement": "%"})
	_, body, _ = familyPage(t, Ding, cfg, "GET", "/raeume/"+robert+"?gewechselt=quatsch", "family")
	mustContain(t, body, "12 % · bald tauschen")
	mustNotContain(t, body, "gleich role=status")
}

// Refused, and HA hears nothing: a part not of the four, none, one beside
// the joystick's fahrt or a slider's wert, not from Homes' page. HA not
// taking it, or not answering in time: each its sentence, never „done“.
func TestSaugerGewechseltNein(t *testing.T) {
	fake, cfg := saugerHaus(t)
	script := map[string]string{"X-Homes-Skript": "1"}
	both := gewechseltForm("heap")
	both.Set("fahrt", "forward")
	wert := gewechseltForm("heap")
	wert.Set("wert", "50")
	for _, c := range []struct {
		form url.Values
		hdr  map[string]string
		code int
		says string
	}{
		{gewechseltForm("dustBag"), script, http.StatusBadRequest, saysNotSwitched},
		{gewechseltForm("Heap"), script, http.StatusBadRequest, saysNotSwitched},
		{both, script, http.StatusBadRequest, saysNotSwitched},
		{wert, script, http.StatusBadRequest, saysNotSwitched},
		{url.Values{"geraet": {"light.kueche"}, "tun": {"vacuum.send_command"}, "teil": {"heap"}}, script, http.StatusBadRequest, saysNotSwitched},
		{gewechseltForm("heap"), map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden, "Das geht nur auf Homes' eigener Seite. Lade sie neu und versuch es noch einmal."},
	} {
		if rec := post(t, Schalten(cfg), "/schalten", c.form, "anna", c.hdr); rec.Code != c.code || strings.TrimSpace(rec.Body.String()) != c.says {
			t.Errorf("%v: %d %q", c.form, rec.Code, rec.Body)
		}
	}
	if n := len(fake.Calls()); n != 0 {
		t.Fatalf("a refused reset reached HA: %+v", fake.Calls())
	}

	fake.FailCalls(http.StatusInternalServerError)
	if rec := post(t, Schalten(cfg), "/schalten", gewechseltForm("heap"), "anna", script); rec.Code != http.StatusBadGateway ||
		strings.TrimSpace(rec.Body.String()) != "Das hat nicht geklappt: Home Assistant hat den Befehl nicht angenommen, Robert zählt weiter wie bisher. Versuch es gleich noch einmal." {
		t.Errorf("HA refused: %d %q", rec.Code, rec.Body)
	}
	if rec := post(t, Schalten(cfg), "/schalten", gewechseltForm("heap"), "anna", nil); rec.Code != http.StatusBadGateway ||
		!strings.Contains(rec.Body.String(), "Robert zählt weiter wie bisher.") || !strings.Contains(rec.Body.String(), `<a href=/raeume/`+robert+`>Zurück</a>`) {
		t.Errorf("HA refused, without script: %d %q", rec.Code, rec.Body)
	}
	fake.FailCalls(0)

	defer func(d time.Duration) { gewechseltZeit = d }(gewechseltZeit)
	gewechseltZeit = time.Nanosecond // HA does not answer in time
	if rec := post(t, Schalten(cfg), "/schalten", gewechseltForm("heap"), "anna", script); rec.Code != http.StatusGatewayTimeout ||
		strings.TrimSpace(rec.Body.String()) != "Home Assistant hat nicht rechtzeitig geantwortet. Ob Robert wieder ab 100 % zählt, ist nicht sicher: schau später hier nach, bevor du es noch einmal versuchst." {
		t.Errorf("timed out: %d %q", rec.Code, rec.Body)
	}
	if got, _ := (&ha.Client{URL: fake.URL, Token: "ha-token"}).State(t.Context(), filterSensor); got.State != "12" {
		t.Errorf("the filter's bar moved without HA: %q", got.State)
	}
}

// From his sheet on the Hauskarte the yes lands back there, his sheet open
// and the part marked, so it says it is set to 100 % shortly.
func TestSaugerGewechseltAufDerHauskarte(t *testing.T) {
	_, cfg := geraeteHaus(t)
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	mustContain(t, blatt(t, body, "blatt-"+robert), `<input type=hidden name=teil value=heap><input type=hidden name=zurueck value="/hauskarte?sauger=`+robert+`">`)
	form := gewechseltForm("heap")
	form.Set("zurueck", "/hauskarte?sauger="+robert)
	rec := post(t, Schalten(cfg), "/schalten", form, "anna", nil)
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || loc != "/hauskarte?sauger="+robert+"&gewechselt=heap" {
		t.Fatalf("yes: %d %s", rec.Code, loc)
	}
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", "/hauskarte?sauger="+robert+"&gewechselt=heap", "anna", "family")
	mustContain(t, blatt(t, body, "blatt-"+robert), `class=blatt data-offen>`, "Wird gleich auf 100 % gesetzt")
}
