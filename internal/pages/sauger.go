package pages

import (
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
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
// run's area („lädt · 46 %“, „saugt · 12 m²“, „steckt fest“), a tap starts
// it or, while it cleans, sends it home. Its own page (a long press) has
// Jetzt, the four buttons, the map, the care parts and the last clean.
// Everything of it is found through its device in HA (internal/sauger).

// saugerKartePfad is a vacuum's map under its own page: /raeume/<vacuum>/karte.
const saugerKartePfad = "/karte"

// saugerTippen is a vacuum's tap: Saugen, or Zur Station while it cleans,
// its pressed words on the tile („startet …“); nil while HA does not reach it.
func saugerTippen(sp texte.Sprache, s ha.State, back string) (*cards.Action, string) {
	do := sauger.Tippen(s)
	switch do {
	case "":
		return nil, ""
	case "vacuum.return_to_base":
		return &cards.Action{Label: sp.T(texte.SaugerZurStation), Entity: s.EntityID, Do: do, Back: back, Laeuft: sp.T(texte.SaugerKommtHeim)}, sp.T(texte.SaugerKommtHeim)
	}
	return &cards.Action{Label: sp.T(texte.SaugerSaugen), Entity: s.EntityID, Do: do, Back: back, Laeuft: sp.T(texte.SaugerStartet)}, sp.T(texte.SaugerStartet)
}

// saugerKachel is a vacuum's tile with its device's words: the battery
// from its sensor, this run's area.
func saugerKachel(sp texte.Sprache, k kachel, states []ha.State, reg ha.Registry) kachel {
	if v, ok := sauger.Of(sp, states, reg, k.s.EntityID); ok {
		k.worte = v.Text(sp)
	}
	return k
}

// saugerZeile is a vacuum's row in its room: its line and its tap's button.
func saugerZeile(sp texte.Sprache, s ha.State, states []ha.State, reg ha.Registry, back string) *cards.Row {
	row := cards.Row{Text: friendly(s), Detail: geraetewort.Text(sp, s, reg.TempUnit), Href: cards.ThingPage(s.EntityID)}
	if v, ok := sauger.Of(sp, states, reg, s.EntityID); ok {
		row.Detail, row.Warn = v.Text(sp), v.Achtung(sp) != ""
	}
	row.Action, _ = saugerTippen(sp, s, back)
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
func saugerSeite(sp texte.Sprache, v sauger.Sauger, now time.Time, loc *time.Location) string {
	back := cards.ThingPage(v.Vacuum.EntityID)
	c := cards.Card{Title: sp.T(texte.SaugerJetzt)}
	row := cards.Row{Text: v.Text(sp), Detail: changedWords(v.Vacuum, now, loc), Warn: v.Achtung(sp) != ""}
	if ts := saugerTasten(sp, v, back); len(ts) > 0 {
		row.Also = ts
	}
	c.Rows = append(c.Rows, row)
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
	var b strings.Builder
	b.WriteString(saugerStyle + c.HTML())
	if !v.Erreichbar() {
		b.WriteString("<p class=k>" + html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerNichtErreichbar), v.Name())) + "</p>")
	}
	b.WriteString(saugerKarteHTML(sp, v) + saugerPflege(sp, v) + saugerLetzte(sp, v, now, loc))
	return b.String()
}

// saugerKarteHTML is the map, fetched through Homes (saugerKarte), never
// from elsewhere; a vacuum without one says when it comes.
func saugerKarteHTML(sp texte.Sprache, v sauger.Sauger) string {
	head := `<section class="karte sauger-karte" id=karte><h2>` + html.EscapeString(sp.T(texte.SaugerKarte)) + `</h2>`
	if v.Karte == "" {
		return head + `<p class=k>` + html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerKeineKarte), v.Name())) + `</p></section>`
	}
	return head + `<img src="` + html.EscapeString(cards.ThingPage(v.Vacuum.EntityID)+saugerKartePfad) + `" alt="` +
		html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), v.Name())) + `" loading=lazy></section>`
}

// saugerPflege is a bar per care part, „bald tauschen“ under 15 %, in words too.
func saugerPflege(sp texte.Sprache, v sauger.Sauger) string {
	if len(v.Pflege) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<section class="karte sauger-pflege"><h2>` + html.EscapeString(sp.T(texte.SaugerPflege)) + `</h2><p class=k>` +
		html.EscapeString(sp.T(texte.SaugerPflegeHinweis)) + `</p><ul class=balken>`)
	for _, t := range v.Pflege {
		p := min(max(t.Prozent, 0), 100)
		class, says := "", strconv.Itoa(t.Prozent)+" %"
		if t.Bald() {
			class, says = " class=bald", says+" · "+sp.T(texte.SaugerBaldTauschen)
		}
		b.WriteString(`<li` + class + `><span class=teil>` + html.EscapeString(t.Name) + `</span><span class=wert>` + html.EscapeString(says) +
			`</span><span class=bahn role=meter aria-valuemin=0 aria-valuemax=100 aria-valuenow=` + strconv.Itoa(p) + ` aria-label="` + html.EscapeString(t.Name) +
			`"><span style="width:` + strconv.Itoa(p) + `%"></span></span></li>`)
	}
	b.WriteString(`</ul></section>`)
	return b.String()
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
// that one alone: no other image or camera goes out through here. HA's
// picture of an Ecovacs map is SVG: it is served so that nothing in it
// runs (a sandbox, no script, no load from elsewhere).
func saugerKarte(w http.ResponseWriter, r *http.Request, cfg StartConfig, id string) {
	var states []ha.State
	var err error
	var reg ha.Registry
	var ok bool
	fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) })
	v, found := sauger.Of(texte.Von(r), states, reg, id)
	if err != nil || !ok || !found || v.Karte == "" {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), backendWait)
	defer cancel()
	bild, typ, err := cfg.HA.Bild(ctx, v.Karte)
	if err != nil {
		log.Printf("homes: sauger %q: map %q: %v", id, v.Karte, err)
		http.Error(w, fmt.Sprintf(texte.T(texte.SaugerKeineKarte), v.Name()), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=30")
	w.Write(bild)
}

// saugerStyle: the map as wide as the card, on the card's ground; the care bars.
const saugerStyle = `<style>.sauger-karte img{display:block;width:100%;height:auto;max-height:70vh;object-fit:contain;border-radius:14px;background:var(--card)}
.sauger-pflege .balken{list-style:none;margin:0;padding:0;display:grid;gap:12px}.sauger-pflege li{display:grid;grid-template-columns:1fr auto;gap:4px 8px;border:0;padding:0}
.sauger-pflege .wert{color:var(--muted);font-variant-numeric:tabular-nums}.sauger-pflege .bald .wert{color:var(--bad);font-weight:700}
.sauger-pflege .bahn{grid-column:1/-1;height:8px;border-radius:4px;background:var(--line);overflow:hidden}.sauger-pflege .bahn>span{display:block;height:100%;background:var(--ok)}
.sauger-pflege .bald .bahn>span{background:var(--bad)}</style>`
