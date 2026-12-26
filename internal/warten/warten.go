// Package warten is what goes on only when a person says so, one truth for
// every place that counts it (owner 2026-12-11: „Ein Frontend muss immer
// konsistent sein!“; 2026-12-22: „nur noch eine Stelle“). The orange number
// of Start's row „Für dich“, the page, the app's badge, its notification
// (/napi/jetzt) and /napi/wartet all say Fuer's, never one of their own; the
// tile „Werkstatt“ says only what runs there.
//
// For an admin that is: Laib's open Inbox entries (a decision), the
// Auftragsbrett's cards that ask her (a question), do not get any further (a
// failure, or stopped with a report and no question) or wait for her check,
// a visitor asking for access, a wish for a tag's automation. A card that
// talks an Inbox entry through counts once, as the entry; the standing card
// „Wissen“ only while it asks. Another person has none of these (they are
// the admins', laib ADR 0038 §2): her number is 0. What a person can set up
// or do when she has time is the page's second part and has no number.
package warten

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/tagaktion"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/zugang"
)

// The kinds of what waits, in the list's order.
const (
	Entscheidung = "entscheidung" // an entry in Laib's Inbox
	Frage        = "frage"        // a card of the Auftragsbrett that asks
	Fehler       = "fehler"       // a card that failed
	Pruefung     = "pruefung"     // a card that waits for the check
	Anfrage      = "anfrage"      // a visitor asking for access, a wish for a tag's automation
)

// arten are the kinds in the page's order; their words are the catalog's fuer-dich.<kind>.1 and .n.
var arten = []string{Entscheidung, Frage, Fehler, Pruefung, Anfrage}

// GastVor begins the id of a guest who waits: gast-<invitation>.<person>.
const GastVor = "gast-"

// Pfad is the list's page in Homes.
const Pfad = "/fuer-dich"

type (
	// Stand is what waits for one person: the number, its parts in words,
	// and exactly the items it counts, each with where it is opened.
	Stand struct {
		Anzahl    int       `json:"anzahl"`
		Satz      string    `json:"satz,omitempty"` // „1 Freigabe · 2 Aufträge fragen dich“; "" at 0
		Teile     []Teil    `json:"teile"`
		Eintraege []Eintrag `json:"eintraege"`
		Stumm     []string  `json:"stumm,omitempty"` // a source that did not answer, in a sentence: its items are missing
	}
	// Teil is one kind's count in words.
	Teil struct {
		Art    string `json:"art"`
		Anzahl int    `json:"anzahl"`
		Text   string `json:"text"`
	}
	// Eintrag is one thing that waits: its kind, its id at its source, its
	// title, why it waits, and the whole address that opens it.
	Eintrag struct {
		Art   string `json:"art"`
		ID    string `json:"id"`
		Titel string `json:"titel"`
		Warum string `json:"warum,omitempty"`
		Mehr  string `json:"mehr,omitempty"` // the worker's report behind it, folded
		Link  string `json:"link,omitempty"`
	}
)

// Quellen are where Homes reads what waits; a nil one has nothing.
type Quellen struct {
	Laib     *laib.Client
	Brett    *brett.Client // nil also while the Aufträge are switched off
	Zugang   *zugang.Store
	Gaeste   *gast.Buch // guests who said a name and wait for a yes (ADR 0007)
	Tags     *tagaktion.Dienst
	HA       *ha.Client // a robot vacuum's care parts; nil: none
	LaibURL  string     // Laib's page: an entry's link
	HomesURL string     // Homes' address: a card's App Link, a request's page
}

// Wait is how long Fuer waits for any one backend.
var Wait = 3 * time.Second

// Fuer is what waits for person, in sp; admin says whether she is one of the
// box's admins. The one function every surface asks.
func (q *Quellen) Fuer(ctx context.Context, sp texte.Sprache, person string, admin bool) Stand {
	out := Stand{Teile: []Teil{}, Eintraege: []Eintrag{}}
	if q == nil || person == "" || !admin {
		return out
	}
	var inbox []laib.Proposal
	var board *brett.Board
	var ierr, berr error
	var reads []func(context.Context)
	if q.Laib != nil {
		reads = append(reads, func(ctx context.Context) { inbox, ierr = q.Laib.Inbox(ctx) })
	}
	if q.Brett != nil {
		reads = append(reads, func(ctx context.Context) {
			b, err := q.Brett.Board(ctx)
			board, berr = &b, err
		})
	}
	nebeneinander(ctx, reads)
	offen := map[int]bool{}
	if ierr != nil {
		protokoll.Printf("homes: wartet: inbox: %v", ierr)
		out.Stumm = append(out.Stumm, sp.T("fuer-dich.stumm.inbox"))
	}
	for _, p := range inbox {
		if p.Status != "" && p.Status != "open" {
			continue
		}
		offen[p.ID] = true
		out.Eintraege = append(out.Eintraege, Eintrag{Art: Entscheidung, ID: strconv.Itoa(p.ID), Titel: p.Titel(),
			Warum: sp.T("fuer-dich.warum.entscheidung"), Link: q.laib("/inbox#" + strconv.Itoa(p.ID))})
	}
	if berr != nil {
		protokoll.Printf("homes: wartet: board: %v", berr)
		out.Stumm = append(out.Stumm, sp.T("fuer-dich.stumm.brett"))
	} else if board != nil {
		out.Eintraege = append(out.Eintraege, q.karten(ctx, sp, *board, offen)...)
	}
	out.Eintraege = append(out.Eintraege, q.anfragen(sp)...)
	slices.SortStableFunc(out.Eintraege, func(a, b Eintrag) int { return rang(a) - rang(b) })
	return zaehlen(sp, out)
}

// Kennung is what waits for an admin as one word that changes when any of
// it does; false when a source did not answer.
func (q *Quellen) Kennung(ctx context.Context) (string, bool) {
	s := q.Fuer(ctx, "de", "admin", true)
	var b strings.Builder
	for _, e := range s.Eintraege {
		b.WriteString(e.Art + " " + e.ID + "\n")
	}
	return b.String(), len(s.Stumm) == 0
}

// zaehlen sets the number, the parts and the sentence from the items.
func zaehlen(sp texte.Sprache, s Stand) Stand {
	var satz []string
	for _, art := range arten {
		n := 0
		for _, e := range s.Eintraege {
			if e.Art == art {
				n++
			}
		}
		if n == 0 {
			continue
		}
		text := sp.T(texte.ID("fuer-dich." + art + ".1"))
		if n > 1 {
			text = fmt.Sprintf(sp.T(texte.ID("fuer-dich."+art+".n")), n)
		}
		s.Teile = append(s.Teile, Teil{Art: art, Anzahl: n, Text: text})
		satz = append(satz, text)
		s.Anzahl += n
	}
	s.Satz = strings.Join(satz, " · ")
	return s
}

// Zahl is a part's count, 0 without it.
func (s Stand) Zahl(art string) int {
	for _, t := range s.Teile {
		if t.Art == art {
			return t.Anzahl
		}
	}
	return 0
}

// rang is the kinds' order; a guest who stands there waiting comes first.
func rang(e Eintrag) int {
	if strings.HasPrefix(e.ID, GastVor) {
		return -1
	}
	return slices.Index(arten, e.Art)
}

// art is what a card's stand means for the admin, "" while it does not
// wait for him (it runs, waits for a worker, is in Besprechung — his own
// draft, which nobody waits on — or is done).
func art(stand string) string {
	return map[string]string{"rueckfrage": Frage, "blockiert": Fehler, "pruefung": Pruefung}[stand]
}

// maxKarten caps the cards read whole for their question.
const maxKarten = 20

// karten are the board's cards that wait for him, each read whole for its
// exact stand and its question (the worker's last line, the failure's
// sentence); a card that talks an open Inbox entry through is that entry.
func (q *Quellen) karten(ctx context.Context, sp texte.Sprache, b brett.Board, offen map[int]bool) []Eintrag {
	var ks []brett.Karte
	for _, col := range b.Columns {
		for _, t := range col.Tasks {
			if k := brett.Aus(t); art(k.Stand) != "" && !offen[t.Inbox()] && len(ks) < maxKarten {
				ks = append(ks, k)
			}
		}
	}
	reads := make([]func(context.Context), len(ks))
	for i := range ks {
		reads[i] = func(ctx context.Context) {
			if s, err := q.Brett.Task(ctx, ks[i].ID); err == nil {
				ks[i] = s.Karte()
				if ks[i].Ruht { // the standing card „Wissen“ waits only while it asks
					ks[i].Stand = ""
				}
			}
		}
	}
	nebeneinander(ctx, reads)
	var out []Eintrag
	for _, k := range ks {
		a := art(k.Stand)
		if a == "" { // the card's own word says it no longer waits
			continue
		}
		e := Eintrag{Art: a, ID: k.ID, Titel: k.Titel, Warum: warum(sp, k), Link: q.homes("/auftraege/" + k.ID)}
		if a == Fehler {
			e.Warum, e.Mehr = sp.T("fuer-dich.warum.fehler"), bericht(k)
		}
		out = append(out, e)
	}
	return out
}

// warum is a card's question in one line; for the others what it is about.
func warum(sp texte.Sprache, k brett.Karte) string {
	if b := bericht(k); b != "" && art(k.Stand) == Frage {
		return kurz(b)
	}
	return sp.T(texte.ID("fuer-dich.warum." + art(k.Stand)))
}

// bericht is a failed run's sentence, else the last thing said on the card
// by anyone but him; "" for nothing.
func bericht(k brett.Karte) string {
	if k.Grund != nil && *k.Grund != "" {
		return *k.Grund
	}
	for i := len(k.Verlauf) - 1; i >= 0; i-- {
		if v := k.Verlauf[i]; v.Von != "du" && strings.TrimSpace(v.Text) != "" {
			return strings.TrimSpace(v.Text)
		}
	}
	return ""
}

// kurz is s in one line of at most 160 characters.
func kurz(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 160 {
		return strings.TrimSpace(string(r[:159])) + "…"
	}
	return s
}

// anfragen are Homes' own: a visitor asking for access, a guest at the link, a wish for a tag's automation.
func (q *Quellen) anfragen(sp texte.Sprache) (out []Eintrag) {
	if q.Zugang != nil {
		as, err := q.Zugang.Offen()
		if err != nil {
			protokoll.Printf("homes: wartet: zugang: %v", err)
		}
		for _, a := range as {
			out = append(out, Eintrag{Art: Anfrage, ID: "zugang-" + a.ID, Titel: fmt.Sprintf(sp.T(texte.ZugangAnfrage), cmp.Or(a.Name, "?")),
				Warum: cmp.Or(a.Kontakt, sp.T("fuer-dich.warum.zugang")), Link: q.homes("/zugang")})
		}
	}
	if q.Gaeste != nil {
		es, err := q.Gaeste.Alle()
		if err != nil {
			protokoll.Printf("homes: wartet: gaeste: %v", err)
		}
		for _, e := range es {
			for _, p := range e.Leute {
				if p.Wartet() && e.Gilt(time.Now()) {
					out = append(out, Eintrag{Art: Anfrage, ID: GastVor + e.ID + "." + p.ID, Titel: fmt.Sprintf(sp.T("fuer-dich.gast"), p.Name),
						Warum: sp.T("fuer-dich.warum.gast"), Link: q.homes("/box/gaeste")})
				}
			}
		}
	}
	for _, f := range q.Tags.Offen() {
		out = append(out, Eintrag{Art: Anfrage, ID: "tag-" + f.ID, Titel: f.Text,
			Warum: sp.T("fuer-dich.warum.tag"), Link: q.homes("/tag/freigabe/" + f.ID)})
	}
	return out
}

// Pflege are the robot vacuums' care parts under sauger.Tauschen, for „Wenn
// du mal Zeit hast“: „Robert: Filter tauschen“, leading to the vacuum's
// page; HA not answering leaves them out (its next read brings them).
func (q *Quellen) Pflege(ctx context.Context, sp texte.Sprache) (out []Eintrag) {
	if q == nil || q.HA == nil {
		return nil
	}
	states, err := q.HA.States(ctx)
	if err != nil {
		protokoll.Printf("homes: wartet: home assistant: %v", err)
		return nil
	}
	reg, _ := q.HA.CachedRegistry(ctx)
	for _, v := range sauger.Find(sp, states, reg, time.Now()) {
		for _, t := range v.Bald() {
			out = append(out, Eintrag{ID: "pflege-" + t.Entity, Titel: v.Name() + ": " + fmt.Sprintf(sp.T(texte.SaugerTauschen), t.Name),
				Warum: fmt.Sprintf(sp.T(texte.SaugerNoch), t.Prozent) + " " + sp.T(texte.SaugerPflegeHinweis), Link: q.homes(cards.ThingPage(v.Vacuum.EntityID))})
		}
	}
	return out
}

func (q *Quellen) laib(pfad string) string {
	if q.LaibURL == "" {
		return ""
	}
	return strings.TrimRight(q.LaibURL, "/") + pfad
}

func (q *Quellen) homes(pfad string) string { return strings.TrimRight(q.HomesURL, "/") + pfad }

// nebeneinander runs reads side by side, each within Wait.
func nebeneinander(ctx context.Context, reads []func(context.Context)) {
	var wg sync.WaitGroup
	for _, f := range reads {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, cancel := context.WithTimeout(ctx, Wait)
			defer cancel()
			f(c)
		}()
	}
	wg.Wait()
}
