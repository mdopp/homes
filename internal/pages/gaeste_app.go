package pages

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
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
		Karten []fdKarte `json:"karten"` // one per open invitation, its people in it; what is over, folded (the app before 4.1.47)
		gaListe
		Raeume []gaRaum   `json:"raeume"` // what the form offers
		Musik  []gastWahl `json:"musik,omitempty"`
		Stumm  []string   `json:"stumm,omitempty"` // why something is missing
		Satz   string     `json:"satz,omitempty"`  // what the button did
		Link   string     `json:"link,omitempty"`  // a new link, only in this answer
	}
	// gaListe is who visits, as „Kontakte“ shows it (owner 2026-12-28: once, not on a page beside it too).
	gaListe struct {
		Fragen      []fdZeile `json:"fragen,omitempty"`      // who waits for a yes
		Einladungen []gaOffen `json:"einladungen,omitempty"` // the open ones; none for who is no admin
		Vorbei      []fdZeile `json:"vorbei,omitempty"`
		Displays    *azListe  `json:"displays,omitempty"` // as GET /napi/anzeigen says them: one page has both (owner 2026-12-30)
	}
	// gaOffen is an open invitation: its one state, what it may, who is in.
	gaOffen struct {
		ID    string    `json:"id"`
		Name  string    `json:"name"`
		Text  string    `json:"text"`
		Darf  string    `json:"darf"`
		Dabei []fdZeile `json:"dabei,omitempty"`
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
		if cfg.Anzeigen != nil {
			d := azListe{Dosen: anzeigeDosen(r.Context(), cfg)}
			d.Raeume, _ = anzeigeRaeume(r.Context(), cfg)
			d.fuellen(r, cfg, person)
			out.Displays = &d
		}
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
	out := gaAntwort{Karten: []fdKarte{}, Raeume: []gaRaum{}}
	fetch(r, func(ctx context.Context) { states, haErr = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) },
		func(context.Context) { alle, gErr = cfg.Gaeste.Alle() },
		func(ctx context.Context) { out.Musik = cfg.GastMusik.angebot(ctx, sp, r.Header.Get("Remote-User")) })
	logErrs("gaeste", map[string]error{"home assistant": haErr, "invitations": gErr})
	if gErr != nil {
		out.Stumm = append(out.Stumm, sp.T("gaeste.liste-weg"))
	}
	out.gaListe = gaSortiert(sp, alle, now, loc)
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

// gaSortiert is alle as the app lists them.
func gaSortiert(sp texte.Sprache, alle []gast.Einladung, now time.Time, loc *time.Location) gaListe {
	l := gaListe{Einladungen: []gaOffen{}}
	for _, e := range alle {
		if !e.Gilt(now) {
			l.Vorbei = append(l.Vorbei, fdZeile{Titel: gaesteEinladung(sp, e, now, loc).Text, Text: fmt.Sprintf(sp.T("gaeste.bis-am"), texte.Tag(e.Ende().Add(-time.Second), now, loc))})
			continue
		}
		o, fragen := gaEinladung(sp, e, now, loc)
		l.Einladungen, l.Fragen = append(l.Einladungen, o), append(l.Fragen, fragen...)
	}
	return l
}

// gaEinladung is e as its own page, and who waits for a yes; who was sent out is in neither.
func gaEinladung(sp texte.Sprache, e gast.Einladung, now time.Time, loc *time.Location) (gaOffen, []fdZeile) {
	frist := sp.T("gaeste.frist.immer")
	if ende := e.Bis.Add(-time.Second); !e.Bis.IsZero() {
		switch vor := -texte.VorTagen(ende, now, loc); {
		case vor == 0:
			frist = sp.T("gaeste.frist.heute")
		case vor < 7:
			frist = fmt.Sprintf(sp.T("gaeste.frist.bis"), texte.Wochentage[ende.In(loc).Weekday()])
		default:
			frist = fmt.Sprintf(sp.T("gaeste.frist.bis"), ende.In(loc).Format("02.01."))
		}
	}
	stand := sp.T("gaeste.niemand")
	if n := gaesteDrin(e); n > 0 {
		stand = gaesteDabei(sp, n)
	}
	o := gaOffen{ID: e.ID, Name: cmp.Or(e.Name, sp.T("gaeste.ohne-name")), Text: capital(stand) + " · " + frist, Darf: capital(strings.Join(append(gaesteDarf(sp, e), frist), ", "))}
	var fragen []fdZeile
	for _, p := range e.Leute {
		z := gaZeile(gaestePerson(sp, e, p, true, loc))
		z.Text = fmt.Sprintf(sp.T("gaeste.person.seit"), texte.Tag(p.Seit, now, loc), p.Seit.In(loc).Format("15:04"))
		switch {
		case !p.Raus.IsZero():
		case p.Wartet():
			z.Text = fmt.Sprintf(sp.T("gaeste.person.wartet"), p.Seit.In(loc).Format("15:04"))
			z.Knoepfe[0].Wort, z.Knoepfe[1].Wort = sp.T("gaeste.ja"), sp.T("gaeste.nein")
			fragen = append(fragen, z)
		default:
			o.Dabei = append(o.Dabei, z)
		}
	}
	return o, fragen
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
