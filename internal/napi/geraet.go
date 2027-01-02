package napi

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/automationen"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/drucker"
	"github.com/mdopp/homes/internal/einstellungen"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/hausgeraet"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// A device's sheet in the app, as its page on Homes (owner 2026-12-15:
// „Die App soll Kachel und Geräteblatt wie im Web zeigen“): its card, the
// automations that use it with their switches, and for a robot vacuum
// what its device has (internal/sauger). Additive: a card of a vacuum
// carries "sauger", and the sheet is a path of its own.
//
//	GET /napi/geraet?entity_id= → {"ok":true,"card":{…},"automationen":[{"entity_id","name","an","zuletzt_ms"?,"weg"?}],
//	     "automationen_fehlt"?:"<sentence>","sauger"?:{…the card's, "pflege":[{"name","prozent","bald","typ"?,"frage"?}],
//	     "flaeche_text"?,"dauer_text"?,"mopp"?:"<words>","letzte"?:{"zeit_ms","wie"?},
//	     "karte"?:"/napi/geraet/karte?entity_id=…&v=<the picture's state>","karte_seite":"/raeume/…#karte","erreichbar",
//	     "kann_raeume","raeume"?:[{"area_id","name"}],"hauskarte":"/hauskarte"},
//	     "einstellungen"?:[{"entity_id","name","art":"saugkraft|select|switch|number","wert","dienst","erreichbar",
//	                        "optionen"?:[{"wert","text"}],"min"?,"max"?,"schritt"?,"einheit"?}]}
//
// A setting is set with /napi/ha/call: "dienst" on "entity_id", data
// {fan_speed|option: <wert>} or {value: <number>}; a switch's "dienst" without data.
//
// The app drives it with /napi/ha/call vacuum.send_command {command: move,
// params: {act}} and cleans one room with vacuum.clean_area
// {cleaning_area_id: [area_id]}; a care part with a "typ" is put in new
// (owner 2026-12-16: „Gewechselt“, after its "frage") with vacuum.send_command
// {command: resetLifeSpan, params: {type: <typ>}}, and its bar follows
// when the robot next reports (internal/schalter allows exactly these).
//	GET /napi/geraet/karte?entity_id=<vacuum>[&v=…] → the map's picture as HA serves it, SVG or PNG only (an Ecovacs map is SVG);
//	"v" only makes a new picture a new path (it changes with every one HA makes), the handler ignores it
//
// A card's "sauger" (also in /napi/portal/favorites, /napi/portal/state
// and the live card_state): {"tippen":"vacuum.start"|"vacuum.return_to_base"
// (absent out of reach),"knoepfe":["vacuum.pause","vacuum.return_to_base"] (the tile's
// buttons by its state, sauger.Knoepfe; absent out of reach),"batterie"?:46,"flaeche"?:12.5,"flaeche_einheit"?:"m²",
// "gemeldet_ms"?:… (when it last said anything: the newest report of the vacuum and its device's sensors),
// "stumm_ab_ms"?:… (from when it counts as saying nothing if no new report comes; absent: never by time,
// docked and full; a card not read again turns by it on the phone's clock), "stumm"?:true (it says
// nothing now: no tippen, knoepfe, batterie or flaeche, its text „keine Antwort seit 10:15“, the date before today; owner 2026-12-17)},
// and its text, wort and achtung are the vacuum's („lädt · 46 %“).

func (h *homeAPI) geraetRoutes(gs gruppen) {
	gs.add("geraete", "GET /napi/geraet", h.geraet)
	gs.add("geraete", "GET /napi/geraet/karte", h.geraetKarte)
}

// saugerKurz is a vacuum's part of its card, words aside (worte puts them in the reader's language).
func saugerKurz(v sauger.Sauger) map[string]any {
	out := map[string]any{}
	if t := v.Tippen(); t != "" {
		out["tippen"] = t
	}
	if k := v.Knoepfe(); len(k) > 0 {
		out["knoepfe"] = k
	}
	if seit, stumm := v.Stumm(); stumm {
		out["stumm"] = true
		if !seit.IsZero() {
			out["gemeldet_ms"] = seit.UnixMilli()
		}
	} else if !v.Gemeldet.IsZero() {
		out["gemeldet_ms"] = v.Gemeldet.UnixMilli()
	}
	if ab, ok := v.StummAb(); ok {
		out["stumm_ab_ms"] = ab.UnixMilli()
	}
	if out["stumm"] == true { // its last battery and area are no news
		return out
	}
	if b, ok := v.Batterie(); ok {
		out["batterie"] = b
	}
	if f, err := strconv.ParseFloat(v.Flaeche.State, 64); err == nil && v.Flaeche.EntityID != "" && !math.IsNaN(f) && !math.IsInf(f, 0) {
		out["flaeche"] = math.Round(f*10) / 10
		if u, _ := v.Flaeche.Attributes["unit_of_measurement"].(string); u != "" {
			out["flaeche_einheit"] = u
		}
	}
	return out
}

// mitSauger puts a vacuum's device into its card ("sauger"), as at now; any other card stays.
func mitSauger(c map[string]any, states []ha.State, reg ha.Registry, now time.Time) {
	if c == nil || c["domain"] != "vacuum" {
		return
	}
	id, _ := c["entity_id"].(string)
	if v, ok := sauger.Of("de", states, reg, id, now); ok {
		c["sauger"], c["name"] = saugerKurz(v), v.Name() // its own name, not its device's in front (owner 2026-12-16)
	}
}

// saugerWorte is a vacuum card's line in sp from its "sauger"; ok false without one.
func saugerWorte(c map[string]any, s ha.State, sp texte.Sprache) (text, wort string, ok bool) {
	k, ok := c["sauger"].(map[string]any)
	if !ok {
		return "", "", false
	}
	if k["stumm"] == true { // the house's clock is the process's (TZ, haushalt.FromEnv)
		seit := time.Time{}
		if ms, ok := k["gemeldet_ms"].(int64); ok {
			seit = time.UnixMilli(ms)
		}
		text := sauger.StummText(sp, seit, time.Now())
		return text, text, true
	}
	akku, hat := k["batterie"].(int)
	flaeche := ""
	if f, ok := k["flaeche"].(float64); ok {
		flaeche = geraetewort.Zahl(sp, strconv.FormatFloat(f, 'f', -1, 64))
		if u, _ := k["flaeche_einheit"].(string); u != "" {
			flaeche += " " + u
		}
	}
	return geraetewort.SaugerText(sp, s.State, float64(akku), hat, flaeche), geraetewort.SaugerWort(sp, s.State, float64(akku), hat), true
}

// GET /napi/geraet?entity_id=
func (h *homeAPI) geraet(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("entity_id")
	domain, _, _ := strings.Cut(id, ".")
	if !ha.EntityRE.MatchString(id) || !cards.Domains[domain] {
		refuse(w, http.StatusBadRequest, "invalid entity_id")
		return
	}
	states, err := h.ha.States(r.Context())
	if err != nil {
		refuse(w, http.StatusBadGateway, "ha_unavailable")
		return
	}
	reg, _ := h.ha.CachedRegistry(r.Context())
	i := indexOf(states, id)
	if i < 0 || reg.Hidden[id] {
		refuse(w, http.StatusNotFound, "unknown_entity")
		return
	}
	s, sp := states[i], texte.Von(r)
	c := card(s)
	mitSauger(c, states, reg, h.uhr())
	withText(worte(c, s, sp, reg.TempUnit), states, reg, sp, h.uhr())
	out := map[string]any{"ok": true, "card": c}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	as, err := automationen.Fuer(ctx, h.ha, states, id, reg.Devices[id])
	if err != nil {
		protokoll.Printf("homes: /napi/geraet %s: its automations: %v", id, err)
		out["automationen_fehlt"] = sp.T(texte.AutoGeraetStumm)
	}
	out["automationen"] = automationRows(as)
	out["angaben"] = angaben(states, reg, s, h.uhr())
	g, istGeraet := hausgeraet.Of(states, reg, id, h.uhr()) // its settings are set where it stands
	v, istSauger := sauger.Of(sp, states, reg, id, h.uhr())
	if es := einstellungRows(sp, einstellungen.Fuer(states, reg, id)); len(es) > 0 && !istGeraet && (!istSauger || v.Erreichbar()) { // none a silent robot would ignore
		out["einstellungen"] = es
	}
	if !istGeraet || g.Status.EntityID != id {
		c["name"] = reg.Name(s) // its own name, not its device's in front (owner 2026-12-16)
	}
	if istSauger {
		blatt := saugerBlatt(sp, v)
		saugerRaeume(ctx, h.ha, blatt, v, reg)
		out["sauger"] = blatt
	}
	answer(w, http.StatusOK, out)
}

// angaben are what its page says beside the state: the room, since when, a printer's inks.
func angaben(states []ha.State, reg ha.Registry, s ha.State, now time.Time) []map[string]string {
	out := []map[string]string{}
	dazu := func(titel, text string) {
		if text != "" {
			out = append(out, map[string]string{"titel": titel, "text": text})
		}
	}
	dazu("Raum", reg.Rooms[s.EntityID])
	if at, err := time.Parse(time.RFC3339Nano, s.LastChanged); err == nil {
		at = at.In(now.Location())
		dazu("Seit", map[bool]string{true: at.Format("15:04"), false: at.Format("02.01. 15:04")}[at.Format(time.DateOnly) == now.Format(time.DateOnly)])
	}
	if p, ok := drucker.Of(states, reg, s.EntityID); ok {
		var farben []string
		for _, i := range p.Inks {
			if v, ok := drucker.Level(i); ok {
				farben = append(farben, drucker.InkName(i, p.Status)+" "+drucker.Percent(v))
			}
		}
		dazu("Farben", strings.Join(farben, " · "))
	}
	if g, ok := hausgeraet.Of(states, reg, s.EntityID, now); ok && g.Status.EntityID == s.EntityID {
		for _, a := range g.Angaben() {
			dazu(a.Titel, a.Text)
		}
	}
	return out
}

// saugerRaeume puts a vacuum's rooms into its sheet (owner 2026-12-15):
// "raeume" [{area_id, name}] for vacuum.clean_area with cleaning_area_id,
// "kann_raeume" whether HA can clean single rooms with it at all; HA not
// saying leaves "raeume" out.
func saugerRaeume(ctx context.Context, c *ha.Client, blatt map[string]any, v sauger.Sauger, reg ha.Registry) {
	blatt["kann_raeume"] = v.KannRaeume()
	blatt["hauskarte"] = "/hauskarte"
	namen := map[string]string{}
	for name, id := range reg.AreaIDs {
		namen[id] = name
	}
	rs, err := v.Raeume(ctx, c, namen)
	if err != nil {
		protokoll.Printf("homes: /napi/geraet %s: its rooms: %v", v.Vacuum.EntityID, err)
		return
	}
	raeume := []map[string]any{}
	for _, r := range rs {
		raeume = append(raeume, map[string]any{"area_id": r.AreaID, "name": r.Name})
	}
	blatt["raeume"] = raeume
}

// einstellungRows are a device's settings for the app (owner 2026-12-16):
// each with the service that sets it ("dienst"; a switch's turns it to
// the other side) and, for a choice, its options with their words.
func einstellungRows(sp texte.Sprache, es []einstellungen.Einstellung) []map[string]any {
	out := []map[string]any{}
	for _, e := range es {
		name := texte.EinstName(sp, e.Name)
		if e.Art == einstellungen.Saugkraft {
			name = sp.T(texte.EinstSaugkraft)
		}
		row := map[string]any{"entity_id": e.Entity, "name": name, "art": e.Art, "wert": e.Wert, "dienst": e.Dienst(), "erreichbar": e.Erreichbar}
		if len(e.Optionen) > 0 {
			os := []map[string]any{}
			for _, o := range e.Optionen {
				os = append(os, map[string]any{"wert": o, "text": texte.Option(sp, o)})
			}
			row["optionen"] = os
		}
		if e.Art == einstellungen.Zahl {
			row["min"], row["max"], row["schritt"] = e.Min, e.Max, e.Schritt
			if e.Einheit != "" {
				row["einheit"] = e.Einheit
			}
		}
		out = append(out, row)
	}
	return out
}

func indexOf(states []ha.State, id string) int {
	for i, s := range states {
		if s.EntityID == id {
			return i
		}
	}
	return -1
}

// automationRows are automations as the sheet lists them.
func automationRows(as []automationen.Automation) []map[string]any {
	out := []map[string]any{}
	for _, a := range as {
		row := map[string]any{"entity_id": a.Entity, "name": a.Name, "an": a.An}
		if !a.Zuletzt.IsZero() {
			row["zuletzt_ms"] = a.Zuletzt.UnixMilli()
		}
		if a.Weg {
			row["weg"] = true
		}
		out = append(out, row)
	}
	return out
}

// saugerBlatt is everything a vacuum's sheet shows, words in sp.
func saugerBlatt(sp texte.Sprache, v sauger.Sauger) map[string]any {
	out := saugerKurz(v)
	out["erreichbar"] = v.Erreichbar()
	pflege := []map[string]any{}
	for _, t := range v.Pflege {
		row := map[string]any{"name": t.Name, "prozent": t.Prozent, "bald": t.Bald()}
		if t.Typ != "" {
			row["typ"], row["frage"] = t.Typ, v.Frage(sp, t)
		}
		pflege = append(pflege, row)
	}
	out["pflege"] = pflege
	if v.Erreichbar() { // this run and the mop: none from a robot that says nothing
		saugerJetzt(sp, v, out)
	}
	if at, wie, ok := v.Letzte(sp); ok {
		l := map[string]any{"zeit_ms": at.UnixMilli()}
		if wie != "" {
			l["wie"] = wie
		}
		out["letzte"] = l
	}
	out["karte_seite"] = cards.ThingPage(v.Vacuum.EntityID) + "#karte"
	if v.Karte != "" {
		out["karte"] = "/napi/geraet/karte?entity_id=" + v.Vacuum.EntityID + "&v=" + url.QueryEscape(v.Stand) // a new picture, a new path
	}
	return out
}

// saugerJetzt puts this run's area and time and the mop into its sheet.
func saugerJetzt(sp texte.Sprache, v sauger.Sauger, out map[string]any) {
	if f := v.FlaecheText(sp); f != "" {
		out["flaeche_text"] = f
	}
	if d := v.DauerText(sp); d != "" {
		out["dauer_text"] = d
	}
	if v.Mopp.State == "on" || v.Mopp.State == "off" {
		out["mopp"] = sp.T(map[bool]texte.ID{true: texte.SaugerMoppDran, false: texte.SaugerMoppAb}[v.Mopp.State == "on"])
	}
}

// GET /napi/geraet/karte?entity_id=<vacuum>: its device's map, that image
// entity alone, nothing else of HA's pictures.
func (h *homeAPI) geraetKarte(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("entity_id")
	if !ha.EntityRE.MatchString(id) || !strings.HasPrefix(id, "vacuum.") {
		refuse(w, http.StatusBadRequest, "invalid entity_id")
		return
	}
	states, err := h.ha.States(r.Context())
	if err != nil {
		refuse(w, http.StatusBadGateway, "ha_unavailable")
		return
	}
	reg, _ := h.ha.CachedRegistry(r.Context())
	v, ok := sauger.Of("de", states, reg, id, time.Now())
	if !ok || v.Karte == "" {
		refuse(w, http.StatusNotFound, "no_map")
		return
	}
	bild, typ, err := h.ha.Bild(r.Context(), v.Karte)
	switch {
	case errors.Is(err, ha.ErrNotFound):
		refuse(w, http.StatusNotFound, "no_map")
	case err != nil:
		protokoll.Printf("homes: /napi/geraet/karte %s: %v", id, err)
		refuse(w, http.StatusBadGateway, "ha_unavailable")
	case !sauger.KarteSenden(w, bild, typ):
		protokoll.Printf("homes: /napi/geraet/karte %s: not a map: %s", id, typ)
		refuse(w, http.StatusBadGateway, "not_a_map")
	}
}
