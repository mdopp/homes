package pages

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// A care part changed (owner 2026-12-16: „wie sage ich dem System, dass
// die Filter und Bürsten und co gewechselt sind?“). HA shows no reset
// button for Robert (deebot-client has no profile of the T9 AIVI), so
// Homes sends the robot's own command: send_command resetLifeSpan with the
// part's type (schalter.Gewechselt), through /schalten like his other
// buttons, for everyone who may start him. HA taking it is not yet the bar
// at 100 %: the sensor follows when Robert next reports, so the page says
// „wird gleich auf 100 % gesetzt“ (saugerPflege, gewechselt=<type>).

// gewechseltZeit is how long Homes waits for HA to take the command.
var gewechseltZeit = 12 * time.Second

// istGewechselt says a /schalten form is a care part's yes: send_command with teil.
func istGewechselt(do string, form url.Values) bool {
	return do == "vacuum.send_command" && form.Get("teil") != ""
}

// gewechselt sends a care part's reset from its yes (teil, its type) and
// lands on the vacuum's page at Pflege, marked; HA not taking it, or not in
// time, is said in a sentence, a part not of the four is not sent at all.
func (cfg StartConfig) gewechselt(w http.ResponseWriter, r *http.Request, id, back string) {
	sp, teil := texte.Von(r), r.PostForm.Get("teil")
	call, data, err := cfg.pageCall(id, "vacuum.send_command", r.PostForm)
	if err == nil {
		ctx, cancel := context.WithTimeout(r.Context(), gewechseltZeit)
		defer cancel()
		var said string
		if said, err = schalter.Do(ctx, cfg.HA, id, call, data, false); err == nil {
			cfg.Witness.Saw(r.Header.Get("Remote-User"), call, id, said)
			if back == cards.ThingPage(id) {
				back += "?gewechselt=" + url.QueryEscape(teil) + "#pflege"
			} else if strings.HasPrefix(back, HauskartePath) { // his sheet on the Hauskarte
				back += map[bool]string{true: "&", false: "?"}[strings.Contains(back, "?")] + "gewechselt=" + url.QueryEscape(teil)
			}
			http.Redirect(w, r, back, http.StatusSeeOther)
			return
		}
	}
	log.Printf("homes: schalten: %s reset %q: %v", id, teil, err)
	reg, _ := cfg.HA.CachedRegistry(r.Context())
	name := reg.Name(ha.State{EntityID: id})
	m := missing{http.StatusBadGateway, fmt.Sprintf(sp.T(texte.SaugerGewechseltNein), name), "Räume", back, "Zurück"}
	var no *schalter.Refusal
	switch {
	case errors.As(err, &no):
		m.code, m.say = no.Code, saysNotSwitched
	case errors.Is(err, context.DeadlineExceeded):
		m.code, m.say = http.StatusGatewayTimeout, fmt.Sprintf(sp.T(texte.SaugerGewechseltLange), name)
	}
	if r.Header.Get("X-Homes-Skript") != "" { // the page stays; the sentence is shown on it
		http.Error(w, m.say, m.code)
		return
	}
	m.write(w, r, cfg)
}

// gleich says the part of type gewechselt was reset and HA does not show
// it at 100 % yet.
func gleich(t sauger.Teil, gewechselt string) bool {
	return t.Typ != "" && t.Typ == gewechselt && t.Prozent < 100
}

// saugerGleichAlle: while a reset part waits for its 100 %, the page is
// fetched every 15 s, as a sensor's change is no push (live.go); else 120.
func saugerGleichAlle(v sauger.Sauger, gewechselt string) int {
	for _, t := range v.Pflege {
		if gleich(t, gewechselt) {
			return 15
		}
	}
	return 120
}
