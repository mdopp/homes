package pages

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/texte"
)

// The guest's page as the app's own screen (owner 2026-12-26: „ja“ to the
// app for guests): the same address, link and rules, asked for with Accept:
// application/json. Who the guest is stays the cookie; the app keeps it. The
// app reads stand and fehler, so the code is always 200.
type gastAntwort struct {
	Stand  string    `json:"stand"` // name | wartet | drin | zu
	Titel  string    `json:"titel"`
	Text   string    `json:"text"`
	Karten []fdKarte `json:"karten"`
	Fehler string    `json:"fehler"` // why what was just asked did not happen
	// The same as Karten, for the app's own tiles and covers (owner 2026-12-26:
	// „eher wie das Original“).
	Raeume []gastRaum     `json:"raeume,omitempty"`
	Musik  *gastMusikWahl `json:"musik,omitempty"`
}

type gastRaum struct {
	Room  string           `json:"room"`
	Cards []map[string]any `json:"cards"`
}

// gastMusikWahl is what may be played (Tun and Wert as the form takes them), and where.
type gastMusikWahl struct {
	Boxen []gastBox    `json:"boxen"`
	Wahl  []gastStueck `json:"wahl"`
	// What of it plays, for the player's screen (ADR 0007 §10).
	Spielt *gastSpielt `json:"spielt,omitempty"`
}

type gastBox struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Spielt bool   `json:"spielt"`
}

type gastStueck struct {
	Name string `json:"name"`
	Text string `json:"text,omitempty"`
	Bild string `json:"bild,omitempty"`
	// The covers of a playlist, below this address.
	Bilder []string `json:"bilder,omitempty"`
	Tun    string   `json:"tun"`
	Wert   string   `json:"wert"`
}

const gastJSON = "application/json"

// gastInApp: r is the app's.
func gastInApp(r *http.Request) bool { return r.Header.Get("Accept") == gastJSON }

func gastSagen(w http.ResponseWriter, a gastAntwort) {
	if a.Karten == nil {
		a.Karten = []fdKarte{}
	}
	fdSagen(w, http.StatusOK, a)
}

// gastKnoepfe are a's buttons; the thing is its Name, what a button chooses its Wert.
func gastKnoepfe(as ...*cards.Action) (out []fdKnopf) {
	for _, a := range as {
		if a == nil {
			continue
		}
		wort := a.Label
		if a.Switch {
			wort = map[bool]string{true: "Ausschalten", false: "Einschalten"}[a.On]
		}
		out = append(out, fdKnopf{Wort: wort, Tun: a.Do, Name: a.Entity})
	}
	return out
}

// gastTeile are the page's cards as rows with buttons.
func gastTeile(karten []cards.Card) []fdKarte {
	out := make([]fdKarte, 0, len(karten)+1)
	for _, c := range karten {
		k := fdKarte{Titel: c.Title}
		for _, z := range c.Rows {
			k.Zeilen = append(k.Zeilen, fdZeile{Titel: z.Text, Text: z.Detail, Knoepfe: gastKnoepfe(append([]*cards.Action{z.Action}, z.Also...)...)})
		}
		out = append(out, k)
	}
	return out
}

// gastRaeume are the guest's things as the app's device cards; no speaker where
// the guest chooses music (mitMusik): there it is picked and steered.
func gastRaeume(sp texte.Sprache, dinge []gastRaumDinge, unit string, mitMusik bool) (out []gastRaum) {
	for _, d := range dinge {
		raum := gastRaum{Room: roomTitle(d.raum)}
		for _, s := range d.dinge {
			if mitMusik && strings.HasPrefix(s.EntityID, "media_player.") {
				continue
			}
			if c := napi.GastKarte(s, sp, unit, false); c != nil {
				raum.Cards = append(raum.Cards, c)
			}
		}
		if len(raum.Cards) > 0 {
			out = append(out, raum)
		}
	}
	return out
}

// teile is the choice of music: one row per speaker, and as the app's covers.
func (m *GastMusik) teile(ctx context.Context, sp texte.Sprache, reg ha.Registry, e gast.Einladung) ([]fdKarte, *gastMusikWahl) {
	boxen, ss := m.auswahl(ctx, reg, e)
	if len(boxen) == 0 {
		return nil, nil
	}
	wahl := &gastMusikWahl{Spielt: m.spielt(ctx, e, boxen)}
	cover := m.cover(ctx, e)
	for _, l := range e.Musik.Listen {
		s := gastStueck{Name: l.Name, Tun: gastListe, Wert: l.ID}
		for _, a := range cover[l.ID][:min(len(cover[l.ID]), gastCoverZahl)] {
			s.Bilder = append(s.Bilder, gastBildWeg+a)
		}
		wahl.Wahl = append(wahl.Wahl, s)
	}
	for _, s := range ss {
		wahl.Wahl = append(wahl.Wahl, gastStueck{Name: s.Name, Text: s.Text, Bild: s.Bild, Tun: gastSender, Wert: s.URL})
	}
	for _, x := range boxen {
		wahl.Boxen = append(wahl.Boxen, gastBox{x.ID, x.Name, x.Spielt})
	}
	k := fdKarte{Titel: sp.T("gast.musik")}
	for _, x := range boxen {
		z := fdZeile{Titel: fmt.Sprintf(sp.T("gast.musik.auf"), x.Name)}
		for _, s := range ss {
			z.Knoepfe = append(z.Knoepfe, fdKnopf{Wort: s.Name, Tun: gastSender, Name: x.ID, Wert: s.URL})
		}
		for _, l := range e.Musik.Listen {
			z.Knoepfe = append(z.Knoepfe, fdKnopf{Wort: l.Name, Tun: gastListe, Name: x.ID, Wert: l.ID})
		}
		k.Zeilen = append(k.Zeilen, z)
	}
	return []fdKarte{k}, wahl
}
