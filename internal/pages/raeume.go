package pages

import (
	"context"
	"fmt"
	"html"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// what a room card shows, in this order (laib DEKONSTRUKTION: Lichter,
// Heizung, Rollläden, Medien), and the locks: a door lock is a device of
// the house too (owner 2026-11-03, the Nuki was missing). A lock's row
// only leads to its own page; opening a door is never one tap on a list.
// A robot vacuum last, its button on its row (owner 2026-12-15).
var roomKinds = map[string]int{"light": 0, "climate": 1, "cover": 2, "media_player": 3, "lock": 4, "vacuum": 5}

// maxRoomRows is the most one room card lists.
const maxRoomRows = 40

// noRoom is the card for what HA puts in no area.
const noRoom = "Ohne Raum"

// Raeume is one card per Home Assistant area (haus#12): its lights,
// heating, covers and media, the area the entity's own or else its
// device's; what has none in one "Ohne Raum" card at the end. A lamp is
// switched right on its row, and every thing is put on the person's
// Start with its ☆ (haus#12) — the forms of the thing's own page
// (haus#35), landing back on the thing's room. HA not answering, or its
// rooms not readable yet, leaves the cards out for one plain line
// (haus#33): a card that put every lamp in "Ohne Raum" because the
// registry failed would be wrong, not just short.
func Raeume(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && cfg.HA != nil { // a room's standard speaker (owner 2026-11-12)
			raeumeStandard(w, r, cfg)
			return
		}
		if !showOnly(w, r, "Räume") {
			return
		}
		if cfg.HA == nil {
			notSetHA.write(w, r, cfg, "Räume")
			return
		}
		writeRaeume(w, r, cfg, "")
	}
}

// writeRaeume is Geräte; saved is the room whose standard speaker was just chosen.
func writeRaeume(w http.ResponseWriter, r *http.Request, cfg StartConfig, saved string) {
	var (
		states  []ha.State
		haErr   error
		reg     ha.Registry
		roomsOK bool
		favs    []string
		favErr  error
	)
	person := r.Header.Get("Remote-User")
	pins := cfg.Favorites != nil && person != ""
	reads := []func(context.Context){
		func(ctx context.Context) { states, haErr = cfg.HA.States(ctx) },
		func(ctx context.Context) { reg, roomsOK = cfg.HA.CachedRegistry(ctx) }}
	if pins {
		reads = append(reads, func(context.Context) { favs, favErr = cfg.Favorites.For(person) })
	}
	fetch(r, reads...)
	states = cfg.allAsSeen(states) // a cover wired the wrong way round, turned over (haus#64)
	logErrs("räume", map[string]error{"home assistant": haErr, "favorites": favErr})
	if haErr == nil && !roomsOK {
		protokoll.Printf("homes: räume page: home assistant's rooms are not known yet; the cards are left out")
	}
	b := familyHead(r, cfg, "Geräte")
	b.WriteString(liveRefresh("seite", 120))
	b.WriteString(standardStyle + "<h1>Geräte</h1>") // the tab's name (owner 2026-10-24)
	if haErr == nil {                                // the way on only while HA answers: a line about it never names it (laib ADR 0021)
		b.WriteString(cfg.homeAssistant().Weiter("/", saysInHA))
	}
	karte := "" // the Hauskarte (owner 2026-12-15), while the box has the Rundgang's (ADR 0008)
	if cfg.hauskarteZiel("") != "" {
		karte = ` · <a href=` + HauskartePath + `>` + html.EscapeString(texte.Von(r).T(texte.Hauskarte)) + `</a>`
	}
	autos := AutomationenPath
	if strings.Contains(r.UserAgent(), "Android") { // with the tags on the phone's own screen (owner 2026-12-24)
		autos = inDerApp("automationen", publicBase(r, cfg)+AutomationenPath)
	}
	b.WriteString(`<p><a href="` + html.EscapeString(autos) + `">` + html.EscapeString(texte.Von(r).T(texte.AutoAlle)) + `</a>` + karte + `</p>`) // owner 2026-12-15
	switch {
	case haErr != nil:
		b.WriteString("<p class=k>" + saysNoHouse + "</p>")
	case !roomsOK:
		b.WriteString("<p class=k>" + saysNoRooms + "</p>")
	default:
		var pinned map[string]bool
		switch {
		case pins && favErr != nil:
			b.WriteString("<p class=k>" + saysNoFavorites + "</p>")
		case pins:
			b.WriteString("<p class=k>" + saysPinWhat + "</p>")
			pinned = map[string]bool{}
			for _, id := range favs {
				pinned[id] = true
			}
		}
		playing := laeuftGerade(states, reg, "/raeume", pinned)
		if len(playing.Rows) > 0 {
			b.WriteString(playing.HTML()) // what plays first, with its buttons: Medien's card (owner 2026-10-24)
		}
		b.WriteString(lichterAn(texte.Von(r), states, reg))
		standard := standardZeilen(states, reg, isAdmin(r), saved)
		now, loc := cfg.clock()
		for _, c := range roomCards(texte.Von(r), states, reg, pinned, playingIDs(playing), printerRows(texte.Von(r), states, reg, now, loc, cfg.HA), now) {
			h := c.HTML()
			if end := strings.LastIndex(h, "</ul>"); end >= 0 {
				h = h[:end] + standard[c.Title] + h[end:] // the room's standard speaker, its last row
			}
			b.WriteString(h)
		}
	}
	writePage(w, http.StatusOK, b)
}

// lichterAn is the lamps that are on, in one line with the one button that
// turns them off — „3 Lichter an · Alle aus“, „Küche an · Aus“ (owner
// 2026-12-06: Start's Im Haus line moved here, beside Läuft gerade); none
// on, nothing.
func lichterAn(sp texte.Sprache, states []ha.State, reg ha.Registry) string {
	lamps := litLamps(states, reg.Hidden)
	var says string
	var a *cards.Action
	switch len(lamps) {
	case 0:
		return ""
	case 1:
		says = fmt.Sprintf(sp.T(texte.ImHausEineAn), friendly(lamps[0]))
		a = &cards.Action{Label: sp.T(texte.ImHausAus), Entity: lamps[0].EntityID, Do: "light.turn_off", Back: "/raeume"}
	default:
		says = fmt.Sprintf(sp.T(texte.ImHausAn), len(lamps))
		a = &cards.Action{Label: sp.T(texte.ImHausAlleAus), Do: allLightsOff, Back: "/raeume"}
	}
	return `<section class="karte lichter-an" aria-label="` + html.EscapeString(says) + `"><ul><li class=tu><div>` + html.EscapeString(says) + `</div>` + a.Form() + `</li></ul></section>`
}

// saysPinWhat is what Räume's ☆ does, once above the rooms.
const saysPinWhat = "Mit ☆ steht ein Gerät auf Start unter „Deine Geräte“."

// saysInHA is what Home Assistant has that Homes does not (haus#64).
const saysInHA = "Für alles, was Homes nicht kann: Einstellungen, Verlauf."

// roomCards groups the states by room: rooms by name, "Ohne Raum" last;
// in a room lights, heating, covers, media, locks, each by name, each
// leading to its own page; a lamp HA reaches with its switch; then the
// extra rows (a printer, owner 2026-11-14). pinned is the person's Start
// (nil: no ☆); now is the house's, for a robot vacuum that says nothing. What HA hides (hidden, config, diagnostic) is left out.
func roomCards(sp texte.Sprache, states []ha.State, reg ha.Registry, pinned, playing map[string]bool, extra []roomExtra, now time.Time) []cards.Card {
	raeume := raumDinge(sp, states, reg, playing, extra, now)
	out := make([]cards.Card, 0, len(raeume))
	for _, raum := range raeume {
		c := cards.Card{Title: roomTitle(raum.raum)}
		back := "/raeume#" + c.ID()
		for i, t := range raum.dinge {
			if i == maxRoomRows {
				break
			}
			c.Rows = append(c.Rows, t.cardRow(pinned, back))
		}
		more(&c, len(raum.dinge)-maxRoomRows)
		out = append(out, c)
	}
	return out
}

// raumMitDingen is a room ("" for none) and what stands in it, in order.
type raumMitDingen struct {
	raum  string
	dinge []roomThing
}

// raumDinge is the one rule which thing stands where, the page's and the
// app's screen's (RaeumeApp).
func raumDinge(sp texte.Sprache, states []ha.State, reg ha.Registry, playing map[string]bool, extra []roomExtra, now time.Time) []raumMitDingen {
	byRoom := map[string][]roomThing{}
	twins := twinPlayers(states, reg) // one tile per thing (haus#83)
	for _, s := range states {
		room := oneLine(reg.Rooms[s.EntityID])
		if t, ok := raumDing(sp, s, states, reg, now, "/raeume#"+(&cards.Card{Title: roomTitle(room)}).ID()); ok && !twins[s.EntityID] && !playing[s.EntityID] { // what plays is on top, once
			byRoom[room] = append(byRoom[room], t)
		}
	}
	for _, e := range extra {
		byRoom[e.room] = append(byRoom[e.room], roomThing{kind: len(roomKinds), id: e.entity, name: e.name, row: &e.row})
	}
	out := make([]raumMitDingen, 0, len(byRoom))
	for n, dinge := range byRoom {
		out = append(out, raumMitDingen{n, nachArt(dinge)})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].raum, out[j].raum
		if (a == "") != (b == "") {
			return b == ""
		}
		return strings.ToLower(a) < strings.ToLower(b)
	})
	return out
}

// raumDing is s as a thing on its room's card, its buttons landing on
// back; false for what a room does not show: no kind of roomKinds, a
// group, what HA hides.
func raumDing(sp texte.Sprache, s ha.State, states []ha.State, reg ha.Registry, now time.Time, back string) (roomThing, bool) {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	kind, ok := roomKinds[domain]
	if _, group := s.Attributes["entity_id"].([]any); !ok || group || reg.Hidden[s.EntityID] { // a group is not a thing in a room; its members are
		return roomThing{}, false
	}
	t := roomThing{kind, s.EntityID, friendly(s), geraetewort.Text(sp, s, reg.TempUnit), s, nil}
	if domain == "vacuum" {
		t.row = saugerZeile(sp, s, states, reg, now, back)
	}
	return t, true
}

// nachArt is things by kind, each kind by name.
func nachArt(things []roomThing) []roomThing {
	sort.SliceStable(things, func(i, j int) bool {
		if things[i].kind != things[j].kind {
			return things[i].kind < things[j].kind
		}
		return strings.ToLower(things[i].name) < strings.ToLower(things[j].name)
	})
	return things
}

// roomTitle is a room card's title: the room's name, „Ohne Raum“ for none.
func roomTitle(n string) string {
	if n == "" {
		return noRoom
	}
	return trimRunes(n, 60)
}

// roomThing is one thing on a room card; row, when set, is its row as it is.
type roomThing struct {
	kind             int
	id, name, detail string
	state            ha.State
	row              *cards.Row
}

// roomExtra is a row a room card shows that is not one entity's own (a
// printer's); entity is what its ☆ pins (its state sensor), "" for none.
type roomExtra struct {
	room, name, entity string
	row                cards.Row
}

// cardRow is the thing's row with the ☆ when pinned is set (a printer's
// too, owner 2026-11-14: „In der Liste hat der Drucker keinen Stern“).
func (t roomThing) cardRow(pinned map[string]bool, back string) cards.Row {
	row := t.ownRow(back)
	if pinned != nil && t.id != "" {
		row.Pin = &cards.Pin{Entity: t.id, Name: t.name, On: pinned[t.id], Back: back}
	}
	return row
}

// ownRow is the thing's row but its ☆: a lamp switched and dimmed on it, a
// cover's buttons and position (haus#64); an extra's as it was made.
func (t roomThing) ownRow(back string) cards.Row {
	if t.row != nil {
		return *t.row
	}
	row := cards.Row{Text: t.name, Detail: t.detail, Href: cards.ThingPage(t.id)}
	switch domain, _, _ := strings.Cut(t.id, "."); domain {
	case "light", "switch": // a tap switches; a dimmer has its slider too (haus#64)
		row.Action = umschalten(t.state, back)
		row.Slider = dimmer(t.state, back)
	case "cover": // Hoch, Stopp, Runter and the position (haus#64)
		if bs := coverButtons(t.state, back); len(bs) > 0 {
			row.Also = bs
		}
		row.Slider = coverSlider(t.state, back)
	}
	return row
}

// number reads an attribute HA sends as a JSON number.
func number(v any) (float64, bool) {
	f, ok := v.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// decimal is a number the German way, to one place: 21,5 · 22.
func decimal(v float64) string {
	return strings.Replace(strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64), ".", ",", 1)
}
