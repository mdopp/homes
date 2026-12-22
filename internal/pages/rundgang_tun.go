package pages

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// The Rundgang's one map (owner 2026-12-22: „Ich möchte an einem Ort alles
// machen können. Die Karte im Zentrum.“): a tap on a device switches it or
// opens its sheet, and the sheet dims a lamp, colours it, moves a blind,
// sends the robot, shows a sensor's value. Homes says in rundgang.json
// what each device's sheet offers (rundgangBlatt) and does what the sheet
// asks (tun), each exactly as Homes' own pages offer and do it: the same
// call (pageCall), pageDoes, package schalter's rule unconfirmed (a garage
// never opens from the Rundgang), never on what HA hides, the person in the
// journal. Nothing a family page may not do.

// rundgangBlatt is what a device's sheet in the Rundgang shows and offers.
type rundgangBlatt struct {
	Tippen string `json:"tippen"` // "schalten": a tap switches it at once; "blatt": a tap opens its sheet only (rundgangTippen)
	// Dimmbar: the lamp's sheet has Homes' brightness slider (dimmer); Hell its level 0–100, 0 while it is off
	Dimmbar bool `json:"dimmbar,omitempty"`
	Hell    *int `json:"hell,omitempty"`
	// Farben: the lamp's sheet has Homes' colour chips (lampenFarben), Farbwahl those chips
	Farben   bool            `json:"farben,omitempty"`
	Farbwahl []rundgangFarbe `json:"farbwahl,omitempty"`
	// Positionierbar: the cover's sheet has Homes' position slider (coverSlider); Position where it is, 0 shut to 100 open
	Positionierbar bool   `json:"positionierbar,omitempty"`
	Position       *int   `json:"position,omitempty"`
	Wert           string `json:"wert,omitempty"` // a sensor's or a window's value, as the family pages word it: „21,5 °C“, „offen“
	Akku           *int   `json:"akku,omitempty"` // a robot's battery, 0–100
}

// rundgangFarbe is one colour chip: the tun farbe's wert, its name in the asker's language.
type rundgangFarbe struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// rundgangTuns are the sheet's controls: each tun the page call Homes'
// own page makes for it, and the form field its wert fills ("" none:
// wert stays out). hell 0 is off (pageCall), as Homes' slider.
var rundgangTuns = map[string]struct{ do, feld string }{
	"hell": {"light.turn_on", "wert"}, "farbe": {"light.turn_on", "farbe"},
	"auf": {"cover.open_cover", ""}, "zu": {"cover.close_cover", ""}, "stopp": {"cover.stop_cover", ""}, "position": {"cover.set_cover_position", "wert"},
	"saugen": {"vacuum.start", ""}, "station": {"vacuum.return_to_base", ""}, "pause": {"vacuum.pause", ""}, "hier_saugen": {"vacuum.clean_area", "raum"},
}

// riskantWorte mark a switch whose accidental tap could heat something
// (an oven's, a stove's, a heater's plug): its sheet opens first. HA's
// classes of a switch (outlet, switch) do not say what hangs on it, so
// its name does.
var riskantWorte = []string{"ofen", "herd", "heiz", "grill", "bügel", "buegel", "kocher", "toast", "fritt", "sauna", "boiler",
	"heater", "oven", "stove", "kettle"}

// rundgangTippen is what a tap on the map does: a lamp, a switch and a
// player switch at once, as on Räume and Start; anything else only opens
// its sheet — a blind, a lock, a garage, a door or a gate, a heating, a
// robot, a sensor, a window — and so does a switch riskantWorte name.
func rundgangTippen(s ha.State) string {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	name, _ := s.Attributes["friendly_name"].(string)
	name = strings.ToLower(name + " " + s.EntityID)
	switch {
	case domain == "light" || domain == "media_player":
		return "schalten"
	case domain == "switch" && !slices.ContainsFunc(riskantWorte, func(w string) bool { return strings.Contains(name, w) }):
		return "schalten"
	}
	return "blatt"
}

// raumMesswerte and raumMelder are the sensors the map shows in a room
// (art sensor), by HA's device_class: what a room measures, what it
// notices; a window or a door is a binary sensor of fensterKlassen (art
// fenster). A robot's battery, a signal's strength and the like stay out.
var (
	raumMesswerte = map[string]bool{"temperature": true, "humidity": true, "carbon_dioxide": true, "illuminance": true, "pm25": true, "pm10": true,
		"volatile_organic_compounds": true, "volatile_organic_compounds_parts": true, "aqi": true}
	raumMelder = map[string]bool{"motion": true, "occupancy": true, "presence": true, "smoke": true, "moisture": true, "gas": true, "carbon_monoxide": true}
)

// rundgangMessbar says s is a sensor the map shows beside what platzbar
// places: a room's measure or notice HA does not hide.
func rundgangMessbar(s ha.State, reg ha.Registry) bool {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	dc, _ := s.Attributes["device_class"].(string)
	return !reg.Hidden[s.EntityID] && (domain == "sensor" && raumMesswerte[dc] || domain == "binary_sensor" && raumMelder[dc])
}

// rundgangBlattVon is s's sheet as Homes' own pages offer it (s as the family sees it, asSeen).
func rundgangBlattVon(sp texte.Sprache, s ha.State, zustand string) rundgangBlatt {
	b := rundgangBlatt{Tippen: rundgangTippen(s)}
	domain, _, _ := strings.Cut(s.EntityID, ".")
	switch domain {
	case "light":
		if dimmer(s, "") != nil {
			h := brightness(s)
			b.Dimmbar, b.Hell = true, &h
			for _, f := range lampenWahl(s) {
				b.Farbwahl = append(b.Farbwahl, rundgangFarbe{ID: f.wert, Name: sp.T(f.wort)})
			}
			b.Farben = len(b.Farbwahl) > 0
		}
	case "cover":
		if v, ok := number(s.Attributes["current_position"]); ok {
			p := max(0, min(100, int(math.Round(v))))
			b.Position = &p
		}
		b.Positionierbar = coverSlider(s, "") != nil
	case "sensor", "binary_sensor":
		b.Wert = zustand
	case "vacuum":
		if v, ok := number(s.Attributes["battery_level"]); ok {
			a := max(0, min(100, int(math.Round(v))))
			b.Akku = &a
		}
	}
	return b
}

// sauger reads, for the floors, each robot's battery and the rooms each
// one HA reaches cleans alone (its „Nur hier saugen“).
func (q *rundgangQuellen) sauger(r *http.Request, cfg StartConfig) {
	vs := sauger.Find(q.sp, q.states, q.reg, cfg.jetzt())
	q.akku, q.hier = rundgangAkku(vs), cfg.rundgangHier(r, vs, q.reg)
}

// rundgangAkku is each robot's battery, its sensor's first.
func rundgangAkku(vs []sauger.Sauger) map[string]int {
	out := map[string]int{}
	for _, v := range vs {
		if a, ok := v.Batterie(); ok {
			out[v.Vacuum.EntityID] = max(0, min(100, a))
		}
	}
	return out
}

// rundgangHier is an area → the robots that clean it alone, as the
// robot's page offers „Nur einen Raum saugen“: a robot HA reaches,
// the area in HA's mapping of its rooms (sauger.Sauger.Raeume). A robot
// whose mapping HA does not give is left out (said in the log).
func (cfg StartConfig) rundgangHier(r *http.Request, vs []sauger.Sauger, reg ha.Registry) map[string][]string {
	rs := make([][]sauger.Raum, len(vs))
	var reads []func(context.Context)
	for i, v := range vs {
		if v.Erreichbar() {
			reads = append(reads, func(ctx context.Context) {
				var err error
				if rs[i], err = v.Raeume(ctx, cfg.HA, areaNamen(reg)); err != nil {
					protokoll.Printf("homes: rundgang: %s's rooms: %v", v.Vacuum.EntityID, err)
				}
			})
		}
	}
	fetch(r, reads...)
	out := map[string][]string{}
	for i, v := range vs {
		for _, rr := range rs[i] {
			out[rr.AreaID] = append(out[rr.AreaID], v.Vacuum.EntityID)
		}
	}
	return out
}

// rundgangAuftrag is one POST to /schalten: a tap (no tun) or one of the sheet's controls with its wert.
type rundgangAuftrag struct {
	Geraet, Person, Tun string
	Wert                json.RawMessage
}

// rundgangSchalten is one tap or one control in the Rundgang, for the
// person its login named: the same rule as a family page (pageDoes, then
// package schalter, unconfirmed), never on what HA hides; who switched
// goes to the journal.
func rundgangSchalten(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	sp := texte.Von(r)
	var q rundgangAuftrag
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&q); err != nil || !ha.EntityRE.MatchString(q.Geraet) {
		rundgangAntwort(w, http.StatusBadRequest, map[string]any{"satz": saysRundgangNicht})
		return
	}
	if !rundgangPerson.MatchString(q.Person) {
		rundgangAntwort(w, http.StatusForbidden, map[string]any{"satz": saysRundgangWer})
		return
	}
	do, form, satz := rundgangFormular(q)
	if satz != "" {
		rundgangAntwort(w, http.StatusBadRequest, map[string]any{"satz": sp.T(satz)})
		return
	}
	var s ha.State
	var reg ha.Registry
	var err error
	fetch(r, func(ctx context.Context) { s, err = cfg.HA.State(ctx, q.Geraet) }, func(ctx context.Context) { reg, _ = cfg.HA.CachedRegistry(ctx) })
	s = cfg.asSeen(s)
	tor, call, said := false, do, ""
	var data map[string]any
	if err == nil {
		tor, call, data, err = cfg.rundgangAufruf(r, s, reg, do, form)
	}
	if err == nil {
		said, err = schalter.Do(daheim.Erlaubt(r.Context()), cfg.HA, q.Geraet, call, data, false)
	}
	if rundgangFehler(w, q, call, tor, err) {
		return
	}
	cfg.Witness.Saw(q.Person, call, q.Geraet, said)
	cfg.rundgangDanach(w, r, s, reg)
}

// rundgangFormular is a control's page call and the form its wert fills,
// as Homes' own page posts it; a tap is none. A tun the Rundgang does not
// have, or a wert of the wrong shape, out of 0–100, or beside a tun that
// takes none: the sentence why.
func rundgangFormular(q rundgangAuftrag) (string, url.Values, texte.ID) {
	keiner := len(q.Wert) == 0 || string(q.Wert) == "null"
	t, ok := rundgangTuns[q.Tun]
	switch {
	case q.Tun == "" && keiner:
		return "", nil, ""
	case q.Tun != "" && !ok:
		return "", nil, "rundgang.tun"
	case t.feld == "" && keiner:
		return t.do, url.Values{}, ""
	}
	var n float64
	var text string
	switch {
	case t.feld == "wert" && json.Unmarshal(q.Wert, &n) == nil && n >= 0 && n <= 100 && n == math.Trunc(n):
		return t.do, url.Values{"wert": {strconv.Itoa(int(n))}}, ""
	case t.feld != "" && t.feld != "wert" && json.Unmarshal(q.Wert, &text) == nil && text != "":
		return t.do, url.Values{t.feld: {text}}, ""
	}
	return "", nil, "rundgang.wert"
}

// rundgangAufruf is the call for do on s with form, as its family page
// makes it, or a refusal: on what HA hides; a tap on what a tap does not
// switch (rundgangRuf); a control of another kind of device, or one
// Homes' page does not offer for s (rundgangBietet). tor: a garage, a
// door or a gate asked to open, which only Homes' own question does.
func (cfg StartConfig) rundgangAufruf(r *http.Request, s ha.State, reg ha.Registry, do string, form url.Values) (bool, string, map[string]any, error) {
	nein := &schalter.Refusal{Code: http.StatusForbidden, Reason: "not the Rundgang's"}
	id := s.EntityID
	domain, _, _ := strings.Cut(id, ".")
	if do == "" {
		tor, call := rundgangRuf(s)
		if reg.Hidden[id] || call == "" || !pageDoes[call] {
			return tor, call, nil, nein
		}
		call, _ = cfg.asHA(id, call, 0) // a cover wired the wrong way round (haus#64)
		return tor, call, nil, nil
	}
	tor := domain == "cover" && !schalter.CoverFree(s) && (do == "cover.open_cover" || do == "cover.set_cover_position")
	if reg.Hidden[id] || !strings.HasPrefix(do, domain+".") || !pageDoes[do] || !cfg.rundgangBietet(r, s, do, form) {
		return tor, do, nil, nein
	}
	call, data, err := cfg.pageCall(id, do, form)
	return tor, call, data, err
}

// rundgangBietet says Homes' own page offers do with form for s: a
// brightness where it has the slider, a colour among its chips, a
// position where it has that slider, a room the robot's „Nur hier
// saugen“ offers. The rest of a kind's controls are its page's for every
// such device; package schalter still decides each call.
func (cfg StartConfig) rundgangBietet(r *http.Request, s ha.State, do string, form url.Values) bool {
	switch {
	case do == "light.turn_on" && form.Get("farbe") != "":
		return dimmer(s, "") != nil && slices.ContainsFunc(lampenWahl(s), func(f lampenfarbe) bool { return f.wert == form.Get("farbe") })
	case do == "light.turn_on":
		return dimmer(s, "") != nil
	case do == "cover.set_cover_position":
		return coverSlider(s, "") != nil
	case do == "vacuum.clean_area":
		var states []ha.State
		var reg ha.Registry
		var err error
		fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, _ = cfg.HA.CachedRegistry(ctx) })
		v, ok := sauger.Of(texte.Von(r), states, reg, s.EntityID, cfg.jetzt())
		return err == nil && ok && slices.Contains(cfg.rundgangHier(r, []sauger.Sauger{v}, reg)[form.Get("raum")], s.EntityID)
	}
	return true
}

// rundgangFehler answers a call that did not happen and says so: refused
// (403, the Rundgang's sentence), a player that did not take it, HA not
// answering (502, Homes' sentence). false: it happened.
func rundgangFehler(w http.ResponseWriter, q rundgangAuftrag, call string, tor bool, err error) bool {
	var no *schalter.Refusal
	var refused *ha.Error
	switch {
	case err == nil:
		return false
	case errors.As(err, &no):
		protokoll.Printf("homes: rundgang: %s may not %q on %q: %s", q.Person, call, q.Geraet, protokoll.Wort(no.Reason))
		rundgangAntwort(w, http.StatusForbidden, map[string]any{"satz": map[bool]string{true: saysRundgangTor, false: saysRundgangNicht}[tor]})
	case errors.As(err, &refused) && refused.Status == http.StatusInternalServerError && strings.HasPrefix(q.Geraet, "media_player."):
		rundgangAntwort(w, http.StatusBadGateway, map[string]any{"satz": saysPlayerNo})
	default:
		protokoll.Printf("homes: rundgang: %s: %s on %s: %v", q.Person, protokoll.Wort(call), q.Geraet, err)
		rundgangAntwort(w, http.StatusBadGateway, map[string]any{"satz": saysSwitchFailed})
	}
	return true
}

// rundgangDanach answers a call that happened: the device as it is now
// (as before, while HA does not say), a robot with its battery.
func (cfg StartConfig) rundgangDanach(w http.ResponseWriter, r *http.Request, s ha.State, reg ha.Registry) {
	var states []ha.State
	fetch(r, func(ctx context.Context) { states, _ = cfg.HA.States(ctx) })
	for _, neu := range states {
		if neu.EntityID == s.EntityID {
			s = cfg.asSeen(neu)
		}
	}
	sp := texte.Von(r)
	d, _ := rundgangDing(sp, s, reg, reg.AreaIDs[reg.Rooms[s.EntityID]])
	if a, ok := rundgangAkku(sauger.Find(sp, states, reg, cfg.jetzt()))[s.EntityID]; ok {
		d.Akku = &a
	}
	rundgangAntwort(w, http.StatusOK, map[string]any{"satz": d.Name + ": " + d.Zustand, "geraet": d})
}
