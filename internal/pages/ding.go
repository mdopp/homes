package pages

import (
	"context"
	"errors"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/automationen"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// Ding is one thing's own page (haus#28), the page a device widget and an
// active-devices row open: its name, its room, its state in the family's
// words and when that changed; a lamp's or a switch's button to switch it
// (through /schalten), and the ☆ that pins it to the person's Start
// (haus#35). Only what a widget may show: an entity of a card domain
// (cards.Domains) that HA does not hide. Anything else — a person, a
// tracker, a hidden entity, one HA does not know — is the same 404, which
// shows nothing of it. HA not answering, or its registry not read yet
// (whether a thing is hidden is not known), is Räume's plain line and the
// way back, a 200 like Start (haus#33).
func Ding(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pinning := r.Method == http.MethodPost && cfg.Favorites != nil
		if !pinning && !showOnly(w, r, "Das Gerät") {
			return
		}
		if cfg.HA == nil {
			notSetHA.write(w, r, cfg, "Räume")
			return
		}
		id := strings.TrimPrefix(r.URL.Path, cards.ThingPages)
		if id == "" && !pinning {
			http.Redirect(w, r, "/raeume", http.StatusFound)
			return
		}
		none := missing{http.StatusNotFound, "Dieses Gerät gibt es nicht.", "Räume", "/raeume", "Alle Räume"}
		if base, ok := strings.CutSuffix(id, saugerKartePfad); ok && !pinning && strings.HasPrefix(base, "vacuum.") && ha.EntityRE.MatchString(base) {
			saugerKarte(w, r, cfg, base) // a robot vacuum's map, through Homes (owner 2026-12-15)
			return
		}
		domain, _, _ := strings.Cut(id, ".")
		if !ha.EntityRE.MatchString(id) || !cards.Domains[domain] {
			none.write(w, r, cfg)
			return
		}
		if pinning {
			pin(w, r, cfg, id)
			return
		}
		var (
			s         ha.State
			err       error
			reg       ha.Registry
			roomsOK   bool
			favs      []string
			favErr    error
			states    []ha.State
			statesErr error
		)
		person := r.Header.Get("Remote-User")
		reads := []func(context.Context){
			func(ctx context.Context) { s, err = cfg.HA.State(ctx, id) },
			func(ctx context.Context) { reg, roomsOK = cfg.HA.CachedRegistry(ctx) },
			func(ctx context.Context) { states, statesErr = cfg.HA.States(ctx) }} // its automations' names, a vacuum's device
		if cfg.Favorites != nil && person != "" {
			reads = append(reads, func(context.Context) { favs, favErr = cfg.Favorites.For(person) })
		}
		fetch(r, reads...)
		switch {
		case errors.Is(err, ha.ErrNotFound) || (roomsOK && reg.Hidden[id]):
			none.write(w, r, cfg)
			return
		case err != nil || !roomsOK:
			unread := none
			unread.code, unread.say = http.StatusOK, saysNoRooms
			if err != nil {
				protokoll.Printf("homes: gerät page: %q: %v", id, err)
				unread.say = saysNoHouse
			}
			unread.write(w, r, cfg)
			return
		}
		s = cfg.asSeen(s) // a cover wired the wrong way round, turned over (haus#64)
		now, loc := cfg.clock()
		name, sp := reg.Name(s), texte.Von(r) // its own name, not its device's in front (owner 2026-12-16)
		b := familyHead(r, cfg, name)
		v, istSauger := dingSauger(sp, s, states, reg, now)
		b.WriteString(liveRefresh("seite", map[bool]int{true: saugerKarteAlle([]sauger.Sauger{v}, saugerGleichAlle(v, r.URL.Query().Get("gewechselt"))), false: 120}[istSauger]))
		b.WriteString("<h1>" + html.EscapeString(name) + "</h1>")
		if istSauger { // a robot vacuum's own page (owner 2026-12-15)
			b.WriteString(saugerSeite(sp, v, r.URL.Query().Get("gewechselt"), now, loc) + dingSaugerMehr(r, cfg, sp, v, reg))
		} else {
			b.WriteString(dingJetzt(sp, s, reg, now, loc).HTML() + printerPage(r, cfg, id, reg))
		}
		b.WriteString(dingEinstellungen(sp, states, reg, id, antwortet(v, istSauger))) // what HA lets a person set on its device (owner 2026-12-16)
		dingEnde(b, r, cfg, id, reg, favs, favErr, dingAutomationen(r, cfg, states, statesErr, id, reg))
		writePage(w, http.StatusOK, b)
	}
}

// dingSauger is the vacuum s is with its device; one whose device is not
// read stands with what its own state says; !ok for anything else.
func dingSauger(sp texte.Sprache, s ha.State, states []ha.State, reg ha.Registry, now time.Time) (sauger.Sauger, bool) {
	if v, ok := sauger.Of(sp, states, reg, s.EntityID, now); ok {
		return v, true
	}
	return sauger.Sauger{Vacuum: s}, strings.HasPrefix(s.EntityID, "vacuum.")
}

// dingSaugerMehr is what a vacuum's page has beyond its state: the
// joystick, „nur einen Raum saugen“ and, while the box has the Rundgang,
// the way to the Hauskarte. An
// admin's view first matches the robot's rooms whose names say the
// house's (sauger_zuordnen.go), as the Hauskarte's did before it became
// the Rundgang's (ADR 0008).
func dingSaugerMehr(r *http.Request, cfg StartConfig, sp texte.Sprache, v sauger.Sauger, reg ha.Registry) string {
	if isAdmin(r) {
		zuordnungenLesen(r, cfg, []sauger.Sauger{v}, areaNamen(reg))
	}
	var raeume []sauger.Raum
	var err error
	fetch(r, func(ctx context.Context) { raeume, err = v.Raeume(ctx, cfg.HA, areaNamen(reg)) })
	if err != nil {
		protokoll.Printf("homes: gerät page: %q: its rooms: %v", v.Vacuum.EntityID, err)
	}
	b := fahrenStyle + saugerFahren(sp, v) + saugerRaeume(sp, v, raeume, err, cards.ThingPage(v.Vacuum.EntityID))
	if cfg.hauskarteZiel("") != "" {
		b += `<p><a href=` + HauskartePath + `>` + html.EscapeString(sp.T(texte.HauskarteLink)) + `</a></p>`
	}
	return b
}

// dingJetzt is a thing's Jetzt: its state in words and since when, its
// switch, a player's buttons, a dimmer's or a cover's level, its room.
func dingJetzt(sp texte.Sprache, s ha.State, reg ha.Registry, now time.Time, loc *time.Location) cards.Card {
	id := s.EntityID
	domain, _, _ := strings.Cut(id, ".")
	c := cards.Card{Title: "Jetzt"}
	row := cards.Row{Text: thingDetail(sp, s, reg, now), Detail: changedWords(s, now, loc)}
	if a := umschalten(s, cards.ThingPage(id)); a != nil {
		row.Action = a
		row.Action.Switch, row.Action.Label = false, map[bool]string{true: "Ausschalten", false: "Einschalten"}[a.On]
	}
	switch domain {
	case "media_player":
		row.Action, row.Also = playerButtons(s, cards.ThingPage(id))
	case "light":
		row.Slider = dimmer(s, cards.ThingPage(id)) // haus#64
	case "cover":
		if bs := coverButtons(s, cards.ThingPage(id)); len(bs) > 0 {
			row.Also = bs
		}
		row.Slider = coverSlider(s, cards.ThingPage(id))
	}
	c.Rows = append(c.Rows, mitDirekt(row)...)
	if dc, _ := s.Attributes["device_class"].(string); domain == "cover" && dc == "" && s.State != "unavailable" {
		c.Add(saysCoverWhat, "")
	}
	room := trimRunes(oneLine(reg.Rooms[s.EntityID]), 60)
	if room == "" {
		room = noRoom
	}
	c.Add(room, "Raum")
	return c
}

// dingAutomationen is the card of the automations that use the thing
// (owner 2026-12-15), HA asked once more; HA not saying is said.
func dingAutomationen(r *http.Request, cfg StartConfig, states []ha.State, statesErr error, id string, reg ha.Registry) string {
	autos, err := []automationen.Automation(nil), statesErr
	if statesErr == nil {
		fetch(r, func(ctx context.Context) { autos, err = automationen.Fuer(ctx, cfg.HA, states, id, reg.Devices[id]) })
	}
	if err != nil {
		protokoll.Printf("homes: gerät page: %q: its automations: %v", id, err)
	}
	now, loc := cfg.clock()
	return geraetAutomationen(texte.Von(r), autos, err, cards.ThingPage(id), now, loc)
}

// dingEnde is what every thing's page ends with: the automations that use
// it, its ☆, the way to HA and back.
func dingEnde(b *strings.Builder, r *http.Request, cfg StartConfig, id string, reg ha.Registry, favs []string, favErr error, autos string) {
	b.WriteString(autos)
	if cfg.Favorites != nil && r.Header.Get("Remote-User") != "" {
		b.WriteString(star(id, favs, favErr))
	}
	b.WriteString(cfg.homeAssistant().Weiter(haThing(id, reg.Devices[id]), saysThingInHA))
	b.WriteString("<p><a href=/raeume>Alle Räume</a></p>")
}

// mitDirekt is a thing's row, and for a lamp its steps and chips in a row
// of their own under it, in sight (owner, 2026-12-10: Bambi's page had no
// colour; the sheet behind its „100 %“ went unfound).
func mitDirekt(row cards.Row) []cards.Row {
	if row.Slider == nil || !strings.HasPrefix(row.Slider.Entity, "light.") {
		return []cards.Row{row}
	}
	return []cards.Row{row, {Direkt: row.Slider}}
}

// saysThingInHA is what a thing's page in Home Assistant has (haus#64).
const saysThingInHA = "Einstellungen und Verlauf dieses Geräts"

// star is the ☆ (haus#35): a plain form that pins the thing to the
// person's Start, or takes it off, and says where it then shows.
func star(id string, favs []string, err error) string {
	if err != nil {
		return "<p class=k>" + saysNoFavorites + "</p>"
	}
	value, label, says := "an", "☆ Auf Start zeigen", "Dann steht es auf Start unter „Deine Geräte“."
	for _, f := range favs {
		if f == id {
			value, label, says = "aus", "★ Von Start nehmen", "Steht auf Start unter „Deine Geräte“."
		}
	}
	return `<section class=stern><form method=post action="` + html.EscapeString(cards.ThingPage(id)) + `"><input type=hidden name=stern value=` + value +
		"><button data-laeuft=\"Merkt …\">" + label + "</button></form><p class=k>" + says + "</p></section>"
}

// pin is the ☆'s POST: the person's own list only, only from Homes' own
// page; then back to Räume (one room on it) when it came from there, else
// to the thing's page (303). A favorites file that does
// not read is never written over: one plain line and the way back.
func pin(w http.ResponseWriter, r *http.Request, cfg StartConfig, id string) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Das Formular ist nicht lesbar.", http.StatusBadRequest)
		return
	}
	on, ok := map[string]bool{"an": true, "aus": false}[r.PostForm.Get("stern")]
	if !ok {
		http.Error(w, "Anheften kennt nur an und aus.", http.StatusBadRequest)
		return
	}
	cfg.Usage.Count("stern." + r.PostForm.Get("stern"))
	back, backText := cards.ThingPage(id), "Zurück zum Gerät"
	switch z := r.PostForm.Get("zurueck"); {
	case inRaeume.MatchString(z):
		back, backText = z, "Zurück zu den Räumen"
	}
	err := cfg.Favorites.Set(r.Header.Get("Remote-User"), id, on)
	if err == nil {
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	protokoll.Printf("homes: gerät page: pinning %q: %v", id, err)
	m := missing{http.StatusOK, saysNoFavorites, "Räume", back, backText}
	if errors.Is(err, favoriten.ErrFull) {
		m.say = "Auf Start ist kein Platz mehr. Nimm erst ein anderes Gerät herunter."
	}
	m.write(w, r, cfg)
}

// changedWords is when a state last changed: "seit heute 14:03"; "" when
// HA does not say.
func changedWords(s ha.State, now time.Time, loc *time.Location) string {
	at, err := time.Parse(time.RFC3339Nano, s.LastChanged)
	if err != nil {
		return ""
	}
	return "seit " + dayWord(at, now, loc) + " " + at.In(loc).Format("15:04")
}
