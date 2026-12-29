package pages

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// azGeraet is a thing of the display's own room that whoever stands there may
// switch (owner 2026-12-29: „einen bereich … um geräte zu steuern die in DEM
// raum sind“).
type azGeraet struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Art  string `json:"art"`  // light, cover, switch
	Wort string `json:"wort"` // „An · 40 %“
	An   bool   `json:"an"`   // on, or open
}

// anzeigeGeraete are the room's lamps, blinds and plugs that answer, in that
// order. Never a door, a garage, a lock: a display has no person behind it.
// Not a charger's plug either: Homes switches that one.
func anzeigeGeraete(cfg StartConfig, states []ha.State, reg ha.Registry, raum string) []azGeraet {
	type ding struct {
		platz int
		g     azGeraet
	}
	var ds []ding
	laden := map[string]bool{}
	for _, a := range cfg.Anzeigen.Alle() {
		laden[a.Dose] = true
	}
	for _, s := range states {
		art, _, _ := strings.Cut(s.EntityID, ".")
		platz := slices.Index([]string{"light", "cover", "switch"}, art)
		klasse, _ := s.Attributes["device_class"].(string)
		switch {
		case raum == "", platz < 0, reg.Rooms[s.EntityID] != raum, !shown(s, reg.Hidden), laden[s.EntityID],
			s.State == "unavailable", s.State == "unknown",
			art == "cover" && !schalter.CoverFree(s),
			art == "switch" && klasse != "outlet":
			continue
		}
		s = cfg.asSeen(s)
		ds = append(ds, ding{platz, azGeraet{s.EntityID, friendly(s), art, geraetewort.Text(texte.Waehle(""), s, ""), !slices.Contains([]string{"off", "closed", "closing"}, s.State)}})
	}
	slices.SortFunc(ds, func(a, b ding) int {
		return cmp.Or(a.platz-b.platz, strings.Compare(strings.ToLower(a.g.Name), strings.ToLower(b.g.Name)))
	})
	out := make([]azGeraet, len(ds))
	for i, d := range ds {
		out[i] = d.g
	}
	return out
}

// anzeigeDa are the things of the display's room now.
func anzeigeDa(ctx context.Context, cfg StartConfig, a anzeige.Anzeige) ([]azGeraet, error) {
	if cfg.HA == nil {
		return nil, anzeige.ErrWeg
	}
	states, err := cfg.HA.States(ctx)
	if err != nil {
		return nil, err
	}
	reg, _ := cfg.HA.CachedRegistry(ctx)
	return anzeigeGeraete(cfg, states, reg, a.Raum), nil
}

// anzeigeSchalten turns one of them over: on or off, up or down.
func anzeigeSchalten(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, id string) error {
	gs, err := anzeigeDa(ctx, cfg, a)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(gs, func(g azGeraet) bool { return g.ID == id })
	if i < 0 {
		return anzeige.ErrWeg
	}
	return anzeigeUm(ctx, cfg, a, gs[i])
}

// anzeigeLicht turns all lamps of the room on, or off: what a reader's key does.
func anzeigeLicht(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, an bool) error {
	gs, err := anzeigeDa(ctx, cfg, a)
	for _, g := range gs {
		if g.Art == "light" && g.An != an {
			err = errors.Join(err, anzeigeUm(ctx, cfg, a, g))
		}
	}
	return err
}

func anzeigeUm(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, g azGeraet) error {
	do := map[bool]string{true: "turn_off", false: "turn_on"}[g.An]
	if g.Art == "cover" {
		do = map[bool]string{true: "close_cover", false: "open_cover"}[g.An]
	}
	call, _ := cfg.asHA(g.ID, g.Art+"."+do, 0)
	kontext, err := schalter.Do(ctx, cfg.HA, g.ID, call, nil, false)
	if err != nil {
		return err
	}
	protokoll.Printf("homes: anzeige %s switched %s on %s", protokoll.Wort(a.ID), call, g.ID)
	cfg.Witness.Saw("display", call, g.ID, kontext)
	return nil
}
