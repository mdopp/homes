package pages

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/schalter"
)

// pageDoes is what a family page may ask Home Assistant to do (haus#35):
// a lamp or a switch on and off, a player's pause, and on Medien
// (haus#12) its going on and its volume a step down or up — narrower than
// package schalter's rule, which every call still passes, never wider.
var pageDoes = map[string]bool{"light.turn_on": true, "light.turn_off": true, "switch.turn_on": true, "switch.turn_off": true,
	"media_player.media_pause": true, "media_player.media_play": true, "media_player.volume_down": true, "media_player.volume_up": true,
	// Geräte's covers (haus#64): Hoch, Stopp, Runter and the position
	"cover.open_cover": true, "cover.stop_cover": true, "cover.close_cover": true, "cover.set_cover_position": true,
	// a robot vacuum's tile and page (owner 2026-12-15)
	"vacuum.start": true, "vacuum.pause": true, "vacuum.return_to_base": true, "vacuum.locate": true,
	// its joystick (send_command move, fahrt) and one room (clean_area, raum) (owner 2026-12-15)
	"vacuum.send_command": true, "vacuum.clean_area": true,
	// an automation's switch, on a device's page and on Automationen (owner 2026-12-15)
	"automation.turn_on": true, "automation.turn_off": true,
	// a device's settings (owner 2026-12-16): its suction power, a select's option, a number's value, each with wahl
	"vacuum.set_fan_speed": true, "select.select_option": true, "number.set_value": true}

// takesWahl is what a setting's wahl becomes in its call (pages einstellungen.go).
var takesWahl = map[string]string{"vacuum.set_fan_speed": "fan_speed", "select.select_option": "option", "number.set_value": "value"}

// takesWert is what a slider sets (haus#64), wert 0–100: a lamp's
// brightness (light.turn_on's brightness_pct; 0 is off), a cover's
// position. set_cover_position wants one; turn_on goes without.
var takesWert = map[string]string{"light.turn_on": "brightness_pct", "cover.set_cover_position": "position"}

// asked is a call sent from its question's Ja (cards.Frage): a garage opens only so, as the app asks first.
var asked = map[string]bool{"cover.open_cover/ja": true}

// allLightsOff is Räume's "Alle aus": every lamp litLamps counts as on.
const allLightsOff = "alle-lichter-aus"

// What a switch that did not happen says.
const (
	saysSwitchFailed = "Das hat nicht geklappt: Licht und Geräte antworten gerade nicht."
	saysPlayerNo     = "Das Gerät nimmt den Befehl gerade nicht an. Läuft dort eine App, die sich nur selbst steuern lässt? Dann am Gerät oder in der App."
	saysNotSwitched  = "Das lässt sich hier nicht schalten."
)

// Schalten is where a family page's switch posts (cards.SwitchPath): one
// thing, one service of pageDoes, through package schalter's rule — the
// widgets' own — and back to the page it came from (303, so a reload
// sends nothing again). Only a person, only from Homes' own page; the
// form's other fields go nowhere. It decides nothing about the box
// (haus#1): it switches the house.
func Schalten(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "Schalten geht nur mit dem Knopf auf der Seite.", http.StatusMethodNotAllowed)
			return
		}
		if cfg.HA == nil {
			http.Redirect(w, r, "/start", http.StatusSeeOther)
			return
		}
		if !fromHomes(r) {
			http.Error(w, "Schalten geht nur von Homes' eigener Seite.", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Das Formular ist nicht lesbar.", http.StatusBadRequest)
			return
		}
		id, do := r.PostForm.Get("geraet"), r.PostForm.Get("tun")
		wieder := do == "vacuum.send_command" && r.PostForm.Get("wieder") != "" // a held arrow's repeat: counted and said once, at its start
		if !wieder && (pageDoes[do] || do == allLightsOff && id == "") {
			cfg.Usage.Count(schaltEreignis(do, r.PostForm))
		}
		back := backTo(r.PostForm.Get("zurueck"))
		var err error
		switch {
		case istGewechselt(do, r.PostForm): // a care part changed (owner 2026-12-16)
			cfg.gewechselt(w, r, id, back)
			return
		case do == allLightsOff && id == "":
			var states []ha.State
			if states, err = cfg.HA.States(r.Context()); err == nil {
				reg, _ := cfg.HA.CachedRegistry(r.Context())
				for _, l := range litLamps(states, reg.Hidden) {
					var said string
					if said, err = schalter.Do(r.Context(), cfg.HA, l.EntityID, "light.turn_off", nil, false); err != nil {
						break
					}
					cfg.Witness.Saw(r.Header.Get("Remote-User"), "light.turn_off", l.EntityID, said)
				}
			}
		case pageDoes[do]:
			var call string
			var data map[string]any
			if call, data, err = cfg.pageCall(id, do, r.PostForm); err != nil {
				break
			}
			var said string
			if said, err = schalter.Do(r.Context(), cfg.HA, id, call, data, asked[do+"/"+r.PostForm.Get("bestaetigt")]); err == nil && !wieder {
				cfg.Witness.Saw(r.Header.Get("Remote-User"), call, id, said) // who it was (haus#82, haus#89)
			}
		default:
			err = &schalter.Refusal{Code: http.StatusBadRequest, Reason: "not a page's"}
		}
		if err == nil {
			http.Redirect(w, r, back, http.StatusSeeOther)
			return
		}
		log.Printf("homes: schalten %q on %q: %v", do, id, err)
		m := missing{http.StatusOK, saysSwitchFailed, "Homes", back, "Zurück"}
		if back != "/start" {
			m.page = "Räume"
		}
		var no *schalter.Refusal
		var refused *ha.Error
		switch {
		case errors.As(err, &no):
			m.code, m.say = no.Code, saysNotSwitched
		case errors.As(err, &refused) && refused.Status == http.StatusInternalServerError && strings.HasPrefix(id, "media_player."):
			m.say = saysPlayerNo // HA answered, the player did not take it (haus#83)
		}
		if r.Header.Get("X-Homes-Skript") != "" { // the page stays; the sentence is shown on it
			code := m.code
			if code == http.StatusOK {
				code = http.StatusBadGateway
			}
			http.Error(w, m.say, code)
			return
		}
		m.write(w, r, cfg)
	}
}

// schaltEreignis is what was pressed, never on what or by whom (haus#50):
// the service, a dimmer's slider (haus#64), a colour chip (owner 2026-12-09),
// a robot's care part changed (owner 2026-12-16).
func schaltEreignis(do string, form url.Values) string {
	switch {
	case do == "light.turn_on" && form.Get("wert") != "":
		return "schalten.light.dimmen"
	case do == "light.turn_on" && form.Get("farbe") != "":
		return "schalten.light.farbe"
	case istGewechselt(do, form):
		return "schalten.vacuum.gewechselt"
	}
	return "schalten." + do
}

// pageCall is the HA call a page's form asks for: do on id with its wert
// (a slider's, haus#64) or its farbe (a colour chip, owner 2026-12-09),
// each only where it belongs; a *schalter.Refusal otherwise.
func (cfg StartConfig) pageCall(id, do string, form url.Values) (string, map[string]any, error) {
	wert, given, ok := wertOf(form.Get("wert"))
	farbe, isFarbe := farbDaten(form.Get("farbe"))
	switch {
	case form.Get("farbe") != "" && (!isFarbe || do != "light.turn_on" || given):
		return "", nil, &schalter.Refusal{Code: http.StatusBadRequest, Reason: "farbe is a chip's, for light.turn_on alone"}
	case !ok || given && takesWert[do] == "":
		return "", nil, &schalter.Refusal{Code: http.StatusBadRequest, Reason: "wert is 0–100, for a slider only"}
	case do == "cover.set_cover_position" && !given:
		return "", nil, &schalter.Refusal{Code: http.StatusBadRequest, Reason: "set_cover_position wants wert"}
	}
	if key, ok := takesWahl[do]; ok { // a setting: its one value (owner 2026-12-16)
		return wahlCall(do, key, form.Get("wahl"), given || isFarbe)
	}
	switch do { // a vacuum's joystick and one room (owner 2026-12-15): their one field each
	case "vacuum.send_command": // or a care part changed (owner 2026-12-16): teil, its type
		f, teil := form.Get("fahrt"), form.Get("teil")
		switch {
		case given || isFarbe || (f == "") == (teil == ""):
		case f != "":
			return do, schalter.Move(f), nil // schalter refuses an act it does not know
		default:
			return do, schalter.Gewechselt(teil), nil // and a type not of its four
		}
		return "", nil, &schalter.Refusal{Code: http.StatusBadRequest, Reason: "send_command is the joystick's, with fahrt, or a care part's, with teil"}
	case "vacuum.clean_area":
		if raum := form.Get("raum"); raum != "" && !given && !isFarbe {
			return do, schalter.CleanArea(raum), nil
		}
		return "", nil, &schalter.Refusal{Code: http.StatusBadRequest, Reason: "clean_area wants raum"}
	}
	call, wert := cfg.asHA(id, do, wert) // a cover wired the wrong way round (haus#64)
	switch {
	case call == "light.turn_on" && given && wert == 0:
		return "light.turn_off", nil, nil
	case given:
		return call, map[string]any{takesWert[call]: wert}, nil
	case isFarbe:
		return call, farbe, nil // on, in that colour
	}
	return call, nil, nil
}

// wahlCall is a setting's call with its wahl: a number's as a number;
// none, or one beside a slider's or a chip's field, is refused.
func wahlCall(do, key, wahl string, other bool) (string, map[string]any, error) {
	if wahl == "" || other {
		return "", nil, &schalter.Refusal{Code: http.StatusBadRequest, Reason: do + " wants wahl"}
	}
	if key != "value" {
		return do, map[string]any{key: wahl}, nil
	}
	f, err := strconv.ParseFloat(strings.Replace(wahl, ",", ".", 1), 64)
	if err != nil {
		return "", nil, &schalter.Refusal{Code: http.StatusBadRequest, Reason: "a number's wahl is a number"}
	}
	return do, map[string]any{key: f}, nil
}

// wertOf reads a slider's wert: 0–100 (ok), or none given (ok, !given).
func wertOf(v string) (wert int, given, ok bool) {
	if v == "" {
		return 0, false, true
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > 100 {
		return 0, true, false
	}
	return n, true, true
}

// backTo is where a switch lands: Start, Räume (one room on it),
// Automationen (one room on it), or the page of a thing that has one;
// anything else is Start.
func backTo(path string) string {
	if inRaeume.MatchString(path) || inAutomationen.MatchString(path) || inHauskarte.MatchString(path) {
		return path
	}
	if id, ok := strings.CutPrefix(path, cards.ThingPages); ok && ha.EntityRE.MatchString(id) {
		if domain, _, _ := strings.Cut(id, "."); cards.Domains[domain] {
			return cards.ThingPage(id)
		}
	}
	return "/start"
}

// inRaeume is Räume, or one room's card on it (cards.Card.ID).
var inRaeume = regexp.MustCompile(`^/raeume(#karte(-[a-z0-9]+)*)?$`)

// inHauskarte is the Hauskarte, its floor, layers and open sheet as the address had them.
var inHauskarte = regexp.MustCompile(`^` + HauskartePath + `(\?[A-Za-z0-9_.%=&-]*)?$`)

// inAutomationen is Automationen, or one room's card on it.
var inAutomationen = regexp.MustCompile(`^` + AutomationenPath + `(#karte(-[a-z0-9]+)*)?$`)
