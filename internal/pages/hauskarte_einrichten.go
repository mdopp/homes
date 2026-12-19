package pages

import (
	"context"
	"fmt"
	"html"
	"log"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The Hauskarte's setup, guided (owner 2026-12-19: „Mit den ganzen Infos
// kann das System doch fast alles selbst machen und die Seite deutlich
// geführter werden und entschlackt.“): Homes puts the maps on the floors
// itself where it can tell (kartenEntscheiden) and says so in a quiet
// line; under an admin's floor one card, „Einrichten: noch N Schritte“,
// shows the next open step alone, in schrittFolge's order, with „Später“
// for the next one. A step done is gone, the card with the last one. The
// rest of the setup is behind „Einrichtung ansehen“ (?einrichten=1).

// schrittFolge is the order of the setup's steps.
var schrittFolge = []string{"karte", "grundriss", "ausrichten", "fotos", "geraete"}

// schritt is one open step: its id (schrittFolge), its title, what it asks.
type schritt struct {
	id    string
	titel texte.ID
	teil  string
}

// einrichtenSchritte are the floor's open steps, in order: a map for a
// floor without one while a robot has a map on no floor; the floor's
// plan; laying it on the floor's loaded map; a photo of the first room
// without one; placing the floor's devices not placed yet.
func einrichtenSchritte(cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger, states []ha.State) []schritt {
	esc := html.EscapeString
	var out []schritt
	if teil := neueKarten(cfg, sp, e, vs, states); e.etage != "" && !slices.ContainsFunc(vs, e.hat) && teil != "" {
		out = append(out, schritt{"karte", texte.HauskarteKartenEtagen, teil})
	}
	gs, err := cfg.Plaetze.Grundrisse()
	if err != nil {
		log.Printf("homes: hauskarte: plans: %v", err)
	}
	g, hat := gs[e.etage]
	v, karte := etagenKarte(e, vs)
	switch {
	case e.etage != "" && !hat:
		out = append(out, schritt{"grundriss", texte.HauskarteGrundrissHinzu, `<p class=k>` + esc(sp.T(texte.HauskarteGrundrissHinweis)) + `</p>` +
			bildForm(sp, grundrissPfad, texte.HauskarteGrundrissHinzu, verborgen("etage", e.etage), false)})
	case e.etage != "" && karte && (g.Ausrichtung == nil || !ausrichtungHier(e, vs, *g.Ausrichtung)):
		satz := fmt.Sprintf(sp.T(texte.HauskarteGrundrissLose), v.Name())
		if g.Ausrichtung != nil {
			satz = fmt.Sprintf(sp.T(texte.HauskarteGrundrissAndereKarte), karteNennen(sp, g.Ausrichtung.Karte))
		}
		out = append(out, schritt{"ausrichten", texte.HauskarteAusrichten, `<p class=k>` + esc(satz) + `</p><p><a class=knopf href="` +
			esc(HauskartePath+"?ausrichten=1&"+e.q()) + `">` + esc(sp.T(texte.HauskarteAusrichten)) + `</a></p>`})
	}
	namen := e.namen()
	if i := slices.IndexFunc(nachName(namen), func(id string) bool { f, _ := cfg.Plaetze.Fotos(id); return len(f) == 0 }); i >= 0 {
		id := nachName(namen)[i]
		out = append(out, schritt{"fotos", texte.HauskarteRaumFotos, `<p class=k>` + esc(fmt.Sprintf(sp.T(texte.HauskarteRaumOhneFoto), namen[id])) + `</p>` +
			bildForm(sp, raumFotoPfad, texte.HauskarteFotoMachen, verborgen("etage", e.etage)+verborgen("raum", id), true)})
	}
	if karte {
		etage, eigene := e.platzEtage(v)
		ps, err := cfg.Plaetze.Auf(v.Karte, etage, eigene)
		if n := len(nichtPlatziert(states, e, ps)); err == nil && n > 0 {
			out = append(out, schritt{"geraete", texte.HauskarteOrdnen, `<p class=k>` + esc(fmt.Sprintf(sp.T(texte.HauskarteGeraeteOffen), texte.Anzahl(n, sp.T(texte.HauskarteGeraet), sp.T(texte.HauskarteGeraete)))) +
				`</p><p><a class=knopf href="` + esc(e.pfad("ordnen=1")) + `">` + esc(sp.T(texte.HauskarteOrdnen)) + `</a></p>`})
		}
	}
	return out
}

// einrichtenKarte is an admin's part under the floor: what was just done,
// the maps Homes put on a floor itself lately (each with „ändern“), the
// card with the next open step after the one put off (nach) and „Später“,
// and the way to the whole setup. Nothing for another person.
func einrichtenKarte(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger, states []ha.State) string {
	if !isAdmin(r) {
		return ""
	}
	esc, q := html.EscapeString, r.URL.Query()
	var b strings.Builder
	b.WriteString(`<div class=einrichten id=einrichten>`)
	if t, ok := map[string]texte.ID{"grundriss": texte.HauskarteGrundrissGespeichert, "ausrichten": texte.HauskarteAusgerichtet, "foto": texte.HauskarteFotoGespeichert}[q.Get("gemacht")]; ok {
		b.WriteString(`<p class=k role=status>` + esc(sp.T(t)) + `</p>`)
	} else if q.Get("etagen-gespeichert") != "" {
		b.WriteString(`<p class=k role=status>` + esc(sp.T(texte.RaeumeGespeichert)) + `</p>`)
	}
	if cfg.Plaetze != nil {
		b.WriteString(selbstGelegt(cfg, sp, e, vs))
		offen := einrichtenSchritte(cfg, sp, e, vs, states)
		nach := slices.Index(schrittFolge, q.Get("nach"))
		i := max(0, slices.IndexFunc(offen, func(s schritt) bool { return slices.Index(schrittFolge, s.id) > nach }))
		if len(offen) > 0 {
			b.WriteString(`<section class="karte einrichten-schritt" data-schritt=` + offen[i].id + `><h2>` + esc(fmt.Sprintf(sp.T(texte.HauskarteEinrichten),
				texte.Anzahl(len(offen), sp.T(texte.HauskarteSchritt), sp.T(texte.HauskarteSchritte)))) + `</h2><p><b>` + esc(sp.T(offen[i].titel)) + `</b></p>` + offen[i].teil)
			if len(offen) > 1 {
				b.WriteString(`<p><a href="` + esc(HauskartePath+"?"+url.Values{"etage": {e.etage}, "nach": {offen[i].id}}.Encode()+"#einrichten") + `">` + esc(sp.T(texte.HauskarteSpaeter)) + `</a></p>`)
			}
			b.WriteString(`</section>` + bilderSkript)
		}
	}
	b.WriteString(`<p><a href="` + esc(e.pfad("einrichten=1")) + `">` + esc(sp.T(texte.HauskarteEinrichtungAnsehen)) + `</a></p></div>`)
	return b.String()
}

// selbstGelegt is a quiet line for each map Homes put on a floor itself
// within plaetze.Vergessen and that is still there, with „ändern“ to the
// setup of that floor.
func selbstGelegt(cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger) string {
	esc := html.EscapeString
	var b strings.Builder
	for _, v := range vs {
		st, err := cfg.Plaetze.Staende(v.Vacuum.EntityID)
		if err != nil {
			log.Printf("homes: hauskarte %s: what Homes decided: %v", v.Vacuum.EntityID, err)
		}
		for _, k := range slices.Sorted(maps.Keys(st)) {
			if f := st[k].Etage; f != "" && e.gesetzt[v.Vacuum.EntityID][k] == f && cfg.jetzt().Sub(st[k].Am) < plaetze.Vergessen {
				b.WriteString(`<p class="k selbst">` + esc(fmt.Sprintf(sp.T(texte.HauskarteSelbst), karteNennen(sp, k), e.name(f))) + ` – <a href="` +
					esc(HauskartePath+"?einrichten=1&etage="+url.QueryEscape(f)+"#etagen") + `">` + esc(sp.T(texte.HauskarteAendern)) + `</a></p>`)
			}
		}
	}
	return b.String()
}

// einrichtenAnsicht is the whole setup of the floor shown, an admin's:
// per robot which map is the floor's and which of its rooms is which of
// the house's; the floor's plan; the rooms' photos and the furniture
// probe; placing the devices; deleting a robot's map, last.
func einrichtenAnsicht(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger, states []ha.State) string {
	esc, q := html.EscapeString, r.URL.Query()
	var b strings.Builder
	b.WriteString(`<p><a href="` + esc(HauskartePath+"?"+e.q()) + `">` + esc(sp.T(texte.HauskarteAusrichtenZurueck)) + `</a></p>`)
	if cfg.Plaetze != nil && len(e.reg.Floors) == 0 {
		b.WriteString(keineEtagen(cfg, sp))
	}
	for _, v := range vs {
		if len(vs) > 1 {
			b.WriteString("<h2>" + esc(v.Name()) + "</h2>")
		}
		if cfg.Plaetze != nil && len(e.reg.Floors) > 0 {
			b.WriteString(etagenForm(cfg, sp, e, v, states, q.Get("etagen-gespeichert") == v.Vacuum.EntityID))
		}
		if v.KannRaeume() {
			var z sauger.Zuordnung
			var err error
			fetch(r, func(ctx context.Context) { z, err = v.ZuordnungLesen(ctx, cfg.HA) })
			if err != nil {
				log.Printf("homes: hauskarte %s: mapping %v", v.Vacuum.EntityID, err)
			}
			b.WriteString(hauskarteForm(sp, v, z, err, e.namen(), q.Get("gespeichert") == v.Vacuum.EntityID))
		}
	}
	if cfg.Plaetze != nil {
		b.WriteString(grundrissTeil(r, cfg, sp, e, vs) + raumFotos(r, cfg, sp, e) + erkennenBilanz(cfg, sp))
		if _, ok := etagenKarte(e, vs); ok {
			b.WriteString(`<p><a class=knopf href="` + esc(e.pfad("ordnen=1")) + `">` + esc(sp.T(texte.HauskarteOrdnen)) + `</a></p>`)
		}
	}
	for _, v := range vs {
		b.WriteString(hauskarteLoeschenTeil(sp, v, q.Get("karte-geloescht") == v.Vacuum.EntityID))
	}
	return b.String() + bilderSkript
}

// pfad is the page with q on the floor shown.
func (e etagenBlick) pfad(q string) string {
	return HauskartePath + "?" + q + map[bool]string{true: "&" + e.q()}[e.etage != ""]
}

// hauskarteZurueck is where an admin's change lands: the setup at anker when it
// was made there (einrichten=1 with the form), else the floor at its card.
func hauskarteZurueck(r *http.Request, q url.Values, anker string) string {
	if r.FormValue("einrichten") != "" {
		q.Set("einrichten", "1")
	} else {
		anker = "#einrichten"
	}
	return HauskartePath + "?" + q.Encode() + anker
}
