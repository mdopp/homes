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
// floor's map is a robot's map put on it (package plaetze, etagen.json):
// by Homes itself where its name or its rooms say the floor, else by an
// admin, who is asked where it lies (owner 2026-12-18: a new map of the
// Büro had landed on the Erdgeschoss); a map put on none is on none — only
// a robot's one map, while none is put, is on the floor of its own room.
// A map the robot no longer reports leaves its floor by itself after
// plaetze.Vergessen (kartenEntscheiden). A robot's image shows only the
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

// keineEtagen tells an admin, in a house without floors in HA, how to make them there.
func keineEtagen(cfg StartConfig, sp texte.Sprache) string {
	esc := html.EscapeString
	b := `<section class="karte hauskarte-etagen" id=etagen><h2>` + esc(sp.T(texte.HauskarteKartenEtagen)) + `</h2><p class=k>` + esc(sp.T(texte.HauskarteKeineEtagen)) + `</p>`
	if cfg.HAPublicURL != "" {
		b += `<p><a href="` + esc(strings.TrimRight(cfg.HAPublicURL, "/")+"/config/areas/dashboard") + `">` + esc(sp.T(texte.HauskarteEtagenAnlegen)) + `</a></p>`
	}
	return b + `</section>`
}

// etagenForm is an admin's „Karte dieser Etage“ in the setup: v's maps to
// tap, the floor's own chosen (karteWahl).
func etagenForm(cfg StartConfig, sp texte.Sprache, e etagenBlick, v sauger.Sauger, states []ha.State, gespeichert bool) string {
	esc := html.EscapeString
	b := `<section class="karte hauskarte-etagen" id=etagen><h2>` + esc(sp.T(texte.HauskarteKartenEtagen)) + `</h2><p class=k>` + esc(fmt.Sprintf(sp.T(texte.HauskarteKartenEtagenHinweis), v.Name())) +
		`</p>` + karteWahl(cfg, sp, e, v, states, saugerKarten(v), verborgen("einrichten", "1"))
	if gespeichert {
		b += `<p class=k role=status>` + esc(sp.T(texte.RaeumeGespeichert)) + `</p>`
	}
	return b + `</section>`
}

// hauskarteEtagen saves an admin's map of a floor (tun=etagen, geraet,
// karte, auf: the floor; the floor's other maps leave it), from Homes' own
// page; then the page again, saying „Gespeichert.“. A robot, map or floor
// that is gone since the page was drawn is a 409, the file not written a
// 502, each with its sentence.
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
	m, _ := cfg.Plaetze.Etagen(id)
	karte, auf := r.PostForm.Get("karte"), r.PostForm.Get("auf")
	if !found || !slices.Contains(saugerKarten(v), karte) || !(etagenBlick{reg: reg}).gibt(auf) {
		http.Error(w, "Die Karten oder Etagen haben sich inzwischen geändert. Lade die Seite neu und wähl noch einmal.", http.StatusConflict)
		return
	}
	wahl := map[string]string{karte: auf} // the map chosen is the floor's alone
	for k, f := range m {
		if f == auf && k != karte {
			wahl[k] = ""
		}
	}
	for _, karte := range slices.Sorted(maps.Keys(wahl)) {
		if err := cfg.Plaetze.SetzeEtage(id, karte, wahl[karte]); err != nil {
			log.Printf("homes: hauskarte %s: floor of map %q: %v", id, karte, err)
			http.Error(w, texte.Von(r).T(texte.RaeumeFehler), http.StatusBadGateway)
			return
		}
	}
	log.Printf("homes: hauskarte %s: map %q put on floor %q by %s", id, karte, auf, r.Header.Get("Remote-User"))
	http.Redirect(w, r, hauskarteZurueck(r, url.Values{"etage": {cmp.Or(r.URL.Query().Get("etage"), auf)}, "etagen-gespeichert": {id}}, "#etagen"), http.StatusSeeOther)
}

// kartenEntscheiden puts each robot's maps on the floors where Homes can
// tell itself (owner 2026-12-19: „Mit den ganzen Infos kann das System
// doch fast alles selbst machen“), once per map, so an admin's later
// change stays: a map whose name says a floor goes there („1.OG“ ≈ „1 OG“,
// „EG“ ≈ Erdgeschoss), even from another floor; a map on no floor whose
// rooms, as the robot reports them, are rooms of one floor alone goes
// there. A map on a floor the robot no longer reports leaves it after
// plaetze.Vergessen. Each logged; without floors or the store, nothing.
func kartenEntscheiden(r *http.Request, cfg StartConfig, reg ha.Registry, vs []sauger.Sauger) {
	if cfg.Plaetze == nil || len(reg.Floors) == 0 {
		return
	}
	e := etagenBlick{reg: reg}
	for _, v := range vs {
		id, karten := v.Vacuum.EntityID, saugerKarten(v)
		m, err := cfg.Plaetze.Etagen(id)
		st, serr := cfg.Plaetze.Staende(id)
		if err != nil || serr != nil {
			log.Printf("homes: hauskarte %s: floors of the maps: %v %v", id, err, serr)
			continue
		}
		neu := e.entscheiden(r, cfg, v, m, st)
		if _, alle := v.AktiveKarte.Attributes["options"].([]any); !alle { // without HA's list of the maps, none is missing
			karten = append(karten, slices.Collect(maps.Keys(m))...)
		}
		weg, err := cfg.Plaetze.Abgleichen(id, karten, neu, cfg.jetzt())
		for _, k := range weg {
			log.Printf("homes: hauskarte %s: map %q forgotten, not reported for %v", id, k, plaetze.Vergessen)
		}
		if err != nil {
			log.Printf("homes: hauskarte %s: maps' floors: %v", id, err)
		}
	}
}

// entscheiden are the floors Homes can tell for v's maps it has not
// judged (st) yet: the floor a map's name says, else, for a map on no
// floor (m), the floor of its rooms, the robot's rooms read once.
func (e etagenBlick) entscheiden(r *http.Request, cfg StartConfig, v sauger.Sauger, m map[string]string, st map[string]plaetze.Stand) map[string]string {
	var segs []ha.Segment
	var err error
	neu, gelesen := map[string]string{}, false
	for _, k := range saugerKarten(v) {
		if _, beurteilt := st[k]; beurteilt {
			continue
		}
		f := e.namensEtage(k)
		if f == "" && m[k] == "" && v.KannRaeume() {
			if !gelesen {
				fetch(r, func(ctx context.Context) { segs, err = cfg.HA.Segmente(ctx, v.Vacuum.EntityID) })
				gelesen = true
			}
			f = e.raeumeEtage(v, k, segs)
		}
		if f != "" && f != m[k] {
			neu[k] = f
			log.Printf("homes: hauskarte %s: map %q put on floor %q by itself (was %q)", v.Vacuum.EntityID, k, f, m[k])
		}
	}
	if err != nil {
		log.Printf("homes: hauskarte %s: rooms: %v", v.Vacuum.EntityID, err)
	}
	return neu
}

// raeumeEtage is the one floor the rooms of v's map k lie on, as the
// robot reports them (segs; those of k by their group, or all for the map
// it has loaded when no group names one of its maps), matched by name to
// the house's rooms; "" when they lie on none or on several.
func (e etagenBlick) raeumeEtage(v sauger.Sauger, k string, segs []ha.Segment) string {
	ohneGruppe := !slices.ContainsFunc(segs, func(s ha.Segment) bool { return slices.Contains(saugerKarten(v), s.Group) })
	etagen, hier := map[string]string{}, map[string]bool{}
	for name, id := range e.reg.AreaIDs {
		etagen[strings.ToLower(strings.TrimSpace(name))] = e.reg.AreaFloors[id]
	}
	for _, s := range segs {
		if f := etagen[strings.ToLower(strings.TrimSpace(s.Name))]; e.gibt(f) && (s.Group == k || ohneGruppe && k == v.AktiveKarte.State) {
			hier[f] = true
		}
	}
	if len(hier) != 1 {
		return ""
	}
	return slices.Collect(maps.Keys(hier))[0]
}

// etagenStyle: the floor chips at the top; the floor's rooms; an admin's maps as tiles to tap.
const etagenStyle = `<style>.etagen,.etage-raeume .chips{display:flex;flex-wrap:wrap;gap:8px}.etagen{margin:0 0 14px}
.etagen .chip,.etage-raeume .chip{display:inline-flex;align-items:center;min-height:44px;box-sizing:border-box;padding:6px 16px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:600;text-decoration:none}
.etagen .chip[aria-current=page]{background:var(--accent);color:var(--accent-ink)}
.kacheln{display:grid;grid-template-columns:repeat(auto-fill,minmax(140px,1fr));gap:10px;margin:0 0 10px}.kachel{display:flex;flex-direction:column;gap:4px;padding:8px;border:2px solid var(--line);border-radius:14px;cursor:pointer}
.kachel:has(input:checked){border-color:var(--accent)}.kachel img{display:block;width:100%;aspect-ratio:1;object-fit:contain;border-radius:8px;background:var(--card)}.kachel small{font-weight:400;color:var(--muted)}</style>`
