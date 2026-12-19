package pages

import (
	"cmp"
	"context"
	"fmt"
	"html"
	"log"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The Hauskarte's floors (owner 2026-12-16: „zu den Hauskarten gehört
// natürlich auch die Etage“): HA's floor registry, in HA's order, one
// chip each at the top; each floor its own map, rooms and devices. A
// floor's map is a robot's map put on it by an admin (package plaetze,
// etagen.json); a map he has not put on a floor is on none, and an admin
// is asked where it lies (owner 2026-12-18: a new map of the Büro had
// landed on the Erdgeschoss) — only a robot's one map, while none is
// put, is on the floor of its own room. A robot's image shows only the
// map it has loaded, so a floor whose map is not the loaded one shows the
// last picture Homes kept of it (hauskarte_karten.go) or says so, and a
// floor without any says how to get one; its rooms are listed either way. Without floors in HA the page is one floor,
// with no chips, and an admin reads how to make floors in HA.

// etagenBlick is the floors as one page sees them.
type etagenBlick struct {
	reg     ha.Registry
	etage   string                       // the floor shown; "" without floors
	gesetzt map[string]map[string]string // vacuum → its map → its floor, as an admin set them
	raten   map[string]bool              // vacuum → its maps are on the floor of its own room: its one map, none put (or no store)
}

// neueEtagen reads the admin's floors of the maps and picks the floor
// shown: wahl when it is one of HA's, else the floor of the first robot's
// loaded map, else the first.
func neueEtagen(reg ha.Registry, store *plaetze.Store, vs []sauger.Sauger, wahl string) etagenBlick {
	e := etagenBlick{reg: reg, gesetzt: map[string]map[string]string{}, raten: map[string]bool{}}
	if len(reg.Floors) == 0 {
		return e
	}
	for _, v := range vs {
		var m map[string]string
		var err error
		if store != nil {
			if m, err = store.Etagen(v.Vacuum.EntityID); err != nil {
				log.Printf("homes: hauskarte: floors of %s's maps: %v", v.Vacuum.EntityID, err)
			}
		}
		e.gesetzt[v.Vacuum.EntityID] = m
		e.raten[v.Vacuum.EntityID] = store == nil || len(m) == 0 && len(saugerKarten(v)) <= 1
	}
	switch {
	case e.gibt(wahl):
		e.etage = wahl
	case len(vs) > 0:
		e.etage = cmp.Or(e.von(vs[0], vs[0].AktiveKarte.State), e.eigene(vs[0]))
	default:
		e.etage = reg.Floors[0].ID
	}
	return e
}

// gibt says id is one of HA's floors.
func (e etagenBlick) gibt(id string) bool {
	return id != "" && slices.ContainsFunc(e.reg.Floors, func(f ha.Floor) bool { return f.ID == id })
}

// eigene is the floor of v's own room, else the first; "" without floors.
func (e etagenBlick) eigene(v sauger.Sauger) string {
	if f := e.reg.AreaFloors[e.reg.AreaIDs[e.reg.Rooms[v.Vacuum.EntityID]]]; e.gibt(f) {
		return f
	}
	if len(e.reg.Floors) == 0 {
		return ""
	}
	return e.reg.Floors[0].ID
}

// von is the floor of v's map karte: the admin's, else v's own while
// it may be guessed, else none ("").
func (e etagenBlick) von(v sauger.Sauger, karte string) string {
	if f := e.gesetzt[v.Vacuum.EntityID][karte]; e.gibt(f) {
		return f
	}
	if e.raten[v.Vacuum.EntityID] {
		return e.eigene(v)
	}
	return ""
}

// zeigt says v's loaded map is on the floor shown (always, without floors).
func (e etagenBlick) zeigt(v sauger.Sauger) bool {
	return e.von(v, v.AktiveKarte.State) == e.etage
}

// hat says one of v's maps is on the floor shown.
func (e etagenBlick) hat(v sauger.Sauger) bool {
	return slices.ContainsFunc(saugerKarten(v), func(k string) bool { return e.von(v, k) == e.etage })
}

// platzEtage is where v's loaded map's places are: its floor, and
// whether that is v's own (with the places that name none).
func (e etagenBlick) platzEtage(v sauger.Sauger) (string, bool) {
	f := e.von(v, v.AktiveKarte.State)
	return f, f == e.eigene(v)
}

// namen is an area's id → its name, of the floor shown (all without floors).
func (e etagenBlick) namen() map[string]string {
	out := areaNamen(e.reg)
	if len(e.reg.Floors) > 0 {
		maps.DeleteFunc(out, func(id, _ string) bool { return e.reg.AreaFloors[id] != e.etage })
	}
	return out
}

// hier says entity's room is on the floor shown, or it has none.
func (e etagenBlick) hier(entity string) bool {
	room := e.reg.Rooms[entity]
	return len(e.reg.Floors) == 0 || room == "" || e.reg.AreaFloors[e.reg.AreaIDs[room]] == e.etage
}

// q is the floor shown as a query's part: "etage=eg", "" without floors.
func (e etagenBlick) q() string {
	if e.etage == "" {
		return ""
	}
	return "etage=" + url.QueryEscape(e.etage)
}

// saugerKarten are v's maps as its „Aktive Karte“ names them (HA's
// options); the one it has loaded when HA lists none, "" without a select.
func saugerKarten(v sauger.Sauger) []string {
	var out []string
	opts, _ := v.AktiveKarte.Attributes["options"].([]any)
	for _, o := range opts {
		if s, ok := o.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		out = []string{v.AktiveKarte.State}
	}
	return out
}

// etagenWahl is the chips at the top, one per floor in HA's order, the one
// shown pressed; nothing without floors.
func etagenWahl(sp texte.Sprache, e etagenBlick) string {
	if len(e.reg.Floors) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<nav class="chips etagen" aria-label="` + html.EscapeString(sp.T(texte.HauskarteEtagen)) + `">`)
	for _, f := range e.reg.Floors {
		cur := map[bool]string{true: ` aria-current=page`}[f.ID == e.etage]
		b.WriteString(`<a class=chip href="` + HauskartePath + `?etage=` + html.EscapeString(url.QueryEscape(f.ID)) + `"` + cur + `>` +
			html.EscapeString(trimRunes(oneLine(cmp.Or(f.Name, f.ID)), 40)) + `</a>`)
	}
	b.WriteString(`</nav>`)
	return b.String()
}

// etageOhneKarte is what a floor says whose map no robot has loaded: one
// of them has it but is on another floor now, or none has one yet.
func etageOhneKarte(sp texte.Sprache, e etagenBlick, vs []sauger.Sauger) string {
	for _, v := range vs {
		if e.hat(v) {
			return `<p class=k role=status>` + html.EscapeString(fmt.Sprintf(sp.T(texte.HauskarteAndereEtage), v.Name())) + `</p>`
		}
	}
	return `<p class=k role=status>` + html.EscapeString(fmt.Sprintf(sp.T(texte.HauskarteEtageOhneKarte), vs[0].Name())) + `</p>`
}

// etageRaeume lists the floor's rooms, each to its card on Räume, so its
// devices are a tap away with or without a map.
func etageRaeume(sp texte.Sprache, e etagenBlick) string {
	namen := e.namen()
	ids := nachName(namen)
	var b strings.Builder
	b.WriteString(`<section class="karte etage-raeume" id=etage-raeume><h2>` + html.EscapeString(sp.T(texte.HauskarteEtageRaeume)) + `</h2>`)
	if len(ids) == 0 {
		b.WriteString(`<p class=k>` + html.EscapeString(sp.T(texte.HauskarteEtageKeineRaeume)) + `</p></section>`)
		return b.String()
	}
	b.WriteString(`<div class=chips>`)
	for _, id := range ids {
		b.WriteString(`<a class=chip href="/raeume#` + html.EscapeString((&cards.Card{Title: roomTitle(namen[id])}).ID()) + `">` + html.EscapeString(namen[id]) + `</a>`)
	}
	b.WriteString(`</div></section>`)
	return b.String()
}

// nachName are the ids of namen (id → name), by name.
func nachName(namen map[string]string) []string {
	return slices.SortedFunc(maps.Keys(namen), func(a, c string) int { return cmp.Compare(strings.ToLower(namen[a]), strings.ToLower(namen[c])) })
}

// etagenForm is an admin's „Karte dieser Etage“: v's maps to tap, the
// floor's own chosen (karteWahl); the maps of this floor v no longer
// knows, to forget. Without floors, how to make them in HA.
func etagenForm(cfg StartConfig, sp texte.Sprache, e etagenBlick, v sauger.Sauger, states []ha.State, gespeichert bool) string {
	esc := html.EscapeString
	var b strings.Builder
	b.WriteString(`<section class="karte hauskarte-etagen" id=etagen><h2>` + esc(sp.T(texte.HauskarteKartenEtagen)) + `</h2>`)
	if len(e.reg.Floors) == 0 {
		b.WriteString(`<p class=k>` + esc(sp.T(texte.HauskarteKeineEtagen)) + `</p>`)
		if cfg.HAPublicURL != "" {
			b.WriteString(`<p><a href="` + esc(strings.TrimRight(cfg.HAPublicURL, "/")+"/config/areas/dashboard") + `">` + esc(sp.T(texte.HauskarteEtagenAnlegen)) + `</a></p>`)
		}
		return b.String() + `</section>`
	}
	b.WriteString(`<p class=k>` + esc(fmt.Sprintf(sp.T(texte.HauskarteKartenEtagenHinweis), v.Name())) + `</p>` + karteWahl(cfg, sp, e, v, states, saugerKarten(v)))
	if weg := vergessene(v, e.gesetzt[v.Vacuum.EntityID], e.etage); len(weg) > 0 {
		b.WriteString(`<form method=post action="` + HauskartePath + `?` + esc(e.q()) + `" class=vergessen>` + verborgen("tun", "etagen") + verborgen("geraet", v.Vacuum.EntityID) + verborgen("auf", e.etage) + verborgen("vergessen", "1") +
			`<span class=k>` + esc(fmt.Sprintf(sp.T(texte.HauskarteVergessen), v.Name(), texte.Anzahl(len(weg), sp.T(texte.HauskarteKarte), sp.T(texte.HauskarteKarten)))) + `</span><button data-laeuft="` + esc(sp.T(texte.HauskarteVergisst)) + `">` + esc(sp.T(texte.HauskarteVergessenKnopf)) + `</button></form>`)
	}
	if gespeichert {
		b.WriteString(`<p class=k role=status>` + esc(sp.T(texte.RaeumeGespeichert)) + `</p>`)
	}
	return b.String() + `</section>`
}

// hauskarteEtagen saves an admin's map of a floor (tun=etagen, geraet,
// karte, auf: the floor; the floor's other maps leave it) or forgets the
// floor's maps the robot no longer knows (vergessen=1), from Homes' own page; then the page again,
// saying „Gespeichert.“. A robot, map or floor that is gone since the page
// was drawn is a 409, the file not written a 502, each with its sentence.
func hauskarteEtagen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	if !fromHomes(r) || !isAdmin(r) || cfg.Plaetze == nil {
		http.Error(w, "Die Karten legt ein Admin auf die Etagen, auf Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	var states []ha.State
	var err error
	var reg ha.Registry
	var ok bool
	fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) })
	if err != nil || !ok {
		http.Error(w, saysNoHouse, http.StatusServiceUnavailable)
		return
	}
	id := r.PostForm.Get("geraet")
	v, found := sauger.Of(texte.Von(r), states, reg, id, cfg.jetzt())
	e := etagenBlick{reg: reg}
	m, _ := cfg.Plaetze.Etagen(id)
	karte, auf := r.PostForm.Get("karte"), r.PostForm.Get("auf")
	wahl := map[string]string{}
	switch {
	case r.PostForm.Get("vergessen") != "": // the floor's maps the robot no longer knows leave it (owner 2026-12-19)
		for _, k := range vergessene(v, m, auf) {
			wahl[k] = ""
		}
	case !found || !slices.Contains(saugerKarten(v), karte) || !e.gibt(auf):
		http.Error(w, "Die Karten oder Etagen haben sich inzwischen geändert. Lade die Seite neu und wähl noch einmal.", http.StatusConflict)
		return
	default: // the map chosen is the floor's alone
		for k, f := range m {
			if f == auf {
				wahl[k] = ""
			}
		}
		wahl[karte] = auf
	}
	for _, karte := range slices.Sorted(maps.Keys(wahl)) {
		if err := cfg.Plaetze.SetzeEtage(id, karte, wahl[karte]); err != nil {
			log.Printf("homes: hauskarte %s: floor of map %q: %v", id, karte, err)
			http.Error(w, texte.Von(r).T(texte.RaeumeFehler), http.StatusBadGateway)
			return
		}
	}
	q := url.Values{"etagen-gespeichert": {id}}
	if f := r.URL.Query().Get("etage"); f != "" {
		q.Set("etage", f)
	}
	http.Redirect(w, r, HauskartePath+"?"+q.Encode()+"#etagen", http.StatusSeeOther)
}

// etagenStyle: the floor chips at the top; the floor's rooms; an admin's maps as tiles to tap.
const etagenStyle = `<style>.etagen,.etage-raeume .chips{display:flex;flex-wrap:wrap;gap:8px}.etagen{margin:0 0 14px}
.etagen .chip,.etage-raeume .chip{display:inline-flex;align-items:center;min-height:44px;box-sizing:border-box;padding:6px 16px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:600;text-decoration:none}
.etagen .chip[aria-current=page]{background:var(--accent);color:var(--accent-ink)}
.kacheln{display:grid;grid-template-columns:repeat(auto-fill,minmax(140px,1fr));gap:10px;margin:0 0 10px}.kachel{display:flex;flex-direction:column;gap:4px;padding:8px;border:2px solid var(--line);border-radius:14px;cursor:pointer}
.kachel:has(input:checked){border-color:var(--accent)}.kachel img{display:block;width:100%;aspect-ratio:1;object-fit:contain;border-radius:8px;background:var(--card)}.kachel small{font-weight:400;color:var(--muted)}
.hauskarte-etagen .vergessen{display:flex;flex-wrap:wrap;gap:10px;align-items:center;margin:10px 0 0}</style>`
