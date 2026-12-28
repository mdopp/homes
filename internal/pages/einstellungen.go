package pages

import (
	"html"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/einstellungen"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// geraetEinstellungen is a device's card „Einstellungen“ (owner
// 2026-12-16): a vacuum's suction power and every select, switch and
// number of its device (package einstellungen), each a POST to /schalten
// with its one value (wahl) — a chip per option, the one it is now
// pressed, saying „stellt …“ while it runs; a switch as every switch; a
// number with its field and „Setzen“. One out of reach says so and offers
// nothing. No card for a device without any.
func geraetEinstellungen(sp texte.Sprache, es []einstellungen.Einstellung, back string) string {
	if len(es) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<section class="karte einstellungen" id=einstellungen><h2>` + html.EscapeString(sp.T(texte.EinstTitel)) + `</h2><p class=k>` +
		html.EscapeString(sp.T(texte.EinstHinweis)) + `</p><ul>`)
	for _, e := range es {
		name := texte.EinstName(sp, e.Name)
		if e.Art == einstellungen.Saugkraft {
			name = sp.T(texte.EinstSaugkraft)
		}
		b.WriteString(`<li class=einst><span class=einst-name>` + html.EscapeString(trimRunes(name, 80)) + `</span>`)
		switch {
		case !e.Erreichbar:
			b.WriteString(`<span class="k warn">` + html.EscapeString(sp.T(texte.EinstWeg)) + `</span>`)
		case e.Art == einstellungen.Schalter:
			a := cards.Action{Label: name, Entity: e.Entity, Do: e.Dienst(), Back: back, Switch: true, On: e.An()}
			b.WriteString(`<span class=k>` + html.EscapeString(sp.T(map[bool]texte.ID{true: texte.EinstAn, false: texte.EinstAus}[e.An()])) + `</span>` + a.Form())
		case e.Art == einstellungen.Zahl:
			b.WriteString(einstZahl(sp, e, name, back))
		default:
			b.WriteString(einstChips(sp, e, name, back))
		}
		b.WriteString(`</li>`)
	}
	return b.String() + `</ul></section>`
}

// einstForm is a setting's POST with its value.
func einstForm(e einstellungen.Einstellung, back, inner string) string {
	return `<form method=post action=` + cards.SwitchPath + `><input type=hidden name=geraet value="` + html.EscapeString(e.Entity) +
		`"><input type=hidden name=tun value="` + html.EscapeString(e.Dienst()) + `"><input type=hidden name=zurueck value="` + html.EscapeString(back) + `">` +
		inner + `</form>`
}

// einstChips are a choice's chips, the one it is now pressed.
func einstChips(sp texte.Sprache, e einstellungen.Einstellung, name, back string) string {
	var b strings.Builder
	b.WriteString(`<div class=chips role=group aria-label="` + html.EscapeString(name) + `">`)
	for _, o := range e.Optionen {
		b.WriteString(einstForm(e, back, `<input type=hidden name=wahl value="`+html.EscapeString(o)+`"><button class=chip aria-pressed=`+
			strconv.FormatBool(o == e.Wert)+` data-laeuft="`+html.EscapeString(sp.T(texte.EinstStellt))+`">`+html.EscapeString(texte.Option(sp, o))+`</button>`))
	}
	return b.String() + `</div>`
}

// einstZahl is a number's field, between its min and max in its steps, and „Setzen“.
func einstZahl(sp texte.Sprache, e einstellungen.Einstellung, name, back string) string {
	f := func(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }
	unit := ""
	if e.Einheit != "" {
		unit = `<span class=k>` + html.EscapeString(e.Einheit) + `</span>`
	}
	return einstForm(e, back, `<span class=zahl><input type=number name=wahl inputmode=decimal min=`+f(e.Min)+` max=`+f(e.Max)+` step=`+f(e.Schritt)+
		` value="`+html.EscapeString(e.Wert)+`" aria-label="`+html.EscapeString(name)+`">`+unit+`<button data-laeuft="`+html.EscapeString(sp.T(texte.EinstStellt))+`">`+
		html.EscapeString(sp.T(texte.EinstSetzen))+`</button></span>`)
}

// einstellungenStyle lays a setting out: its name, then its chips, switch or field.
const einstellungenStyle = `<style>.einstellungen ul{list-style:none;margin:0;padding:0}.einstellungen .einst{display:flex;flex-wrap:wrap;align-items:center;gap:8px 12px;padding:10px 0;border-top:1px solid var(--line)}` +
	`.einstellungen .einst:first-child{border-top:0}.einstellungen .einst-name{flex:1 1 40%}.einstellungen .chips{display:flex;flex-wrap:wrap;gap:6px;flex-basis:100%}` +
	`.einstellungen .chips form{margin:0}.einstellungen .chip[aria-pressed=true]{background:var(--accent);color:var(--accent-ink)}` +
	`.einstellungen .zahl{display:flex;gap:8px;align-items:center}.einstellungen input[type=number]{width:6em}.einstellungen .warn{color:var(--bad)}</style>`

// dingEinstellungen is the card for id's device, read from what the page already holds; none while it does not answer (a silent robot vacuum).
func dingEinstellungen(sp texte.Sprache, states []ha.State, reg ha.Registry, id string, antwortet bool) string {
	es := einstellungen.Fuer(states, reg, id)
	if len(es) == 0 || !antwortet { // nothing a robot that says nothing would ignore
		return ""
	}
	return einstellungenStyle + geraetEinstellungen(sp, es, cards.ThingPage(id))
}
