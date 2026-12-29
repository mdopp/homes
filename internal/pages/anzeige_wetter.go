package pages

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

// The rough weather on a display (owner 2026-12-29: „das grobe wetter … wenn
// ich eine lokale wetterstation habe die, sonst aus dem internet“): whatever
// weather Home Assistant has, and a thermometer of the household's own outside
// before any service's.
type (
	azWetter struct {
		Grad   *int   `json:"grad,omitempty"`
		Art    string `json:"art,omitempty"`  // Home Assistant's condition, for the sign
		Wort   string `json:"wort,omitempty"` // the same for a person
		Hier   bool   `json:"hier,omitempty"` // grad is measured at the house
		Heute  string `json:"heute,omitempty"`
		Morgen string `json:"morgen,omitempty"` // „2 bis 7°, Regen“
	}
	haTag struct {
		Wann time.Time `json:"datetime"`
		Art  string    `json:"condition"`
		Bis  *float64  `json:"temperature"`
		Von  *float64  `json:"templow"`
	}
)

var wetterWorte = map[string]string{
	"sunny": "sonnig", "clear-night": "klar", "partlycloudy": "leicht bewölkt", "cloudy": "bewölkt", "fog": "neblig",
	"rainy": "Regen", "pouring": "starker Regen", "snowy": "Schnee", "snowy-rainy": "Schneeregen", "hail": "Hagel",
	"lightning": "Gewitter", "lightning-rainy": "Gewitter", "windy": "windig", "windy-variant": "windig",
}

// draussen are the words by which a room or a thermometer is outside.
var draussen = []string{"außen", "aussen", "draußen", "draussen", "garten", "terrasse", "balkon", "wetterstation", "outdoor"}

// anzeigeWetter is nil where Home Assistant knows no weather and no thermometer is outside.
func anzeigeWetter(ctx context.Context, c *ha.Client, states []ha.State, reg ha.Registry, now time.Time) (*azWetter, error) {
	var w azWetter
	i := slices.IndexFunc(states, func(s ha.State) bool {
		return strings.HasPrefix(s.EntityID, "weather.") && s.State != "unavailable" && s.State != "unknown"
	})
	var err error
	if i >= 0 {
		s := states[i]
		w.Art, w.Wort = s.State, wetterWorte[s.State]
		if g, ok := s.Attributes["temperature"].(float64); ok {
			w.Grad = grad(g)
		}
		w.Heute, w.Morgen, err = vorhersage(ctx, c, s.EntityID, now)
	}
	if g := thermometer(states, reg, func(wo string) bool {
		return slices.ContainsFunc(draussen, func(w string) bool { return strings.Contains(wo, w) })
	}); g != nil {
		w.Grad, w.Hier = g, true
	}
	if w == (azWetter{}) {
		return nil, err
	}
	return &w, err
}

func grad(g float64) *int { n := int(math.Round(g)); return &n }

// drinnen is the room's own thermometer; what is colder or warmer than a room is the fridge or a device.
func drinnen(states []ha.State, reg ha.Registry, raum string) *int {
	if raum == "" {
		return nil
	}
	raeume := slices.DeleteFunc(slices.Clone(states), func(s ha.State) bool {
		v, err := strconv.ParseFloat(s.State, 64)
		return err != nil || v < 10 || v > 40 || reg.Rooms[s.EntityID] != raum
	})
	return thermometer(raeume, reg, func(string) bool { return true })
}

// thermometer is the coldest where passt says yes to its room and name: the others stand in the sun or on something warm.
func thermometer(states []ha.State, reg ha.Registry, passt func(wo string) bool) *int {
	var kalt *float64
	for _, s := range states {
		wo := strings.ToLower(reg.Rooms[s.EntityID] + " " + friendly(s))
		v, err := strconv.ParseFloat(s.State, 64)
		if err != nil || !strings.HasPrefix(s.EntityID, "sensor.") || s.Attributes["device_class"] != "temperature" || reg.Hidden[s.EntityID] || !passt(wo) {
			continue
		}
		if kalt == nil || v < *kalt {
			kalt = &v
		}
	}
	if kalt == nil {
		return nil
	}
	return grad(*kalt)
}

func vorhersage(ctx context.Context, c *ha.Client, id string, now time.Time) (heute, morgen string, err error) {
	var a map[string]struct {
		Forecast []haTag `json:"forecast"`
	}
	if err := c.Frage(ctx, "weather", "get_forecasts", map[string]any{"entity_id": id, "type": "daily"}, &a); err != nil {
		return "", "", err
	}
	for _, t := range a[id].Forecast {
		switch t.Wann.In(now.Location()).Format(time.DateOnly) {
		case now.Format(time.DateOnly):
			heute = cmp.Or(heute, t.satz())
		case now.AddDate(0, 0, 1).Format(time.DateOnly):
			morgen = cmp.Or(morgen, t.satz())
		}
	}
	return heute, morgen, nil
}

func (t haTag) satz() string {
	var teile []string
	switch {
	case t.Bis != nil && t.Von != nil && *grad(*t.Von) != *grad(*t.Bis):
		teile = append(teile, fmt.Sprintf("%s bis %s", minus(*grad(*t.Von)), gradWort(*grad(*t.Bis))))
	case t.Bis != nil:
		teile = append(teile, gradWort(*grad(*t.Bis)))
	}
	if w := wetterWorte[t.Art]; w != "" {
		teile = append(teile, w)
	}
	return strings.Join(teile, ", ")
}

func minus(n int) string { return strings.Replace(strconv.Itoa(n), "-", "−", 1) }

func gradWort(n int) string { return minus(n) + "°" }
