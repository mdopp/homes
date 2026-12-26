package pages

import (
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/napi"
)

// RaeumeApp is Geräte's rooms for the app's own screen (owner 2026-12-26:
// „Alles auf dem Handy“): the page's things in the page's order.
func RaeumeApp(cfg StartConfig) napi.Aufteilung {
	return func(states []ha.State, reg ha.Registry) ([]napi.Raum, []string) {
		var lichter []string
		for _, l := range litLamps(states, reg.Hidden) {
			lichter = append(lichter, l.EntityID)
		}
		now, loc := cfg.clock()
		raeume := []napi.Raum{}
		for _, k := range raumDinge("de", states, reg, nil, printerRows("de", states, reg, now, loc, cfg.HA), now) {
			raum := napi.Raum{Name: roomTitle(k.raum)}
			for _, t := range k.dinge {
				if t.id != "" {
					raum.Dinge = append(raum.Dinge, t.id)
				}
			}
			raeume = append(raeume, raum)
		}
		return raeume, lichter
	}
}
