package pages

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// „Einladen“ as the app's own screen (owner 2026-12-26), admins only: the
// page's invitations with their buttons and what its form offers. A new
// account is not here: the app's token works from outside without the second
// factor, the page /box/personen does not (homes ADR 0007 §8).
type (
	gaAntwort struct {
		Karten []fdKarte  `json:"karten"`          // one per open invitation, its people in it; what is over, folded
		Raeume []gaRaum   `json:"raeume"`          // what the form offers
		Musik  []gastWahl `json:"musik,omitempty"` //
		Bis    string     `json:"bis"`             // the last day a new one has at first
		Stumm  []string   `json:"stumm,omitempty"` // why something is missing
		Satz   string     `json:"satz,omitempty"`  // what the button did
		Link   string     `json:"link,omitempty"`  // a new link, only in this answer
	}
	gaRaum struct {
		Name  string   `json:"name"`
		Wert  string   `json:"wert,omitempty"`  // for „raum“; none: only its things
		Alles string   `json:"alles,omitempty"` // „Alles in Küche, …“
		Dinge []gaDing `json:"dinge"`
	}
	gaDing struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	// gaFrage is a button (tun, name) or „neu“ with the form's fields.
	gaFrage struct {
		Tun    string   `json:"tun"`
		Name   string   `json:"name"`
		Raum   []string `json:"raum"`
		Geraet []string `json:"geraet"`
		Musik  []string `json:"musik"`
		Liste  []string `json:"liste"`
		Bis    string   `json:"bis"` // YYYY-MM-DD; "": until ended
	}
)

// GaesteApp answers GET and POST /napi/gaeste for the device's person.
func GaesteApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		r = alsPerson(r, cfg, person)
		if !cfg.Einrichtung.IstAdmin(person) {
			fdSagen(w, http.StatusForbidden, map[string]string{"fehler": "Gäste einladen können nur die Admins der Box."})
			return
		}
		satz, link := "", ""
		if r.Method == http.MethodPost {
			var f gaFrage
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&f) != nil || f.Tun != "neu" && !slices.Contains(gaesteTaten, f.Tun) {
				fdSagen(w, http.StatusBadRequest, map[string]string{"fehler": "Das geht hier nicht."})
				return
			}
			var nein texte.ID
			if f.Tun == "neu" {
				v := url.Values{"name": {f.Name}, "raum": f.Raum, "geraet": f.Geraet, "musik": f.Musik, "liste": f.Liste, "bis": {f.Bis}}
				if f.Bis == "" {
					v.Set("dauer", "immer")
				}
				link, satz, nein = gastAnlegen(r, cfg, v)
			} else {
				satz, link, nein = gaesteTat(r, cfg, f.Tun, f.Name)
			}
			if nein != "" {
				fdSagen(w, http.StatusConflict, map[string]string{"fehler": texte.Von(r).T(nein)})
				return
			}
		}
		out := gaesteLesen(r, cfg)
		out.Satz, out.Link = satz, link
		fdSagen(w, http.StatusOK, out)
	}
}

func gaesteLesen(r *http.Request, cfg StartConfig) gaAntwort {
	sp := texte.Von(r)
	now, loc := cfg.clock()
	var (
		states []ha.State
		reg    ha.Registry
		ok     bool
		haErr  error
		alle   []gast.Einladung
		gErr   error
	)
	out := gaAntwort{Karten: []fdKarte{}, Raeume: []gaRaum{}, Bis: now.AddDate(0, 0, gaesteTage).Format(time.DateOnly)}
	fetch(r, func(ctx context.Context) { states, haErr = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) },
		func(context.Context) { alle, gErr = cfg.Gaeste.Alle() },
		func(ctx context.Context) { out.Musik = cfg.GastMusik.angebot(ctx, sp, r.Header.Get("Remote-User")) })
	logErrs("gaeste", map[string]error{"home assistant": haErr, "invitations": gErr})
	if gErr != nil {
		out.Stumm = append(out.Stumm, sp.T("gaeste.liste-weg"))
	}
	var vorbei []fdZeile
	for _, e := range alle {
		row := gaesteEinladung(sp, e, now, loc)
		if !e.Gilt(now) {
			vorbei = append(vorbei, gaZeile(row))
			continue
		}
		k := fdKarte{Titel: row.Text}
		row.Text = ""
		k.Zeilen = append(k.Zeilen, gaZeile(row))
		for _, p := range e.Leute {
			k.Zeilen = append(k.Zeilen, gaZeile(gaestePerson(sp, e, p, true, loc)))
		}
		out.Karten = append(out.Karten, k)
	}
	if len(vorbei) > 0 {
		out.Karten = append(out.Karten, fdKarte{Titel: sp.T("gaeste.vorbei"), Zu: true, Zeilen: vorbei})
	}
	if haErr != nil || !ok {
		out.Stumm = append(out.Stumm, sp.T("gaeste.ha-weg"))
		return out
	}
	for _, x := range gaesteRaeume(cfg.allAsSeen(states), reg) {
		g := gaRaum{Name: roomTitle(x.name), Wert: x.name}
		if x.name != "" {
			g.Alles = fmt.Sprintf(sp.T("gaeste.raum"), x.name)
		}
		for _, s := range x.dinge {
			g.Dinge = append(g.Dinge, gaDing{s.EntityID, friendly(s)})
		}
		out.Raeume = append(out.Raeume, g)
	}
	return out
}

// gaZeile is a row of the page's list as the app draws it.
func gaZeile(row cards.Row) fdZeile {
	z := fdZeile{Titel: row.Text, Text: row.Detail}
	if row.Action == nil {
		return z
	}
	for i, a := range append([]*cards.Action{row.Action}, row.Also...) {
		k := fdKnopf{Wort: a.Label, Laeuft: a.Laeuft, Tun: a.Do, Name: a.Entity, Haupt: i == 0 && a.Do == "herein"}
		if a.Frage != nil {
			k.Frage = a.Frage.Text
		}
		z.Knoepfe = append(z.Knoepfe, k)
	}
	return z
}
