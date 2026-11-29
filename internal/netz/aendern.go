package netz

import (
	"cmp"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/texte"
)

// A contact's relations (owner 2026-11-09), shown on its page as the
// phone books say them. They are changed only in the person's archive
// (owner 2026-11-29, decision 6: one place to change); what the person
// answers there, internal/uebernahme writes into the cards, with its
// German word (X-HOMES-LABEL), and this shows it.

// Bezug is a relation of a node: Mit is its Art (one of Arten, "" a phone
// book's label that is none of them); Wie as the family reads it.
type Bezug struct {
	Mit Knoten
	Art string
	Wie string
}

// relArt is a phone's relation (netz.rel.<key>) as a kind.
var relArt = map[string]string{"spouse": "partner", "partner": "partner", "child": "kind", "son": "kind", "daughter": "kind", "parent": "eltern",
	"mother": "eltern", "father": "eltern", "sibling": "geschwister", "brother": "geschwister", "sister": "geschwister", "friend": "freund",
	"relative": "verwandt", "kin": "verwandt", "colleague": "kollege", "coworker": "kollege", "neighbor": "nachbar", "acquaintance": "bekannt",
	"sweetheart": "partner", "domesticpartner": "partner", "xexpartner": "expartner"}

// artVon is a phone book's label (label) as a kind; "" none.
func artVon(wie string) string {
	for k, a := range relArt {
		if texte.T(texte.ID("netz.rel."+k)) == wie {
			return a
		}
	}
	for _, a := range Arten {
		if strings.EqualFold(Wort(a), wie) || strings.EqualFold(Kurz(a), wie) {
			return a
		}
	}
	return ""
}

// Beziehungen are id's relations by name, as the phone books say them;
// a card's own word for the other first, else the other card's seen back.
func (n *Netz) Beziehungen(id string) []Bezug {
	if n == nil || id == "" {
		return nil
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.laden()
	m := map[string]Bezug{}
	for _, f := range n.st.Fest {
		a, b := n.von[f.A], n.von[f.B]
		art := artVon(f.Wie)
		switch {
		case f.Art != Beziehung || a == b:
		case a == id: // A's card: B is A's Wie
			m[b] = Bezug{Mit: n.knoten[b], Art: art, Wie: f.Wie}
		case b == id && m[a].Mit.ID == "":
			art = cmp.Or(gegen[art], art)
			m[a] = Bezug{Mit: n.knoten[a], Art: art, Wie: map[bool]string{true: Kurz(art), false: f.Wie}[art != ""]}
		}
	}
	var out []Bezug
	for mit, b := range m {
		if _, da := n.knoten[mit]; da {
			out = append(out, b)
		}
	}
	slices.SortFunc(out, func(a, b Bezug) int {
		return cmp.Or(strings.Compare(a.Mit.Name, b.Mit.Name), strings.Compare(a.Mit.ID, b.Mit.ID))
	})
	return out
}
