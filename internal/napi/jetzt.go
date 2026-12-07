package napi

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/texte"
)

// jetzt is GET /napi/jetzt (owner 2026-12-07: the app's permanent
// notification „kann mehr“): what matters for the device's person now, in
// one answer, for the phone's live notification and its icon's badge. Each
// backend is read side by side within jetztWait; a silent one is left out,
// never a failure of the whole.
//
//	{"gut": true,
//	 "kaputt": [{"art":"geraet","text":"Drucker: nicht erreichbar","seite":"/raeume/sensor.drucker"}],
//	 "wartet": {"entscheidungen":2,"fragen":1,"inbox":"https://laib.…/inbox"},   admins only
//	 "fakten": [{"art":"muell","text":"Morgen: Gelbe Tonne","seite":"/kalender"}, …],
//	 "schalter": {"entity_id":"light.kueche","name":"Küche","an":true}}
//
// kaputt: the person's own favourites that need a look (their card's
// achtung) and every service of the box that is red; fakten, at most four,
// in this order: the next waste pickup (today, tomorrow), the next entry
// of the calendar or a due reminder, a running card's live line (admins),
// the house's energy; schalter: the person's first favourite a tap
// switches (a lamp or a switch). Another person never gets wartet or a
// card (the Aufträge are the admins', laib ADR 0038 §2).
type jetzt struct {
	c Config
}

// jetztWait is how long the answer waits for any one backend.
var jetztWait = 3 * time.Second

// What jetzt answers.
type (
	jetztAntwort struct {
		Gut      bool           `json:"gut"`
		Kaputt   []jetztZeile   `json:"kaputt"`
		Wartet   *jetztWartet   `json:"wartet,omitempty"`
		Fakten   []jetztZeile   `json:"fakten"`
		Schalter *jetztSchalter `json:"schalter,omitempty"`
	}
	// jetztZeile is one line: its kind (geraet, box, muell, kalender,
	// auftrag, energie), its words, the Homes page a tap opens, the card
	jetztZeile struct {
		Art   string `json:"art"`
		Text  string `json:"text"`
		Seite string `json:"seite,omitempty"`
		ID    string `json:"id,omitempty"`
	}
	jetztWartet struct {
		Entscheidungen int    `json:"entscheidungen"` // Laib's Inbox
		Fragen         int    `json:"fragen"`         // cards of the board that wait for an admin
		Inbox          string `json:"inbox,omitempty"`
	}
	jetztSchalter struct {
		EntityID string `json:"entity_id"`
		Name     string `json:"name"`
		An       bool   `json:"an"`
	}
)

// jetztFakten: at most four facts, the notification's expanded lines.
const jetztFakten = 4

// schaltbar are the domains a notification's button switches without a question.
var schaltbar = set("light", "switch")

// muellWort finds a waste pickup by its calendar's name or its title.
var muellWort = regexp.MustCompile(`(?i)müll|abfall|tonne|wertstoff|altpapier`)

func (j jetzt) get(w http.ResponseWriter, r *http.Request) {
	person := personOf(r, j.c.Whoami)
	admin := person != "" && j.c.Einrichtung.IstAdmin(person)
	out := jetztAntwort{Kaputt: []jetztZeile{}, Fakten: []jetztZeile{}}
	var geraete, box []jetztZeile
	var muell, termin, auftrag, energie *jetztZeile
	now := time.Now()
	if j.c.Now != nil {
		now = j.c.Now()
	}
	loc := j.c.Haushalt.Loc
	if loc == nil {
		loc = time.Local
	}
	sp := texte.Von(r)
	var reads []func(context.Context)
	if j.c.HA != nil && j.c.Favorites != nil && person != "" {
		reads = append(reads, func(ctx context.Context) { geraete, out.Schalter = j.geraete(ctx, person, sp) })
	}
	if j.c.Laib != nil {
		reads = append(reads, func(ctx context.Context) { out.Gut, box = j.box(ctx, admin) })
	}
	if cal := j.c.Haushalt.Calendar; cal != nil {
		reads = append(reads, func(ctx context.Context) { muell, termin = kalenderJetzt(ctx, cal, now, loc) })
	}
	if j.c.EnergieKurz != nil {
		reads = append(reads, func(ctx context.Context) {
			if s := j.c.EnergieKurz(ctx); s != "" {
				energie = &jetztZeile{Art: "energie", Text: s, Seite: "/energie"}
			}
		})
	}
	if admin {
		out.Wartet = &jetztWartet{}
		if j.c.LaibURL != "" {
			out.Wartet.Inbox = strings.TrimRight(j.c.LaibURL, "/") + "/inbox"
		}
		if j.c.Laib != nil {
			reads = append(reads, func(ctx context.Context) {
				if ps, err := j.c.Laib.Inbox(ctx); err == nil {
					out.Wartet.Entscheidungen = len(ps)
				}
			})
		}
		if j.c.Brett != nil && !j.c.OhneAuftraege {
			reads = append(reads, func(ctx context.Context) { out.Wartet.Fragen, auftrag = j.brett(ctx) })
		}
	}
	nebeneinander(r.Context(), reads)
	out.Kaputt = append(append(out.Kaputt, geraete...), box...)
	for _, z := range []*jetztZeile{muell, termin, auftrag, energie} {
		if z != nil && len(out.Fakten) < jetztFakten {
			out.Fakten = append(out.Fakten, *z)
		}
	}
	sag(w, out)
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

// geraete are the person's favourites that need a look, and the first one a tap switches.
func (j jetzt) geraete(ctx context.Context, person string, sp texte.Sprache) (out []jetztZeile, schalter *jetztSchalter) {
	ids, err := j.c.Favorites.For(person)
	if err != nil || len(ids) == 0 {
		return nil, nil
	}
	states, err := j.c.HA.States(ctx)
	if err != nil {
		return nil, nil
	}
	byID := make(map[string]ha.State, len(states))
	for _, s := range states {
		byID[s.EntityID] = s
	}
	reg, _ := j.c.HA.CachedRegistry(ctx)
	for _, id := range ids {
		s, ok := byID[id]
		c := worte(card(s), s, sp, reg.TempUnit)
		if !ok || c == nil || reg.Hidden[id] {
			continue
		}
		withText(c, states, reg)
		name, _ := c["name"].(string)
		if a, _ := c["achtung"].(string); a != "" {
			out = append(out, jetztZeile{Art: "geraet", Text: name + ": " + a, Seite: c["page"].(string)})
		}
		if domain, _, _ := strings.Cut(id, "."); schalter == nil && schaltbar[domain] && s.State != "unavailable" {
			schalter = &jetztSchalter{EntityID: id, Name: name, An: s.State == "on"}
		}
	}
	return out, schalter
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

// brett is how many cards wait for an admin (as the Aufträge tile counts
// them, brett.Board.Offen) and the live line of the newest running one.
func (j jetzt) brett(ctx context.Context) (fragen int, laeuft *jetztZeile) {
	b, err := j.c.Brett.Board(ctx)
	if err != nil {
		return 0, nil
	}
	var neueste *brett.Karte
	for _, k := range b.Karten() {
		switch k.Stand {
		case "laeuft":
			if neueste == nil || k.Aktualisiert > neueste.Aktualisiert {
				neueste = &k
			}
		case "bereit", "fertig", "archiviert":
		default: // every other stand waits for him
			fragen++
		}
	}
	if neueste == nil {
		return fragen, nil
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
	return fragen, &jetztZeile{Art: "auftrag", Text: text, ID: neueste.ID}
}

// kalenderJetzt is the next waste pickup of today and tomorrow, and the
// next other entry: an appointment that has not ended, or a reminder due
// by tomorrow's end (an overdue one first).
func kalenderJetzt(ctx context.Context, cal *caldav.Client, now time.Time, loc *time.Location) (muell, termin *jetztZeile) {
	y, m, d := now.In(loc).Date()
	heute := time.Date(y, m, d, 0, 0, 0, 0, loc)
	bis := heute.AddDate(0, 0, 2)
	var es []caldav.Event
	var ts []caldav.Todo
	nebeneinander(ctx, []func(context.Context){
		func(c context.Context) { es, _ = cal.Events(c, heute, bis) },
		func(c context.Context) { ts, _ = cal.OpenTodos(c) },
	})
	slices.SortStableFunc(es, func(a, b caldav.Event) int { return a.Start.Compare(b.Start) })
	for _, e := range es {
		ende := e.End
		if ende.IsZero() {
			ende = e.Start
		}
		if !e.AllDay && ende.Before(now) { // over already
			continue
		}
		titel := einzeilig(e.Summary)
		if muellWort.MatchString(e.CalendarName) || muellWort.MatchString(e.Summary) {
			if muell == nil {
				muell = &jetztZeile{Art: "muell", Text: tagWort(e.Start, heute, loc) + ": " + titel, Seite: "/kalender"}
			}
			continue
		}
		if termin == nil {
			wann := tagWort(e.Start, heute, loc)
			if !e.AllDay {
				wann += " " + e.Start.In(loc).Format("15:04")
			}
			termin = &jetztZeile{Art: "kalender", Text: wann + ": " + titel, Seite: "/kalender"}
		}
	}
	for _, t := range ts {
		if t.Due.IsZero() || !t.Due.Before(bis) {
			continue
		}
		if t.Due.Before(heute) || !t.DueAllDay && t.Due.Before(now) {
			return muell, &jetztZeile{Art: "kalender", Text: "Überfällig: " + einzeilig(t.Summary), Seite: "/kalender"}
		}
	}
	return muell, termin
}

// tagWort is „Heute“ or „Morgen“ for t, by the house's calendar.
func tagWort(t, heute time.Time, loc *time.Location) string {
	if t.In(loc).Before(heute.AddDate(0, 0, 1)) {
		return "Heute"
	}
	return "Morgen"
}

// einzeilig is a title on one line, at most 60 characters.
func einzeilig(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 60 {
		return string(r[:59]) + "…"
	}
	if s == "" {
		return "(ohne Titel)"
	}
	return s
}
