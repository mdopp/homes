package pages

import (
	"cmp"
	"fmt"
	"html"
	"math"
	"net/url"
	"strings"

	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The Hauskarte's picture is the Rundgang's family top view (owner
// 2026-12-21: one picture of the house, not two): the Rundgang stores each
// floor's plan as the list its own view paints (rundgang.Zeichnung, in
// metres), and Homes draws that list as inline SVG — rooms, stairs,
// furniture, walls — with the devices over it, live and to switch, each
// room's name where the list writes it. A tap on a room opens its sheet.
// Robert's laid map („Roberts Karte“) and its Wi-Fi lie in one group under
// the walls, turned by the map's Lage from its picture's fractions into the
// plan's metres. A floor without a plan shows its rooms as a list.

// planRahmen is the plan's frame: x0, the width, y1, the height; false for a frame that is none.
func planRahmen(z *rundgang.Zeichnung) (x0, w, y1, h float64, ok bool) {
	r := z.Rahmen
	return r[0], r[2] - r[0], r[3], r[3] - r[1], r[2] > r[0] && r[3] > r[1]
}

// zeichnung is the floor shown's plan; nil without one (or a frame that is none).
func (e etagenBlick) zeichnung() *rundgang.Zeichnung {
	f, _ := e.haus.Von(e.etage)
	if f.Zeichnung == nil || e.etage == "" {
		return nil
	}
	if _, _, _, _, ok := planRahmen(f.Zeichnung); !ok {
		return nil
	}
	return f.Zeichnung
}

// gelegt are the floor shown's maps laid on its plan.
func (e etagenBlick) gelegt() []rundgang.Karte {
	f, _ := e.haus.Von(e.etage)
	var out []rundgang.Karte
	for _, m := range f.Karten {
		if m.Lage != nil {
			out = append(out, m)
		}
	}
	return out
}

// planTeil is the plan's figure: the SVG with its rooms, laid maps and
// walls, the rooms' names and the devices over it, the layers' switch at
// its foot; what the Wi-Fi says goes under it.
func (k karteSicht) plan(z *rundgang.Zeichnung) string {
	esc, sp := html.EscapeString, k.sp
	x0, w, y1, h, _ := planRahmen(z)
	pt := func(p rundgang.Punkt) (float64, float64) { return p[0] - x0, y1 - p[1] }
	an := k.ebenenAn()
	namen := k.e.namen()
	var b, unter strings.Builder
	b.WriteString(`<figure class=hauskarte data-teil="plan-` + esc(k.e.etage) + `"><div class=plan-flaeche><svg class=plan viewBox="0 0 ` + koord(runde(w)) + ` ` + koord(runde(h)) +
		`" role=img aria-label="` + esc(fmt.Sprintf(sp.T(texte.HauskartePlan), z.Name)) + `">`)
	for _, r := range z.Raeume {
		art := map[string]string{"zu": "zu", "draussen": "draussen"}[r.Art]
		form := `<path class="raum ` + art + `" d="` + pfad(r.Umriss, pt) + `"/>`
		if _, da := namen[r.Area]; da && r.Area != "" {
			form = `<a href="` + esc(k.zuRaum(r.Area)) + `" data-blatt="raum-` + esc(r.Area) + `" aria-label="` + esc(namen[r.Area]) + `">` + form + `</a>`
		}
		b.WriteString(form)
	}
	wlan := false
	for _, m := range k.e.gelegt() {
		g, w := k.kartenLage(m, an, x0, y1)
		b.WriteString(g)
		unter.WriteString(w.unter)
		wlan = wlan || w.wlan
	}
	for _, t := range z.Treppen {
		b.WriteString(`<path class=treppe d="` + pfad(t.Umriss, pt) + `"/>`)
	}
	for _, m := range z.Moebel {
		b.WriteString(`<path class=moebel d="` + pfad(m.Umriss, pt) + `"/>`)
	}
	for _, wd := range z.Waende {
		ax, ay := pt(wd.A)
		bx, by := pt(wd.B)
		b.WriteString(`<line class=wand x1="` + koord(runde(ax)) + `" y1="` + koord(runde(ay)) + `" x2="` + koord(runde(bx)) + `" y2="` + koord(runde(by)) + `" stroke-width="` + koord(max(wd.D, 0.05)) + `"/>`)
	}
	geraete := k.planGeraete(z, x0, w, y1, h)
	if an["geraete"] {
		b.WriteString(geraete.linien)
	}
	b.WriteString(`</svg><div class=ebenen><div class="ebene namen">`)
	for _, r := range z.Raeume {
		if r.Etikett != nil && r.Name != "" {
			x, y := pt(*r.Etikett)
			b.WriteString(`<span class="raum-name ` + map[bool]string{true: "draussen"}[r.Art == "draussen"] + `" style="left:` + prozent(x/w) + `;top:` + prozent(y/h) + `">` + esc(r.Name) + `</span>`)
		}
	}
	for _, t := range z.Treppen { // „Treppe“ where the Rundgang writes it, on the biggest stairwell only
		if t.Etikett != nil {
			x, y := pt(*t.Etikett)
			b.WriteString(`<span class="raum-name treppe-name" style="left:` + prozent(x/w) + `;top:` + prozent(y/h) + `">` + esc(sp.T(texte.HauskarteTreppe)) + `</span>`)
		}
	}
	b.WriteString(`</div><div class="ebene geraete"` + map[bool]string{true: " hidden"}[!an["geraete"]] + `>` + geraete.punkte + `</div></div></div>`)
	b.WriteString(`<div class=karte-knoepfe>` + k.ebenenWahl(an, geraete.punkte != "", k.kartenName(), wlan))
	for _, v := range k.vs {
		if !geraete.da[v.Vacuum.EntityID] { // his sheet even while he is not on the plan
			b.WriteString(k.saugerChip(v))
		}
	}
	return b.String() + `</div></figure>` + unter.String()
}

// zuRaum is the page with room id's sheet open, the floor and layers as shown.
func (k karteSicht) zuRaum(id string) string {
	back := k.zurueck()
	return back + map[bool]string{true: "&", false: "?"}[strings.Contains(back, "?")] + "raum=" + url.QueryEscape(id)
}

// pfad is an outline as an SVG path in the plan's frame; "" for one that is no area.
func pfad(umriss []rundgang.Punkt, pt func(rundgang.Punkt) (float64, float64)) string {
	if len(umriss) < 3 {
		return ""
	}
	var b strings.Builder
	for i, p := range umriss {
		x, y := pt(p)
		b.WriteString(map[bool]string{true: "M", false: "L"}[i == 0] + koord(runde(x)) + " " + koord(runde(y)))
	}
	return b.String() + "Z"
}

// runde is a length to the centimetre, as the Rundgang stores it.
func runde(f float64) float64 { return math.Round(f*100) / 100 }

// runde3 is a length to the millimetre: a line's width.
func runde3(f float64) float64 { return math.Round(f*1000) / 1000 }

// kartenLage is map m laid under the walls: its picture („Roberts Karte“,
// half through) and its Wi-Fi in the picture's own frame, in one group
// turned from the picture's fractions into the plan; the Wi-Fi's legend or
// why there is none, for under the plan.
func (k karteSicht) kartenLage(m rundgang.Karte, an map[string]bool, x0, y1 float64) (string, wlanTeil) {
	v, _ := k.saugerVon(m.Sauger)
	var w wlanTeil
	if wlanFuer(k.cfg, k.e, v) {
		w = hauskarteWLAN(k.r, k.cfg, k.sp, v, m)
	}
	if !an["karte"] && w.ebene == "" {
		return "", w
	}
	l := m.Lage
	g := `<g class=karte-lage transform="matrix(` + koord(l[0]) + ` ` + koord(0-l[3]) + ` ` + koord(l[1]) + ` ` + koord(0-l[4]) + ` ` + koord(runde(l[2]-x0)) + ` ` + koord(runde(y1-l[5])) + `)">`
	if an["karte"] {
		g += `<image class=karte-bild href="` + html.EscapeString(k.cfg.bildVom(m)) + `" width=1 height=1 preserveAspectRatio=none />`
	}
	return g + w.ebene + `</g>`, w
}

// kartenName is the layer of the laid maps, named by their robot („Roberts Karte“); "" without one.
func (k karteSicht) kartenName() string {
	ms := k.e.gelegt()
	if len(ms) == 0 {
		return ""
	}
	return fmt.Sprintf(k.sp.T(texte.HauskarteKarteVon), k.saugerName(ms[0].Sauger))
}

// planGeraete are the plan's devices: each one's dot where the plan puts
// it, a thin line to its place when the two differ, and which are there.
type planGeraete struct {
	punkte, linien string
	da             map[string]bool
}

// planGeraete are z's devices HA shows, live: a lamp switches, a robot
// opens his sheet (and says when he does not answer), anything else its
// page; a switch lands back on the floor as shown.
func (k karteSicht) planGeraete(z *rundgang.Zeichnung, x0, w, y1, h float64) planGeraete {
	out := planGeraete{da: map[string]bool{}}
	px := w * symbolGroesse / 26 // a css px of the Rundgang's phone view, in metres
	var p, l strings.Builder
	for _, g := range z.Geraete {
		i := indexOfState(k.states, g.Entity)
		if i < 0 || out.da[g.Entity] || !platzbar(k.states[i], k.e.reg) {
			continue
		}
		out.da[g.Entity] = true
		x, y := (g.X-x0)/w, (y1-g.Y)/h
		p.WriteString(k.punkt(k.states[i], x, y, g.Art))
		if math.Hypot(g.X-g.AX, g.Y-g.AY) > px { // pushed aside: a thin line to where it stands, a dot there
			l.WriteString(`<line class=linie x1="` + koord(runde(g.X-x0)) + `" y1="` + koord(runde(y1-g.Y)) + `" x2="` + koord(runde(g.AX-x0)) + `" y2="` + koord(runde(y1-g.AY)) +
				`" stroke-width="` + koord(runde3(px)) + `"/><circle class=linie-ort cx="` + koord(runde(g.AX-x0)) + `" cy="` + koord(runde(y1-g.AY)) + `" r="` + koord(runde3(2*px)) + `"/>`)
		}
	}
	out.punkte, out.linien = p.String(), l.String()
	return out
}

// stummText is v's short line while he says nothing: „Robert antwortet
// nicht – Stand 17:48“ (a day before: its date); "" while he answers.
func (k karteSicht) stummText(v sauger.Sauger) string {
	seit, stumm := v.Stumm()
	if !stumm {
		return ""
	}
	if seit.IsZero() {
		return fmt.Sprintf(k.sp.T(texte.HauskarteStummOhne), v.Name())
	}
	jetzt, loc := k.cfg.clock()
	seit = seit.In(loc)
	stand := seit.Format("02.01.")
	if y, m, d := jetzt.In(loc).Date(); seit.Year() == y && seit.Month() == m && seit.Day() == d {
		stand = seit.Format("15:04")
	}
	return fmt.Sprintf(k.sp.T(texte.HauskarteStumm), v.Name(), stand)
}

// saugerChip opens v's sheet, his name on it, or his short line while he does not answer.
func (k karteSicht) saugerChip(v sauger.Sauger) string {
	return `<button type=button class=chip popovertarget="` + html.EscapeString(blattID(v)) + `">` + html.EscapeString(cmp.Or(k.stummText(v), v.Name())) + `</button>`
}

// planStyle: the plan as wide as the page in the house's colours (a tap
// through all but the rooms), the rooms' names and the devices over it.
const planStyle = `<style>.plan-flaeche{position:relative}.plan{display:block;width:100%;height:auto;border-radius:14px;background:var(--card)}
.plan .raum{fill:var(--line)}.plan .raum.zu{fill:var(--edge)}.plan .raum.draussen{fill:var(--ok-soft)}.plan .treppe{fill:var(--warn-soft)}
.plan .moebel{fill:var(--line);stroke:var(--muted);stroke-width:1px;vector-effect:non-scaling-stroke}.plan .wand{stroke:var(--muted);stroke-linecap:butt}
.plan a{cursor:pointer}.plan a:focus-visible .raum{fill:var(--accent-soft)}.plan .linie{stroke:var(--muted)}.plan .linie-ort{fill:var(--muted)}
.plan .karte-bild{opacity:.5}.plan .treppe,.plan .moebel,.plan .wand,.plan .linie,.plan .linie-ort,.plan .karte-lage{pointer-events:none}.hauskarte .ebene.namen{pointer-events:none}
.raum-name{position:absolute;transform:translate(-50%,-50%);color:var(--ink);font-size:12px;font-weight:600;white-space:nowrap}.raum-name.draussen{color:var(--muted)}
.platz:has(.platz-stumm){z-index:1}.platz-stumm{position:absolute;top:100%;left:50%;transform:translateX(-50%);width:max-content;max-width:110px;margin-top:3px;padding:1px 6px;border-radius:6px;background:var(--panel);box-shadow:inset 0 0 0 1px var(--bad);color:var(--bad);font-size:11px;line-height:14px;text-align:center;pointer-events:none}</style>`
