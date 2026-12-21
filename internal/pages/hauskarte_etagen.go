package pages

import (
	"cmp"
	"html"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The Hauskarte's floors (owner 2026-12-16: „zu den Hauskarten gehört
// natürlich auch die Etage“): HA's floor registry, in HA's order, one
// chip each at the top; each floor its own maps, rooms and devices. Which
// robot map lies on which floor is the Rundgang's (owner 2026-12-21, ADR
// 0008; an admin sets it in its „Einrichten › Ebenen“); a floor without
// one says so, its rooms there to switch either way. Without floors in HA
// the page is one floor, with no chips, and an admin reads how to make
// floors in HA.

// etagenBlick is the floors as one page sees them.
type etagenBlick struct {
	reg   ha.Registry
	haus  rundgang.Haus // the Rundgang's maps and places, per floor
	etage string        // the floor shown; "" without floors
}

// neueEtagen picks the floor shown: wahl when it is one of HA's, else the
// floor the Rundgang puts the first robot's loaded map on, else that
// robot's own, else the first.
func neueEtagen(reg ha.Registry, haus rundgang.Haus, vs []sauger.Sauger, wahl string) etagenBlick {
	e := etagenBlick{reg: reg, haus: haus}
	if len(reg.Floors) == 0 {
		return e
	}
	switch {
	case e.gibt(wahl):
		e.etage = wahl
	case len(vs) > 0:
		e.etage = cmp.Or(e.von(vs[0]), e.eigene(vs[0]))
	default:
		e.etage = reg.Floors[0].ID
	}
	return e
}

// von is the floor the Rundgang puts v's loaded map on; "" for none.
func (e etagenBlick) von(v sauger.Sauger) string {
	for _, f := range e.haus.Etagen {
		if e.gibt(f.ID) && slices.ContainsFunc(f.Karten, func(k rundgang.Karte) bool { return k.Sauger == v.Vacuum.EntityID && k.Karte == v.AktiveKarte.State }) {
			return f.ID
		}
	}
	return ""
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

// namen is an area's id → its name, of the floor shown (all without floors).
func (e etagenBlick) namen() map[string]string {
	out := areaNamen(e.reg)
	if len(e.reg.Floors) > 0 {
		maps.DeleteFunc(out, func(id, _ string) bool { return e.reg.AreaFloors[id] != e.etage })
	}
	return out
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

// etagenStyle: the floor pills at the top.
const etagenStyle = `<style>.etagen{display:flex;flex-wrap:wrap;gap:8px}.etagen{margin:0 0 14px}
.etagen .chip{display:inline-flex;align-items:center;min-height:44px;box-sizing:border-box;padding:6px 16px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:600;text-decoration:none}
.etagen .chip[aria-current=page]{background:var(--accent);color:var(--accent-ink)}</style>`
