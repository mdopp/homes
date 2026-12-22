// Package warten is what waits for a person, one truth for every place that
// counts it (owner 2026-12-11: „Die App sagt mir in der Übersicht, dass 3
// Dinge auf mich warten … aber wo und welche … finde ich nirgends. … Ein
// Frontend muss immer konsistent sein!“). The app's badge and its
// notification (/napi/jetzt), Start's row, the list /wartet and
// /napi/wartet all say Fuer's number and its parts, never one of their own.
//
// What waits for a person is what nobody else moves on until she does: for
// an admin, Laib's open Inbox entries (a decision), the Auftragsbrett's
// cards that ask her (a question), failed (a failure) or wait for her check
// (a review), a visitor asking for access, a wish for a tag's automation
// and a robot vacuum's care part to replace (owner 2026-12-15). A card that talks an Inbox entry through counts once, as
// the entry. Another person has none of these (they are the admins', laib
// ADR 0038 §2): her number is 0, and nothing shows. Deine Aufgaben is a
// different thing — what she can set up or do — and says so in its words.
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
	Pflege       = "pflege"       // a robot vacuum's care part to replace soon (owner 2026-12-15)
)

// arten are the kinds in order, each part's words for one and for more.
var arten = []struct{ art, eins, mehr string }{
	{Entscheidung, "1 Entscheidung in der Inbox", "%d Entscheidungen in der Inbox"},
	{Frage, "1 Frage auf dem Auftragsbrett", "%d Fragen auf dem Auftragsbrett"},
	{Fehler, "1 gescheiterter Auftrag", "%d gescheiterte Aufträge"},
	{Pruefung, "1 Auftrag zum Prüfen", "%d Aufträge zum Prüfen"},
	{Anfrage, "1 Anfrage in Homes", "%d Anfragen in Homes"},
	{Pflege, "1 Teil zum Tauschen", "%d Teile zum Tauschen"},
}

// Pfad is the list's page in Homes.
const Pfad = "/wartet"

type (
	// Stand is what waits for one person: the number, its parts in words,
	// and exactly the items it counts, each with where it is opened.
	Stand struct {
		Anzahl    int       `json:"anzahl"`
		Satz      string    `json:"satz,omitempty"` // „1 Entscheidung in der Inbox · 2 Fragen auf dem Auftragsbrett“; "" at 0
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
		Link  string `json:"link,omitempty"`
	}
)

// Quellen are where Homes reads what waits; a nil one has nothing.
type Quellen struct {
	Laib     *laib.Client
	Brett    *brett.Client // nil also while the Aufträge are switched off
	Zugang   *zugang.Store
	Tags     *tagaktion.Dienst
	HA       *ha.Client // a robot vacuum's care parts; nil: none
	LaibURL  string     // Laib's page: an entry's link
	HomesURL string     // Homes' address: a card's App Link, a request's page
}

// Wait is how long Fuer waits for any one backend.
var Wait = 3 * time.Second

// Satzteile are the sentences for a source that did not answer.
const (
	SagtInboxStumm = "Laibs Inbox hat nicht geantwortet: was dort wartet, fehlt hier."
	SagtBrettStumm = "Das Auftragsbrett hat nicht geantwortet: was dort wartet, fehlt hier."
)

// Fuer is what waits for person; admin says whether she is one of the
// box's admins. The one function every surface asks.
func (q *Quellen) Fuer(ctx context.Context, person string, admin bool) Stand {
	out := Stand{Teile: []Teil{}, Eintraege: []Eintrag{}}
	if q == nil || person == "" || !admin {
		return out
	}
	var inbox []laib.Proposal
	var board *brett.Board
	var ierr, berr error
	var pflege []Eintrag
	var reads []func(context.Context)
	if q.HA != nil {
		reads = append(reads, func(ctx context.Context) { pflege = q.pflege(ctx) })
	}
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
		out.Stumm = append(out.Stumm, SagtInboxStumm)
	}
	for _, p := range inbox {
		if p.Status != "" && p.Status != "open" {
			continue
		}
		offen[p.ID] = true
		out.Eintraege = append(out.Eintraege, Eintrag{Art: Entscheidung, ID: strconv.Itoa(p.ID), Titel: p.Titel(),
			Warum: "Laib fragt, bevor es die Box ändert.", Link: q.laib("/inbox#" + strconv.Itoa(p.ID))})
	}
	if berr != nil {
		protokoll.Printf("homes: wartet: board: %v", berr)
		out.Stumm = append(out.Stumm, SagtBrettStumm)
	} else if board != nil {
		out.Eintraege = append(out.Eintraege, q.karten(ctx, *board, offen)...)
	}
	out.Eintraege = append(out.Eintraege, q.anfragen()...)
	out.Eintraege = append(out.Eintraege, pflege...)
	slices.SortStableFunc(out.Eintraege, func(a, b Eintrag) int { return rang(a.Art) - rang(b.Art) })
	return zaehlen(out)
}

// zaehlen sets the number, the parts and the sentence from the items.
func zaehlen(s Stand) Stand {
	var satz []string
	for _, a := range arten {
		n := 0
		for _, e := range s.Eintraege {
			if e.Art == a.art {
				n++
			}
		}
		if n == 0 {
			continue
		}
		text := a.eins
		if n > 1 {
			text = strings.Replace(a.mehr, "%d", strconv.Itoa(n), 1)
		}
		s.Teile = append(s.Teile, Teil{Art: a.art, Anzahl: n, Text: text})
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

func rang(art string) int {
	return slices.IndexFunc(arten, func(a struct{ art, eins, mehr string }) bool { return a.art == art })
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
func (q *Quellen) karten(ctx context.Context, b brett.Board, offen map[int]bool) []Eintrag {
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
				if s.Steht() { // the standing card „Wissen“ waits only while it asks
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
		out = append(out, Eintrag{Art: a, ID: k.ID, Titel: k.Titel, Warum: warum(k), Link: q.homes("/auftraege/" + k.ID)})
	}
	return out
}

// warum is a card's question, its failure or the check it waits for, in one line.
func warum(k brett.Karte) string {
	if k.Grund != nil && *k.Grund != "" {
		return kurz(*k.Grund)
	}
	for i := len(k.Verlauf) - 1; i >= 0; i-- {
		if v := k.Verlauf[i]; v.Von != "du" && strings.TrimSpace(v.Text) != "" {
			return kurz(v.Text)
		}
	}
	return map[string]string{Frage: "Der Auftrag fragt dich etwas.", Fehler: "Der Auftrag ist gescheitert.", Pruefung: "Der Auftrag wartet, dass du ihn prüfst."}[art(k.Stand)]
}

// kurz is s in one line of at most 160 characters.
func kurz(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 160 {
		return strings.TrimSpace(string(r[:159])) + "…"
	}
	return s
}

// anfragen are Homes' own: a visitor asking for access, a wish for a tag's automation.
func (q *Quellen) anfragen() (out []Eintrag) {
	if q.Zugang != nil {
		as, err := q.Zugang.Offen()
		if err != nil {
			protokoll.Printf("homes: wartet: zugang: %v", err)
		}
		for _, a := range as {
			out = append(out, Eintrag{Art: Anfrage, ID: "zugang-" + a.ID, Titel: fmt.Sprintf(texte.T(texte.ZugangAnfrage), cmp.Or(a.Name, "?")),
				Warum: cmp.Or(a.Kontakt, "Ja oder Nein sagt ein Admin."), Link: q.homes("/zugang")})
		}
	}
	for _, f := range q.Tags.Offen() {
		out = append(out, Eintrag{Art: Anfrage, ID: "tag-" + f.ID, Titel: f.Text,
			Warum: "Freigeben oder ablehnen; die erste Antwort eines Admins zählt.", Link: q.homes("/tag/freigabe/" + f.ID)})
	}
	return out
}

// pflege are the robot vacuums' care parts under sauger.Tauschen, each
// „Robert: Filter tauschen“, leading to the vacuum's page; HA not
// answering leaves them out (its next read brings them).
func (q *Quellen) pflege(ctx context.Context) (out []Eintrag) {
	states, err := q.HA.States(ctx)
	if err != nil {
		protokoll.Printf("homes: wartet: home assistant: %v", err)
		return nil
	}
	reg, _ := q.HA.CachedRegistry(ctx)
	for _, v := range sauger.Find("de", states, reg, time.Now()) {
		for _, t := range v.Bald() {
			out = append(out, Eintrag{Art: Pflege, ID: "pflege-" + t.Entity, Titel: v.Name() + ": " + fmt.Sprintf(texte.T(texte.SaugerTauschen), t.Name),
				Warum: fmt.Sprintf(texte.T(texte.SaugerNoch), t.Prozent) + " " + texte.T(texte.SaugerPflegeHinweis), Link: q.homes(cards.ThingPage(v.Vacuum.EntityID))})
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
