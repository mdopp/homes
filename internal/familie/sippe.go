package familie

import (
	"maps"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/texte"
)

// Who is what, derived (ported from the archive's verwandt.go, homes ADR
// 0005 §1: a conclusion from stated facts is Homes' own): the person says
// only the plain lines — Mutter/Vater and Kind, Partner/in, Geschwister —
// and everything else is read from them. The shortest way from her to
// another over those lines (E up to a parent, K down to a child, P to the
// partner, G to a sibling, X to a former partner) has a name where German
// has one („EG“ Onkel/Tante, „PG“ Schwager/Schwägerin) and is described
// where it has none: „Partner/in von Thomas (Cousin/e) · angeheiratet“.
// A parent's partner is just that, never a step-parent by a guess. Nothing
// of it is stored; the words are familie.weg.<steps> in internal/texte.

const wegWeit = 6 // steps a way may have

// sippe are the plain lines, as steps from each one; ex the former partners.
type sippe struct{ eltern, kinder, partner, geschw, ex map[string][]string }

// sippeVon reads the plain lines among ls; a sibling without parents of
// its own has its sibling's. A Stief- line is no step of a way.
func sippeVon(ls []Linie) sippe {
	s := sippe{map[string][]string{}, map[string][]string{}, map[string][]string{}, map[string][]string{}, map[string][]string{}}
	add := func(m map[string][]string, a, b string) {
		if !slices.Contains(m[a], b) {
			m[a] = append(m[a], b)
		}
	}
	for _, l := range ls {
		x, y, r := l.X, l.Y, l.Rolle
		switch {
		case x == y || r.Stief:
		case r.Art == "eltern":
			add(s.eltern, y, x)
			add(s.kinder, x, y)
		case r.Art == "kind":
			add(s.eltern, x, y)
			add(s.kinder, y, x)
		case r.Art == "partner" && !r.Ex:
			add(s.partner, x, y)
			add(s.partner, y, x)
		case r.Art == "partner" || r.Art == "expartner":
			add(s.ex, x, y)
			add(s.ex, y, x)
		case r.Art == "geschwister":
			add(s.geschw, x, y)
			add(s.geschw, y, x)
		}
	}
	for neu := true; neu; {
		neu = false
		for _, a := range slices.Sorted(maps.Keys(s.geschw)) {
			for _, b := range s.geschw[a] {
				if len(s.eltern[a]) == 0 && len(s.eltern[b]) > 0 {
					s.eltern[a], neu = slices.Clone(s.eltern[b]), true
					for _, e := range s.eltern[a] {
						add(s.kinder, e, a)
					}
				}
			}
		}
	}
	return s
}

// weg is a way over the lines: its steps and who stands after each.
type weg struct {
	Schritte string
	Ueber    []string
}

// schritte are the ones a step from id, by step (E K P G X), each sorted.
func (s sippe) schritte(id string) [5][]string {
	g := slices.Clone(s.geschw[id])
	for _, e := range s.eltern[id] {
		for _, k := range s.kinder[e] {
			if k != id && !slices.Contains(g, k) {
				g = append(g, k)
			}
		}
	}
	out := [5][]string{slices.Clone(s.eltern[id]), slices.Clone(s.kinder[id]), slices.Clone(s.partner[id]), g, slices.Clone(s.ex[id])}
	for i := range out {
		slices.Sort(out[i])
	}
	return out
}

// wege are the shortest ways from von to everyone within wegWeit steps
// (von left out), breadth first: the fewest steps name it.
func (s sippe) wege(von string) map[string]weg {
	out := map[string]weg{von: {}}
	for schlange := []string{von}; len(schlange) > 0; schlange = schlange[1:] {
		w := out[schlange[0]]
		if len(w.Schritte) == wegWeit {
			continue
		}
		for i, ids := range s.schritte(schlange[0]) {
			for _, id := range ids {
				if _, da := out[id]; !da {
					out[id] = weg{w.Schritte + "EKPGX"[i:i+1], append(slices.Clone(w.Ueber), id)}
					schlange = append(schlange, id)
				}
			}
		}
	}
	delete(out, von)
	return out
}

// wegWort is the word of a way's steps; "" none.
func wegWort(schritte string) string {
	id := texte.ID("familie.weg." + schritte)
	if w := texte.T(id); w != string(id) {
		return w
	}
	return ""
}

// satz names the way: its word, or the last named stretch from the one
// who stands before it with what that one is, „Partner/in von Jonas
// (Cousin/e)“, and a partner (a former one) of a relative by blood with
// „· angeheiratet“ („· ehemals angeheiratet“); "" a way nothing names.
func (w weg) satz(name func(string) string) string {
	if wort := wegWort(w.Schritte); wort != "" {
		return wort
	}
	for i := len(w.Schritte) - 1; i > 0; i-- {
		vor, nach := wegWort(w.Schritte[:i]), wegWort(w.Schritte[i:])
		if vor == "" || nach == "" {
			continue
		}
		s := nach + " " + texte.T(texte.FamilieVon) + " " + name(w.Ueber[i-1]) + " (" + vor + ")"
		if strings.ContainsAny(w.Schritte[:i], "PX") || i < 2 { // a parent's partner is just that
			return s
		}
		switch w.Schritte[i:] {
		case "P":
			return s + " · " + texte.T(texte.FamilieAngeheiratet)
		case "X":
			return s + " · " + texte.T(texte.FamilieEhemalsAngeheiratet)
		}
		return s
	}
	return ""
}

// generation is how many rows below her the way ends: a parent -1, a child +1.
func (w weg) generation() int {
	return strings.Count(w.Schritte, "K") - strings.Count(w.Schritte, "E")
}
