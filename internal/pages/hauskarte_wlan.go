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
	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The Wi-Fi coverage on the Hauskarte (owner 2026-12-16: „WLAN-Abdeckung
// als Ebene auf der Hauskarte: ja“): the robot vacuum measures the Wi-Fi
// while it cleans; Bumper's bumper-wlan asks it for that map after each
// clean (package bumper), one measurement per map. The segment „WLAN“ on
// each map of an Ecovacs robot lays that map's own measurement on it (a
// floor never shows another floor's) as three levels, gut, mittel,
// schwach, in the house's colours, with their legend and when it was
// measured. The segment
// is a GET (?wlan=1), so the page fetched again in place while the robot
// drives keeps it. The levels are in the frame of HA's map picture
// (deebot-client's viewBox): the layer is an SVG with that picture's own
// viewBox, so it sits where the picture sits, at every size: HA's for the
// map Robert has loaded, the Rundgang's kept one for the others.

// wlanTeil is what the layers add around the map: the layer in its slot,
// the legend or why there is none under it; whether it exists, for its
// segment.
type wlanTeil struct {
	ebene, unter string
	wlan         bool
}

// wlanFuer says whether v gets the layer: Bumper is wired and v is the
// box's Ecovacs robot (Bumper serves Ecovacs robots only).
func wlanFuer(cfg StartConfig, e etagenBlick, v sauger.Sauger) bool {
	return cfg.WLAN != nil && e.reg.Platforms[v.Vacuum.EntityID] == "ecovacs"
}

// hauskarteWLAN is the layer's part for v's map m: only that it exists
// while it is off; while on, m's own measurement from bumper-wlan and the
// viewBox of the picture shown (HA's while m is live, else the Rundgang's
// kept one), fetched together, and the layer, or the sentence why there
// is none.
func hauskarteWLAN(r *http.Request, cfg StartConfig, sp texte.Sprache, v sauger.Sauger, m rundgang.Karte, live bool) wlanTeil {
	t := wlanTeil{wlan: true}
	if r.URL.Query().Get("wlan") == "" {
		return t
	}
	var alle []bumper.Ebene
	var werr, berr error
	var bild []byte
	fetch(r, func(ctx context.Context) { alle, werr = cfg.WLAN.WLAN(ctx) }, func(ctx context.Context) {
		if live {
			bild, _, berr = cfg.HA.Bild(ctx, v.Karte)
		} else {
			bild, _, berr = cfg.Rundgang.Bild(ctx, m.Sauger, kartenID(m.Karte))
		}
	})
	box, ok := viewBox(bild)
	ebene, da := bumper.Fuer(alle, m.Karte)
	switch {
	case errors.Is(werr, bumper.ErrNochNicht) || (werr == nil && !da):
		t.unter = wlanSagt(fmt.Sprintf(sp.T(texte.HauskarteWLANNochNie), v.Name()), false)
	case werr != nil:
		log.Printf("homes: hauskarte %s: wifi map: %v", v.Vacuum.EntityID, werr)
		t.unter = wlanSagt(sp.T(texte.HauskarteWLANFehler), true)
	case berr != nil || !ok:
		log.Printf("homes: hauskarte %s: wifi map: the picture of map %q (live %v) has no viewBox (%v)", v.Vacuum.EntityID, m.Karte, live, berr)
		t.unter = wlanSagt(sp.T(texte.HauskarteWLANBild), true)
	default:
		_, loc := cfg.clock()
		t.ebene = wlanEbene(box, ebene)
		t.unter = wlanLegende(sp) + wlanSagt(fmt.Sprintf(sp.T(texte.HauskarteWLANGemessen), v.Name(), ebene.Gemessen.In(loc).Format("02.01. 15:04")), false)
	}
	return t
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

// wlanStyle: the levels over the map, half
// through, and their legend.
const wlanStyle = `<style>.hauskarte .ebene.wlan svg{display:block;width:100%;height:100%}.hauskarte .ebene.wlan rect{opacity:.5}
.ebene.wlan .gut,.wlan-legende .gut{fill:var(--ok);background:var(--ok)}.ebene.wlan .mittel,.wlan-legende .mittel{fill:var(--warn);background:var(--warn)}.ebene.wlan .schwach,.wlan-legende .schwach{fill:var(--bad);background:var(--bad)}
.wlan-legende{display:flex;gap:16px;list-style:none;margin:0 0 6px;padding:0}.wlan-legende li{display:flex;align-items:center;gap:6px}.wlan-legende .farbe{display:inline-block;width:14px;height:14px;border-radius:4px;opacity:.7}
.wlan-stand.bad{color:var(--bad)}</style>`
