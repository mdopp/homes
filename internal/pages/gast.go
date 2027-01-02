package pages

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// GastPrefix is a guest's page, /gast/<token> (homes ADR 0007): no login
// (Laib's route lets the path past Authelia, and no proxy secret comes
// with it), only from the house's own network. It shows the house's name
// and exactly the things the invitation names, with the family pages'
// switches, and switches them through package schalter's rule after
// gast.Darf's; it reads the token, the address and the form, never a
// person's header.
const GastPrefix = "/gast/"

// How much one address may ask, and one invitation switch: a burst, then
// one each takt. The page fetches itself every gastAuffrischen seconds.
const (
	gastPro, gastTakt             = 60, time.Second
	gastSchaltPro, gastSchaltTakt = 20, 3 * time.Second
	gastAuffrischen               = 15
)

// gastDrossel holds the buckets: per address, and per invitation for its switches.
type gastDrossel struct {
	mu  sync.Mutex
	je  map[string]*eimer
	now func() time.Time
}

func (d *gastDrossel) darf(key string, cap float64, takt time.Duration) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.je) > 5000 {
		clear(d.je) // a full bucket again for everyone: at worst one more burst
	}
	e := cmp.Or(d.je[key], &eimer{})
	d.je[key] = e
	return e.nimm(d.now(), cap, takt)
}

// Gast serves /gast/<token>: GET the page, POST one switch (the page's
// own form: geraet and tun).
func Gast(cfg StartConfig) http.HandlerFunc {
	d := &gastDrossel{je: map[string]*eimer{}, now: time.Now}
	if cfg.Now != nil {
		d.now = cfg.Now
	}
	api := gastNapi(cfg, d)
	return func(w http.ResponseWriter, r *http.Request) {
		nonce := frageNonce()
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("Vary", "Accept")
		h.Set("Referrer-Policy", "no-referrer") // the token is in the address
		h.Set("X-Robots-Tag", "noindex, nofollow")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
		sp := texte.Von(r)
		token, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, GastPrefix), "/")
		post := r.Method == http.MethodPost
		if strings.HasPrefix(rest, gastNapiWeg) { // the app's screens, for a guest
			api(w, r, token)
			return
		}
		switch {
		case !d.darf("a "+anschluss(clientIP(r)), gastPro, gastTakt):
			h.Set("Retry-After", "60")
			gastHinweis(w, r, sp, nonce, http.StatusTooManyRequests, "gast.zu-viele", "")
			return
		case !daheim.Zuhause(r): // before the token: outside, the link says nothing about itself
			gastHinweis(w, r, sp, nonce, http.StatusForbidden, "gast.wlan", "gast.wlan.text")
			return
		case !post && r.Method != http.MethodGet && r.Method != http.MethodHead:
			h.Set("Allow", "GET, HEAD, POST")
			http.Error(w, sp.T("gast.nicht"), http.StatusMethodNotAllowed)
			return
		}
		if !post && geraetSeite(w, r, sp, nonce, token, rest, cfg) {
			return
		}
		r = r.WithContext(daheim.Erlaubt(r.Context())) // at home (above), and only what the invitation names (gastSchalten)
		e, p, err := gastWer(cfg.Gaeste, r, token)
		r = r.WithContext(daheim.Nur(r.Context(), gastGrenze(r.Context(), cfg, e)))
		drin := err == nil
		if errors.Is(err, errGastNeu) {
			err = nil
		}
		if errors.Is(err, gast.ErrRaus) {
			gastHinweis(w, r, sp, nonce, http.StatusForbidden, "gast.raus", "gast.raus.text")
			return
		}
		if errors.Is(err, gast.ErrWartet) {
			gastWartet(w, r, sp, p, nonce)
			return
		}
		if rest != "" && !(drin && !post && gastNeben(rest)) || r.URL.RawQuery != "" || cfg.HA == nil || err != nil {
			if err != nil && !errors.Is(err, gast.ErrWeg) && !errors.Is(err, gast.ErrVorbei) {
				protokoll.Printf("homes: gast: reading the invitations: %v", err)
			}
			gastHinweis(w, r, sp, nonce, http.StatusNotFound, "gast.abgelaufen", "gast.abgelaufen.text")
			return
		}
		if !drin {
			gastAnmelden(w, r, cfg, d, e, token, nonce)
			return
		}
		if rest != "" {
			gastNebenGeben(w, r, cfg, e, rest)
			return
		}
		if post {
			gastSchalten(w, r, cfg, d, e, p, token, nonce)
			return
		}
		gastSeite(w, r, cfg, e, p, token, nonce, "")
	}
}

// gastSchalten is one switch from the page itself (gastTun), or the music's. Logged with the invitation's id and name,
// noted in Laib's journal by its id only, counted on the invitation.
func gastSchalten(w http.ResponseWriter, r *http.Request, cfg StartConfig, d *gastDrossel, e gast.Einladung, p gast.Person, token, nonce string) {
	sp := texte.Von(r)
	say := func(code int, id texte.ID) {
		if r.Header.Get("X-Homes-Skript") != "" { // the page stays; the script says the sentence
			http.Error(w, sp.T(id), code)
			return
		}
		gastSeite(w, r, cfg, e, p, token, nonce, sp.T(id))
	}
	if herkunft(r) == andere {
		say(http.StatusForbidden, "gast.nicht")
		return
	}
	if !d.darf("e "+e.ID, gastSchaltPro, gastSchaltTakt) {
		w.Header().Set("Retry-After", "10")
		say(http.StatusTooManyRequests, "gast.zu-viele")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := r.ParseForm(); err != nil {
		say(http.StatusBadRequest, "gast.nicht")
		return
	}
	id, do := r.PostForm.Get("geraet"), r.PostForm.Get("tun")
	if do == gastSender || do == gastListe || do == gastSteuern {
		code, was := 0, texte.ID("")
		if wert := r.PostForm.Get("wert"); do == gastSteuern {
			code, was = gastBefehl(r, cfg, e, id, wert)
		} else {
			code, was = gastSpielen(r, cfg, e, p, id, do, wert)
		}
		if was != "" {
			say(code, was)
			return
		}
		gastFertig(w, r, cfg, e, p, token, nonce)
		return
	}
	do, data, ok := gastRegler(do, r.PostForm)
	if !ok {
		say(http.StatusBadRequest, "gast.nicht")
		return
	}
	if code, was := gastTun(r, cfg, e, p, id, do, data); was != "" {
		say(code, was)
		return
	}
	gastFertig(w, r, cfg, e, p, token, nonce)
}

// gastRegler is a slider's wert or a colour chip's farbe as the call's data, as
// the app sends it; !ok for one that does not belong to do.
func gastRegler(do string, form url.Values) (string, map[string]any, bool) {
	wert, given, ok := wertOf(form.Get("wert"))
	f, isFarbe := farbDaten(form.Get("farbe"))
	switch {
	case !ok, given && takesWert[do] == "", form.Get("farbe") != "" && (!isFarbe || given):
		return do, nil, false
	case given && do == "light.turn_on" && wert == 0:
		return "light.turn_off", nil, true
	case given:
		return do, map[string]any{takesWert[do]: float64(wert)}, true
	case !isFarbe:
		return do, nil, true
	}
	raw, _ := json.Marshal(f) // the chip's numbers as JSON has them (gast.Daten)
	f = nil
	return do, f, json.Unmarshal(raw, &f) == nil
}

// gastTun does do with data to id when gast.Darf and gast.Daten name them and the invitation the
// thing, which must be the guest's now (gastSieht), by schalter's rule, unconfirmed; the sentence
// why not ("": done). The page's switches and the app's (gast_napi.go).
func gastTun(r *http.Request, cfg StartConfig, e gast.Einladung, p gast.Person, id, do string, data map[string]any) (int, texte.ID) {
	domain, _, _ := strings.Cut(do, ".")
	var s ha.State
	var reg ha.Registry
	var err error
	if gast.Darf[do] && gast.Daten(do, data) && strings.HasPrefix(id, domain+".") && ha.EntityRE.MatchString(id) {
		fetch(r, func(ctx context.Context) { s, err = cfg.HA.State(ctx, id) }, func(ctx context.Context) { reg, _ = cfg.HA.CachedRegistry(ctx) })
		if err == nil && !gastSieht(s, reg, e) {
			err = &schalter.Refusal{Code: http.StatusForbidden, Reason: "not the guest's"}
		}
	} else {
		err = &schalter.Refusal{Code: http.StatusBadRequest, Reason: "not a guest's"}
	}
	said := ""
	if err == nil {
		hoehe, _ := number(data["position"])
		call, soll := cfg.asHA(id, do, int(hoehe)) // a cover wired the wrong way round (haus#64)
		if do == "cover.set_cover_position" {
			data = map[string]any{"position": soll}
		}
		said, err = schalter.Do(r.Context(), cfg.HA, id, call, data, false)
	}
	var no *schalter.Refusal
	switch {
	case errors.As(err, &no):
		protokoll.Printf("homes: gast %s refused %q on %q: %s", protokoll.Wort(e.ID), do, id, protokoll.Wort(no.Reason))
		return no.Code, "gast.nicht"
	case err != nil:
		protokoll.Printf("homes: gast %s: %s on %s: %v", protokoll.Wort(e.ID), protokoll.Wort(do), id, err)
		return http.StatusBadGateway, "gast.fehler"
	}
	protokoll.Printf("homes: gast %s (%q) switched %s on %s", protokoll.Wort(e.ID), e.Name, protokoll.Wort(do), id)
	cfg.Witness.Saw("gast-"+e.ID, do, id, said) // the journal names the invitation, not the guest
	if err := cfg.Gaeste.Benutzt(e.ID, p.ID); err != nil {
		protokoll.Printf("homes: gast %s: counting the switch: %v", protokoll.Wort(e.ID), err)
	}
	return 0, ""
}

// gastFertig follows a switch: back to the page, for the app its new state.
func gastFertig(w http.ResponseWriter, r *http.Request, cfg StartConfig, e gast.Einladung, p gast.Person, token, nonce string) {
	if gastInApp(r) {
		gastSeite(w, r, cfg, e, p, token, nonce, "")
		return
	}
	http.Redirect(w, r, GastPrefix+token, http.StatusSeeOther)
}

// gastSeite is the guest's page; problem, when set, is said above the
// things (a switch that did not happen, without script).
func gastSeite(w http.ResponseWriter, r *http.Request, cfg StartConfig, e gast.Einladung, p gast.Person, token, nonce, problem string) {
	sp := texte.Von(r)
	var (
		states []ha.State
		reg    ha.Registry
		ok     bool
		haErr  error
		ort    string
	)
	fetch(r, func(ctx context.Context) { states, haErr = cfg.HA.States(ctx) },
		func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) },
		func(ctx context.Context) { ort, _ = cfg.HA.Ortsname(ctx) })
	hallo, bei := fmt.Sprintf(sp.T("gast.hallo"), p.Name), sp.T("gast.bei.ohne")
	if ort != "" {
		bei = fmt.Sprintf(sp.T("gast.bei"), ort)
	}
	if !e.Bis.IsZero() {
		_, loc := cfg.clock()
		bei += " " + fmt.Sprintf(sp.T("gast.bis"), e.Bis.Add(-time.Second).In(loc).Format("02.01.2006"))
	}
	dinge := gastDinge(cfg.allAsSeen(states), reg, e)
	karten, stumm := gastKarten(sp, dinge, reg.TempUnit, GastPrefix+token), ""
	switch {
	case haErr != nil || !ok:
		logErrs("gast", map[string]error{"home assistant": haErr})
		karten, stumm = nil, sp.T("gast.weg")
	case len(karten) == 0:
		stumm = sp.T("gast.nichts")
	}
	if gastInApp(r) {
		a := gastAntwort{Stand: "drin", Titel: hallo, Text: bei, Karten: gastTeile(karten), Fehler: cmp.Or(problem, stumm)}
		if haErr == nil && ok {
			var musik []fdKarte
			musik, a.Musik = cfg.GastMusik.teile(r.Context(), sp, reg, e)
			a.Raeume = gastRaeume(sp, dinge, reg.TempUnit, a.Musik != nil)
			a.Karten = append(a.Karten, musik...)
		}
		gastSagen(w, a)
		return
	}
	b := gastKopf(sp, nonce, cmp.Or(ort, sp.T("gast.titel")))
	b.WriteString(gastOben + "<h1>" + html.EscapeString(hallo) + "</h1><p>" + html.EscapeString(bei) + "</p>" + refreshEvery(gastAuffrischen))
	for _, s := range []string{problem, stumm} {
		if s != "" {
			b.WriteString(`<div class=achtung role=alert><p>` + html.EscapeString(s) + `</p></div>`)
		}
	}
	if stumm == "" {
		b.WriteString(gastKacheln(sp, dinge, reg.TempUnit, GastPrefix+token, cfg.jetzt()))
	}
	if haErr == nil && ok {
		b.WriteString(cfg.GastMusik.karte(r.Context(), sp, reg, e, GastPrefix+token))
	}
	b.WriteString(`<p class="k nur">` + html.EscapeString(sp.T("gast.nur")) + `</p>` + gastApp(sp, r))
	writePage(w, http.StatusOK, b)
}

// gastRaumDinge are one room's things a guest may switch.
type gastRaumDinge struct {
	raum  string
	dinge []ha.State
}

// gastSieht: s is the guest's, by the invitation and as the family's Geräte
// lists things (raumDing, twinPlayers): not hidden, no Jellyfin session, a
// group only when the invitation names it.
func gastSieht(s ha.State, reg ha.Registry, e gast.Einladung) bool {
	_, gruppe := s.Attributes["entity_id"].([]any)
	return e.Erlaubt(s.EntityID, reg.Rooms[s.EntityID]) && gast.Geeignet(s) && !reg.Hidden[s.EntityID] &&
		reg.Platforms[s.EntityID] != "jellyfin" && !(gruppe && !slices.Contains(e.Geraete, s.EntityID))
}

// gastDinge are the invitation's things by room, as the family's Geräte: rooms by name, in one
// its lamps, blinds, players, switches, each by name, „Ohne Raum“ last; none that does not answer, and a speaker known in two ways
// once, as Music Assistant has it: there plays what the guest starts.
func gastDinge(states []ha.State, reg ha.Registry, e gast.Einladung) []gastRaumDinge {
	byRoom, schon := map[string][]ha.State{}, map[string]bool{}
	ma := func(s ha.State) int {
		if reg.Platforms[s.EntityID] == "music_assistant" {
			return 0
		}
		return 1
	}
	states = slices.Clone(states)
	slices.SortStableFunc(states, func(a, b ha.State) int { return ma(a) - ma(b) })
	for _, s := range states {
		room := oneLine(reg.Rooms[s.EntityID])
		if s.State == "unavailable" || !gastSieht(s, reg, e) {
			continue
		}
		if t := reg.Twins[s.EntityID]; t != "" && strings.HasPrefix(s.EntityID, "media_player.") {
			if schon[t] {
				continue
			}
			schon[t] = true
		}
		byRoom[room] = append(byRoom[room], s)
	}
	out := make([]gastRaumDinge, 0, len(byRoom))
	for n, dinge := range byRoom {
		slices.SortStableFunc(dinge, func(a, b ha.State) int {
			return cmp.Or(gastArt(a)-gastArt(b), strings.Compare(strings.ToLower(friendly(a)), strings.ToLower(friendly(b))))
		})
		out = append(out, gastRaumDinge{n, dinge})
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

// gastArt is where a thing stands in its room: roomKinds' order, a switch, which it has not, last.
func gastArt(s ha.State) int {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	if n, ok := roomKinds[domain]; ok {
		return n
	}
	return len(roomKinds)
}

// gastKarten are they as rows with buttons, for the app before its own
// screens (gastTeile): each with its state and only the buttons gast.Darf
// names; no link to a thing's page, no ☆, no slider.
func gastKarten(sp texte.Sprache, dinge []gastRaumDinge, unit, path string) []cards.Card {
	out := make([]cards.Card, 0, len(dinge))
	for _, d := range dinge {
		rows := make([]cards.Row, 0, len(d.dinge))
		for _, s := range d.dinge {
			rows = append(rows, gastZeile(sp, s, unit, path))
		}
		out = append(out, cards.Card{Title: roomTitle(d.raum), Rows: rows})
	}
	return out
}

func gastZeile(sp texte.Sprache, s ha.State, unit, path string) cards.Row {
	row := cards.Row{Text: friendly(s), Detail: geraetewort.Text(sp, s, unit)}
	switch domain, _, _ := strings.Cut(s.EntityID, "."); domain {
	case "light", "switch":
		row.Action = umschalten(s, path)
	case "cover":
		row.Also = coverButtons(s, path)
	case "media_player":
		row.Action, row.Also = playerButtons(s, path)
	}
	for _, a := range append([]*cards.Action{row.Action}, row.Also...) {
		if a != nil {
			a.Path, a.Back, a.Frage = path, "", nil
		}
	}
	if len(row.Also) == 0 {
		row.Also = nil // one button or none: the row's own line
	}
	return row
}

// gastKopf opens a guest's page: the house's look, the cards, the family
// pages' script under the page's nonce; no way to Start, no nav.
func gastKopf(sp texte.Sprache, nonce, title string) *strings.Builder {
	b := &strings.Builder{}
	b.WriteString("<!doctype html><html lang=" + string(sp) + "><meta charset=utf-8><meta name=viewport content='width=device-width,initial-scale=1,viewport-fit=cover'>" +
		"<meta name=color-scheme content='dark light'><meta name=robots content='noindex,nofollow'><title>" + html.EscapeString(title) + "</title>")
	b.WriteString(frame + cards.Style + homesStyle + strings.Replace(homesScript, "<script>", `<script nonce="`+nonce+`">`, 1))
	b.WriteString(`<style>.nur{margin-top:28px;font-size:.85rem}.gname input{display:block;width:100%;margin:6px 0 16px}.gname button{width:100%}.gmusik h3{margin:14px 0 6px;font-size:.9rem;color:var(--muted)}.gmusik form{display:flex;flex-wrap:wrap;gap:8px}.gmusik summary{min-height:44px;display:flex;align-items:center;font-weight:600}</style>`)
	return b
}

// gastHinweis is the page for a link that does not open here: its
// heading and, when set, the line under it.
func gastHinweis(w http.ResponseWriter, r *http.Request, sp texte.Sprache, nonce string, code int, title, text texte.ID) {
	if gastInApp(r) {
		a := gastAntwort{Stand: "zu", Titel: sp.T(title)}
		if text != "" {
			a.Text = sp.T(text)
		}
		gastSagen(w, a)
		return
	}
	b := gastKopf(sp, nonce, sp.T(title))
	b.WriteString(gastOben + "<h1>" + html.EscapeString(sp.T(title)) + "</h1>")
	if text != "" {
		b.WriteString("<p>" + html.EscapeString(sp.T(text)) + "</p>")
	}
	writePage(w, code, b)
}
