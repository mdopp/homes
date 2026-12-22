package pages

import (
	"context"
	"maps"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/sauger"
)

// The robot's rooms and the house's (owner 2026-12-19: „Entscheide, was
// klar ist“): Home Assistant keeps which of Robert's rooms is which of
// the house's; Homes matches what the names say itself, when an admin
// looks at the robot's page (raeumeErraten; until 2026-12-22 the
// Hauskarte's, now the Rundgang's, ADR 0008), and asks nothing as a list
// (owner 2026-12-20: five rows of „Default“ — „Und was soll das sein?“).
// The Rundgang's „Hier saugen“ reads that matching through the relay.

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
				protokoll.Printf("homes: sauger %s: mapping %v", id, err)
				return
			}
			if neu := raeumeErraten(z, namen); len(neu) > 0 {
				if err := v.ZuordnungSetzen(ctx, cfg.HA, zuordnungMit(z, neu), namen); err != nil {
					protokoll.Printf("homes: sauger %s: rooms matched by name: %v", id, err)
					return
				}
				protokoll.Printf("homes: sauger %s: rooms matched by name by itself: %v", id, neu)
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
