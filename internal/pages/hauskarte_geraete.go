package pages

import (
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The devices on the Hauskarte (owner 2026-12-16): placed by an admin in
// the Rundgang's „Einrichten › Möbel & Geräte“ (owner 2026-12-21, ADR
// 0008), each place a fraction of its map's picture
// (hauskarte_karten.go); the map shows them live — a lamp that is on
// glows, a blind open or shut, a window open, the robot cleaning (the map
// itself shows where he is) — and a tap switches a lamp or a switch,
// opens the page of anything else; a long press opens every one's page.
// The Wi-Fi coverage lies under them (.ebene.wlan, hauskarte_wlan.go).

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

// hauskartePunkte are the placed devices over the map, each where it
// sits; its tap: a lamp switches, a robot of vs opens his sheet, anything
// else its page; a switch lands back on back, the floor as shown.
func hauskartePunkte(sp texte.Sprache, back string, states []ha.State, reg ha.Registry, ps map[string]rundgang.Platz, vs []sauger.Sauger) string {
	var b strings.Builder
	for _, s := range states {
		p, ok := ps[s.EntityID]
		if !ok || !platzbar(s, reg) {
			continue
		}
		name := kurzname(reg.Name(s))
		wort := geraetewort.Text(sp, s, reg.TempUnit)
		page := cards.ThingPage(s.EntityID)
		b.WriteString(`<div class="platz ` + platzArt(s) + `" style="left:` + prozent(p.X) + `;top:` + prozent(p.Y) + `" data-seite="` + html.EscapeString(page) + `">`)
		if a := umschalten(s, back); a != nil {
			a.Label, a.Bild, a.Switch = fmt.Sprintf(sp.T(texte.HauskarteSchalten), name, wort), "punkt", false
			b.WriteString(a.Form())
		} else if i := slices.IndexFunc(vs, func(v sauger.Sauger) bool { return v.Vacuum.EntityID == s.EntityID }); i >= 0 {
			b.WriteString(`<button type=button class=punkt popovertarget="` + html.EscapeString(blattID(vs[i])) + `" aria-label="` + html.EscapeString(fmt.Sprintf(sp.T(texte.HauskarteOeffnen), name, wort)) + `"></button>`)
		} else {
			b.WriteString(`<a class=punkt href="` + html.EscapeString(page) + `" aria-label="` + html.EscapeString(fmt.Sprintf(sp.T(texte.HauskarteOeffnen), name, wort)) + `"></a>`)
		}
		b.WriteString(`<span class=platz-name>` + html.EscapeString(name) + `</span></div>`)
	}
	return b.String()
}

// prozent is a fraction of the map as a CSS percentage.
func prozent(f float64) string { return strconv.FormatFloat(f*100, 'f', 2, 64) + "%" }

// platzStyle: the dots over the map, a lamp that is on glowing, a blind's
// and a window's state as a sign, the robot's dot while he cleans.
const platzStyle = `<style>.hauskarte .ebene{position:absolute;inset:0}.hauskarte .ebene.geraete{pointer-events:none}
.platz{position:absolute;transform:translate(-50%,-50%);display:flex;flex-direction:column;align-items:center;pointer-events:auto;touch-action:none}
.platz form{margin:0}.platz .punkt{display:block;width:30px;height:30px;border-radius:50%;border:2px solid var(--edge);background:var(--card);padding:0;cursor:pointer;text-decoration:none}
.platz .punkt::after{content:'';display:block;text-align:center;line-height:26px;font-size:14px;color:var(--ink)}
.platz-name{margin-top:2px;padding:0 5px;border-radius:6px;background:var(--panel);color:var(--ink);font-size:11px;line-height:16px;white-space:nowrap;max-width:110px;overflow:hidden;text-overflow:ellipsis}
.platz.an .punkt{background:var(--warn);border-color:var(--warn);box-shadow:0 0 0 6px var(--warn-soft),0 0 18px 6px var(--warn-soft)}
.platz.rollo.offen .punkt::after{content:'▲'}.platz.rollo.zu .punkt::after{content:'▼'}
.platz.fenster.offen .punkt{border-color:var(--bad);background:var(--bad-soft)}.platz.fenster.offen .punkt::after{content:'◇';color:var(--bad)}
.platz.sauger .punkt::after{content:'◉'}.platz.sauger.an .punkt{background:var(--accent);border-color:var(--accent);box-shadow:0 0 0 6px var(--accent-soft)}
.platz .punkt[aria-busy=true]{border-color:var(--accent);border-style:dashed}.platz.weg{opacity:.45}
.platz .punkt{min-width:0;min-height:0;flex:none;box-sizing:border-box}</style>`
