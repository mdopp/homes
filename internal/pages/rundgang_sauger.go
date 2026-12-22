package pages

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The robots for the Rundgang (owner 2026-12-21, Homes ADR 0008: Homes
// holds no house model): Homes relays what Home Assistant says of each
// robot and stores nothing; the Rundgang keeps his maps from it, decides
// their floors and lays Robert's Wi-Fi on them: `wlan` his newest
// measurement, `wlan_karten` every map's (bumper-wlan keeps one per map,
// laib-apps#63), each by the map's id and name as HA names the map.

// relaisSauger is one robot in RundgangPfad + "/sauger.json".
type relaisSauger struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Etage      string         `json:"etage"`       // the HA floor of his area; "" for none
	Karte      string         `json:"karte"`       // the map loaded, as HA names it; "" for none
	Karten     []string       `json:"karten"`      // every map he reports
	Bild       *relaisBild    `json:"bild"`        // HA's picture of the loaded map now; nil for none
	WLAN       *rundgangWLAN  `json:"wlan"`        // his newest Wi-Fi measurement; nil for none
	WLANKarten []rundgangWLAN `json:"wlan_karten"` // every map's measurement, newest first; [] for none
}

// relaisBild is HA's picture of a robot's loaded map: its type, when HA drew it.
type relaisBild struct {
	Typ   string    `json:"typ"`
	Stand time.Time `json:"stand"`
}

// saugerRelais is every robot HA shows, as it is now; HA not answering is a 502.
func saugerRelais(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	var states []ha.State
	var reg ha.Registry
	var ok bool
	var err error
	fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) })
	if err != nil || !ok {
		protokoll.Printf("homes: rundgang: robots: states %v, registry %v", err, ok)
		rundgangAntwort(w, http.StatusBadGateway, map[string]any{"satz": saysSwitchFailed})
		return
	}
	wlan := rundgangWLANLesen(r.Context(), cfg.WLAN)
	vs := sauger.Find(texte.Von(r), states, reg, cfg.jetzt())
	out := make([]relaisSauger, len(vs))
	var reads []func(context.Context)
	for i, v := range vs {
		id := v.Vacuum.EntityID
		out[i] = relaisSauger{ID: id, Name: v.Name(), Etage: reg.AreaFloors[reg.AreaIDs[reg.Rooms[id]]], Karte: v.AktiveKarte.State, Karten: []string{}}
		for _, k := range saugerKarten(v) {
			if k != "" {
				out[i].Karten = append(out[i].Karten, k)
			}
		}
		out[i].WLANKarten = []rundgangWLAN{}
		if reg.Platforms[id] == "ecovacs" { // Bumper serves Ecovacs robots only
			for _, w := range wlan {
				out[i].WLANKarten = append(out[i].WLANKarten, rundgangWLAN{Karte: w.Karte, Name: w.Name, Gemessen: w.Gemessen.UTC(), Stufen: w.Stufen})
			}
			if len(wlan) > 0 {
				out[i].WLAN = &out[i].WLANKarten[0]
			}
		}
		stand, serr := time.Parse(time.RFC3339Nano, v.Stand)
		if v.Karte == "" || serr != nil {
			continue
		}
		reads = append(reads, func(ctx context.Context) { // the type is the picture's: fetched to know it
			if _, typ, err := cfg.HA.Bild(ctx, v.Karte); err == nil && (typ == "image/svg+xml" || typ == "image/png") {
				out[i].Bild = &relaisBild{Typ: typ, Stand: stand.UTC()}
			} else if err != nil {
				protokoll.Printf("homes: rundgang: %s's map picture: %v", id, err)
			}
		})
	}
	fetch(r, reads...)
	rundgangAntwort(w, http.StatusOK, map[string]any{"sauger": out})
}

// saugerBildRelais is HA's picture of robot <vacuum>'s loaded map, the robot and his path taken out, as a kept map
// shows them no more (sauger.OhneRoboter), X-Karte the map it shows; only when the robot read again after the fetch
// still names that map and the picture is newer than its change (sauger.KarteStand), else, and for a robot or a
// picture HA does not have, 404.
func saugerBildRelais(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, RundgangPfad+"/sauger/"), "/bild")
	sp, ctx := texte.Von(r), r.Context()
	lesen := func() (sauger.Sauger, bool) {
		var states []ha.State
		var reg ha.Registry
		var ok bool
		var err error
		fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) })
		v, found := sauger.Of(sp, states, reg, id, cfg.jetzt())
		return v, err == nil && ok && found && v.Karte != ""
	}
	v, ok := lesen()
	var bild []byte
	var typ string
	err := context.Canceled
	if ok {
		fetch(r, func(ctx context.Context) { bild, typ, err = cfg.HA.Bild(ctx, v.Karte) })
	}
	nach, _ := lesen()
	_, passt := v.KarteStand(nach)
	if err != nil || !passt || typ != "image/svg+xml" && typ != "image/png" || ctx.Err() != nil {
		protokoll.Printf("homes: rundgang: %s's map picture: found %v, %v, sure %v, %q", id, ok, err, passt, typ)
		rundgangAntwort(w, http.StatusNotFound, map[string]any{"satz": "Von diesem Saugroboter hat Home Assistant gerade kein sicheres Bild seiner Karte."})
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("X-Karte", url.PathEscape(v.AktiveKarte.State))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(sauger.OhneRoboter(bild, typ))
}

// saugerKarten are v's maps as its „Aktive Karte“ names them (HA's
// options); the one it has loaded when HA lists none, "" without a select.
func saugerKarten(v sauger.Sauger) []string {
	var out []string
	opts, _ := v.AktiveKarte.Attributes["options"].([]any)
	for _, o := range opts {
		if s, ok := o.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		out = []string{v.AktiveKarte.State}
	}
	return out
}
