package netz

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/texte"
)

// The kinds of a relation, as the person's archive answers them and
// internal/uebernahme writes them (archiv#27, ADR 0002). Since the owner's
// decisions of 2026-11-29 („Beziehungen, die alles sagen können“) a kind
// carries its modifiers (Rolle): früher (Ex-), Stief-, Halb-; and a
// godparent is a kind of its own. „Andere …“ (the person's own words) is no
// kind here: it is a line's label, and goes only to the person's phone.

// Arten are the kinds a line may carry; „X ist <Art> von Y“. expartner is
// version 2's „Ex-Partner/in“ (version 3: partner with Ex).
var Arten = []string{"partner", "expartner", "eltern", "kind", "geschwister", "grosseltern", "enkel", "onkel", "neffe", "cousin",
	"schwiegereltern", "schwiegerkind", "schwager", "pate", "patenkind", "freund", "kollege", "nachbar", "bekannt", "verwandt"}

// gegen is a kind seen from the other end; one not here is its own.
var gegen = map[string]string{"eltern": "kind", "kind": "eltern", "grosseltern": "enkel", "enkel": "grosseltern", "onkel": "neffe",
	"neffe": "onkel", "schwiegereltern": "schwiegerkind", "schwiegerkind": "schwiegereltern", "pate": "patenkind", "patenkind": "pate"}

// related is a kind as vCard's RELATED TYPE (RFC 6350 6.6.6); kin the rest.
// Ex-Partner/in has none: x-ex-partner (homes#415, owner 2026-11-29).
var related = map[string]string{"partner": "spouse", "eltern": "parent", "kind": "child", "geschwister": "sibling",
	"expartner": "x-ex-partner", "freund": "friend", "kollege": "colleague", "nachbar": "neighbor", "bekannt": "acquaintance"}

// The modifiers and the kinds they fit: früher only for a tie by marriage,
// Stief- for a parent, a child or a sibling, Halb- for a sibling.
var (
	mitEx    = []string{"partner", "schwiegereltern", "schwiegerkind", "schwager"}
	mitStief = []string{"eltern", "kind", "geschwister"}
)

// eingebaut are the kinds Android names by a type of its own; any other,
// and any with a modifier, goes to the phone with its German word.
var eingebaut = []string{"partner", "eltern", "kind", "freund", "verwandt"}

// Gegen is art seen from the other end.
func Gegen(art string) string { return cmp.Or(gegen[art], art) }

// Wort is a kind as the family reads it (netz.art.<kind>).
func Wort(art string) string { return texte.T(texte.ID("netz.art." + art)) }

// Kurz is a kind without its explanation in brackets: „Mutter/Vater“.
func Kurz(art string) string {
	w, _, _ := strings.Cut(Wort(art), " (")
	return w
}

// Rolle is one relation: X is Art of Y, früher (Ex), Stief- or Halb-.
type Rolle struct {
	Art   string `json:"art"`
	Ex    bool   `json:"ex,omitempty"`
	Stief bool   `json:"stief,omitempty"`
	Halb  bool   `json:"halb,omitempty"`
}

// Gueltig: a kind of Arten, each modifier only where it fits, one at most.
func (r Rolle) Gueltig() bool {
	n := 0
	for _, m := range []bool{r.Ex, r.Stief, r.Halb} {
		if m {
			n++
		}
	}
	return slices.Contains(Arten, r.Art) && n <= 1 && (!r.Ex || slices.Contains(mitEx, r.Art)) &&
		(!r.Stief || slices.Contains(mitStief, r.Art)) && (!r.Halb || r.Art == "geschwister")
}

// Gegen is r seen from the other end: a Stiefmutter's Stiefkind.
func (r Rolle) Gegen() Rolle { r.Art = Gegen(r.Art); return r }

// Wort is r as the family reads it: „Ex-Partner/in“, „Stiefkind“, „Halbgeschwister“.
func (r Rolle) Wort() string {
	switch {
	case r.Stief:
		return texte.T(texte.ID("netz.stief." + r.Art))
	case r.Halb:
		return texte.T(texte.NetzHalb)
	case r.Ex:
		return fmt.Sprintf(texte.T(texte.NetzEx), Kurz(r.Art))
	}
	return Kurz(r.Art)
}

// Typ is r as vCard's RELATED TYPE: a former partner x-ex-partner (homes#415),
// another former tie by marriage an acquaintance; the word says which.
func (r Rolle) Typ() string {
	switch {
	case r.Ex && r.Art == "partner":
		return related["expartner"]
	case r.Ex:
		return "acquaintance"
	}
	return cmp.Or(related[r.Art], "kin")
}

// Handy is r for the person's phone: the kind an app before version 3
// understands (a former partner its expartner), and the German word for
// a Relation row of its own (TYPE_CUSTOM), "" where Android has a type.
func (r Rolle) Handy() (art, label string) {
	art = r.Art
	if r.Ex && r.Art == "partner" {
		art = "expartner"
	}
	if r.Ex || r.Stief || r.Halb || !slices.Contains(eingebaut, r.Art) {
		label = r.Wort()
	}
	return art, label
}

// Worte are the roles' words, joined: „Cousin/e · Pate/Patin“.
func Worte(rs []Rolle) string {
	var ws []string
	for _, r := range rs {
		ws = append(ws, r.Wort())
	}
	return strings.Join(ws, " · ")
}
