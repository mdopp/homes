package pages

import (
	"html"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// gastOben is the head of a guest's pages, opened from outside: Homes' mark,
// the green line, the page's name under it (gestaltung ADR 0002, 1); no way
// back, there is no other page.
var gastOben = `<header class="head large"><span class=home aria-hidden=true>` + markeBild + `Homes</span></header>`

// gastKacheln are the guest's things by room as Start's tiles (owner
// 2026-12-27: „Warum sehen die unterschiedlich aus?“): a tap switches, a level
// opens its sheet with the steps and a lamp's colours; everything posts to
// path, nothing leads to a page.
func gastKacheln(sp texte.Sprache, raeume []gastRaumDinge, unit, path string, now time.Time) string {
	var b strings.Builder
	b.WriteString(kachelStyle + gastKachelStyle)
	for i, d := range raeume {
		ks := make([]kachel, 0, len(d.dinge))
		for _, s := range d.dinge {
			ks = append(ks, gastKachel(sp, s, unit, path))
		}
		alleinStellen(ks)
		title := cards.Card{Title: roomTitle(d.raum)}
		b.WriteString(`<section class="karte geraete" aria-labelledby=` + title.ID() + `>`)
		if i == 0 {
			b.WriteString(standZeile(sp, now.Format("15:04")))
		}
		b.WriteString(`<h2 id=` + title.ID() + `>` + html.EscapeString(title.Title) + `</h2><ul class=kacheln>`)
		for _, k := range ks {
			b.WriteString(k.html())
		}
		b.WriteString(`</ul></section>`)
	}
	return b.String()
}

// gastKachel is s as a guest's tile; a player has its buttons on it, as in the app.
func gastKachel(sp texte.Sprache, s ha.State, unit, path string) kachel {
	k := neueKachel(sp, s, unit, "")
	k.gast = true
	if k.domain == "media_player" {
		erster, rest := playerButtons(s, "")
		for _, a := range append([]*cards.Action{erster}, rest...) {
			if a != nil {
				a.Bild = spielerBild[a.Do]
				a.Label = k.name + ": " + a.Label
				k.knoepfe = append(k.knoepfe, a)
			}
		}
	}
	alle := append([]*cards.Action{k.tippen}, k.knoepfe...)
	if k.stufe != nil {
		k.stufe.Path = path
		alle = append(alle, k.stufe.Stopp)
	}
	for _, a := range alle {
		if a != nil {
			a.Path, a.Back = path, ""
		}
	}
	return k
}

// spielerBild is the class that draws a player's button.
var spielerBild = map[string]string{"media_player.media_pause": "halt", "media_player.media_play": "weiter", "media_player.volume_down": "leiser", "media_player.volume_up": "lauter"}

const gastKachelStyle = `<style>.kachel button.weiter::before{content:"";width:12px;height:14px;background:currentColor;clip-path:polygon(0 0,100% 50%,0 100%)}
.kachel button.halt::before{content:"";width:12px;height:14px;background:linear-gradient(90deg,currentColor 35%,transparent 35% 65%,currentColor 65%)}
.kachel button:is(.leiser,.lauter)::before{content:"";width:14px;height:14px;background:linear-gradient(currentColor,currentColor) center/14px 2px no-repeat}
.kachel button.lauter::before{background:linear-gradient(currentColor,currentColor) center/14px 2px no-repeat,linear-gradient(currentColor,currentColor) center/2px 14px no-repeat}
@media (max-width:379px){.karte.geraete>h2{margin-inline:8px}}</style>`
