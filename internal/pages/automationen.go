package pages

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/automationen"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// AutomationenPath is the page of the house's automations.
const AutomationenPath = "/automationen"

// Automationen is the house's Home Assistant automations (owner
// 2026-12-15), one card per room (internal/automationen: its own area,
// else the one room of what it names), „Im ganzen Haus“ last: each one's
// name, when it last ran and its switch, which turns it on or off like a
// lamp (/schalten, package schalter's rule). Homes writes none: a new one
// is said, to the assistant (Sprechen, the Bote's Automat) or in the
// Werkstatt (homes ADR 0004 §3). Everyone's, as a device's page is: every
// person sees and switches the same.
func Automationen(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != AutomationenPath {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/raeume", "Alle Räume"}.write(w, r, cfg)
			return
		}
		if !showOnly(w, r, "Automationen") {
			return
		}
		if cfg.HA == nil {
			notSetHA.write(w, r, cfg, "Räume")
			return
		}
		sp := texte.Von(r)
		var states []ha.State
		var err error
		var reg ha.Registry
		fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, _ = cfg.HA.CachedRegistry(ctx) })
		var as []automationen.Automation
		if err == nil {
			as = automationen.Aus(states)
			fetch(r, func(ctx context.Context) { as = automationen.MitRaum(ctx, cfg.HA, as, reg) })
		} else {
			protokoll.Printf("homes: automationen page: %v", err)
		}
		b := familyHead(r, cfg, sp.T(texte.AutoTitel))
		b.WriteString(liveRefresh("seite", 120))
		b.WriteString("<h1>" + html.EscapeString(sp.T(texte.AutoTitel)) + "</h1>")
		switch {
		case err != nil:
			b.WriteString("<p class=k role=status>" + html.EscapeString(sp.T(texte.AutoStumm)) + "</p>")
		case len(as) == 0:
			b.WriteString("<p class=k>" + html.EscapeString(sp.T(texte.AutoKeineImHaus)) + "</p>")
		default:
			b.WriteString("<p class=k>" + html.EscapeString(sp.T(texte.AutoHinweis)) + "</p>")
			now, loc := cfg.clock()
			for _, c := range automationKarten(sp, as, now, loc) {
				b.WriteString(c.HTML())
			}
		}
		b.WriteString(automationNeu(sp))
		writePage(w, http.StatusOK, b)
	}
}

// automationKarten are the automations by room, rooms by name, „Im ganzen Haus“ last.
func automationKarten(sp texte.Sprache, as []automationen.Automation, now time.Time, loc *time.Location) []cards.Card {
	byRoom := map[string][]automationen.Automation{}
	for _, a := range as {
		byRoom[oneLine(a.Raum)] = append(byRoom[oneLine(a.Raum)], a)
	}
	names := make([]string, 0, len(byRoom))
	for n := range byRoom {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if (names[i] == "") != (names[j] == "") {
			return names[j] == ""
		}
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	out := make([]cards.Card, 0, len(names))
	for _, n := range names {
		c := cards.Card{Title: trimRunes(n, 60)}
		if n == "" {
			c.Title = sp.T(texte.AutoGanzesHaus)
		}
		for _, a := range byRoom[n] {
			c.Rows = append(c.Rows, automationZeile(sp, a, AutomationenPath+"#"+c.ID(), now, loc))
		}
		out = append(out, c)
	}
	return out
}

// automationZeile is one automation's row: its name, when it last ran,
// its switch (none while HA does not reach it).
func automationZeile(sp texte.Sprache, a automationen.Automation, back string, now time.Time, loc *time.Location) cards.Row {
	detail := sp.T(texte.AutoNie)
	if !a.Zuletzt.IsZero() {
		detail = fmt.Sprintf(sp.T(texte.AutoZuletzt), dayWord(a.Zuletzt, now, loc)+" "+a.Zuletzt.In(loc).Format("15:04"))
	}
	if a.Weg {
		return cards.Row{Text: trimRunes(a.Name, 80), Detail: sp.T(texte.ZustandNichtErreichbar), Warn: true}
	}
	if !a.An {
		detail = sp.T(texte.AutoAus) + " · " + detail
	}
	return cards.Row{Text: trimRunes(a.Name, 80), Detail: detail, Action: &cards.Action{Label: a.Name, Entity: a.Entity,
		Do: map[bool]string{true: "automation.turn_off", false: "automation.turn_on"}[a.An], Back: back, Switch: true, On: a.An}}
}

// automationNeu is how a new one comes: said to the assistant, on Sprechen.
func automationNeu(sp texte.Sprache) string {
	name := assistent.Name()
	return `<p class=k>` + html.EscapeString(fmt.Sprintf(sp.T(texte.AutoNeu), name)) + ` <a href=/sprechen>` +
		html.EscapeString(fmt.Sprintf(sp.T(texte.AutoSagen), name)) + `</a></p>`
}

// geraetAutomationen is a device page's card of the automations that use
// it (HA's search/related for the entity and its device), each with its
// switch, and the way to all of them; HA not saying is said, never „none“.
func geraetAutomationen(sp texte.Sprache, as []automationen.Automation, err error, back string, now time.Time, loc *time.Location) string {
	c := cards.Card{Title: sp.T(texte.AutoMitGeraet), Link: &cards.Link{Href: AutomationenPath, Text: sp.T(texte.AutoAlle)}}
	switch {
	case err != nil:
		c.Add(sp.T(texte.AutoGeraetStumm), "")
	case len(as) == 0:
		c.Add(sp.T(texte.AutoKeine), "")
	}
	for _, a := range as {
		c.Rows = append(c.Rows, automationZeile(sp, a, back, now, loc))
	}
	return c.HTML()
}
