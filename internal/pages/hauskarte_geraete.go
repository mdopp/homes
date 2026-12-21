package pages

import (
	"cmp"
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

// symbolGroesse is a device symbol's width as a share of the plan's frame:
// the Rundgang's symbol is 26 css px across on the 390 px wide phone view
// its list is built for (its zeichnung.js SYMBOL, BREITE), so it has the
// same size against the plan here and lies where the Rundgang laid it,
// none on another.
const symbolGroesse = 26.0 / 390 // platzStyle's width, 6.67 %

// symbolArten are the kinds the Rundgang draws a symbol for (its geraete.js
// symbolArt), and the kind of a device the list names none for, by HA's domain.
var (
	symbolArten  = map[string]bool{"licht": true, "tv": true, "lautsprecher": true, "rollo": true, "schalter": true, "heizung": true, "sauger": true, "sensor": true}
	symbolDomain = map[string]string{"light": "licht", "switch": "schalter", "cover": "rollo", "media_player": "lautsprecher", "vacuum": "sauger", "climate": "heizung"}
)

// symbolArt is the symbol device s wears: the list's kind, else its domain's, else a sensor's.
func symbolArt(art string, s ha.State) string {
	if symbolArten[art] {
		return art
	}
	domain, _, _ := strings.Cut(s.EntityID, ".")
	return cmp.Or(symbolDomain[domain], "sensor")
}

// symbol is a device's round badge with its kind drawn inside, as the
// Rundgang draws it (geraete.js symbolMalen, radius 13): a bulb, a screen, a
// speaker, a blind's slats (down while it is shut), a switch's knob (up
// while on), a radiator, the robot, a sensor. Its colours are the page's
// (hauskarte's platzStyle): a lamp that is on glows and is filled in its
// colour, its bulb dark on it in either theme; a player that plays is ringed.
func symbol(art string, s ha.State) string {
	var g strings.Builder
	linie := func(x1, y1, x2, y2 float64) {
		g.WriteString(`<path d="M` + koord(x1) + ` ` + koord(y1) + `L` + koord(x2) + ` ` + koord(y2) + `"/>`)
	}
	kreis := func(x, y, r float64, voll bool) {
		g.WriteString(`<circle cx="` + koord(x) + `" cy="` + koord(y) + `" r="` + koord(r) + `"` + map[bool]string{true: ` class=voll`}[voll] + `/>`)
	}
	kasten := func(x, y, w, h float64) {
		g.WriteString(`<rect x="` + koord(x) + `" y="` + koord(y) + `" width="` + koord(w) + `" height="` + koord(h) + `"/>`)
	}
	switch art {
	case "licht":
		kreis(0, -2, 5, false)
		linie(-2.5, 4, 2.5, 4)
		linie(-2, 6.5, 2, 6.5)
	case "tv":
		kasten(-7, -5, 14, 9)
		linie(-3, 7, 3, 7)
	case "lautsprecher":
		kasten(-5, -7, 10, 14)
		kreis(0, 2, 2.5, false)
		kreis(0, -4, 1, true)
	case "rollo": // open: its slats up in the box; shut: down over the window
		kasten(-6, -6, 12, 12)
		ys := []float64{-4}
		if s.State == "closed" || s.State == "closing" {
			ys = []float64{-2, 1, 4}
		}
		for _, y := range ys {
			linie(-6, y, 6, y)
		}
	case "schalter":
		kasten(-4, -7, 8, 14)
		kreis(0, map[bool]float64{true: -3, false: 3}[s.State == "on"], 2, true)
	case "heizung":
		for _, x := range []float64{-5, -1.7, 1.7, 5} {
			linie(x, -6, x, 6)
		}
	case "sauger":
		kreis(0, 0, 6, false)
		kreis(0, -2, 1.5, true)
	default:
		kreis(0, 0, 2, true)
		g.WriteString(`<path d="M4.18 -4.3A6 6 0 0 1 4.18 4.3"/>`)
	}
	return `<svg class=symbol viewBox="-13 -13 26 26" aria-hidden=true><circle class=ring r=13 /><g>` + g.String() + `</g></svg>`
}

// spielt says a player plays now: the Rundgang rings it.
func spielt(art string, s ha.State) bool {
	return (art == "tv" || art == "lautsprecher") && (s.State == "playing" || s.State == "on")
}

// punkt is device s's symbol at x, y (fractions of the plan), live, its
// kind art; its name is its button's words (a screen reader's, and a long
// press opens its page), never written on the plan, as in the Rundgang. Its
// tap: a lamp switches, a robot opens his sheet, anything else its page; a
// switch lands back on the floor as shown. A robot that does not answer
// says so under his symbol: the only words beside one.
func (k karteSicht) punkt(s ha.State, x, y float64, art string) string {
	esc, sp := html.EscapeString, k.sp
	name := kurzname(k.e.reg.Name(s))
	wort := geraetewort.Text(sp, s, k.e.reg.TempUnit)
	page := cards.ThingPage(s.EntityID)
	art = symbolArt(art, s)
	klasse, farbe, marke := "art-"+art+" "+platzArt(s), "", "" // art-: the page's .schalter is its switches'

	if spielt(art, s) {
		klasse += " spielt"
	}
	if f := lampenSwatch(s); f != "" && art == "licht" {
		farbe = `--farbe:` + f + `;`
	}
	b := `<div class="platz ` + klasse + `" style="` + farbe + `left:` + prozent(x) + `;top:` + prozent(y) + `" title="` + esc(name) + `" data-seite="` + esc(page) + `">` + symbol(art, s)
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

// platzStyle: the symbols over the plan, as big against it as in the
// Rundgang; a lamp that is on glows and is filled in its colour (its
// --farbe), a player that plays is ringed (--ok), as the Rundgang draws
// them; Homes' own: a window open is ringed red, the robot cleaning in the
// accent, a symbol whose switch runs dashed in the accent, one HA lost faint.
const platzStyle = `<style>.hauskarte .ebene{position:absolute;inset:0}.hauskarte .ebene.geraete{pointer-events:none}
.platz{position:absolute;width:6.67%;aspect-ratio:1;transform:translate(-50%,-50%);pointer-events:auto;touch-action:none}
.platz .symbol{position:absolute;inset:0;width:100%;height:100%;overflow:visible;pointer-events:none}
.symbol .ring{fill:var(--panel);stroke:var(--muted);stroke-width:1.5}
.symbol g{fill:none;stroke:var(--ink);stroke-width:1.6;stroke-linecap:round}.symbol g .voll{fill:var(--ink);stroke:none}
.platz.art-licht.an::before{content:'';position:absolute;inset:-80%;border-radius:50%;background:radial-gradient(closest-side,var(--farbe,var(--warn)),transparent);opacity:.55;pointer-events:none}
.platz.art-licht.an .ring{fill:var(--farbe,var(--warn))}.platz.art-licht.an g{stroke:var(--bg)}
@media (prefers-color-scheme:light){:root:not([data-theme="dark"]) .platz.art-licht.an g{stroke:var(--ink)}}[data-theme="light"] .platz.art-licht.an g{stroke:var(--ink)}
.platz.spielt .ring{stroke:var(--ok);stroke-width:3}
.platz.fenster.offen .ring{stroke:var(--bad);stroke-width:3}.platz.sauger.an .ring{stroke:var(--accent);stroke-width:3}
.platz:has([aria-busy=true]) .ring{stroke:var(--accent);stroke-width:3;stroke-dasharray:3 2}.platz.weg{opacity:.45}
.platz form{position:absolute;inset:0;margin:0}
.platz .punkt{position:absolute;inset:-4px;display:block;width:auto;height:auto;min-width:0;min-height:0;margin:0;padding:0;border:0;border-radius:50%;background:transparent;cursor:pointer;text-decoration:none}
.platz .punkt:focus-visible{outline:2px solid var(--accent)}</style>`
