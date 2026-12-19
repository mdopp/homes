package pages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The devices on the Hauskarte (owner 2026-12-16): placed once by an
// admin, dragged onto the robot's map (?ordnen=1) as the rooms' names, each kept in Homes'
// data (package plaetze: x and y as fractions of the map, the map's image
// entity as its floor); then the map shows them live — a lamp that is on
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

// hauskartePunkte are the placed devices over the map karte, each where
// it sits; in the edit mode each one a handle to drag, else its tap: a
// lamp switches, a robot of vs opens his sheet, anything else its page.
func hauskartePunkte(sp texte.Sprache, states []ha.State, reg ha.Registry, ps map[string]plaetze.Platz, ordnen bool, vs []sauger.Sauger) string {
	var b strings.Builder
	for _, s := range states {
		p, ok := ps[s.EntityID]
		if !ok || !platzbar(s, reg) {
			continue
		}
		name := kurzname(reg.Name(s))
		wort := geraetewort.Text(sp, s, reg.TempUnit)
		page := cards.ThingPage(s.EntityID)
		style := `left:` + prozent(p.X) + `;top:` + prozent(p.Y)
		if ordnen {
			b.WriteString(`<div class="platz ` + platzArt(s) + `" style="` + style + `"><button type=button class=punkt data-platz="` + html.EscapeString(s.EntityID) +
				`" aria-label="` + html.EscapeString(name) + `"></button><span class=platz-name>` + html.EscapeString(name) + `</span></div>`)
			continue
		}
		b.WriteString(`<div class="platz ` + platzArt(s) + `" style="` + style + `" data-seite="` + html.EscapeString(page) + `">`)
		if a := umschalten(s, HauskartePath); a != nil {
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

// hauskarteAblage is the edit mode's tray, right under the map so both
// fit on a phone: every room (raeume: their ids) and device not on the map
// yet, rooms first, devices by room, one strip to swipe through, each a
// handle to drag onto the map (or to tap, then tap its spot); the line
// that says what happens.
func hauskarteAblage(sp texte.Sprache, states []ha.State, e etagenBlick, ps map[string]plaetze.Platz, raeume []string) string {
	type ding struct{ id, name, raum string }
	var ds, rs []ding
	reg := e.reg
	for _, id := range raeume {
		rs = append(rs, ding{"area." + id, e.namen()[id], sp.T(texte.HauskarteRaumMarke)})
	}
	for _, s := range nichtPlatziert(states, e, ps) {
		ds = append(ds, ding{s.EntityID, kurzname(reg.Name(s)), trimRunes(oneLine(reg.Rooms[s.EntityID]), 40)})
	}
	slices.SortFunc(ds, func(a, c ding) int {
		if (a.raum == "") != (c.raum == "") {
			return map[bool]int{true: 1, false: -1}[a.raum == ""]
		}
		return cmp.Or(cmp.Compare(strings.ToLower(a.raum), strings.ToLower(c.raum)), cmp.Compare(strings.ToLower(a.name), strings.ToLower(c.name)))
	})
	ds = append(rs, ds...)
	var b strings.Builder
	b.WriteString(`<p class=platz-stand id=platz-stand role=status aria-live=polite></p><section class=ablage id=ablage aria-label="` +
		html.EscapeString(sp.T(texte.HauskarteAblage)) + `"><p class=k>` + html.EscapeString(sp.T(texte.HauskarteAblage)) + `</p>`)
	if len(ds) == 0 {
		b.WriteString(`<p class=k>` + html.EscapeString(sp.T(texte.HauskarteAlleDa)) + `</p>`)
	} else {
		b.WriteString(`<div class=ablage-reihe>`)
		for _, d := range ds {
			b.WriteString(`<button type=button class=ablage-ding data-platz="` + html.EscapeString(d.id) + `" data-gewaehlt="` +
				html.EscapeString(fmt.Sprintf(sp.T(texte.HauskarteGewaehlt), d.name)) + `">` + html.EscapeString(d.name) + `<span class=k>` +
				html.EscapeString(cmp.Or(d.raum, noRoom)) + `</span></button>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`<p class=k>` + html.EscapeString(sp.T(texte.HauskarteOrdnenHinweis)) + `</p></section>`)
	return b.String()
}

// nichtPlatziert are the floor's devices that can be placed and are not in ps.
func nichtPlatziert(states []ha.State, e etagenBlick, ps map[string]plaetze.Platz) []ha.State {
	return slices.DeleteFunc(slices.Clone(states), func(s ha.State) bool {
		_, placed := ps[s.EntityID]
		return placed || !platzbar(s, e.reg) || !e.hier(s.EntityID)
	})
}

// hauskartePlatz saves where an admin put a device (tun=platz, x, y,
// karte) or takes it off the map (tun=weg), from Homes' own page; the
// script then draws the page again. Not a device of the house, or a spot
// off the map, is a 400 with its sentence; the file not written a 502.
func hauskartePlatz(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	if !fromHomes(r) || !isAdmin(r) || cfg.Plaetze == nil {
		http.Error(w, "Die Geräte platziert ein Admin, auf Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	sp, id := texte.Von(r), r.PostForm.Get("geraet")
	var err error
	raum, istRaum := strings.CutPrefix(id, "area.") // a room's name on the map (owner 2026-12-19)
	if r.PostForm.Get("tun") == "weg" {
		err = cfg.Plaetze.Weg(id)
	} else {
		var s ha.State
		var reg ha.Registry
		var ok bool
		fetch(r, func(ctx context.Context) { s, err = cfg.HA.State(ctx, id) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) })
		x, xerr := strconv.ParseFloat(r.PostForm.Get("x"), 64)
		y, yerr := strconv.ParseFloat(r.PostForm.Get("y"), 64)
		etage := r.PostForm.Get("etage")
		if istRaum {
			s, err = ha.State{EntityID: id}, nil
		}
		if istRaum && (!ok || areaNamen(reg)[raum] == "") || !istRaum && (err != nil || !ok || !platzbar(s, reg)) || xerr != nil || yerr != nil || etage != "" && !(etagenBlick{reg: reg}).gibt(etage) {
			http.Error(w, "Dieses Gerät lässt sich nicht auf die Karte legen. Lade die Seite neu.", http.StatusBadRequest)
			return
		}
		err = cfg.Plaetze.Setze(id, plaetze.Platz{X: x, Y: y, Karte: r.PostForm.Get("karte"), Etage: etage})
	}
	switch {
	case errors.Is(err, plaetze.ErrNotOnMap):
		http.Error(w, "Dieser Platz liegt nicht auf der Karte.", http.StatusBadRequest)
		return
	case errors.Is(err, plaetze.ErrFull):
		http.Error(w, "Auf der Karte ist kein Platz mehr frei: nimm erst ein anderes Gerät weg.", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("homes: hauskarte: place %q: %v", id, err)
		http.Error(w, sp.T(texte.HauskartePlatzFehler), http.StatusBadGateway)
		return
	}
	if r.Header.Get("X-Homes-Skript") != "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	q := url.Values{"ordnen": {"1"}}
	if f := r.PostForm.Get("etage"); f != "" {
		q.Set("etage", f)
	}
	http.Redirect(w, r, HauskartePath+"?"+q.Encode(), http.StatusSeeOther)
}

// ordnenSkript drags a device onto the map (or taps it, then its spot),
// moves one that is there, takes one off by dropping it beside the map;
// each change is sent at once, „speichert …“ meanwhile, then the page is
// drawn again; a refusal or no answer in 8 s is said under the map.
const ordnenSkript = `<script>(function(){var f=document.querySelector('figure.hauskarte.ordnen');if(!f)return;var img=f.querySelector('img'),st=document.getElementById('platz-stand'),gew=null,d=null;
function sag(t,bad){if(!st)return;st.textContent=t||'';st.classList.toggle('bad',!!bad)}
function bei(x,y){var r=img.getBoundingClientRect();if(x<r.left||x>r.right||y<r.top||y>r.bottom)return null;return[(x-r.left)/r.width,(y-r.top)/r.height]}
function setze(id,p){var q=new URLSearchParams({tun:p?'platz':'weg',geraet:id,karte:f.dataset.karte,etage:f.dataset.etage||''});if(p){q.set('x',p[0].toFixed(4));q.set('y',p[1].toFixed(4))}
sag(f.dataset.speichert);var c=new AbortController(),u=setTimeout(function(){c.abort()},8000);
fetch('/hauskarte',{method:'POST',body:q,credentials:'same-origin',headers:{'X-Homes-Skript':'1'},signal:c.signal}).then(function(r){clearTimeout(u);if(!r.ok)return r.text().then(function(t){throw t.trim()})})
.then(function(){location.replace(location.pathname+location.search)}).catch(function(t){sag(typeof t==='string'&&t?t:f.dataset.fehler,true)})}
document.addEventListener('pointerdown',function(e){var b=e.target.closest&&e.target.closest('[data-platz]');if(!b||e.button)return;e.preventDefault();d={id:b.getAttribute('data-platz'),el:b.closest('.platz')||b,b:b,x:e.clientX,y:e.clientY,zog:false,auf:f.contains(b)}});
document.addEventListener('pointermove',function(e){if(!d)return;var dx=e.clientX-d.x,dy=e.clientY-d.y;if(!d.zog&&Math.abs(dx)+Math.abs(dy)<8)return;d.zog=true;d.el.classList.add('zieht');d.el.style.translate=dx+'px '+dy+'px'});
function los(){if(!d)return null;var x=d;d=null;x.el.classList.remove('zieht');x.el.style.translate='';return x}
document.addEventListener('pointercancel',los);
document.addEventListener('pointerup',function(e){var x=los();if(!x)return;var p=bei(e.clientX,e.clientY);
if(!x.zog){if(x.auf)return;gew=x.id;document.querySelectorAll('.gewaehlt').forEach(function(g){g.classList.remove('gewaehlt')});x.b.classList.add('gewaehlt');sag(x.b.getAttribute('data-gewaehlt'));return}
if(p)setze(x.id,p);else if(x.auf)setze(x.id,null)});
f.addEventListener('click',function(e){if(!gew)return;var p=bei(e.clientX,e.clientY);if(p){var g=gew;gew=null;setze(g,p)}});
})()</script>`

// platzStyle: the dots over the map, a lamp that is on glowing, a blind's
// and a window's state as a sign, the robot's dot while he cleans; the
// tray's handles; a handle being dragged lifted.
const platzStyle = `<style>.hauskarte .ebene{position:absolute;inset:0}.hauskarte .ebene.geraete{pointer-events:none}
.platz{position:absolute;transform:translate(-50%,-50%);display:flex;flex-direction:column;align-items:center;pointer-events:auto;touch-action:none}
.platz form{margin:0}.platz .punkt{display:block;width:30px;height:30px;border-radius:50%;border:2px solid var(--edge);background:var(--card);padding:0;cursor:pointer;text-decoration:none}
.platz .punkt::after{content:'';display:block;text-align:center;line-height:26px;font-size:14px;color:var(--ink)}
.platz-name{margin-top:2px;padding:0 5px;border-radius:6px;background:var(--panel);color:var(--ink);font-size:11px;line-height:16px;white-space:nowrap;max-width:110px;overflow:hidden;text-overflow:ellipsis}
.platz.an .punkt{background:var(--warn);border-color:var(--warn);box-shadow:0 0 0 6px var(--warn-soft),0 0 18px 6px var(--warn-soft)}
.platz.rollo.offen .punkt::after{content:'▲'}.platz.rollo.zu .punkt::after{content:'▼'}
.platz.fenster.offen .punkt{border-color:var(--bad);background:var(--bad-soft)}.platz.fenster.offen .punkt::after{content:'◇';color:var(--bad)}
.platz.sauger .punkt::after{content:'◉'}.platz.sauger.an .punkt{background:var(--accent);border-color:var(--accent);box-shadow:0 0 0 6px var(--accent-soft)}
.platz .punkt[aria-busy=true]{border-color:var(--accent);border-style:dashed}.platz.weg{opacity:.45}.platz.zieht{z-index:3;opacity:.85}.ordnen .platz .punkt{cursor:grab;border-style:dashed}
.platz .punkt{min-width:0;min-height:0;flex:none;box-sizing:border-box}.ordnen,.ablage{user-select:none;-webkit-user-select:none;-webkit-touch-callout:none}
.ablage-reihe{display:flex;gap:8px;overflow-x:auto;padding:4px 2px 10px;scroll-snap-type:x proximity}
.ablage-ding{flex:none;touch-action:none;cursor:grab;min-height:48px;padding:4px 14px;border-radius:14px;display:flex;flex-direction:column;align-items:flex-start;justify-content:center;scroll-snap-align:start}
.ablage-ding .k{font-size:11px}
.ablage-ding.gewaehlt{outline:2px solid var(--accent)}.ablage-ding.zieht{position:relative;z-index:3}.platz-stand{min-height:1.4em;color:var(--muted)}.platz-stand.bad{color:var(--bad)}</style>`
