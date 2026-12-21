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
// natürlich auch die Etage“; 2026-12-21: the same names in the same order
// everywhere): one chip each at the top, first the Rundgang's floors in its
// order (bottom up) with its names, then an HA floor it has no plan of
// („Draußen“) only while something there can be switched. Without the
// Rundgang, HA's floors by their level, the same rule for each. Without
// floors the page is one floor, with no chips, and an admin reads how to
// make floors in HA.

// etagenBlick is the floors as one page sees them.
type etagenBlick struct {
	reg   ha.Registry
	haus  rundgang.Haus // the Rundgang's plans and maps, per floor
	chips []etagenChip  // the floors to choose, in order
	etage string        // the floor shown; "" without floors
}

// etagenChip is a floor to choose: its HA id and its name.
type etagenChip struct{ id, name string }

// neueEtagen picks the floor shown: wahl when it is one of the chips, else
// the floor the Rundgang puts the first robot's loaded map on, else that
// robot's own, else the first.
func neueEtagen(reg ha.Registry, haus rundgang.Haus, states []ha.State, vs []sauger.Sauger, wahl string) etagenBlick {
	e := etagenBlick{reg: reg, haus: haus, chips: etagenChips(reg, haus, states)}
	if len(e.chips) == 0 {
		return e
	}
	e.etage = e.chips[0].id
	kandidaten := []string{wahl}
	if len(vs) > 0 {
		kandidaten = append(kandidaten, e.von(vs[0]), e.eigene(vs[0]))
	}
	for _, id := range kandidaten {
		if e.gibt(id) {
			e.etage = id
			break
		}
	}
	return e
}

// etagenChips are the floors to choose: the Rundgang's with a plan, in its
// order and with its names; then HA's others by level (unknown last), each
// only while a device there can be switched.
func etagenChips(reg ha.Registry, haus rundgang.Haus, states []ha.State) []etagenChip {
	var out []etagenChip
	plan := map[string]bool{}
	for _, f := range haus.Etagen {
		if f.ID != "" && !plan[f.ID] && (f.Name != "" || f.Zeichnung != nil) {
			plan[f.ID] = true
			out = append(out, etagenChip{f.ID, trimRunes(oneLine(cmp.Or(f.Name, f.ID)), 40)})
		}
	}
	schaltbar := map[string]bool{}
	for _, s := range states {
		if domain, _, _ := strings.Cut(s.EntityID, "."); (domain == "light" || domain == "switch") && platzbar(s, reg) {
			schaltbar[reg.AreaFloors[reg.AreaIDs[reg.Rooms[s.EntityID]]]] = true
		}
	}
	rest := slices.Clone(reg.Floors)
	slices.SortStableFunc(rest, func(a, b ha.Floor) int {
		if a.Level == nil || b.Level == nil {
			return map[bool]int{true: 1}[a.Level == nil] - map[bool]int{true: 1}[b.Level == nil]
		}
		return cmp.Compare(*a.Level, *b.Level)
	})
	for _, f := range rest {
		if !plan[f.ID] && schaltbar[f.ID] {
			out = append(out, etagenChip{f.ID, trimRunes(oneLine(cmp.Or(f.Name, f.ID)), 40)})
		}
	}
	return out
}

// von is the floor the Rundgang puts v's loaded map on; "" for none.
func (e etagenBlick) von(v sauger.Sauger) string {
	for _, f := range e.haus.Etagen {
		if slices.ContainsFunc(f.Karten, func(k rundgang.Karte) bool { return k.Sauger == v.Vacuum.EntityID && k.Karte == v.AktiveKarte.State }) {
			return f.ID
		}
	}
	return ""
}

// gibt says id is one of the chips.
func (e etagenBlick) gibt(id string) bool {
	return id != "" && slices.ContainsFunc(e.chips, func(c etagenChip) bool { return c.id == id })
}

// eigene is the floor of v's own room; "" for none.
func (e etagenBlick) eigene(v sauger.Sauger) string {
	return e.reg.AreaFloors[e.reg.AreaIDs[e.reg.Rooms[v.Vacuum.EntityID]]]
}

// namen is an area's id → its name, of the floor shown (all without floors).
func (e etagenBlick) namen() map[string]string {
	out := areaNamen(e.reg)
	if e.etage != "" {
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

// etagenWahl is the chips at the top, the one shown pressed; nothing without floors.
func etagenWahl(sp texte.Sprache, e etagenBlick) string {
	if len(e.chips) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<nav class="chips etagen" aria-label="` + html.EscapeString(sp.T(texte.HauskarteEtagen)) + `">`)
	for _, c := range e.chips {
		cur := map[bool]string{true: ` aria-current=page`}[c.id == e.etage]
		b.WriteString(`<a class=chip href="` + HauskartePath + `?etage=` + html.EscapeString(url.QueryEscape(c.id)) + `"` + cur + `>` + html.EscapeString(c.name) + `</a>`)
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
