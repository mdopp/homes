package pages

import (
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/texte"
)

// Jetzt on Start, as the app's (homes-android ui/Jetzt; owner 2026-11-27:
// „nothing hidden; every area speaks only as loud as it matters now“): at
// most two hints, only while something wants attention, each with × —
// gone until it says something else — and each also in its own area. A
// pinned device that needs a look (its words, as /napi's achtung), the
// box when a person must act (owner 2026-12-06: red is a hint, yellow
// only the claim), and a part of the person's phone backup quiet for more
// than two days. None: the section is not there.

// maxJetzt are the hints shown at most.
const maxJetzt = 2

// jetztStill is how long a backup part may be quiet before it is a hint, as the app's.
const jetztStill = 48 * time.Hour

// hinweis is one hint: its id (stable per thing), what it says now (a
// new one shows again after ×), its line, where it leads ("": nowhere).
type hinweis struct {
	id, stand, text, href string
}

// jetzt is the section; "" without a hint. Without script the first two
// show and × is not there; with it, the dismissed ones (this browser's,
// localStorage) leave and the next take their place.
func jetzt(r *http.Request, cfg StartConfig, s startDaten) string {
	hs := jetztHinweise(r, cfg, s)
	if len(hs) == 0 {
		return ""
	}
	sp := texte.Von(r)
	var b strings.Builder
	b.WriteString(jetztStyle + `<section class="karte jetzt" aria-labelledby=karte-jetzt><h2 id=karte-jetzt>` + html.EscapeString(sp.T(texte.StartJetzt)) + `</h2><ul>`)
	for i, h := range hs {
		b.WriteString(`<li data-hinweis="` + html.EscapeString(h.id) + `" data-stand="` + html.EscapeString(h.stand) + `"`)
		if i >= maxJetzt {
			b.WriteString(` hidden`)
		}
		b.WriteString(`>`)
		if h.href != "" {
			b.WriteString(`<a href="` + html.EscapeString(h.href) + `">` + html.EscapeString(h.text) + `</a>`)
		} else {
			b.WriteString(`<span>` + html.EscapeString(h.text) + `</span>`)
		}
		b.WriteString(`<button type=button class=weg hidden aria-label="` + html.EscapeString(sp.T(texte.StartAusblenden)+": "+h.text) + `">×</button></li>`)
	}
	b.WriteString(`</ul></section>` + jetztScript)
	return b.String()
}

// jetztHinweise are every hint in their order: devices first, as the app's, then the box, then the backup.
func jetztHinweise(r *http.Request, cfg StartConfig, s startDaten) []hinweis {
	sp := texte.Von(r)
	var hs []hinweis
	if s.pins && s.haErr == nil && s.favErr == nil {
		for _, st := range meineGeraete(s.favs, s.states, s.reg) {
			if a := geraetAchtung(sp, st, s.states, s.reg, s.now); a != "" {
				hs = append(hs, hinweis{"geraet:" + st.EntityID, a, friendly(st) + ": " + a, cards.ThingPage(st.EntityID)})
			}
		}
	}
	if s.kept != nil {
		if h, ok := boxHinweis(r, s.kept); ok {
			hs = append(hs, h)
		}
	}
	return append(hs, sicherungHinweise(r, cfg, s.now)...)
}

// boxHinweis is the box when a person must act (boxLage's hilfe) and a
// service the family uses is down, or the box is wrong beyond one: what
// it means, for an admin leading to /box. A backup not done is the Meine
// Daten tile's line, not a hint.
func boxHinweis(r *http.Request, kept *boxRead) (hinweis, bool) {
	var down []string
	for _, s := range kept.services {
		if s.State == "rot" && !adminOnlyService[s.Name] { // haus#173: what the family uses
			down = append(down, familyLabel(s))
		}
	}
	text := ""
	switch {
	case jemandDran(kept):
		return hinweis{}, false // yellow: the box mends it itself; the claim says so
	case len(down) > 0:
		text = "Gerade nicht erreichbar: " + andList(down) + "."
	case len(kept.ready.Problems) > 0: // red beyond one service: disk, firewall … (laib#856)
		text = "An der Box stimmt gerade etwas nicht."
	default:
		return hinweis{}, false
	}
	h := hinweis{id: "box", stand: text, text: text + " Wer die Box betreut, weiß Bescheid."}
	if isAdmin(r) {
		h.href = "/box"
	}
	return h, true
}

// jemandDran: something automatic is on it — the Operator on an incident,
// or trying to mend it itself (laib#856).
func jemandDran(kept *boxRead) bool {
	return kept.ready.OperatorWork.Incident != "" || kept.ready.Operator == "läuft" || kept.ready.Operator == "startet"
}

// sicherungHinweise are the person's phone backup parts that came once and
// have been quiet for more than two days, leading to Meine Daten.
func sicherungHinweise(r *http.Request, cfg StartConfig, now time.Time) []hinweis {
	person := r.Header.Get("Remote-User")
	if cfg.Sicherung == nil || person == "" {
		return nil
	}
	st, err := cfg.Sicherung.Stand(person)
	if err != nil {
		return nil // Meine Daten says it; Start stays quiet
	}
	var hs []hinweis
	for _, q := range napi.Quellen {
		t := am(st.Quellen[q])
		if t.IsZero() || now.Sub(t) <= jetztStill {
			continue
		}
		text := fmt.Sprintf(texte.Von(r).T(texte.StartGesichertVor), quelleName[q], int(now.Sub(t)/(24*time.Hour)))
		hs = append(hs, hinweis{"sicherung:" + q, t.UTC().Format(time.RFC3339), text, "/meine-daten"})
	}
	return hs
}

const jetztStyle = `<style>.jetzt li{display:flex;align-items:center;gap:8px}.jetzt li>a,.jetzt li>span{flex:1;min-width:0}.jetzt li>a::after{display:none}
.jetzt .weg{flex:none;width:44px;padding:0;background:none;color:var(--faint);font-size:1.2rem;font-weight:400}</style>`

// jetztScript: × keeps the hint's id with what it said in this browser;
// the hints show again, the dismissed ones left out, at most two; the
// section goes when none is left.
var jetztScript = `<script>(function(){var k='homes.jetzt.';function zeigen(){document.querySelectorAll('.jetzt').forEach(function(s){var n=0;
s.querySelectorAll('li[data-hinweis]').forEach(function(li){var weg=false;try{weg=localStorage.getItem(k+li.getAttribute('data-hinweis'))===li.getAttribute('data-stand')}catch(e){}
li.hidden=weg||n>=` + strconv.Itoa(maxJetzt) + `;if(!li.hidden)n++;var b=li.querySelector('.weg');if(b)b.hidden=false});s.hidden=n===0})}
if(!window.homesJetzt){window.homesJetzt=1;document.addEventListener('click',function(e){var b=e.target.closest&&e.target.closest('.jetzt .weg');if(!b)return;var li=b.closest('li');
try{localStorage.setItem(k+li.getAttribute('data-hinweis'),li.getAttribute('data-stand'))}catch(x){}zeigen()})}zeigen()})()</script>`
