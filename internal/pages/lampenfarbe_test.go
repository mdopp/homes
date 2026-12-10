package pages

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// colourHouse is the Esszimmer with Bambi as the owner had it on
// 2026-12-09: a Tapo colour bulb, on, red; a lamp with whites only; and a
// lamp that only dims.
func colourHouse(t *testing.T, fake *hafake.HA) {
	t.Helper()
	dimHouse(t, fake)
	fake.SetRegistries([]map[string]any{{"area_id": "ess", "name": "Esszimmer"}}, nil, []map[string]any{
		{"entity_id": "light.bambi", "area_id": "ess"}, {"entity_id": "light.weiss", "area_id": "ess"}, {"entity_id": "light.dimmer", "area_id": "ess"}})
	fake.Set("light.bambi", "on", map[string]any{"friendly_name": "Bambi", "brightness": 153.0, "supported_color_modes": []any{"color_temp", "hs"},
		"color_mode": "hs", "rgb_color": []any{255.0, 0.0, 0.0}, "hs_color": []any{0.0, 100.0}})
	fake.Set("light.weiss", "on", map[string]any{"friendly_name": "Leselampe", "brightness": 255.0, "supported_color_modes": []any{"color_temp"},
		"color_mode": "color_temp", "color_temp_kelvin": 4100.0})
}

// sheetOf is the sheet of the thing whose id is regler-<slug> in body.
func sheetOf(body, slug string) string {
	s := body[strings.Index(body, "<div popover id=regler-"+slug+" "):]
	return s[:strings.Index(s, "Fertig</button></div>")]
}

const bambiChip = `name=geraet value="light.bambi"><input type=hidden name=tun value="light.turn_on"><input type=hidden name=zurueck value="/raeume#karte-esszimmer"><input type=hidden name=farbe value="`

// owner, 2026-12-09: „Du hast mir nirgends in der App die Möglichkeit
// gelassen die Farbe anzupassen.“ Idle: a colour lamp's sheet has the
// whites and the colours as chips, the one it shows now pressed; a lamp
// with whites only has the whites; a lamp that only dims has none.
func TestAColourLampsSheetHasItsChips(t *testing.T) {
	fake, hc := house(t)
	colourHouse(t, fake)
	_, body, _ := familyPage(t, Raeume, StartConfig{HA: hc}, "GET", "/raeume", "family")
	ess := section(t, body, "karte-esszimmer")
	bambi := sheetOf(ess, "light-bambi")
	mustContain(t, bambi, `<p class="blatt-wert farben-titel"><span class=k>Farbe</span></p>`,
		bambiChip+`warmweiss"><button class=farbchip style="--lampe:#ffc98a" aria-pressed=false data-laeuft="…" aria-label="Farbe Warmweiß">Warmweiß</button>`,
		bambiChip+`rot"><button class=farbchip style="--lampe:#ff0000" aria-pressed=true data-laeuft="…" aria-label="Farbe Rot">Rot</button>`)
	for _, w := range []string{"Neutral", "Kaltweiß", "Orange", "Gelb", "Grün", "Blau", "Lila", "Pink"} {
		mustContain(t, bambi, `aria-pressed=false data-laeuft="…" aria-label="Farbe `+w+`">`+w+`</button>`)
	}
	if n := strings.Count(bambi, "aria-pressed=true"); n != 1 {
		t.Fatalf("%d chips marked, want Rot alone:\n%s", n, bambi)
	}
	weiss := sheetOf(ess, "light-weiss")
	mustContain(t, weiss, `aria-pressed=true data-laeuft="…" aria-label="Farbe Neutral">`, `aria-label="Farbe Warmweiß">`, `aria-label="Farbe Kaltweiß">`)
	mustNotContain(t, weiss, `aria-label="Farbe Rot"`, `aria-label="Farbe Blau"`)
	dim := sheetOf(ess, "light-dimmer")
	mustNotContain(t, dim, "farbchip", "Farbe")
	// the thing's own page has them too
	_, own, _ := familyPage(t, Ding, StartConfig{HA: hc}, "GET", "/raeume/light.bambi", "family")
	mustContain(t, own, `aria-pressed=true data-laeuft="…" aria-label="Farbe Rot">Rot</button>`)
}

// Done: a chip is one light.turn_on in its colour — Warmweiß by
// color_temp_kelvin, a colour by rgb_color — that also turns a lamp on
// that was off; the page it lands on has the new chip pressed.
func TestAColourChipSetsTheLamp(t *testing.T) {
	fake, hc := house(t)
	colourHouse(t, fake)
	fake.ApplyCalls(true)
	h := Schalten(StartConfig{HA: hc})
	chip := func(farbe string) {
		t.Helper()
		before := len(fake.Calls())
		if rec := post(t, h, "/schalten", url.Values{"geraet": {"light.bambi"}, "tun": {"light.turn_on"}, "farbe": {farbe}, "zurueck": {"/raeume#karte-esszimmer"}}, "anna", nil); rec.Code != http.StatusSeeOther {
			t.Fatalf("%s → %d %s", farbe, rec.Code, rec.Body)
		}
		if calls := fake.Calls()[before:]; len(calls) != 1 || calls[0].Domain+"."+calls[0].Service != "light.turn_on" {
			t.Fatalf("%s called %v, want one light.turn_on", farbe, calls)
		}
	}
	chip("warmweiss")
	if d := fmtData(fake.Calls()[len(fake.Calls())-1].Data); d != "color_temp_kelvin:2700 entity_id:light.bambi" {
		t.Fatalf("Warmweiß sent %s", d)
	}
	_, body, _ := familyPage(t, Raeume, StartConfig{HA: hc}, "GET", "/raeume", "family")
	mustContain(t, body, `aria-pressed=true data-laeuft="…" aria-label="Farbe Warmweiß">`)
	mustNotContain(t, body, `aria-pressed=true data-laeuft="…" aria-label="Farbe Rot">`)

	fake.Set("light.bambi", "off", map[string]any{"friendly_name": "Bambi", "supported_color_modes": []any{"color_temp", "hs"}})
	_, body, _ = familyPage(t, Raeume, StartConfig{HA: hc}, "GET", "/raeume", "family")
	mustNotContain(t, sheetOf(body, "light-bambi"), `aria-pressed=true`) // off: no colour is shown
	chip("blau")
	if d := fmtData(fake.Calls()[len(fake.Calls())-1].Data); d != "entity_id:light.bambi rgb_color:[0 0 255]" {
		t.Fatalf("Blau sent %s", d)
	}
	_, body, _ = familyPage(t, Raeume, StartConfig{HA: hc}, "GET", "/raeume", "family")
	mustContain(t, body, `role=switch aria-checked=true aria-label="Bambi"`, `aria-pressed=true data-laeuft="…" aria-label="Farbe Blau">`)
}

// A chip is only a chip: an unknown farbe, a farbe on another service or
// with a wert is refused, and HA hears nothing.
func TestAColourChipIsNarrow(t *testing.T) {
	fake, hc := house(t)
	colourHouse(t, fake)
	h := Schalten(StartConfig{HA: hc})
	for _, form := range []url.Values{
		{"geraet": {"light.bambi"}, "tun": {"light.turn_on"}, "farbe": {"türkis"}},
		{"geraet": {"light.bambi"}, "tun": {"light.turn_off"}, "farbe": {"rot"}},
		{"geraet": {"switch.kaffee"}, "tun": {"switch.turn_on"}, "farbe": {"rot"}},
		{"geraet": {"light.bambi"}, "tun": {"light.turn_on"}, "farbe": {"rot"}, "wert": {"50"}},
	} {
		before := len(fake.Calls())
		if rec := post(t, h, "/schalten", form, "anna", nil); rec.Code != http.StatusBadRequest || len(fake.Calls()) != before {
			t.Fatalf("%v → %d, %d calls; want 400 and none", form, rec.Code, len(fake.Calls())-before)
		}
	}
}

// Failed and timed out: the page's script sent the chip (X-Homes-Skript);
// HA refusing it, or not answering in time, is a plain German sentence the
// page shows, and the chip that was pressed before stays pressed.
func TestAColourChipThatFailsSaysSo(t *testing.T) {
	fake, hc := house(t)
	colourHouse(t, fake)
	form := url.Values{"geraet": {"light.bambi"}, "tun": {"light.turn_on"}, "farbe": {"warmweiss"}, "zurueck": {"/raeume#karte-esszimmer"}}
	script := map[string]string{"X-Homes-Skript": "1"}
	fake.FailCalls(http.StatusServiceUnavailable)
	rec := post(t, Schalten(StartConfig{HA: hc}), "/schalten", form, "anna", script)
	if rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysSwitchFailed {
		t.Fatalf("failed → %d %q, want 502 and the sentence", rec.Code, rec.Body)
	}
	fake.FailCalls(0)
	slow := &ha.Client{URL: fake.URL, Token: "ha-token", HTTP: &http.Client{Timeout: time.Nanosecond}}
	rec = post(t, Schalten(StartConfig{HA: slow}), "/schalten", form, "anna", script)
	if rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysSwitchFailed || strings.Contains(rec.Body.String(), "deadline") {
		t.Fatalf("timed out → %d %q, want 502 and the sentence", rec.Code, rec.Body)
	}
	_, body, _ := familyPage(t, Raeume, StartConfig{HA: hc}, "GET", "/raeume", "family")
	mustContain(t, body, `aria-pressed=true data-laeuft="…" aria-label="Farbe Rot">`)
	// without script: the page with the sentence and the way back
	fake.FailCalls(http.StatusServiceUnavailable)
	rec = post(t, Schalten(StartConfig{HA: hc}), "/schalten", form, "anna", nil)
	if !strings.Contains(rec.Body.String(), saysSwitchFailed) {
		t.Fatalf("failed without script: %d %s", rec.Code, rec.Body)
	}
}

// The chip's colour is the nearest the lamp shows: a white by kelvin (HA's
// older mireds too), a colour by hue while it is clearly coloured.
func TestLampeJetzt(t *testing.T) {
	lamp := func(attrs map[string]any) ha.State {
		return ha.State{EntityID: "light.x", State: "on", Attributes: attrs}
	}
	for want, s := range map[string]ha.State{
		"warmweiss": lamp(map[string]any{"color_mode": "color_temp", "color_temp_kelvin": 2900.0}),
		"kaltweiss": lamp(map[string]any{"color_mode": "color_temp", "color_temp": 160.0}),
		"orange":    lamp(map[string]any{"color_mode": "hs", "rgb_color": []any{255.0, 140.0, 20.0}}),
		"pink":      lamp(map[string]any{"color_mode": "xy", "rgb_color": []any{255.0, 0.0, 160.0}}),
		"":          lamp(map[string]any{"color_mode": "hs", "rgb_color": []any{255.0, 240.0, 230.0}}), // nearly white
	} {
		if got := lampeJetzt(s); got != want {
			t.Errorf("%v → %q, want %q", s.Attributes, got, want)
		}
	}
}

// direktOf is the row of a thing's page with its steps and chips in place;
// "" when it has none.
func direktOf(body string) string {
	i := strings.Index(body, "<li class=direkt>")
	if i < 0 {
		return ""
	}
	s := body[i:]
	return s[:strings.Index(s, "</li>")]
}

// owner, 2026-12-10: a long press on Bambi opened its page, which said
// „an · 100 % · Ausschalten“ and nothing of its colour; the chips were in
// the sheet behind the dotted „100 %“. Idle: a colour lamp's page has the
// brightness steps and the chips in place under „Jetzt“, the colour it
// shows now pressed, each a post that lands back on the page; a lamp that
// only dims has the steps alone; a lamp that only switches neither. The
// sheet stays as it was.
func TestAThingsPageShowsALampsColoursInPlace(t *testing.T) {
	fake, hc := house(t)
	colourHouse(t, fake)
	_, bambi, _ := familyPage(t, Ding, StartConfig{HA: hc}, "GET", "/raeume/light.bambi", "family")
	d := direktOf(bambi)
	back := `name=geraet value="light.bambi"><input type=hidden name=tun value="light.turn_on"><input type=hidden name=zurueck value="/raeume/light.bambi">`
	mustContain(t, d, `<p class=k>Helligkeit</p><div class=schritte>`, `<p class=k>Farbe</p><div class=farben>`,
		back+`<input type=hidden name=wert value=25><button data-laeuft="…" aria-label="Helligkeit 25 %">25 %</button>`,
		back+`<input type=hidden name=farbe value="rot"><button class=farbchip style="--lampe:#ff0000" aria-pressed=true data-laeuft="…" aria-label="Farbe Rot">Rot</button>`)
	for _, w := range []string{"Warmweiß", "Neutral", "Kaltweiß", "Orange", "Gelb", "Grün", "Blau", "Lila", "Pink"} {
		mustContain(t, d, `aria-pressed=false data-laeuft="…" aria-label="Farbe `+w+`">`+w+`</button>`)
	}
	if n := strings.Count(d, "aria-pressed=true"); n != 1 {
		t.Fatalf("%d chips pressed, want Rot alone:\n%s", n, d)
	}
	if strings.Index(bambi, "<li class=direkt>") > strings.Index(bambi, "<span class=k>Raum</span>") || !strings.Contains(bambi, `<h2 id=karte-jetzt>Jetzt</h2>`) {
		t.Fatalf("the controls are not under Jetzt, before the room:\n%s", bambi)
	}
	mustContain(t, sheetOf(bambi, "light-bambi"), `aria-pressed=true data-laeuft="…" aria-label="Farbe Rot">`, `type=range`) // the sheet as it was
	_, dimmer, _ := familyPage(t, Ding, StartConfig{HA: hc}, "GET", "/raeume/light.dimmer", "family")
	mustContain(t, direktOf(dimmer), `aria-label="Helligkeit 25 %">25 %</button>`, `aria-label="Helligkeit 100 %">100 %</button>`)
	mustNotContain(t, direktOf(dimmer), "farbchip", "Farbe")
	_, onoff, _ := familyPage(t, Ding, StartConfig{HA: hc}, "GET", "/raeume/light.schalter", "family")
	mustContain(t, onoff, "Stehlampe", "Ausschalten")
	mustNotContain(t, onoff, "<li class=direkt>", "class=farbchip", "Helligkeit")
	fake.Set("light.bambi", "unavailable", map[string]any{"friendly_name": "Bambi", "supported_color_modes": []any{"color_temp", "hs"}})
	_, gone, _ := familyPage(t, Ding, StartConfig{HA: hc}, "GET", "/raeume/light.bambi", "family")
	mustNotContain(t, gone, "<li class=direkt>", "class=farbchip") // nothing to press that HA cannot do
}

// Done and refused on the thing's page: a chip there is the same POST
// /schalten, it lands back on the page with the new colour pressed; a step
// turns a lamp on at its level. HA refusing is the plain sentence (with
// script) and the colour pressed before stays pressed.
func TestAThingsPageColourChipDoneAndRefused(t *testing.T) {
	fake, hc := house(t)
	colourHouse(t, fake)
	fake.ApplyCalls(true)
	h := Schalten(StartConfig{HA: hc})
	form := url.Values{"geraet": {"light.bambi"}, "tun": {"light.turn_on"}, "farbe": {"blau"}, "zurueck": {"/raeume/light.bambi"}}
	rec := post(t, h, "/schalten", form, "anna", nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/raeume/light.bambi" {
		t.Fatalf("chip → %d %q, want 303 back to the page", rec.Code, rec.Header().Get("Location"))
	}
	if d := fmtData(fake.Calls()[len(fake.Calls())-1].Data); d != "entity_id:light.bambi rgb_color:[0 0 255]" {
		t.Fatalf("Blau sent %s", d)
	}
	_, body, _ := familyPage(t, Ding, StartConfig{HA: hc}, "GET", "/raeume/light.bambi", "family")
	mustContain(t, direktOf(body), `aria-pressed=true data-laeuft="…" aria-label="Farbe Blau">`, `aria-pressed=false data-laeuft="…" aria-label="Farbe Rot">`)

	step := url.Values{"geraet": {"light.dimmer"}, "tun": {"light.turn_on"}, "wert": {"50"}, "zurueck": {"/raeume/light.dimmer"}}
	if rec := post(t, h, "/schalten", step, "anna", nil); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/raeume/light.dimmer" {
		t.Fatalf("step → %d %q", rec.Code, rec.Header().Get("Location"))
	}
	_, dim, _ := familyPage(t, Ding, StartConfig{HA: hc}, "GET", "/raeume/light.dimmer", "family")
	mustContain(t, dim, "Ausschalten", ">50 %</button>")

	fake.FailCalls(http.StatusServiceUnavailable)
	form.Set("farbe", "gelb")
	rec = post(t, h, "/schalten", form, "anna", map[string]string{"X-Homes-Skript": "1"})
	if rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysSwitchFailed {
		t.Fatalf("refused → %d %q, want 502 and the sentence", rec.Code, rec.Body)
	}
	_, body, _ = familyPage(t, Ding, StartConfig{HA: hc}, "GET", "/raeume/light.bambi", "family")
	mustContain(t, direktOf(body), `aria-pressed=true data-laeuft="…" aria-label="Farbe Blau">`, `aria-pressed=false data-laeuft="…" aria-label="Farbe Gelb">`)
}
