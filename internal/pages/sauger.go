package pages

import (
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// A robot vacuum on Homes (owner 2026-12-15): its tile on Start and its
// row in its room say its state in one word with the battery or this
// run's area („lädt · 46 %“, „saugt · 12 m²“, „steckt fest“). The tile's
// pill has what it can do next (▶ Saugen, ⏸ Pause, ⌂ Zur Station; owner
// 2026-12-16) and a tap on it opens its page; in its room a tap starts it
// or, while it cleans, sends it home. Its own page has
// Jetzt, the four buttons, the map, the care parts and the last clean.
// Everything of it is found through its device in HA (internal/sauger).

// saugerKartePfad is a vacuum's map under its own page: /raeume/<vacuum>/karte.
const saugerKartePfad = "/karte"

// saugerTippen is a vacuum's tap in its room: Saugen, or Zur Station while
// it cleans, with its pressed words; nil while HA does not reach it.
func saugerTippen(sp texte.Sprache, s ha.State, back string) *cards.Action {
	do := sauger.Tippen(s)
	switch do {
	case "":
		return nil
	case "vacuum.return_to_base":
		return &cards.Action{Label: sp.T(texte.SaugerZurStation), Entity: s.EntityID, Do: do, Back: back, Laeuft: sp.T(texte.SaugerKommtHeim)}
	}
	return &cards.Action{Label: sp.T(texte.SaugerSaugen), Entity: s.EntityID, Do: do, Back: back, Laeuft: sp.T(texte.SaugerStartet)}
}

// saugerKnoepfe are a vacuum's tile buttons by its state (sauger.Knoepfe):
// pictures (▶ ⏸ ⌂) named for a screen reader, each with its pressed words.
func saugerKnoepfe(sp texte.Sprache, s ha.State, name, back string) []*cards.Action {
	var out []*cards.Action
	for _, do := range sauger.Knoepfe(s) {
		t := map[string][2]texte.ID{"vacuum.start": {texte.SaugerSaugen, texte.SaugerStartet}, "vacuum.pause": {texte.SaugerPause, texte.SaugerHaeltAn},
			"vacuum.return_to_base": {texte.SaugerZurStation, texte.SaugerKommtHeim}}[do]
		bild := map[string]string{"vacuum.start": "saugen", "vacuum.pause": "pause", "vacuum.return_to_base": "station"}[do]
		out = append(out, &cards.Action{Label: name + ": " + sp.T(t[0]), Bild: bild, Entity: s.EntityID, Do: do, Back: back, Laeuft: sp.T(t[1])})
	}
	return out
}

// saugerKachel is a vacuum's tile with its device's words: the battery
// from its sensor, this run's area; grey and without buttons while it
// says nothing („keine Antwort seit 10:15“, sauger.Stumm).
func saugerKachel(sp texte.Sprache, k kachel, states []ha.State, reg ha.Registry, now time.Time) kachel {
	if v, ok := sauger.Of(sp, states, reg, k.s.EntityID, now); ok {
		name := kurzname(v.Name()) // its own name, not its device's in front (owner 2026-12-16)
		for _, a := range k.knoepfe {
			a.Label = name + strings.TrimPrefix(a.Label, k.name)
		}
		k.worte, k.name = v.Text(sp), name
		if _, stumm := v.Stumm(); stumm {
			k.knoepfe, k.farbe = nil, "--faint"
		}
	}
	return k
}

// saugerZeile is a vacuum's row in its room: its line and its tap's
// button; none while it says nothing.
func saugerZeile(sp texte.Sprache, s ha.State, states []ha.State, reg ha.Registry, now time.Time, back string) *cards.Row {
	row := cards.Row{Text: friendly(s), Detail: geraetewort.Text(sp, s, reg.TempUnit), Href: cards.ThingPage(s.EntityID)}
	v, ok := sauger.Of(sp, states, reg, s.EntityID, now)
	if ok {
		row.Text, row.Detail, row.Warn = v.Name(), v.Text(sp), v.Achtung(sp) != ""
	}
	if !ok || v.Tippen() != "" {
		row.Action = saugerTippen(sp, s, back)
	}
	return &row
}

// saugerTasten are the page's four buttons, each with its pressed words;
// none while HA does not reach it.
func saugerTasten(sp texte.Sprache, v sauger.Sauger, back string) []*cards.Action {
	if !v.Erreichbar() {
		return nil
	}
	id := v.Vacuum.EntityID
	return []*cards.Action{
		{Label: sp.T(texte.SaugerSaugen), Entity: id, Do: "vacuum.start", Back: back, Laeuft: sp.T(texte.SaugerStartet)},
		{Label: sp.T(texte.SaugerPause), Entity: id, Do: "vacuum.pause", Back: back, Laeuft: sp.T(texte.SaugerHaeltAn)},
		{Label: sp.T(texte.SaugerZurStation), Entity: id, Do: "vacuum.return_to_base", Back: back, Laeuft: sp.T(texte.SaugerKommtHeim)},
		{Label: sp.T(texte.SaugerFinden), Entity: id, Do: "vacuum.locate", Back: back, Laeuft: sp.T(texte.SaugerPiept)},
	}
}

// saugerSeite is a vacuum's page below its name: Jetzt with the buttons,
// the map, Pflege, Letzte Reinigung.
func saugerSeite(sp texte.Sprache, v sauger.Sauger, gewechselt string, now time.Time, loc *time.Location) string {
	back := cards.ThingPage(v.Vacuum.EntityID)
	c := cards.Card{Title: sp.T(texte.SaugerJetzt)}
	row := cards.Row{Text: v.Text(sp), Detail: changedWords(v.Vacuum, now, loc), Warn: v.Achtung(sp) != ""}
	if ts := saugerTasten(sp, v, back); len(ts) > 0 {
		row.Also = ts
	}
	c.Rows = append(c.Rows, row)
	_, stumm := v.Stumm()
	if stumm { // its last battery, area and mop are no news: its line says since when
		c.Rows[0].Detail = ""
	} else {
		saugerWerte(sp, v, &c)
	}
	var b strings.Builder
	b.WriteString(saugerStyle + c.HTML())
	if stumm {
		b.WriteString(saugerStummHinweis(sp, v))
	}
	b.WriteString(saugerKarteHTML(sp, v) + saugerPflege(sp, v, gewechselt, back) + saugerLetzte(sp, v, now, loc))
	return b.String()
}

// antwortet says whether a thing's page may offer its settings: anything
// but a robot vacuum that says nothing.
func antwortet(v sauger.Sauger, istSauger bool) bool { return !istSauger || v.Erreichbar() }

// saugerStummHinweis says why its buttons are gone while it says nothing:
// HA does not reach it, or its last word is all there is.
func saugerStummHinweis(sp texte.Sprache, v sauger.Sauger) string {
	id := map[bool]texte.ID{true: texte.SaugerNichtErreichbar, false: texte.SaugerStummHinweis}[v.Achtung(sp) != ""]
	return "<p class=k>" + html.EscapeString(fmt.Sprintf(sp.T(id), v.Name())) + "</p>"
}

// saugerWerte are Jetzt's battery, this run's area and time, the mop.
func saugerWerte(sp texte.Sprache, v sauger.Sauger, c *cards.Card) {
	if akku, ok := v.Batterie(); ok {
		c.Add(strconv.Itoa(akku)+" %", sp.T(texte.SaugerAkku))
	}
	if f := v.FlaecheText(sp); f != "" {
		c.Add(f, sp.T(texte.SaugerFlaeche))
	}
	if d := v.DauerText(sp); d != "" {
		c.Add(d, sp.T(texte.SaugerDauer))
	}
	if v.Mopp.EntityID != "" && (v.Mopp.State == "on" || v.Mopp.State == "off") {
		c.Add(sp.T(map[bool]texte.ID{true: texte.SaugerMoppDran, false: texte.SaugerMoppAb}[v.Mopp.State == "on"]), sp.T(texte.SaugerMopp))
	}
}

// saugerKarteAlle: a page with a driving vacuum's map is fetched every 5 s (owner 2026-12-16: „aktualisiert sich nicht“).
func saugerKarteAlle(vs []sauger.Sauger, sonst int) int {
	if slices.ContainsFunc(vs, func(v sauger.Sauger) bool { return v.Karte != "" && (v.Laeuft() || v.Vacuum.State == "returning") }) {
		return 5
	}
	return sonst
}

// saugerKarteHTML is the map, fetched through Homes (saugerKarte), never
// from elsewhere; a vacuum without one says when it comes.
func saugerKarteHTML(sp texte.Sprache, v sauger.Sauger) string {
	head := `<section class="karte sauger-karte" id=karte><h2>` + html.EscapeString(sp.T(texte.SaugerKarte)) + `</h2>`
	if v.Karte == "" {
		return head + `<p class=k>` + html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerKeineKarte), v.Name())) + `</p></section>`
	}
	return head + `<img src="` + html.EscapeString(cards.ThingPage(v.Vacuum.EntityID)+saugerKartePfad+"?v="+url.QueryEscape(v.Stand)) + `" alt="` +
		html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), v.Name())) + `" loading=lazy></section>`
}

// saugerPflege is a bar per care part, „bald tauschen“ under 15 %, in words
// too; a part Robert can reset has its „Gewechselt“ (owner 2026-12-16), which
// opens its one question, whose yes posts to /schalten (send_command
// resetLifeSpan, schalter.Gewechselt) and comes back with gewechselt=<its
// type>: that part then says it is set to 100 % shortly, without the
// button (so its question closes), until HA shows it; back is where the yes lands.
func saugerPflege(sp texte.Sprache, v sauger.Sauger, gewechselt, back string) string {
	if len(v.Pflege) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<section class="karte sauger-pflege" id=pflege><h2>` + html.EscapeString(sp.T(texte.SaugerPflege)) + `</h2><p class=k>` +
		html.EscapeString(sp.T(texte.SaugerPflegeHinweis)) + `</p><ul class=balken>`)
	for _, t := range v.Pflege {
		p := min(max(t.Prozent, 0), 100)
		class, says, status := "", strconv.Itoa(t.Prozent)+" %", ""
		switch {
		case gleich(t, gewechselt):
			says, status = sp.T(texte.SaugerGleich), `<p class=gleich role=status>`+html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerGleichHinweis), v.Name()))+`</p>`
		case t.Bald():
			class, says = " class=bald", says+" · "+sp.T(texte.SaugerBaldTauschen)
		}
		b.WriteString(`<li` + class + `><span class=teil>` + html.EscapeString(t.Name) + `</span><span class=wert>` + html.EscapeString(says) +
			`</span><span class=bahn role=meter aria-valuemin=0 aria-valuemax=100 aria-valuenow=` + strconv.Itoa(p) + ` aria-label="` + html.EscapeString(t.Name) +
			`"><span style="width:` + strconv.Itoa(p) + `%"></span></span>` + map[bool]string{true: status, false: saugerGewechselt(sp, v, t, back)}[status != ""] + `</li>`)
	}
	b.WriteString(`</ul></section>`)
	return b.String()
}

// saugerGewechselt is a care part's „Gewechselt“ and its question with its
// yes; none for a part Homes does not reset or while HA does not reach it.
func saugerGewechselt(sp texte.Sprache, v sauger.Sauger, t sauger.Teil, back string) string {
	frage := v.Frage(sp, t)
	if frage == "" || !v.Erreichbar() {
		return ""
	}
	esc, klappe := html.EscapeString, "gewechselt-"+t.Typ
	return `<button type=button class="klappt zweit" aria-expanded=false aria-controls=` + klappe + `>` + esc(sp.T(texte.SaugerGewechselt)) +
		`</button><div id=` + klappe + ` class=klappe hidden><p>` + esc(frage) + `</p><form method=post action=` + cards.SwitchPath +
		`><input type=hidden name=geraet value="` + esc(v.Vacuum.EntityID) + `"><input type=hidden name=tun value=vacuum.send_command><input type=hidden name=teil value=` +
		t.Typ + `><input type=hidden name=zurueck value="` + esc(back) + `"><button data-laeuft="` + esc(sp.T(texte.SaugerSetztZurueck)) + `">` +
		esc(sp.T(texte.SaugerGewechseltJa)) + `</button></form></div>`
}

// saugerLetzte is the last clean: when, how it ended.
func saugerLetzte(sp texte.Sprache, v sauger.Sauger, now time.Time, loc *time.Location) string {
	c := cards.Card{Title: sp.T(texte.SaugerLetzte)}
	at, wie, ok := v.Letzte(sp)
	if !ok {
		c.Add(sp.T(texte.SaugerKeineLetzte), "")
		return c.HTML()
	}
	c.Add(dayWord(at, now, loc)+" "+at.In(loc).Format("15:04"), wie)
	return c.HTML()
}

// saugerKarte serves a vacuum's map from HA's image entity of its device,
// that one alone: no other image or camera goes out through here, and
// keeps a copy of it (karteBewahren); ?karte=<another of its maps> is the
// copy kept of that one. HA's picture of an Ecovacs map is SVG: it is
// served so that nothing in it runs (a sandbox, no script, no load from
// elsewhere).
func saugerKarte(w http.ResponseWriter, r *http.Request, cfg StartConfig, id string) {
	var states []ha.State
	var err error
	var reg ha.Registry
	var ok bool
	fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) })
	v, found := sauger.Of(texte.Von(r), states, reg, id, time.Now())
	if err != nil || !ok || !found || v.Karte == "" {
		http.NotFound(w, r)
		return
	}
	if k := r.URL.Query().Get("karte"); k != "" && k != v.AktiveKarte.State {
		bewahrteKarteSenden(w, r, cfg, v, k)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), backendWait)
	defer cancel()
	bild, typ, err := cfg.HA.Bild(ctx, v.Karte)
	if err == nil && !sauger.KarteSenden(w, bild, typ) {
		err = fmt.Errorf("not a map: %s", typ)
	} else if err == nil {
		karteBewahren(ctx, cfg, texte.Von(r), v, bild, typ)
	}
	if err != nil {
		log.Printf("homes: sauger %q: map %q: %v", id, v.Karte, err)
		http.Error(w, fmt.Sprintf(texte.T(texte.SaugerKeineKarte), v.Name()), http.StatusBadGateway)
	}
}

// saugerStyle: the map as wide as the card, on the card's ground; the care bars.
const saugerStyle = `<style>.sauger-karte img{display:block;width:100%;height:auto;max-height:70vh;object-fit:contain;border-radius:14px;background:var(--card)}
.sauger-pflege .balken{list-style:none;margin:0;padding:0;display:grid;gap:12px}.sauger-pflege li{display:grid;grid-template-columns:1fr auto;gap:4px 8px;border:0;padding:0}
.sauger-pflege .wert{color:var(--muted);font-variant-numeric:tabular-nums}.sauger-pflege .bald .wert{color:var(--bad);font-weight:700}
.sauger-pflege .bahn{grid-column:1/-1;height:8px;border-radius:4px;background:var(--line);overflow:hidden}.sauger-pflege .bahn>span{display:block;height:100%;background:var(--ok)}
.sauger-pflege .bald .bahn>span{background:var(--bad)}.sauger-pflege .teil{grid-row:1;grid-column:1}.sauger-pflege .wert{grid-row:1;grid-column:1/-1;justify-self:end}.sauger-pflege .bahn:has(+.klappt){grid-column:1;align-self:center}.sauger-pflege .klappt{grid-column:2;min-height:36px;padding:0 12px;font-size:.9rem}
.sauger-pflege .klappe,.sauger-pflege .gleich{grid-column:1/-1;margin:0}.sauger-pflege .klappe p{margin:4px 0 8px}.sauger-pflege .gleich{color:var(--muted)}</style>`

// fahrten are the joystick's buttons (owner 2026-12-15, measured on the box:
// send_command move with these acts drives it): the act, its arrow, its
// name for a screen reader, its words while held; Stopp in the middle.
var fahrten = []struct {
	act, pfeil   string
	name, laeuft texte.ID
}{
	{"forward", "▲", texte.SaugerVor, texte.SaugerFaehrtVor},
	{"turnLeft", "◀", texte.SaugerLinks, texte.SaugerDrehtLinks},
	{"stop", "", texte.SaugerStopp, texte.SaugerHaeltAn},
	{"turnRight", "▶", texte.SaugerRechts, texte.SaugerDrehtRechts},
	{"backward", "▼", texte.SaugerZurueck, texte.SaugerFaehrtZurueck},
}

// saugerFahren is the joystick: press and hold an arrow and the robot
// drives while it is held — the command again every 250 ms, as the robot
// stops by itself when they end —, let go and it stops (stop at once and
// again 300 ms later; „hält an …“ until it settled); Stopp stops it, and
// so does leaving or hiding the page (fahrenSkript). None out of reach.
func saugerFahren(sp texte.Sprache, v sauger.Sauger) string {
	if !v.Erreichbar() {
		return ""
	}
	name := v.Name()
	var b strings.Builder
	b.WriteString(`<section class="karte sauger-fahren" id=fahren data-geraet="` + html.EscapeString(v.Vacuum.EntityID) + `" data-zurueck="` +
		html.EscapeString(cards.ThingPage(v.Vacuum.EntityID)) + `" data-fehler="` + html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerFahrenFehler), name)) +
		`" data-zulange="` + html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerFahrenZuLange), name)) + `" data-steht="` + html.EscapeString(sp.T(texte.SaugerSteht)) + `"><h2>` +
		html.EscapeString(sp.T(texte.SaugerFahren)) + `</h2><p class=k>` + html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerFahrenHinweis), name)) + `</p><div class=kreuz>`)
	for _, f := range fahrten {
		label := f.pfeil
		class := "pfeil"
		if f.act == "stop" {
			label, class = sp.T(f.name), "stopp"
		}
		b.WriteString(`<button type=button class="` + class + ` f-` + f.act + `" data-fahrt=` + f.act + ` data-laeuft="` + html.EscapeString(sp.T(f.laeuft)) +
			`" aria-label="` + html.EscapeString(sp.T(f.name)) + `">` + html.EscapeString(label) + `</button>`)
	}
	b.WriteString(`</div><p class=fahren-stand role=status aria-live=polite></p></section>` + fahrenSkript)
	return b.String()
}

// saugerRaeume is „Nur einen Raum saugen“: a button per room of the house
// HA's mapping names (vacuum.clean_area), or why there is none — HA cannot
// clean single rooms with it, did not say, or nobody matched the robot's
// rooms yet (an admin does, once, on the Hauskarte).
func saugerRaeume(sp texte.Sprache, v sauger.Sauger, raeume []sauger.Raum, err error, admin bool, back string) string {
	name := v.Name()
	var b strings.Builder
	b.WriteString(`<section class="karte sauger-raeume" id=raeume><h2>` + html.EscapeString(sp.T(texte.RaeumeTitel)) + `</h2>`)
	switch {
	case !v.KannRaeume():
		b.WriteString(`<p class=k>` + html.EscapeString(fmt.Sprintf(sp.T(texte.RaeumeKannNicht), name)) + `</p>`)
	case err != nil:
		b.WriteString(`<p class=k>` + html.EscapeString(fmt.Sprintf(sp.T(texte.RaeumeStumm), name)) + `</p>`)
	case len(raeume) == 0:
		b.WriteString(`<p class=k>` + html.EscapeString(fmt.Sprintf(sp.T(texte.RaeumeOhne), name)) + ` `)
		if admin {
			b.WriteString(`<a href="` + HauskartePath + `?ordnen=1#zuordnen">` + html.EscapeString(sp.T(texte.RaeumeZuordnen)) + `</a></p>`)
		} else {
			b.WriteString(html.EscapeString(sp.T(texte.RaeumeAdmin)) + `</p>`)
		}
	case v.Erreichbar():
		b.WriteString(`<div class=raum-knoepfe>`)
		for _, r := range raeume {
			b.WriteString(`<form method=post action=` + cards.SwitchPath + `><input type=hidden name=geraet value="` + html.EscapeString(v.Vacuum.EntityID) +
				`"><input type=hidden name=tun value=vacuum.clean_area><input type=hidden name=raum value="` + html.EscapeString(r.AreaID) +
				`"><input type=hidden name=zurueck value="` + html.EscapeString(back) + `"><button data-laeuft="` + html.EscapeString(sp.T(texte.RaeumeLaeuft)) + `">` +
				html.EscapeString(fmt.Sprintf(sp.T(texte.RaeumeNur), r.Name)) + `</button></form>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</section>`)
	return b.String()
}

// fahrenSkript drives the joystick. Its state lives on window, so a page
// swapped in place (a push, a button's answer) keeps a held arrow's stop;
// it posts to /schalten as a page's button does (X-Homes-Skript: a refusal
// is a sentence), each repeat marked wieder=1 (not said to Laib again).
const fahrenSkript = `<script>(function(){var W=window.homesFahren||(window.homesFahren={act:null,uhr:null,bis:0});
function el(){return document.getElementById('fahren')}
function sag(t,bad){var f=el();if(!f)return;var s=f.querySelector('.fahren-stand');s.textContent=t||'';s.classList.toggle('bad',!!bad)}
function senden(a,wieder,still){var f=el();if(!f)return Promise.resolve(false);var d=f.dataset,q=new URLSearchParams({geraet:d.geraet,tun:'vacuum.send_command',fahrt:a,zurueck:d.zurueck});if(wieder)q.set('wieder','1');
var ac=window.AbortController?new AbortController():null,u=setTimeout(function(){if(ac)ac.abort()},4000);
return fetch('/schalten',{method:'POST',body:q,credentials:'same-origin',redirect:'manual',keepalive:a==='stop',headers:{'X-Homes-Skript':'1'},signal:ac?ac.signal:undefined}).then(function(r){clearTimeout(u);
if(r.type==='opaqueredirect'||r.ok)return true;if(!still){los(true);sag(d.fehler,true)}return false},function(e){clearTimeout(u);if(!still){los(true);sag(e&&e.name==='AbortError'?d.zulange:d.fehler,true)}return false})}
function knopf(a){var f=el();return f&&f.querySelector('[data-fahrt="'+a+'"]')}
function los(stumm){clearInterval(W.uhr);W.uhr=null;var a=W.act;W.act=null;document.querySelectorAll('#fahren .drueckt').forEach(function(b){b.classList.remove('drueckt')});return a}
function halt(){los();var f=el(),s=knopf('stop');sag(s?s.getAttribute('data-laeuft'):'');W.bis=Date.now()+2500;
senden('stop',false,true).then(function(ok){if(!ok&&!W.act){var d=el();sag(d?d.dataset.fehler:'',true)}});
setTimeout(function(){senden('stop',true,true)},300);setTimeout(function(){if(!W.act&&Date.now()>=W.bis){var d=el();sag(d?d.dataset.steht:'')}},2600)}
function druck(e){var b=e.target.closest('#fahren [data-fahrt]');if(!b)return;e.preventDefault();var a=b.getAttribute('data-fahrt');if(a==='stop'){halt();return}
if(W.act)los();W.act=a;b.classList.add('drueckt');try{b.setPointerCapture(e.pointerId)}catch(x){}sag(b.getAttribute('data-laeuft'));senden(a,false,false);
W.uhr=setInterval(function(){if(W.act===a)senden(a,true,false)},250)}
function loslassen(){if(W.act)halt()}
if(!W.an){W.an=1;document.addEventListener('pointerdown',druck);['pointerup','pointercancel'].forEach(function(t){document.addEventListener(t,loslassen)});
document.addEventListener('contextmenu',function(e){if(e.target.closest&&e.target.closest('#fahren [data-fahrt]'))e.preventDefault()});
document.addEventListener('visibilitychange',function(){if(document.hidden)loslassen()});window.addEventListener('pagehide',loslassen);window.addEventListener('blur',loslassen)}})()</script>`

// fahrenStyle: the joystick a cross of large keys, held ones pressed; the rooms' buttons in a row.
const fahrenStyle = `<style>.sauger-fahren .kreuz{display:grid;grid-template-columns:repeat(3,72px);grid-template-rows:repeat(3,72px);gap:8px;justify-content:center;margin:12px 0;touch-action:none;user-select:none;-webkit-user-select:none}
.sauger-fahren .kreuz button{border-radius:18px;font-size:26px;touch-action:none;-webkit-touch-callout:none}.sauger-fahren .f-forward{grid-column:2;grid-row:1}.sauger-fahren .f-turnLeft{grid-column:1;grid-row:2}
.sauger-fahren .kreuz .f-stop{grid-column:2;grid-row:2;font-size:15px;font-weight:700}.sauger-fahren .f-turnRight{grid-column:3;grid-row:2}.sauger-fahren .f-backward{grid-column:2;grid-row:3}
.sauger-fahren .drueckt{background:var(--accent);color:var(--accent-ink)}.sauger-fahren .fahren-stand{min-height:1.4em;text-align:center;color:var(--muted)}.sauger-fahren .fahren-stand.bad{color:var(--bad)}
.sauger-raeume .raum-knoepfe{display:flex;flex-wrap:wrap;gap:8px}</style>`
