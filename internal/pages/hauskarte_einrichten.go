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
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The Hauskarte's edit mode (owner 2026-12-19: „Sehr gut. Ja.“ to the map
// as the control): an admin's pencil on the map opens the same map with
// its devices and rooms to drag (?ordnen=1), and under it this floor's map
// among the robot's as pictures to tap, the floor's plan, and the robot's
// rooms Homes could not match by name itself. Homes decides what is clear
// on its own (kartenEntscheiden, raeumeErraten); what is still open is one
// line above the map, „Noch offen: … – jetzt einrichten“, the first open
// step alone, opening the edit mode at it.

// offen is an admin's line above the map: the floor's first open step — a
// map for a floor without one while a robot has one on no floor, the
// floor's plan, laying it on the floor's loaded map, the robot's rooms
// Homes could not match, the floor's devices not placed yet; "" when none
// is open or for another person.
func (k karteSicht) offen() string {
	if !k.admin || k.cfg.Plaetze == nil || len(k.vs) == 0 {
		return ""
	}
	gs, err := k.cfg.Plaetze.Grundrisse()
	if err != nil {
		log.Printf("homes: hauskarte: plans: %v", err)
	}
	g, hat := gs[k.e.etage]
	v, karte := etagenKarte(k.e, k.vs)
	ordnen := k.e.pfad("ordnen=1")
	var was, wohin string
	switch {
	case k.e.etage != "" && !slices.ContainsFunc(k.vs, k.e.hat) && ohneEtage(k.e, k.vs):
		was, wohin = k.sp.T(texte.HauskarteOffenKarte), ordnen+"#etagen"
	case k.e.etage != "" && !hat:
		was, wohin = k.sp.T(texte.HauskarteOffenGrundriss), ordnen+"#grundriss"
	case k.e.etage != "" && karte && (g.Ausrichtung == nil || !ausrichtungHier(k.e, k.vs, *g.Ausrichtung)):
		was, wohin = k.sp.T(texte.HauskarteAusrichten), HauskartePath+"?ausrichten=1&"+k.e.q()
	case slices.ContainsFunc(k.vs, func(v sauger.Sauger) bool { return len(k.z[v.Vacuum.EntityID].offen()) > 0 }):
		was, wohin = k.sp.T(texte.RaeumeZuordnen), ordnen+"#zuordnen"
	case karte && k.unplatziert(v) > 0:
		was, wohin = k.sp.T(texte.HauskarteOffenGeraete), ordnen
	default:
		return ""
	}
	return `<p class=offen><a href="` + html.EscapeString(wohin) + `">` + html.EscapeString(fmt.Sprintf(k.sp.T(texte.HauskarteOffen), was)) + `</a></p>`
}

// unplatziert is how many of the floor's devices are not on v's loaded map.
func (k karteSicht) unplatziert(v sauger.Sauger) int {
	etage, eigene := k.e.platzEtage(v)
	ps, err := k.cfg.Plaetze.Auf(v.Karte, etage, eigene)
	if err != nil {
		return 0
	}
	return len(nichtPlatziert(k.states, k.e, ps))
}

// ohneEtage says a robot has a map on no floor.
func ohneEtage(e etagenBlick, vs []sauger.Sauger) bool {
	return slices.ContainsFunc(vs, func(v sauger.Sauger) bool {
		return slices.ContainsFunc(saugerKarten(v), func(k string) bool { return e.von(v, k) == "" })
	})
}

// bearbeiten is the edit mode of the floor shown: the map with its tray,
// this floor's map among each robot's (or how to make floors in HA), the
// floor's plan, the robots' rooms not matched yet, the furniture probe's
// count, Fertig.
func (k karteSicht) bearbeiten() string {
	esc, q := html.EscapeString, k.r.URL.Query()
	var b strings.Builder
	b.WriteString(`<h2>` + esc(k.sp.T(texte.HauskarteBearbeiten)) + `</h2>`)
	b.WriteString(k.gemacht())
	for _, v := range k.vs {
		if k.e.zeigt(v) && v.Karte != "" {
			b.WriteString(k.figur(v, wlanTeil{}, true))
		}
	}
	if len(k.e.reg.Floors) == 0 {
		b.WriteString(keineEtagen(k.cfg, k.sp))
	}
	for _, v := range k.vs {
		if len(k.e.reg.Floors) > 0 {
			b.WriteString(etagenForm(k.cfg, k.sp, k.e, v, k.states, q.Get("etagen-gespeichert") == v.Vacuum.EntityID))
		}
	}
	b.WriteString(grundrissTeil(k.cfg, k.sp, k.e, k.vs))
	for _, v := range k.vs {
		b.WriteString(k.zuordnenForm(v, q.Get("gespeichert") == v.Vacuum.EntityID))
	}
	return b.String() + erkennenBilanz(k.cfg, k.sp) + `<p class=fertig><a class=knopf href="` + esc(HauskartePath+map[bool]string{true: "?" + k.e.q()}[k.e.etage != ""]) + `">` +
		esc(k.sp.T(texte.HauskarteFertig)) + `</a></p>`
}

// gemacht is what was just done to the floor's plan; "" for nothing or a room's photo.
func (k karteSicht) gemacht() string {
	q := k.r.URL.Query()
	if t, ok := map[string]texte.ID{"grundriss": texte.HauskarteGrundrissGespeichert, "weg": texte.HauskarteGrundrissEntfernt, "ausrichten": texte.HauskarteAusgerichtet}[q.Get("gemacht")]; ok && q.Get("raum") == "" {
		return `<p class=k role=status>` + html.EscapeString(k.sp.T(t)) + `</p>`
	}
	return ""
}

// zuordnungStand is a robot's rooms and how they are matched to the house's, or why not.
type zuordnungStand struct {
	z   sauger.Zuordnung
	err error
}

// offen are the robot's rooms matched to none of the house's.
func (s zuordnungStand) offen() []ha.Segment {
	if s.err != nil {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(s.z.Segmente), func(seg ha.Segment) bool { return s.z.Area[seg.ID] != "" })
}

// zuordnungenLesen reads each robot's matching, saving first what is clear
// by name (raeumeErraten), logged.
func zuordnungenLesen(r *http.Request, cfg StartConfig, vs []sauger.Sauger, namen map[string]string) map[string]zuordnungStand {
	out := map[string]zuordnungStand{}
	for _, v := range vs {
		if !v.KannRaeume() {
			continue
		}
		id := v.Vacuum.EntityID
		var s zuordnungStand
		fetch(r, func(ctx context.Context) {
			if s.z, s.err = v.ZuordnungLesen(ctx, cfg.HA); s.err != nil {
				return
			}
			if neu := raeumeErraten(s.z, namen); len(neu) > 0 {
				wahl := zuordnungMit(s.z, neu)
				if err := v.ZuordnungSetzen(ctx, cfg.HA, wahl, namen); err != nil {
					log.Printf("homes: hauskarte %s: rooms matched by name: %v", id, err)
					return
				}
				log.Printf("homes: hauskarte %s: rooms matched by name by itself: %v", id, neu)
				s.z.Area = wahl
			}
		})
		if s.err != nil {
			log.Printf("homes: hauskarte %s: mapping %v", id, s.err)
		}
		out[id] = s
	}
	return out
}

// zuordnungMit is the matching of the robot's rooms of now with neu over it.
func zuordnungMit(z sauger.Zuordnung, neu map[string]string) map[string]string {
	wahl := map[string]string{}
	for _, s := range z.Segmente {
		wahl[s.ID] = z.Area[s.ID]
	}
	maps.Copy(wahl, neu)
	return wahl
}

// raeumeErraten are the robot's rooms matched to none whose name says one
// of the house's rooms alone (owner 2026-12-19: „Entscheide, was klar
// ist“): Küche = Kueche = küche, Bad ≈ Badezimmer, Wohnzimmer ≈ Wohnen.
func raeumeErraten(z sauger.Zuordnung, namen map[string]string) map[string]string {
	nachWort := map[string][]string{}
	for id, n := range namen {
		nachWort[raumWort(n)] = append(nachWort[raumWort(n)], id)
	}
	neu := map[string]string{}
	for _, s := range z.Segmente {
		if ids := nachWort[raumWort(s.Name)]; z.Area[s.ID] == "" && len(ids) == 1 && raumWort(s.Name) != "" {
			neu[s.ID] = ids[0]
		}
	}
	return neu
}

// raumWoerter are the rooms' other names, by the word compared.
var raumWoerter = map[string]string{"badezimmer": "bad", "wohnen": "wohnzimmer", "schlafen": "schlafzimmer", "essen": "esszimmer", "arbeitszimmer": "buero", "kinder": "kinderzimmer"}

// raumWort is a room's name as names are compared: no case, ä as ae, only letters and digits, each room by one word.
func raumWort(s string) string {
	s = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss").Replace(strings.ToLower(s))
	s = strings.Map(func(c rune) rune {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			return c
		}
		return -1
	}, s)
	if w, ok := raumWoerter[s]; ok {
		return w
	}
	return s
}

// zuordnenForm asks an admin, for v's rooms Homes could not match by
// name, which of the house's each is; nothing when all are matched.
func (k karteSicht) zuordnenForm(v sauger.Sauger, gespeichert bool) string {
	esc, sp, s := html.EscapeString, k.sp, k.z[v.Vacuum.EntityID]
	offen := s.offen()
	var b strings.Builder
	switch {
	case gespeichert:
		b.WriteString(`<p class=k role=status id=zuordnen>` + esc(sp.T(texte.RaeumeGespeichert)) + `</p>`)
	case s.err != nil && v.KannRaeume():
		return `<p class=k role=status id=zuordnen>` + esc(fmt.Sprintf(sp.T(texte.RaeumeStumm), v.Name())) + `</p>`
	}
	if len(offen) == 0 {
		return b.String()
	}
	namen := areaNamen(k.e.reg)
	b.WriteString(`<section class="karte hauskarte-zuordnen" id=zuordnen><h2>` + esc(fmt.Sprintf(sp.T(texte.HauskarteOffenRaeumeVon), v.Name())) + `</h2><p class=k>` +
		esc(fmt.Sprintf(sp.T(texte.RaeumeZuordnenHinweis), v.Name())) + `</p><form method=post action="` + esc(HauskartePath+"?"+k.e.q()) + `">` + verborgen("geraet", v.Vacuum.EntityID))
	gruppen := map[string]bool{}
	for _, seg := range s.z.Segmente {
		gruppen[seg.Group] = true
	}
	for _, seg := range offen {
		label := seg.Name
		if len(gruppen) > 1 && seg.Group != "" {
			label += " · " + seg.Group
		}
		b.WriteString(`<label class=zuordnung><span>` + esc(label) + `</span><select name="seg.` + esc(seg.ID) + `"><option value="">` + esc(sp.T(texte.RaeumeKeiner)) + `</option>`)
		for _, a := range nachName(namen) {
			b.WriteString(`<option value="` + esc(a) + `">` + esc(namen[a]) + `</option>`)
		}
		b.WriteString(`</select></label>`)
	}
	b.WriteString(`<button data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` + esc(sp.T(texte.RaeumeSpeichern)) + `</button></form></section>`)
	return b.String()
}

// pfad is the page with q on the floor shown.
func (e etagenBlick) pfad(q string) string {
	return HauskartePath + "?" + q + map[bool]string{true: "&" + e.q()}[e.etage != ""]
}

// hauskarteZurueck is where an admin's change lands: the edit mode at anker
// when it was made there (ordnen=1 with the form), else the floor, its
// room's sheet open when the change was a room's.
func hauskarteZurueck(r *http.Request, q url.Values, anker string) string {
	if r.FormValue("ordnen") == "" {
		return HauskartePath + "?" + q.Encode()
	}
	q.Set("ordnen", "1")
	return HauskartePath + "?" + q.Encode() + anker
}
