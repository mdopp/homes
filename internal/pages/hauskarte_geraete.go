package pages

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// The devices on the Hauskarte (owner 2026-12-16): placed by an admin in
// the Rundgang's „Einrichten › Möbel & Geräte“ (owner 2026-12-21, ADR
// 0008), each where the Rundgang's plan puts it (hauskarte_plan.go); the
// plan shows them live — a lamp that is on
// glows, a blind open or shut, a window open, the robot cleaning (the map
// itself shows where he is) — and a tap switches a lamp or a switch,
// opens the page of anything else; a long press opens every one's page.
// The Wi-Fi coverage lies under them (hauskarte_wlan.go).

// fensterKlassen are the binary sensors that are a window or a door: open on „on“.
var fensterKlassen = map[string]bool{"window": true, "door": true, "opening": true, "garage_door": true}

// platzbar says s is a device that can sit on the map: a card's domain
// (sensors aside), a window or a door; none that HA hides.
func platzbar(s ha.State, reg ha.Registry) bool {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	if reg.Hidden[s.EntityID] || !cards.Domains[domain] || domain == "sensor" {
		return false
	}
	dc, _ := s.Attributes["device_class"].(string)
	return domain != "binary_sensor" || fensterKlassen[dc]
}

// platzArt is a device's look on the map: its kind and its state as two classes.
func platzArt(s ha.State) string {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	if s.State == "unavailable" {
		return "ding weg"
	}
	switch domain {
	case "light", "switch":
		return "schaltbar " + map[bool]string{true: "an", false: "aus"}[s.State == "on"]
	case "cover":
		return "rollo " + map[bool]string{true: "offen", false: "zu"}[s.State == "open" || s.State == "opening"]
	case "binary_sensor":
		return "fenster " + map[bool]string{true: "offen", false: "zu"}[s.State == "on"]
	case "vacuum":
		return "sauger " + map[bool]string{true: "an", false: "aus"}[s.State == "cleaning"]
	}
	return "ding"
}

// punkt is device s's dot at x, y (fractions of the plan), live; its tap:
// a lamp switches, a robot opens his sheet, anything else its page; a
// switch lands back on the floor as shown. A robot that does not answer
// says so beside his dot instead of his name.
func (k karteSicht) punkt(s ha.State, x, y float64) string {
	esc, sp := html.EscapeString, k.sp
	name := kurzname(k.e.reg.Name(s))
	wort := geraetewort.Text(sp, s, k.e.reg.TempUnit)
	page := cards.ThingPage(s.EntityID)
	marke := `<span class=platz-name>` + esc(name) + `</span>`
	b := `<div class="platz ` + platzArt(s) + `" style="left:` + prozent(x) + `;top:` + prozent(y) + `" data-seite="` + esc(page) + `">`
	if a := umschalten(s, k.zurueck()); a != nil {
		a.Label, a.Bild, a.Switch = fmt.Sprintf(sp.T(texte.HauskarteSchalten), name, wort), "punkt", false
		b += a.Form()
	} else if v, ok := k.saugerVon(s.EntityID); ok {
		b += `<button type=button class=punkt popovertarget="` + esc(blattID(v)) + `" aria-label="` + esc(fmt.Sprintf(sp.T(texte.HauskarteOeffnen), name, wort)) + `"></button>`
		if t := k.stummText(v); t != "" {
			marke = `<span class=platz-stumm>` + esc(t) + `</span>`
		}
	} else {
		b += `<a class=punkt href="` + esc(page) + `" aria-label="` + esc(fmt.Sprintf(sp.T(texte.HauskarteOeffnen), name, wort)) + `"></a>`
	}
	return b + marke + `</div>`
}

// prozent is a fraction of the plan as a CSS percentage.
func prozent(f float64) string { return strconv.FormatFloat(f*100, 'f', 2, 64) + "%" }

// platzStyle: the dots over the plan, a lamp that is on glowing, a blind's
// and a window's state as a sign, the robot's dot while he cleans.
const platzStyle = `<style>.hauskarte .ebene{position:absolute;inset:0}.hauskarte .ebene.geraete{pointer-events:none}
.platz{position:absolute;transform:translate(-50%,-50%);display:flex;flex-direction:column;align-items:center;pointer-events:auto;touch-action:none}
.platz form{margin:0}.platz .punkt{display:block;width:28px;height:28px;border-radius:50%;border:2px solid var(--edge);background:var(--card);padding:0;cursor:pointer;text-decoration:none}
.platz .punkt::after{content:'';display:block;text-align:center;line-height:24px;font-size:13px;color:var(--ink)}
.platz-name{margin-top:2px;padding:0 5px;border-radius:6px;background:var(--panel);color:var(--ink);font-size:10px;line-height:14px;white-space:nowrap;max-width:84px;overflow:hidden;text-overflow:ellipsis}
.platz.an .punkt{background:var(--warn);border-color:var(--warn);box-shadow:0 0 0 6px var(--warn-soft),0 0 18px 6px var(--warn-soft)}
.platz.rollo.offen .punkt::after{content:'▲'}.platz.rollo.zu .punkt::after{content:'▼'}
.platz.fenster.offen .punkt{border-color:var(--bad);background:var(--bad-soft)}.platz.fenster.offen .punkt::after{content:'◇';color:var(--bad)}
.platz.sauger .punkt::after{content:'◉'}.platz.sauger.an .punkt{background:var(--accent);border-color:var(--accent);box-shadow:0 0 0 6px var(--accent-soft)}
.platz .punkt[aria-busy=true]{border-color:var(--accent);border-style:dashed}.platz.weg{opacity:.45}
.platz .punkt{min-width:0;min-height:0;flex:none;box-sizing:border-box}</style>`
