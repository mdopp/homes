package pages

import (
	"fmt"
	"html"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/texte"
)

// What the models saw, linked to the real devices (owner 2026-12-19): in an admin's room sheet, under „Möbel
// erkennen“, each recognised lamp, blind or TV is the HA device the Rundgang matched, a question with one chip per
// device left and „keine davon“, or one calm line that it is not switchable, hidden per thing. The Rundgang links
// and keeps the owner's choice (ADR 0008 step 3); the family sees none of it here; the Rundgang draws a linked
// device as the thing.

// dingImSatz is a thing as a sentence names it: in German with its article („die Stehlampe“, „Die Stehlampe“ at
// the start, as the Rundgang gives it), elsewhere in quotes.
func dingImSatz(sp texte.Sprache, v rundgang.Verbindung, anfang bool) string {
	if sp != "de" {
		return "„" + v.Ding + "“"
	}
	artikel := v.Artikel
	if anfang && artikel != "" {
		r, n := utf8.DecodeRuneInString(artikel)
		artikel = string(unicode.ToUpper(r)) + artikel[n:]
	}
	return strings.TrimSpace(artikel + " " + v.Ding)
}

// verbindenTeil is the part of room raum's sheet under the list: per thing linked, asked or not switchable.
func verbindenTeil(d erkennenDaten, sp texte.Sprache, etage, raum string) string {
	if !d.An || d.laeuftIn(raum) {
		return ""
	}
	esc, felder := html.EscapeString, verborgen("etage", etage)+verborgen("raum", raum)+verborgen("tun", "verbinden")
	var b strings.Builder
	for _, v := range d.Raeume[raum].Verbindungen {
		if v.Nicht && v.Still {
			continue
		}
		felder := felder + verborgen("name", v.Ding)
		satz := dingImSatz(sp, v, true)
		switch {
		case v.Frage:
			frage := map[string]texte.ID{"licht": texte.VerbindenFrageLicht, "rollo": texte.VerbindenFrageRollo, "medien": texte.VerbindenFrageMedien}[v.Art]
			if v.Mehrzahl {
				frage = texte.VerbindenFrageMehr
			}
			b.WriteString(`<li class=frage><p>` + esc(fmt.Sprintf(sp.T(frage), dingImSatz(sp, v, false))) + `</p>` + verlorenSatz(sp, v) + verbindenWahl(sp, felder, v) + `</li>`)
		case v.Geraet != "":
			wer := map[bool]texte.ID{true: texte.VerbindenVonDir, false: texte.VerbindenVonHomes}[v.Hand]
			b.WriteString(`<li class=verbunden>` + esc(fmt.Sprintf(sp.T(map[bool]texte.ID{true: texte.VerbindenSind, false: texte.VerbindenIst}[v.Mehrzahl]), satz, v.GeraetName)) +
				` <span class=k>` + esc(sp.T(wer)) + `</span>` + verlorenSatz(sp, v) + verbindenAendern(sp, felder, v) + `</li>`)
		default:
			b.WriteString(`<li class=nicht>` + esc(fmt.Sprintf(sp.T(map[bool]texte.ID{true: texte.VerbindenNichtMehr, false: texte.VerbindenNicht}[v.Mehrzahl]), satz)) + verlorenSatz(sp, v) +
				`<form method=post action=` + erkennenPfad + `>` + felder + verborgen("still", "1") + `<button class=zweit data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` +
				esc(sp.T(texte.VerbindenAusblenden)) + `</button></form>` + verbindenAendern(sp, felder, v) + `</li>`)
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return `<div class=verbinden><h4>` + esc(sp.T(texte.VerbindenTitel)) + `</h4><ul>` + b.String() + `</ul></div>`
}

// verlorenSatz says the device the owner chose is gone from HA.
func verlorenSatz(sp texte.Sprache, v rundgang.Verbindung) string {
	if v.Verloren == "" || v.Verloren == rundgang.Keine {
		return ""
	}
	return `<p class=bad>` + html.EscapeString(fmt.Sprintf(sp.T(texte.VerbindenVerloren), v.Verloren)) + `</p>`
}

// verbindenAendern is a linked or not switchable thing's choices behind „Ändern“, where its room has any.
func verbindenAendern(sp texte.Sprache, felder string, v rundgang.Verbindung) string {
	if len(v.Wahl) == 0 {
		return ""
	}
	return `<details><summary>` + html.EscapeString(sp.T(texte.VerbindenAendern)) + `</summary>` + verbindenWahl(sp, felder, v) + `</details>`
}

// verbindenWahl is one chip per device v may be and „keine davon“, the owner's choice pressed.
func verbindenWahl(sp texte.Sprache, felder string, v rundgang.Verbindung) string {
	esc := html.EscapeString
	b := `<div class=wahl>`
	for _, k := range append(v.Wahl, rundgang.Kandidat{ID: rundgang.Keine, Name: sp.T(texte.VerbindenKeine)}) {
		gewaehlt := v.Hand && (k.ID == v.Geraet || k.ID == rundgang.Keine && v.Geraet == "")
		b += `<form method=post action=` + erkennenPfad + `>` + felder + verborgen("geraet", k.ID) + `<button class=zweit aria-pressed=` + fmt.Sprint(gewaehlt) +
			` data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` + esc(k.Name) + `</button></form>`
	}
	return b + `</div>`
}

const verbindenStyle = `<style>.verbinden ul{padding:0;list-style:none}.verbinden li{padding:6px 0;border-top:1px solid var(--edge)}.verbinden p{margin:0 0 4px}
.verbinden .wahl{display:flex;flex-wrap:wrap;gap:6px}.verbinden form{margin:0}.verbinden li.nicht>form{display:inline-block;margin-left:6px}.verbinden .bad{color:var(--bad)}
.verbinden [aria-pressed=true]{background:var(--accent);color:var(--accent-ink)}</style>`
