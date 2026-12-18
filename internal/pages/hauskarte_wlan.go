package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The Wi-Fi coverage on the Hauskarte (owner 2026-12-16: „WLAN-Abdeckung
// als Ebene auf der Hauskarte: ja“): the robot vacuum measures the Wi-Fi
// while it cleans; Bumper's bumper-wlan asks it for that map after each
// clean (package bumper). A chip „WLAN“ over the map of an Ecovacs robot
// lays it on the map as three levels, gut, mittel, schwach, in the
// house's colours, with their legend and when it was measured. The chip
// is a GET (?wlan=1), so the page fetched again in place while the robot
// drives keeps it. The levels are in the frame of HA's map picture
// (deebot-client's viewBox): the layer is an SVG with that picture's own
// viewBox, so it sits where the picture sits, at every size.

// wlanParam is the query switch of the layer.
const wlanParam = "wlan"

// wlanTeil is what the layers add around the map: the chips above it, the
// layer in its slot, the legend or why there is none under it; the floor's
// plan under them (hauskarte_bilder.go).
type wlanTeil struct{ chip, ebene, unter, plan string }

// wlanFuer says whether v gets the chip: Bumper is wired and v is the
// box's Ecovacs robot (Bumper serves Ecovacs robots only).
func wlanFuer(cfg StartConfig, e etagenBlick, v sauger.Sauger) bool {
	return cfg.WLAN != nil && v.Karte != "" && e.reg.Platforms[v.Vacuum.EntityID] == "ecovacs"
}

// hauskarteWLAN is the layer's part for v: only the chip while it is off;
// while on, the map from bumper-wlan and HA's picture's viewBox, fetched
// together, and the layer, or the sentence why there is none.
func hauskarteWLAN(r *http.Request, cfg StartConfig, sp texte.Sprache, v sauger.Sauger, e etagenBlick) wlanTeil {
	an := r.URL.Query().Get(wlanParam) != ""
	t := wlanTeil{chip: ebenenChip(e, wlanParam, sp.T(texte.HauskarteWLAN), sp.T(texte.HauskarteWLANLaedt), an)}
	if !an {
		return t
	}
	var ebene bumper.Ebene
	var werr, berr error
	var bild []byte
	fetch(r, func(ctx context.Context) { ebene, werr = cfg.WLAN.WLAN(ctx) }, func(ctx context.Context) { bild, _, berr = cfg.HA.Bild(ctx, v.Karte) })
	box, ok := viewBox(bild)
	switch {
	case errors.Is(werr, bumper.ErrNochNicht) || (werr == nil && ebene.Leer()):
		t.unter = wlanSagt(fmt.Sprintf(sp.T(texte.HauskarteWLANNochNie), v.Name()), false)
	case werr != nil:
		log.Printf("homes: hauskarte %s: wifi map: %v", v.Vacuum.EntityID, werr)
		t.unter = wlanSagt(sp.T(texte.HauskarteWLANFehler), true)
	case berr != nil || !ok:
		log.Printf("homes: hauskarte %s: wifi map: the map picture %q has no viewBox (%v)", v.Vacuum.EntityID, v.Karte, berr)
		t.unter = wlanSagt(sp.T(texte.HauskarteWLANBild), true)
	default:
		_, loc := cfg.clock()
		t.ebene = wlanEbene(box, ebene)
		t.unter = wlanLegende(sp) + wlanSagt(fmt.Sprintf(sp.T(texte.HauskarteWLANGemessen), v.Name(), ebene.Gemessen.In(loc).Format("02.01. 15:04")), false)
	}
	return t
}

// ebenenChip is a layer's switch: a GET of the same floor with or without
// the layer param; while the page loads it says laedt („WLAN lädt …“).
func ebenenChip(e etagenBlick, param, name, laedt string, an bool) string {
	var b strings.Builder
	b.WriteString(`<form class=wlan-wahl method=get action=` + HauskartePath + `>`)
	if e.etage != "" {
		b.WriteString(`<input type=hidden name=etage value="` + html.EscapeString(e.etage) + `">`)
	}
	if !an {
		b.WriteString(`<input type=hidden name=` + param + ` value=1>`)
	}
	b.WriteString(`<button class=chip aria-pressed=` + strconv.FormatBool(an) + ` data-laeuft="` + html.EscapeString(laedt) + `">` + html.EscapeString(name) + `</button></form>`)
	return b.String()
}

// viewBoxRE is the root's viewBox of an SVG: four numbers.
var viewBoxRE = regexp.MustCompile(`<svg\b[^>]*?\sviewBox="\s*(-?[0-9.]+)[\s,]+(-?[0-9.]+)[\s,]+([0-9.]+)[\s,]+([0-9.]+)\s*"`)

// viewBox is the map picture's viewBox, as it stands; false when the
// picture is no SVG with one (then the layer would not sit on it).
func viewBox(svg []byte) (string, bool) {
	head := svg[:min(len(svg), 4096)]
	m := viewBoxRE.FindSubmatch(head)
	if m == nil {
		return "", false
	}
	for _, n := range m[1:] {
		if _, err := strconv.ParseFloat(string(n), 64); err != nil {
			return "", false
		}
	}
	return string(m[1]) + " " + string(m[2]) + " " + string(m[3]) + " " + string(m[4]), true
}

// wlanEbene is the layer: each level's rectangles in the picture's frame.
func wlanEbene(box string, e bumper.Ebene) string {
	var b strings.Builder
	b.WriteString(`<svg viewBox="` + box + `" preserveAspectRatio="xMidYMid meet" aria-hidden=true>`)
	for _, s := range bumper.Stufen {
		b.WriteString(`<g class=` + s + `>`)
		for _, r := range e.Stufen[s] {
			b.WriteString(`<rect x="` + koord(r[0]) + `" y="` + koord(r[1]) + `" width="` + koord(r[2]) + `" height="` + koord(r[3]) + `"/>`)
		}
		b.WriteString(`</g>`)
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// koord is a coordinate, short.
func koord(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// wlanLegende is the three levels in their colours.
func wlanLegende(sp texte.Sprache) string {
	var b strings.Builder
	b.WriteString(`<ul class=wlan-legende>`)
	for i, s := range bumper.Stufen {
		b.WriteString(`<li><span class="farbe ` + s + `"></span>` + html.EscapeString(sp.T([]texte.ID{texte.HauskarteWLANGut, texte.HauskarteWLANMittel, texte.HauskarteWLANSchwach}[i])) + `</li>`)
	}
	b.WriteString(`</ul>`)
	return b.String()
}

// wlanSagt is a line under the map; a failure in the colour of one.
func wlanSagt(text string, fehler bool) string {
	return `<p class="k wlan-stand` + map[bool]string{true: " bad"}[fehler] + `" role=status>` + html.EscapeString(text) + `</p>`
}

// wlanStyle: the chip pressed or not, the levels over the map, half
// through, and their legend.
const wlanStyle = `<style>.wlan-wahl{margin:0 0 10px}.wlan-wahl .chip{min-height:44px;padding:6px 16px;border-radius:999px;border:0;background:var(--accent-soft);color:var(--accent);font-weight:600}
.wlan-wahl .chip[aria-pressed=true]{background:var(--accent);color:var(--accent-ink)}.hauskarte .ebene.wlan svg{display:block;width:100%;height:100%}.hauskarte .ebene.wlan rect{opacity:.5}
.ebene.wlan .gut,.wlan-legende .gut{fill:var(--ok);background:var(--ok)}.ebene.wlan .mittel,.wlan-legende .mittel{fill:var(--warn);background:var(--warn)}.ebene.wlan .schwach,.wlan-legende .schwach{fill:var(--bad);background:var(--bad)}
.wlan-legende{display:flex;gap:16px;list-style:none;margin:0 0 6px;padding:0}.wlan-legende li{display:flex;align-items:center;gap:6px}.wlan-legende .farbe{display:inline-block;width:14px;height:14px;border-radius:4px;opacity:.7}
.wlan-stand.bad{color:var(--bad)}</style>`
