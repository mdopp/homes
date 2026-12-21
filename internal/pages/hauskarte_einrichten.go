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

	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The Hauskarte's edit mode (owner 2026-12-19: „Sehr gut. Ja.“ to the map
// as the control): an admin's pencil on the map opens the same map with
// its devices and rooms to drag (?ordnen=1), and under it this floor's map
// among the robot's as pictures to tap, and „Grundriss im Haus
// einrichten“: the plan is the Rundgang's (owner 2026-12-21, ADR 0008). Homes
// decides what is clear on its own (kartenEntscheiden, raeumeErraten: the
// robot's rooms by their names); a robot's room no name says stays
// unmatched and is not asked as a list (owner 2026-12-20: five rows of
// „Default“ — „Und was soll das sein?“). What is still open is one
// line above the map, „Noch offen: … – jetzt einrichten“, the first open
// step alone, opening the edit mode at it.

// offen is an admin's line above the map: the floor's first open step — a
// map for a floor without one while a robot has one on no floor, the
// floor's devices not placed yet; "" when none is open or for another
// person. The plan is no step of Homes' any more: the Rundgang's.
func (k karteSicht) offen() string {
	if !k.admin || k.cfg.Plaetze == nil || len(k.vs) == 0 {
		return ""
	}
	v, karte := etagenKarte(k.e, k.vs)
	ordnen := k.e.pfad("ordnen=1")
	var was, wohin string
	switch {
	case k.e.etage != "" && !slices.ContainsFunc(k.vs, k.e.hat) && ohneEtage(k.e, k.vs):
		was, wohin = k.sp.T(texte.HauskarteOffenKarte), ordnen+"#etagen"
	case karte && k.unplatziert(v) > 0:
		was, wohin = k.sp.T(texte.HauskarteOffenGeraete), ordnen
	default:
		return ""
	}
	return `<p class=offen><a href="` + html.EscapeString(wohin) + `">` + html.EscapeString(fmt.Sprintf(k.sp.T(texte.HauskarteOffen), was)) + `</a></p>`
}

// etagenKarte is the robot whose loaded map is on the floor shown; false for none.
func etagenKarte(e etagenBlick, vs []sauger.Sauger) (sauger.Sauger, bool) {
	for _, v := range vs {
		if v.Karte != "" && e.zeigt(v) {
			return v, true
		}
	}
	return sauger.Sauger{}, false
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
// this floor's map among each robot's (or how to make floors in HA),
// „Grundriss im Haus einrichten“, Fertig.
func (k karteSicht) bearbeiten() string {
	esc, q := html.EscapeString, k.r.URL.Query()
	var b strings.Builder
	b.WriteString(`<h2>` + esc(k.sp.T(texte.HauskarteBearbeiten)) + `</h2>`)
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
	b.WriteString(k.cfg.imHaus("grundriss", "", "im-haus", k.sp.T(texte.HauskarteGrundrissImHaus)))
	return b.String() + `<p class=fertig><a class=knopf href="` + esc(HauskartePath+map[bool]string{true: "?" + k.e.q()}[k.e.etage != ""]) + `">` +
		esc(k.sp.T(texte.HauskarteFertig)) + `</a></p>`
}

// zuordnungenLesen reads each robot's matching and saves what is clear
// by name (raeumeErraten), logged.
func zuordnungenLesen(r *http.Request, cfg StartConfig, vs []sauger.Sauger, namen map[string]string) {
	for _, v := range vs {
		if !v.KannRaeume() {
			continue
		}
		id := v.Vacuum.EntityID
		fetch(r, func(ctx context.Context) {
			z, err := v.ZuordnungLesen(ctx, cfg.HA)
			if err != nil {
				log.Printf("homes: hauskarte %s: mapping %v", id, err)
				return
			}
			if neu := raeumeErraten(z, namen); len(neu) > 0 {
				if err := v.ZuordnungSetzen(ctx, cfg.HA, zuordnungMit(z, neu), namen); err != nil {
					log.Printf("homes: hauskarte %s: rooms matched by name: %v", id, err)
					return
				}
				log.Printf("homes: hauskarte %s: rooms matched by name by itself: %v", id, neu)
			}
		})
	}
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
