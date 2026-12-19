package pages

import (
	"fmt"
	"html"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/erkennen"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// What the models saw, linked to the real devices (owner 2026-12-19): in an admin's room sheet, under
// „Möbel erkennen“, each recognised lamp, blind or TV is the HA device Homes matched (erkennen.Verbinden),
// a question with one chip per device left and „keine davon“, or one calm line that it is not
// switchable, hidden per thing. The family sees none of it; the Rundgang draws a linked device as the thing.

// raumKandidaten are the devices of HA area that a recognised thing may be: lamps, switches whose
// name says Licht or Lampe (what hangs on a plug only the owner links), blinds but never a garage,
// a door or a gate, players; none HA hides.
func raumKandidaten(states []ha.State, reg ha.Registry, area string) []erkennen.Kandidat {
	var out []erkennen.Kandidat
	for _, s := range states {
		if area == "" || reg.Hidden[s.EntityID] || reg.AreaIDs[reg.Rooms[s.EntityID]] != area {
			continue
		}
		domain, _, _ := strings.Cut(s.EntityID, ".")
		name, dc := kurzname(reg.Name(s)), fmt.Sprint(s.Attributes["device_class"])
		klein := strings.ToLower(name)
		art := map[string]string{"light": "licht", "cover": "rollo", "media_player": "medien"}[domain]
		switch {
		case domain == "switch" && (strings.Contains(klein, "licht") || strings.Contains(klein, "lampe") || strings.Contains(klein, "leuchte")):
			art = "licht"
		case domain == "cover" && (dc == "garage" || dc == "door" || dc == "gate"):
			art = ""
		}
		if art != "" {
			out = append(out, erkennen.Kandidat{ID: s.EntityID, Name: name, Art: art})
		}
	}
	return out
}

// raumVerbindungen are area's recognised things and the devices they are, from the probe's answers.
func raumVerbindungen(as []erkennen.Antwort, states []ha.State, reg ha.Registry, area, name string) []erkennen.Verbindung {
	if len(as) == 0 {
		return nil
	}
	return erkennen.Verbinden(erkennen.Liste(as), raumKandidaten(states, reg, area), name)
}

// dingImSatz is a thing as a sentence names it: in German with its article („die Stehlampe“, „Die
// Stehlampe“ at the start), elsewhere in quotes; mehr for a plural.
func dingImSatz(sp texte.Sprache, name string, anfang bool) (string, bool) {
	if sp != "de" {
		return "„" + name + "“", false
	}
	artikel, mehr := erkennen.Artikel(name)
	if anfang {
		r, n := utf8.DecodeRuneInString(artikel)
		artikel = string(unicode.ToUpper(r)) + artikel[n:]
	}
	return artikel + " " + name, mehr
}

// verbindenTeil is the part of room raum's sheet under the probe's list: per thing linked, asked or not switchable.
func verbindenTeil(cfg StartConfig, sp texte.Sprache, etage, raum, name string, states []ha.State, reg ha.Registry) string {
	if cfg.Erkennen == nil || cfg.Erkennen.Jetzt().Laeuft && cfg.Erkennen.Jetzt().Raum == raum {
		return ""
	}
	all, _ := cfg.Erkennen.Alle() // a file that does not read is said by erkennenTeil above
	namen := map[string]string{}
	for _, s := range states {
		namen[s.EntityID] = kurzname(reg.Name(s))
	}
	esc, felder := html.EscapeString, verborgen("etage", etage)+verborgen("raum", raum)+verborgen("tun", "verbinden")
	var b strings.Builder
	for _, v := range raumVerbindungen(all[raum], states, reg, raum, name) {
		if v.Nicht() && v.Still {
			continue
		}
		felder := felder + verborgen("name", v.Ding)
		satz, mehr := dingImSatz(sp, v.Ding, true)
		switch {
		case v.Frage:
			klein, _ := dingImSatz(sp, v.Ding, false)
			frage := map[string]texte.ID{"licht": texte.VerbindenFrageLicht, "rollo": texte.VerbindenFrageRollo, "medien": texte.VerbindenFrageMedien}[v.Art]
			if mehr {
				frage = texte.VerbindenFrageMehr
			}
			b.WriteString(`<li class=frage><p>` + esc(fmt.Sprintf(sp.T(frage), klein)) + `</p>` + verlorenSatz(sp, v) + verbindenWahl(sp, felder, v, namen) + `</li>`)
		case v.Geraet != "":
			wer := map[bool]texte.ID{true: texte.VerbindenVonDir, false: texte.VerbindenVonHomes}[v.Hand]
			b.WriteString(`<li class=verbunden>` + esc(fmt.Sprintf(sp.T(map[bool]texte.ID{true: texte.VerbindenSind, false: texte.VerbindenIst}[mehr]), satz, namen[v.Geraet])) +
				` <span class=k>` + esc(sp.T(wer)) + `</span>` + verlorenSatz(sp, v) + verbindenAendern(sp, felder, v, namen) + `</li>`)
		default:
			b.WriteString(`<li class=nicht>` + esc(fmt.Sprintf(sp.T(map[bool]texte.ID{true: texte.VerbindenNichtMehr, false: texte.VerbindenNicht}[mehr]), satz)) + verlorenSatz(sp, v) +
				`<form method=post action=` + erkennenPfad + `>` + felder + verborgen("still", "1") + `<button class=zweit data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` +
				esc(sp.T(texte.VerbindenAusblenden)) + `</button></form>` + verbindenAendern(sp, felder, v, namen) + `</li>`)
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return `<div class=verbinden><h4>` + esc(sp.T(texte.VerbindenTitel)) + `</h4><ul>` + b.String() + `</ul></div>`
}

// verlorenSatz says the device the owner chose is gone from HA.
func verlorenSatz(sp texte.Sprache, v erkennen.Verbindung) string {
	if v.Verloren == "" || v.Verloren == erkennen.Keine {
		return ""
	}
	return `<p class=bad>` + html.EscapeString(fmt.Sprintf(sp.T(texte.VerbindenVerloren), v.Verloren)) + `</p>`
}

// verbindenAendern is a linked or not switchable thing's choices behind „Ändern“, where its room has any.
func verbindenAendern(sp texte.Sprache, felder string, v erkennen.Verbindung, namen map[string]string) string {
	if len(v.Wahl) == 0 {
		return ""
	}
	return `<details><summary>` + html.EscapeString(sp.T(texte.VerbindenAendern)) + `</summary>` + verbindenWahl(sp, felder, v, namen) + `</details>`
}

// verbindenWahl is one chip per device v may be and „keine davon“, the owner's choice pressed.
func verbindenWahl(sp texte.Sprache, felder string, v erkennen.Verbindung, namen map[string]string) string {
	esc := html.EscapeString
	b := `<div class=wahl>`
	for _, k := range append(v.Wahl, erkennen.Kandidat{ID: erkennen.Keine, Name: sp.T(texte.VerbindenKeine)}) {
		gewaehlt := v.Hand && (k.ID == v.Geraet || k.ID == erkennen.Keine && v.Geraet == "")
		b += `<form method=post action=` + erkennenPfad + `>` + felder + verborgen("geraet", k.ID) + `<button class=zweit aria-pressed=` + fmt.Sprint(gewaehlt) +
			` data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` + esc(k.Name) + `</button></form>`
	}
	return b + `</div>`
}

const verbindenStyle = `<style>.verbinden ul{padding:0;list-style:none}.verbinden li{padding:6px 0;border-top:1px solid var(--edge)}.verbinden p{margin:0 0 4px}
.verbinden .wahl{display:flex;flex-wrap:wrap;gap:6px}.verbinden form{margin:0}.verbinden li.nicht>form{display:inline-block;margin-left:6px}.verbinden .bad{color:var(--bad)}
.verbinden [aria-pressed=true]{background:var(--accent);color:var(--accent-ink)}</style>`
