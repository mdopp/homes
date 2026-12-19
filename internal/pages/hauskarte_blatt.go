package pages

import (
	"fmt"
	"html"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The Hauskarte's sheets (owner 2026-12-19: „Was zu einem Raum gehört,
// ist an vier Stellen verteilt“): a tap on a room of the map opens its
// sheet, from below on a phone, with everything of it — its devices to
// switch, „Nur hier saugen“, for an admin its photos, „Foto machen“ and the
// furniture probe; a tap on Robert opens his — Saugen, Pause, Zur Station,
// a single room, the care parts, for an admin deleting his map. A sheet is
// a popover: it stays open while the page is fetched again in place. A
// room sits on the map where an admin put its name (its place under
// „area.<id>“ in package plaetze), else amid its placed devices; a tap on
// the map elsewhere opens the nearest room's.

// raumAnker is where room id sits on the map: its own place, else the
// middle of its placed devices; false for neither.
func (k karteSicht) raumAnker(ps map[string]plaetze.Platz, id string) (float64, float64, bool) {
	if p, ok := ps["area."+id]; ok {
		return p.X, p.Y, true
	}
	name, n, x, y := k.e.namen()[id], 0.0, 0.0, 0.0
	for ent, p := range ps {
		if r := k.e.reg.Rooms[ent]; r != "" && r == name {
			n, x, y = n+1, x+p.X, y+p.Y
		}
	}
	return x / max(n, 1), y / max(n, 1), n > 0
}

// raumMarken are the floor's rooms on the map, each its name where it
// sits: a tap opens its sheet, in the edit mode a handle to drag; and the
// rooms on no spot yet (the tray's).
func (k karteSicht) raumMarken(ps map[string]plaetze.Platz, ordnen bool) (string, []string) {
	esc, namen := html.EscapeString, k.e.namen()
	var b strings.Builder
	var ohne []string
	for _, id := range nachName(namen) {
		x, y, ok := k.raumAnker(ps, id)
		if !ok {
			ohne = append(ohne, id)
			continue
		}
		style := `left:` + prozent(x) + `;top:` + prozent(y)
		if ordnen {
			b.WriteString(`<div class="platz raum" style="` + style + `"><button type=button class=punkt data-platz="area.` + esc(id) + `">` + esc(namen[id]) + `</button></div>`)
			continue
		}
		b.WriteString(`<button type=button class=raum-marke popovertarget="raum-` + esc(id) + `" style="` + style + `" data-x="` + koord(x) + `" data-y="` + koord(y) + `">` + esc(namen[id]) + `</button>`)
	}
	return b.String(), ohne
}

// ebenenAn is which layers are on: the devices unless geraete=aus, the
// Wi-Fi with wlan=1, the plan with grundriss=1.
func (k karteSicht) ebenenAn() map[string]bool {
	q := k.r.URL.Query()
	return map[string]bool{"geraete": q.Get("geraete") != "aus", "wlan": q.Get("wlan") != "", "grundriss": q.Get("grundriss") != ""}
}

// ebenenWahl is the layers' switch on the map, one segment each that
// exists (Geräte · WLAN · Grundriss): a GET of the same floor with that
// layer turned, the others as they are; „lädt …“ on it meanwhile.
func (k karteSicht) ebenenWahl(an map[string]bool, geraete, wlan, grundriss bool) string {
	esc := html.EscapeString
	var da []string
	for i, ok := range []bool{geraete, wlan, grundriss} {
		if ok {
			da = append(da, []string{"geraete", "wlan", "grundriss"}[i])
		}
	}
	if len(da) == 0 {
		return ""
	}
	name := map[string]texte.ID{"geraete": texte.HauskarteGeraeteEbene, "wlan": texte.HauskarteWLAN, "grundriss": texte.HauskarteGrundriss}
	b := `<div class=ebenen-wahl role=group aria-label="` + esc(k.sp.T(texte.HauskarteEbenen)) + `">`
	for _, n := range da {
		b += `<form method=get action=` + HauskartePath + `>` + map[bool]string{true: verborgen("etage", k.e.etage)}[k.e.etage != ""]
		for _, m := range da {
			if neu := an[m] != (m == n); m == "geraete" && !neu {
				b += verborgen("geraete", "aus")
			} else if m != "geraete" && neu {
				b += verborgen(m, "1")
			}
		}
		laedt := map[bool]string{true: k.sp.T(texte.HauskarteWLANLaedt), false: k.sp.T(name[n]) + " …"}[n == "wlan"]
		b += `<button aria-pressed=` + strconv.FormatBool(an[n]) + ` data-laeuft="` + esc(laedt) + `">` + esc(k.sp.T(name[n])) + `</button></form>`
	}
	return b + `</div>`
}

// blattID is v's sheet's id.
func blattID(v sauger.Sauger) string { return "blatt-" + v.Vacuum.EntityID }

// blaetter are the sheets of the floor's rooms and of every robot; the
// one the address names (raum, sauger) open.
func (k karteSicht) blaetter() string {
	var b strings.Builder
	namen := k.e.namen()
	for _, id := range nachName(namen) {
		b.WriteString(k.raumBlatt(id, namen[id]))
	}
	for _, v := range k.vs {
		b.WriteString(k.saugerBlatt(v))
	}
	return b.String()
}

// blattKopf opens a sheet: its id, open when the address names it, its ×.
func (k karteSicht) blattKopf(id string, offen bool) string {
	esc := html.EscapeString
	return `<div popover id="` + esc(id) + `" class=blatt` + map[bool]string{true: " data-offen"}[offen] + `><button type=button class=zu popovertarget="` + esc(id) +
		`" popovertargetaction=hide aria-label="` + esc(k.sp.T(texte.HauskarteSchliessen)) + `">×</button>`
}

// raumBlatt is room id's sheet: its devices with their buttons, „Nur hier
// saugen“ for each robot whose rooms it is one of; an admin's photos, „Foto
// machen“ and the furniture probe.
func (k karteSicht) raumBlatt(id, name string) string {
	esc, back := html.EscapeString, k.zurueck()
	var b strings.Builder
	b.WriteString(k.blattKopf("raum-"+id, k.r.URL.Query().Get("raum") == id))
	c := cards.Card{Title: roomTitle(name)}
	var things []roomThing
	for _, s := range k.states {
		if t, ok := raumDing(k.sp, s, k.states, k.e.reg, k.cfg.jetzt(), back, true); ok && oneLine(k.e.reg.Rooms[s.EntityID]) == oneLine(name) {
			things = append(things, t)
		}
	}
	for _, t := range nachArt(things) {
		c.Rows = append(c.Rows, t.ownRow(back))
	}
	if c.Empty() {
		b.WriteString(`<section class=karte><h2>` + esc(c.Title) + `</h2><p class=k>` + esc(k.sp.T(texte.HauskarteRaumLeer)) + `</p></section>`)
	}
	b.WriteString(c.HTML())
	for _, v := range k.vs {
		for _, rr := range k.raeume[v.Vacuum.EntityID] {
			if rr.AreaID == id && v.Erreichbar() {
				label := map[bool]string{true: v.Name() + ": ", false: ""}[len(k.vs) > 1] + k.sp.T(texte.HauskarteNurHier)
				b.WriteString(`<form method=post action=` + cards.SwitchPath + `>` + verborgen("geraet", v.Vacuum.EntityID) + verborgen("tun", "vacuum.clean_area") + verborgen("raum", id) +
					verborgen("zurueck", back) + `<button data-laeuft="` + esc(k.sp.T(texte.RaeumeLaeuft)) + `">` + esc(label) + `</button></form>`)
			}
		}
	}
	if k.admin && k.cfg.Plaetze != nil {
		b.WriteString(raumFotos(k.r, k.cfg, k.sp, k.e, id, name, k.states))
	}
	return b.String() + `</div>`
}

// saugerBlatt is v's sheet: what he does now with Saugen, Pause, Zur
// Station and Finden; a single room; his care parts; an admin's deleting
// his map.
func (k karteSicht) saugerBlatt(v sauger.Sauger) string {
	q, id := k.r.URL.Query(), v.Vacuum.EntityID
	back := k.zurueck()
	sep := map[bool]string{true: "&", false: "?"}[strings.Contains(back, "?")]
	var b strings.Builder
	b.WriteString(k.blattKopf(blattID(v), q.Get("sauger") == id))
	c := cards.Card{Title: v.Name()}
	row := cards.Row{Text: v.Text(k.sp), Warn: v.Achtung(k.sp) != "", Href: cards.ThingPage(id)}
	if ts := saugerTasten(k.sp, v, back); len(ts) > 0 {
		row.Also = ts
	}
	c.Rows = append(c.Rows, row)
	b.WriteString(c.HTML())
	if _, stumm := v.Stumm(); stumm {
		b.WriteString(saugerStummHinweis(k.sp, v))
	}
	b.WriteString(saugerRaeume(k.sp, v, k.raeume[id], k.rerr[id], k.admin, back) + saugerPflege(k.sp, v, q.Get("gewechselt"), back+sep+"sauger="+id))
	if k.admin {
		b.WriteString(hauskarteLoeschenTeil(k.sp, v, q.Get("karte-geloescht") == id))
	}
	return b.String() + `</div>`
}

// raumFotos is an admin's photos of room id in its sheet: each a
// thumbnail with „Löschen“, „Foto machen“, the furniture probe and what of it is which device; what was
// just done above them.
func raumFotos(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, id, name string, states []ha.State) string {
	esc := html.EscapeString
	fotos, err := cfg.Plaetze.Fotos(id)
	if err != nil {
		log.Printf("homes: hauskarte: photos of %s: %v", id, err)
	}
	var b strings.Builder
	b.WriteString(`<section class=raum-fotos><h3>` + esc(sp.T(texte.HauskarteRaumFotos)) + `</h3>`)
	if t, ok := map[string]texte.ID{"foto": texte.HauskarteFotoGespeichert, "weg": texte.HauskarteFotoGeloescht}[r.FormValue("gemacht")]; ok && r.FormValue("raum") == id {
		b.WriteString(`<p class=k role=status>` + esc(sp.T(t)) + `</p>`)
	}
	felder := verborgen("etage", e.etage) + verborgen("raum", id)
	b.WriteString(`<div class=fotos>`)
	for _, f := range fotos {
		pfad := raumFotoPfad + "/" + id + "/" + f
		b.WriteString(`<figure><a href="` + esc(pfad+".jpg") + `"><img src="` + esc(pfad+".klein.jpg") + `" alt="` + esc(fmt.Sprintf(sp.T(texte.HauskarteFotoAlt), name)) +
			`" loading=lazy></a><form method=post action=` + raumFotoPfad + ` data-frage="` + esc(sp.T(texte.HauskarteFotoFrage)) + `">` + felder + verborgen("tun", "weg") + verborgen("id", f) +
			`<button class=zweit data-laeuft="` + esc(sp.T(texte.HauskarteLoescht)) + `">` + esc(sp.T(texte.HauskarteFotoLoeschen)) + `</button></form></figure>`)
	}
	b.WriteString(`</div>` + bildForm(sp, raumFotoPfad, texte.HauskarteFotoMachen, felder, true) + erkennenTeil(cfg, sp, e.etage, id, len(fotos)) + verbindenTeil(cfg, sp, e.etage, id, name, states, e.reg) + `</section>`)
	return b.String()
}

// blattSkript opens the sheet the address names, takes it out of the
// address once closed (a page fetched again does not open it again), and
// opens the nearest room's on a tap of the map beside every room's name.
const blattSkript = `<script>(function(){var o=document.querySelector('.blatt[data-offen]');if(o&&o.showPopover)try{if(!o.matches(':popover-open'))o.showPopover()}catch(e){}
if(window.homesBlatt)return;window.homesBlatt=1;
document.addEventListener('toggle',function(e){var p=e.target;if(!(p.classList&&p.classList.contains('blatt'))||e.newState!=='closed')return;var u=new URL(location.href);
['raum','sauger','gemacht','gewechselt','karte-geloescht'].forEach(function(n){u.searchParams.delete(n)});history.replaceState(null,'',u)},true);
document.addEventListener('click',function(e){var i=e.target.closest&&e.target.closest('figure.hauskarte:not(.ordnen)>img');if(!i)return;var r=i.getBoundingClientRect(),x=(e.clientX-r.left)/r.width,y=(e.clientY-r.top)/r.height,best=null,d=1e9;
i.parentNode.querySelectorAll('.raum-marke').forEach(function(m){var dx=m.dataset.x-x,dy=(m.dataset.y-y)*r.height/r.width,n=dx*dx+dy*dy;if(n<d){d=n;best=m}});
var p=best&&document.getElementById(best.getAttribute('popovertarget'));if(p&&p.showPopover)p.showPopover()})})()</script>`

// blattStyle: the layers' switch and the pencil on the map's foot, the rooms'
// names on it, a sheet from below on a phone (a dialog in the middle on a
// wide screen), the line of what is open, „Durchs Haus gehen“.
const blattStyle = `<style>.karte-knoepfe{position:absolute;bottom:8px;left:8px;right:8px;display:flex;gap:6px;align-items:flex-end;pointer-events:none}.karte-knoepfe>*{pointer-events:auto}
.ebenen-wahl{display:flex;border-radius:999px;background:var(--panel);box-shadow:0 1px 4px var(--line);overflow:hidden}.ebenen-wahl form{margin:0}
.ebenen-wahl button{min-height:36px;padding:0 12px;border:0;border-radius:0;background:none;color:var(--ink);font-size:.85rem;font-weight:600}.ebenen-wahl button[aria-pressed=true]{background:var(--accent);color:var(--accent-ink)}
.karte-knoepfe .chip{min-height:36px;padding:0 12px;border:0;border-radius:999px;background:var(--panel);color:var(--ink);font-weight:600}
.stift{margin-left:auto;display:grid;place-items:center;width:40px;height:40px;border-radius:50%;background:var(--panel);color:var(--ink);text-decoration:none;font-size:1.1rem;box-shadow:0 1px 4px var(--line)}
.hauskarte .ebene.raeume{pointer-events:none}.raum-marke{position:absolute;transform:translate(-50%,-180%);pointer-events:auto;min-height:28px;min-width:0;padding:0 10px;border:1px solid var(--accent);border-radius:999px;background:var(--panel);color:var(--accent);font-size:.8rem;font-weight:700;white-space:nowrap}
.platz.raum{transform:translate(-50%,-180%)}.platz.raum .punkt{width:auto;height:auto;min-height:28px;padding:0 10px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-size:.8rem;font-weight:700;white-space:nowrap}.platz.raum .punkt::after{display:none}
.blatt{border:0;padding:16px;background:var(--bg);color:var(--ink);box-shadow:0 -4px 24px var(--line);width:min(36rem,100%);max-height:85vh;overflow:auto;box-sizing:border-box}
.blatt:popover-open{position:fixed;inset:auto 0 0 0;margin:0 auto;border-radius:18px 18px 0 0}.blatt .zu{float:right;min-height:40px;min-width:40px;padding:0;border-radius:50%;font-size:1.3rem}
@media (min-width:700px){.blatt:popover-open{inset:0;margin:auto;height:fit-content;border-radius:18px}}.blatt form{margin:8px 0}.blatt h3{margin:16px 0 6px}
.raum-fotos .fotos{display:flex;flex-wrap:wrap;gap:10px}.raum-fotos figure{margin:0;display:grid;gap:4px;justify-items:start}.raum-fotos figure img{width:120px;height:90px;object-fit:cover;border-radius:10px;background:var(--card)}.raum-fotos figure form{margin:0}
.offen{margin:0 0 10px}.offen a{color:var(--accent);font-weight:600}.raum-liste{display:flex;flex-wrap:wrap;gap:8px;margin:10px 0}.raum-liste .chip{min-height:44px;padding:6px 16px;border:0;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:600}.rundgang,.fertig{margin:12px 0}</style>`
