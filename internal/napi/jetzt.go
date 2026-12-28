package napi

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/warten"
)

// jetzt is GET /napi/jetzt, the app's permanent notification (owner
// 2026-12-07, 2026-12-10: „Da sollte doch auch schon lange … etwas anderes
// stehen“): what matters for the device's person now, at most three short
// lines, ranked, each with where a tap leads. Three kinds, in this order:
// das Wichtigste (her own favourites that need a look, a window, a door or
// a gate open, a red service of the box), what the Werkstatt does (an
// admin's only: what waits for his yes, the running card) and the house
// (the lamps that are on, the music that plays). Each kind gets its first
// line before a kind gets a second. Never the calendar („es ist kein
// Kalender!“), never filler: nothing that matters is an empty list, and
// the app says it is calm. Each backend is read side by side within
// jetztWait; a silent one is left out, never a failure of the whole.
//
//	{"gut": true,
//	 "zeilen": [{"art":"geraet","text":"Drucker: nicht erreichbar","seite":"/raeume/sensor.drucker"},
//	            {"art":"wartet","text":"Für dich: 2 Freigaben · 1 Auftrag fragt dich","seite":"/fuer-dich"},
//	            {"art":"an","text":"An: Küche, Wohnzimmer","seite":"/raeume"}],
//	 "wartet": {"anzahl":3,"satz":"2 Freigaben · 1 Auftrag fragt dich","liste":"/fuer-dich",
//	            "entscheidungen":2,"fragen":1,"inbox":"https://laib.…/inbox"}}   admins only
//
// Her favourites are hers; the windows, the lamps and the box are the
// household's, as /napi/portal/active shows them to every device. Another
// person never gets wartet or a card (the Aufträge are the admins', laib
// ADR 0038 §2), and the board is not asked for her. The live stream says
// when a house's line may have changed (a jetzt frame, live.go).
type jetzt struct {
	c Config
}

// jetztWait is how long the answer waits for any one backend.
var jetztWait = 3 * time.Second

// jetztZeilen: at most three lines, the notification's title and its two lines.
const jetztZeilen = 3

// What jetzt answers.
type (
	jetztAntwort struct {
		Gut    bool         `json:"gut"`
		Zeilen []jetztZeile `json:"zeilen"`
		Wartet *jetztWartet `json:"wartet,omitempty"`
	}
	// jetztZeile is one line: its kind (geraet, offen, box, wartet,
	// auftrag, an), its words, where a tap leads (a Homes page, or Laib's
	// Inbox as a whole address; "": the app), the card of an auftrag.
	jetztZeile struct {
		Art   string `json:"art"`
		Text  string `json:"text"`
		Seite string `json:"seite,omitempty"`
		ID    string `json:"id,omitempty"`
	}
	// jetztWartet is wartet.Fuer, the one count of what waits (homes
	// internal/warten): anzahl is the badge, satz its parts, liste the page
	// that shows exactly those items. entscheidungen and fragen add up to
	// anzahl for an app that sums them; fragen is all but the Inbox's.
	jetztWartet struct {
		Anzahl         int    `json:"anzahl"`
		Satz           string `json:"satz,omitempty"`
		Liste          string `json:"liste"`
		Entscheidungen int    `json:"entscheidungen"`
		Fragen         int    `json:"fragen"`
		Inbox          string `json:"inbox,omitempty"`
	}
)

func (j jetzt) get(w http.ResponseWriter, r *http.Request) {
	person := personOf(r, j.c.Whoami)
	admin := person != "" && j.c.Einrichtung.IstAdmin(person)
	out := jetztAntwort{}
	var geraete, offen, box, an []jetztZeile
	var auftrag *jetztZeile
	sp := texte.Von(r)
	var reads []func(context.Context)
	if j.c.HA != nil {
		reads = append(reads, func(ctx context.Context) { geraete, offen, an = j.haus(ctx, person, sp) })
	}
	if j.c.Laib != nil {
		reads = append(reads, func(ctx context.Context) { out.Gut, box = j.box(ctx, admin) })
	}
	if admin {
		reads = append(reads, func(ctx context.Context) { out.Wartet = wartetAus(j.c.Wartet.Fuer(ctx, sp, person, true), j.c.LaibURL) })
		if j.c.Brett != nil && !j.c.OhneAuftraege {
			reads = append(reads, func(ctx context.Context) { auftrag = j.laeuft(ctx) })
		}
	}
	nebeneinander(r.Context(), reads)
	werkstatt := []jetztZeile{}
	if z := wartetZeile(sp, out.Wartet); z != nil {
		werkstatt = append(werkstatt, *z)
	}
	if auftrag != nil {
		werkstatt = append(werkstatt, *auftrag)
	}
	out.Zeilen = auswahl(jetztZeilen, slices.Concat(geraete, offen, box), werkstatt, an)
	sag(w, out)
}

// auswahl is at most n lines of the kinds, in their order: each kind's
// first before any kind's second, the rest by the kinds' order.
func auswahl(n int, arten ...[]jetztZeile) []jetztZeile {
	nimm := make([]int, len(arten))
	for i, a := range arten { // each kind's first
		if n > 0 && len(a) > 0 {
			nimm[i], n = 1, n-1
		}
	}
	for i, a := range arten { // then the rest, by the kinds' order
		k := max(0, min(len(a)-nimm[i], n))
		nimm[i], n = nimm[i]+k, n-k
	}
	out := []jetztZeile{}
	for i, a := range arten {
		out = append(out, a[:nimm[i]]...)
	}
	return out
}

// nebeneinander runs reads side by side, each within jetztWait.
func nebeneinander(ctx context.Context, reads []func(context.Context)) {
	var wg sync.WaitGroup
	for _, f := range reads {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, cancel := context.WithTimeout(ctx, jetztWait)
			defer cancel()
			f(c)
		}()
	}
	wg.Wait()
}

// zaehlt is what s says for jetzt in the house: "achtung" (it needs a
// look), "offen" (a window, a door or a gate open), "an" (a lamp on, music
// playing) or "". The live stream asks it too: a change is a jetzt frame.
func zaehlt(sp texte.Sprache, s ha.State) string {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	klasse, _ := s.Attributes["device_class"].(string)
	switch {
	case geraetewort.Achtung(sp, s) != "":
		return "achtung"
	case domain == "binary_sensor" && s.State == "on" && offenKlassen[strings.ToLower(klasse)],
		domain == "cover" && s.State == "open" && offenKlassen[strings.ToLower(klasse)]:
		return "offen"
	case domain == "light" && s.State == "on", domain == "media_player" && s.State == "playing":
		return "an"
	case domain == "event" && (s.Attributes["event_type"] == "finished" || s.Attributes["event_type"] == "finished_with_warnings"):
		return "fertig " + s.State // a job just ended (a robot vacuum's „ist fertig“): each end is new
	}
	return ""
}

// offenKlassen are the device classes whose „open“ matters now; a blind
// or a shutter open is the day's.
var offenKlassen = set("window", "door", "garage_door", "garage", "gate")

// haus reads HA once: the person's favourites that need a look, the
// house's open windows, doors and gates, and what is on.
func (j jetzt) haus(ctx context.Context, person string, sp texte.Sprache) (geraete, offen, an []jetztZeile) {
	states, err := j.c.HA.States(ctx)
	if err != nil {
		return nil, nil, nil
	}
	reg, _ := j.c.HA.CachedRegistry(ctx)
	if j.c.Favorites != nil && person != "" {
		geraete = j.geraete(person, states, reg, sp, j.uhr())
	}
	var offenNamen, anNamen []string
	spielt := map[string]bool{} // one speaker, known in two ways, is named once
	offenSeite := "/raeume"
	for _, s := range states {
		c := card(s)
		if c == nil || reg.Hidden[s.EntityID] {
			continue
		}
		switch zaehlt(sp, s) {
		case "offen":
			offenNamen, offenSeite = append(offenNamen, c["name"].(string)), c["page"].(string)
		case "an":
			if t := reg.Twins[s.EntityID]; t == "" || !spielt[t] {
				anNamen, spielt[t] = append(anNamen, c["name"].(string)), true
			}
		}
	}
	if len(offenNamen) > 1 {
		offenSeite = "/raeume"
	}
	if len(offenNamen) > 0 {
		offen = []jetztZeile{{Art: "offen", Text: "Offen: " + namenListe(offenNamen), Seite: offenSeite}}
	}
	steckt, fertig := j.sauger(states, reg, sp)
	geraete = append(steckt, geraete...)
	an = fertig
	if len(anNamen) > 0 {
		an = append(an, jetztZeile{Art: "an", Text: "An: " + namenListe(anNamen), Seite: "/raeume"})
	}
	return geraete, offen, an
}

// sauger are the house's robot vacuums' lines (owner 2026-12-15): „Robert
// steckt fest“ with das Wichtigste, „Robert ist fertig“ for an hour after
// a run ended on its own, with the house. They are the household's, as
// the lamps are: every device's person gets them.
func (j jetzt) sauger(states []ha.State, reg ha.Registry, sp texte.Sprache) (steckt, fertig []jetztZeile) {
	now := j.uhr()
	for _, v := range sauger.Find(sp, states, reg, now) {
		seite := cards.ThingPage(v.Vacuum.EntityID)
		switch {
		case v.Vacuum.State == "error" && v.Erreichbar(): // a stuck robot that says nothing any more may be anywhere now
			steckt = append(steckt, jetztZeile{Art: "geraet", Text: fmt.Sprintf(sp.T(texte.SaugerStecktFestZeile), v.Name()), Seite: seite})
		case v.Fertig(now):
			fertig = append(fertig, jetztZeile{Art: "an", Text: fmt.Sprintf(sp.T(texte.SaugerFertigZeile), v.Name()), Seite: seite})
		}
	}
	return steckt, fertig
}

// uhr is the time now, by Config.Now when the tests set one.
func (j jetzt) uhr() time.Time {
	if j.c.Now != nil {
		return j.c.Now()
	}
	return time.Now()
}

// namenListe is up to three names by the alphabet, „und 2 weitere“ for the
// rest; a name two things share (a room's lamp and its speaker) once.
func namenListe(namen []string) string {
	for i, n := range namen {
		namen[i] = strings.TrimSpace(n)
	}
	slices.SortFunc(namen, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	namen = slices.Compact(namen)
	if len(namen) <= 3 {
		return strings.Join(namen, ", ")
	}
	return strings.Join(namen[:3], ", ") + " und " + strconv.Itoa(len(namen)-3) + " weitere"
}

// geraete are the person's favourites that need a look, in her order.
func (j jetzt) geraete(person string, states []ha.State, reg ha.Registry, sp texte.Sprache, now time.Time) (out []jetztZeile) {
	ids, err := j.c.Favorites.For(person)
	if err != nil || len(ids) == 0 {
		return nil
	}
	byID := make(map[string]ha.State, len(states))
	for _, s := range states {
		byID[s.EntityID] = s
	}
	for _, id := range ids {
		s, ok := byID[id]
		c := worte(card(s), s, sp, reg.TempUnit)
		if !ok || c == nil || reg.Hidden[id] {
			continue
		}
		withText(c, states, reg, sp, now)
		name, _ := c["name"].(string)
		if s.State == "error" && strings.HasPrefix(id, "vacuum.") {
			continue // the household's line says it (sauger)
		}
		if a, _ := c["achtung"].(string); a != "" {
			out = append(out, jetztZeile{Art: "geraet", Text: name + ": " + a, Seite: c["page"].(string)})
		}
	}
	return out
}

// box is whether all is well on the box, and each red service in words;
// the Box page only for an admin, whose it is.
func (j jetzt) box(ctx context.Context, admin bool) (gut bool, out []jetztZeile) {
	ready, services, err := j.c.Laib.Status(ctx)
	if err != nil {
		return false, nil
	}
	for _, s := range services {
		if s.State == "rot" {
			z := jetztZeile{Art: "box", Text: s.Titel() + " geht gerade nicht"}
			if admin {
				z.Seite = "/box"
			}
			out = append(out, z)
		}
	}
	return laib.Gut(ready, services), out
}

// wartetAus is what waits as jetzt says it.
func wartetAus(st warten.Stand, laibURL string) *jetztWartet {
	w := &jetztWartet{Anzahl: st.Anzahl, Satz: st.Satz, Liste: warten.Pfad, Entscheidungen: st.Zahl(warten.Entscheidung)}
	w.Fragen = st.Anzahl - w.Entscheidungen
	if st.Anzahl == 0 && len(st.Stumm) > 0 { // the app's row says it too: never „nichts“ over what was not read
		w.Satz = st.Stumm[0]
	}
	if laibURL != "" {
		w.Inbox = strings.TrimRight(laibURL, "/") + "/inbox"
	}
	return w
}

// wartetZeile is what waits for an admin in one line, leading to the
// list of exactly those items; nil while nothing waits.
func wartetZeile(sp texte.Sprache, w *jetztWartet) *jetztZeile {
	if w == nil || w.Anzahl == 0 {
		return nil
	}
	return &jetztZeile{Art: "wartet", Text: sp.T(texte.NavAufgaben) + ": " + w.Satz, Seite: w.Liste}
}

// laeuft is the live line of the board's newest running card; nil without one.
func (j jetzt) laeuft(ctx context.Context) *jetztZeile {
	b, err := j.c.Brett.Board(ctx)
	if err != nil {
		return nil
	}
	var neueste *brett.Karte
	for _, k := range b.Karten() {
		if k.Stand == "laeuft" && (neueste == nil || k.Aktualisiert > neueste.Aktualisiert) {
			neueste = &k
		}
	}
	if neueste == nil {
		return nil
	}
	wer := "Die Werkstatt"
	if neueste.Arbeiter != nil {
		_, wer = brett.Wer(*neueste.Arbeiter)
	}
	text := wer + " arbeitet an „" + neueste.Titel + "“"
	if s, err := j.c.Brett.Task(ctx, neueste.ID); err == nil {
		if jz := s.Karte().Jetzt; jz != nil && jz.Text != "" {
			text = wer + " arbeitet: " + jz.Text
		}
	}
	return &jetztZeile{Art: "auftrag", Text: text, ID: neueste.ID}
}
