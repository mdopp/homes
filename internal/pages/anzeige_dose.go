package pages

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/automationen"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/schalter"
)

// anzeigeDosen are the switches an admin may name for a display's charger.
func anzeigeDosen(ctx context.Context, cfg StartConfig) []azDose {
	out := []azDose{}
	if cfg.HA == nil {
		return out
	}
	states, err := cfg.HA.States(ctx)
	if err != nil {
		protokoll.Printf("homes: anzeige: the plugs: %v", err)
		return out
	}
	reg, _ := cfg.HA.CachedRegistry(ctx)
	for _, s := range states {
		if strings.HasPrefix(s.EntityID, "switch.") && shown(s, reg.Hidden) {
			name := friendly(s)
			if raum := reg.Rooms[s.EntityID]; raum != "" && !strings.Contains(name, raum) {
				name += " (" + raum + ")"
			}
			out = append(out, azDose{s.EntityID, name, reg.Rooms[s.EntityID]})
		}
	}
	slices.SortFunc(out, func(a, b azDose) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// doseVorsicht says what speaks against dose as a charger's plug: a lamp hangs on it, or an automation uses it; "" for nothing.
func doseVorsicht(ctx context.Context, cfg StartConfig, dose string) string {
	if cfg.HA == nil || !strings.HasPrefix(dose, "switch.") {
		return ""
	}
	states, err := cfg.HA.States(ctx)
	if err != nil {
		return saysDoseUngeprueft
	}
	reg, _ := cfg.HA.CachedRegistry(ctx)
	geraet, name, lampe := reg.Devices[dose], dose, false
	for _, s := range states {
		if s.EntityID == dose {
			name = friendly(s)
		}
		lampe = lampe || geraet != "" && reg.Devices[s.EntityID] == geraet && strings.HasPrefix(s.EntityID, "light.")
	}
	klein := strings.ToLower(name)
	lampe = lampe || slices.ContainsFunc([]string{"licht", "lampe", "leuchte"}, func(w string) bool { return strings.Contains(klein, w) })
	var out []string
	if lampe {
		out = append(out, "Daran hängt wohl eine Lampe. Sie ginge dann mit dem Laden an und aus.")
	}
	as, err := automationen.Fuer(ctx, cfg.HA, states, dose, geraet)
	if err != nil {
		protokoll.Printf("homes: anzeige: what uses the plug: %v", err)
		return strings.Join(append(out, saysDoseUngeprueft), " ")
	}
	if len(as) > 0 {
		out = append(out, "Die Automatisierung „"+as[0].Name+"“ schaltet sie auch schon. Beide kämen sich in die Quere.")
	}
	return strings.Join(out, " ")
}

const saysDoseUngeprueft = "Homes kann gerade nicht nachsehen, ob schon etwas anderes sie schaltet."

// AnzeigenLaden keeps each display's battery between a third and four fifths, by its plug, until ctx ends.
func AnzeigenLaden(ctx context.Context, cfg StartConfig, takt time.Duration) {
	if cfg.Anzeigen == nil || cfg.HA == nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(takt):
			anzeigenLaden(ctx, cfg)
		}
	}
}

func anzeigenLaden(ctx context.Context, cfg StartConfig) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	for _, a := range cfg.Anzeigen.Alle() {
		if !strings.HasPrefix(a.Dose, "switch.") {
			continue
		}
		s, err := cfg.HA.State(ctx, a.Dose)
		if err != nil || s.State != "on" && s.State != "off" { // not to be reached: the next round asks again
			continue
		}
		an, soll := s.State == "on", cfg.Anzeigen.Laden(a.ID, s.State == "on")
		if an == soll {
			continue
		}
		dienst := map[bool]string{true: "switch.turn_on", false: "switch.turn_off"}[soll]
		kontext, err := schalterFuerAnzeige(ctx, cfg.HA, a.Dose, dienst)
		if err != nil {
			protokoll.Printf("homes: anzeige: the plug of %s: %v", a.ID, err)
			continue
		}
		cfg.Witness.Saw("display", dienst, a.Dose, kontext)
	}
}

// schalterFuerAnzeige switches the one plug an admin named for a display.
func schalterFuerAnzeige(ctx context.Context, h *ha.Client, dose, dienst string) (string, error) {
	return schalter.Do(daheim.Erlaubt(ctx), h, dose, dienst, nil, false)
}
