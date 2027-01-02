package pages

import (
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

type haSchalter struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Art   string `json:"art"` // light, switch, cover
	An    bool   `json:"an"`
	Stand string `json:"stand"`
	Hell  *int   `json:"hell,omitempty"` // per cent, for a lamp that can
}

type haRaum struct {
	Name  string       `json:"name"`
	Dinge []haSchalter `json:"dinge"`
}

// HARaeume is the lamps, blinds and sockets by room, and with a POST one of
// them switched: at home only, and never a door, a garage or a lock.
func HARaeume(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(daheim.NachAdresse(r)) // a sign-in in Home Assistant has no second factor
		if r.Method == http.MethodPost {
			var f struct {
				ID, Tun string
				Data    map[string]any
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&f) != nil {
				azFehler(w, http.StatusBadRequest, saysAnzeigeNein)
				return
			}
			if code, satz := haSchalten(r, cfg, f.ID, f.Tun, f.Data); code != 0 {
				azFehler(w, code, satz)
				return
			}
			time.Sleep(300 * time.Millisecond) // Home Assistant's own word on it, where it is quick
		}
		states, err := cfg.HA.States(r.Context())
		reg, ok := cfg.HA.CachedRegistry(r.Context())
		if err != nil || !ok {
			protokoll.Printf("homes: ha-app: the rooms: %v", err)
			azFehler(w, http.StatusServiceUnavailable, saysAnzeigeHaus)
			return
		}
		fdSagen(w, http.StatusOK, map[string]any{"raeume": haRaeumeVon(r, states, reg), "daheim": daheim.Zuhause(r)})
	}
}

func haRaeumeVon(r *http.Request, states []ha.State, reg ha.Registry) []haRaum {
	alles := gast.Einladung{Raeume: slices.Collect(maps.Values(reg.Rooms))}
	for _, s := range states {
		if reg.Rooms[s.EntityID] == "" {
			alles.Geraete = append(alles.Geraete, s.EntityID)
		}
	}
	out := []haRaum{}
	for _, d := range gastDinge(states, reg, alles) {
		z := haRaum{Name: cmp.Or(d.raum, "Ohne Raum")}
		for _, s := range d.dinge {
			art, _, _ := strings.Cut(s.EntityID, ".")
			if art == "media_player" || daheim.Sieht(r.Context(), s.EntityID) != nil { // speakers are under „Hören“
				continue
			}
			g := haSchalter{ID: s.EntityID, Name: friendly(s), Art: art, An: s.State == "on", Stand: geraetewort.Text(texte.Von(r), s, "")}
			if m, _ := s.Attributes["supported_color_modes"].([]any); art == "light" && len(m) > 0 && m[0] != "onoff" {
				h, _ := number(s.Attributes["brightness"])
				p := int(math.Round(h / 2.55))
				g.Hell = &p
			}
			z.Dinge = append(z.Dinge, g)
		}
		if len(z.Dinge) > 0 {
			out = append(out, z)
		}
	}
	return out
}

// haSchalten does do with data to id, as the guest's page knows it; 0: done.
func haSchalten(r *http.Request, cfg StartConfig, id, do string, data map[string]any) (int, string) {
	domain, _, _ := strings.Cut(do, ".")
	if !gast.Darf[do] || !gast.Daten(do, data) || domain == "media_player" || !strings.HasPrefix(id, domain+".") {
		return http.StatusBadRequest, saysAnzeigeNein
	}
	call, _ := cfg.asHA(id, do, 0)
	said, err := schalter.Do(r.Context(), cfg.HA, id, call, data, false)
	var no *schalter.Refusal
	switch {
	case err == nil:
		cfg.Witness.Saw(r.Header.Get("Remote-User"), do, id, said)
		return 0, ""
	case errors.Is(err, daheim.ErrDraussen):
		return http.StatusConflict, "Schalten geht nur zu Hause im WLAN."
	case errors.Is(err, daheim.ErrGrenze):
		return http.StatusForbidden, "Das gehört nicht zu deinen Räumen."
	case errors.As(err, &no):
		return no.Code, "Das geht nur in Home Assistant selbst."
	}
	protokoll.Printf("homes: ha-app: %s on %s: %v", protokoll.Wort(do), id, err)
	return http.StatusBadGateway, saysAnzeigeHaus
}
