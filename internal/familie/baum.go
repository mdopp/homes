package familie

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/netz"
)

// The person's family as one tree (ADR 0005 §2): the persons of her book
// „Familie“ and of the household's book, one each however many cards she
// has (a household card linked to a familie card is that card), and the
// lines between them — the familie cards' RELATED and the household cards'
// RELATED to another household card. What each is for her is read from the
// lines (sippe.go), never stored.

// Person is one of her tree, or of her books to pick from.
type Person struct {
	Key      string // familie/<uid>; for a card no familie card links, haushalt/<uid> or handy/<uid>
	Name     string
	Ich, Tot bool
	Haushalt string // the household card's UID, "" none
	Handy    string // her phone card's UID, "" none
	Hinweis  string // what tells two of one name apart: the end of a number, an address
	Fuer     string // what she is for the person, "" not known
	Gen      int    // the generation below her (a parent -1), while Weg
	Weg      bool   // the lines lead from her to this one
}

// Buch is where the person's card is: familie, haushalt or handy.
func (p Person) Buch() string { b, _, _ := strings.Cut(p.Key, "/"); return b }

// Linie is one stated relation: X is Rolle of Y; Buch where it is written.
type Linie struct {
	X, Y  string
	Rolle netz.Rolle
	Buch  string // "familie" or Haushalt
}

// Baum is what Lesen found for a person.
type Baum struct {
	Ich      string // her own node's key; "" she has not said which card is hers
	Personen []Person
	Linien   []Linie
	Waehlbar []Person // every card she may name in a relation: the tree's, then the rest of her phone's
	Fragen   int      // Wer ist wer?'s questions waiting

	karten map[string]Karte // her familie cards, by key
	alias  map[string]string
	q      quellen
}

// Von is the person of key (any of her cards' keys); ok false for none.
func (b Baum) Von(key string) (Person, bool) {
	key = cmp.Or(b.alias[key], key)
	for _, ps := range [][]Person{b.Personen, b.Waehlbar} {
		if i := slices.IndexFunc(ps, func(p Person) bool { return p.Key == key }); i >= 0 {
			return ps[i], true
		}
	}
	return Person{}, false
}

// Zwischen are the lines between x and y, each read as x is Rolle of y.
func (b Baum) Zwischen(x, y string) []netz.Rolle {
	x, y = cmp.Or(b.alias[x], x), cmp.Or(b.alias[y], y)
	var out []netz.Rolle
	for _, l := range b.Linien {
		switch {
		case l.X == x && l.Y == y && !slices.Contains(out, l.Rolle):
			out = append(out, l.Rolle)
		case l.X == y && l.Y == x && !slices.Contains(out, l.Rolle.Gegen()):
			out = append(out, l.Rolle.Gegen())
		}
	}
	return out
}

// Lesen is person's tree: her familie cards linked to her other cards (as
// Abgleichen links them), the household's cards, and what each is for her;
// Fragen are Abgleichen's questions.
func (f *Familie) Lesen(ctx context.Context, person, email string) (Baum, error) {
	st, q, err := f.abgleichen(ctx, person, email)
	if err != nil {
		return Baum{}, err
	}
	b := Baum{karten: map[string]Karte{}, alias: map[string]string{}, q: q, Fragen: len(st.Fragen)}
	for _, k := range st.Karten {
		b.karten[k.Key()] = k
		p := Person{Key: k.Key(), Name: k.Name, Ich: k.Ich, Tot: k.Tot != "", Haushalt: k.Haushalt, Hinweis: hinweis(caldav.Contact{Phones: k.Tel, Emails: k.Mail})}
		if len(k.Handy) > 0 {
			p.Handy = k.Handy[0]
		}
		for _, l := range k.Links() {
			b.alias[l] = k.Key()
			if ct, da := q.cards[l]; da && p.Hinweis == "" {
				p.Hinweis = hinweis(ct)
			}
		}
		if k.Ich {
			b.Ich = k.Key()
		}
		b.Personen = append(b.Personen, p)
	}
	for _, key := range q.keys {
		if _, da := b.alias[key]; da {
			continue
		}
		ct := q.cards[key]
		p := Person{Key: key, Name: ct.Name, Hinweis: hinweis(ct)}
		if strings.HasPrefix(key, Haushalt+"/") {
			p.Haushalt = ct.UID
			b.Personen = append(b.Personen, p)
			continue
		}
		p.Handy = ct.UID
		b.Waehlbar = append(b.Waehlbar, p)
	}
	b.linien(st.Karten)
	b.fuer()
	b.Waehlbar = append(slices.Clone(b.Personen), b.Waehlbar...)
	slices.SortStableFunc(b.Waehlbar, func(x, y Person) int {
		return cmp.Or(cmp.Compare(rang(x), rang(y)), cmp.Compare(namen.Plain(x.Name), namen.Plain(y.Name)))
	})
	return b, nil
}

// rang orders the ones to pick from: her relatives, the rest of her
// family book, the household's, her phone's.
func rang(p Person) int {
	switch {
	case p.Fuer != "":
		return 0
	case p.Buch() == "familie":
		return 1
	case p.Buch() == Haushalt:
		return 2
	}
	return 3
}

// linien reads the lines of her familie cards and of the household's
// cards to one another, each once.
func (b *Baum) linien(ks []Karte) {
	add := func(l Linie) {
		l.X, l.Y = cmp.Or(b.alias[l.X], l.X), cmp.Or(b.alias[l.Y], l.Y)
		gegen := Linie{X: l.Y, Y: l.X, Rolle: l.Rolle.Gegen(), Buch: l.Buch}
		if l.X != l.Y && !slices.Contains(b.Linien, l) && !slices.Contains(b.Linien, gegen) {
			b.Linien = append(b.Linien, l)
		}
	}
	for _, k := range ks {
		for _, r := range k.Rel {
			add(Linie{X: "familie/" + r.Zu, Y: k.Key(), Rolle: r.Rolle, Buch: "familie"})
		}
	}
	for _, key := range b.q.keys {
		for _, p := range b.q.rel[key] {
			uid := strings.TrimPrefix(strings.TrimSpace(p.Value), "urn:uuid:")
			if _, da := b.q.cards[Haushalt+"/"+uid]; !da || p.Params["VALUE"] == "text" {
				continue // a name, or no card of the household's: no line of the tree
			}
			for _, r := range rollenAus(p.Params["TYPE"], p.Params[paramWort]) {
				add(Linie{X: Haushalt + "/" + uid, Y: key, Rolle: r, Buch: Haushalt})
			}
		}
	}
}

// fuer sets what each is for her, and the generation of those the lines reach.
func (b *Baum) fuer() {
	if b.Ich == "" {
		return
	}
	name := func(key string) string {
		p, _ := b.Von(key)
		return p.Name
	}
	ws := sippeVon(b.Linien).wege(b.Ich)
	for i := range b.Personen {
		p := &b.Personen[i]
		if p.Key == b.Ich {
			p.Weg = true
			continue
		}
		w, da := ws[p.Key]
		p.Gen, p.Weg = w.generation(), da
		if rs := b.Zwischen(p.Key, b.Ich); len(rs) > 0 {
			p.Fuer = netz.Worte(rs)
			if !da { // a kind she said without its way („Erna ist meine Oma“): its row
				p.Gen, p.Weg = reihe[rs[0].Art], true
			}
		} else if da {
			p.Fuer = w.satz(name)
		}
	}
}

// reihe is the row a kind puts one in, from her: a grandparent two up.
var reihe = map[string]int{"eltern": -1, "kind": 1, "grosseltern": -2, "enkel": 2, "onkel": -1, "neffe": 1,
	"schwiegereltern": -1, "schwiegerkind": 1, "pate": -1, "patenkind": 1}

// hinweis is what tells a card from another of its name.
func hinweis(ct caldav.Contact) string {
	for _, t := range ct.Phones {
		if d := namen.Ziffern(t); len(d) >= 4 {
			return "… " + d[len(d)-4:]
		}
	}
	if len(ct.Addresses) > 0 {
		return ct.Addresses[0]
	}
	if len(ct.Emails) > 0 {
		return ct.Emails[0]
	}
	return ""
}

// verwandtZeilen are a card's RELATED lines.
func verwandtZeilen(data string) []caldav.Prop {
	root, err := caldav.Parse(data)
	if err != nil {
		return nil
	}
	var out []caldav.Prop
	root.Walk(func(c *caldav.Component) {
		for _, p := range c.Props {
			if p.Name == "RELATED" {
				out = append(out, p)
			}
		}
	})
	return out
}

var (
	woerterEinmal sync.Once
	wortRolle     map[string]netz.Rolle
)

// typRolle is a RELATED TYPE without Homes' word, as the family reads it.
var typRolle = map[string]netz.Rolle{"parent": {Art: "eltern"}, "child": {Art: "kind"}, "sibling": {Art: "geschwister"},
	"spouse": {Art: "partner"}, "sweetheart": {Art: "partner"}, "x-ex-partner": {Art: "partner", Ex: true}, "friend": {Art: "freund"},
	"colleague": {Art: "kollege"}, "co-worker": {Art: "kollege"}, "neighbor": {Art: "nachbar"}, "acquaintance": {Art: "bekannt"}, "kin": {Art: "verwandt"}}

// rollenAus are a household line's roles: Homes' words (X-HOMES-LABEL,
// several joined „ · “) where it wrote them, else its TYPE.
func rollenAus(typ, wort string) []netz.Rolle {
	woerterEinmal.Do(func() {
		wortRolle = map[string]netz.Rolle{}
		for _, art := range netz.Arten {
			for _, r := range []netz.Rolle{{Art: art}, {Art: art, Ex: true}, {Art: art, Stief: true}, {Art: art, Halb: true}} {
				if r.Gueltig() && art != "expartner" {
					wortRolle[r.Wort()] = r
				}
			}
		}
	})
	var out []netz.Rolle
	for _, w := range strings.Split(wort, " · ") {
		if r, ok := wortRolle[strings.TrimSpace(w)]; ok {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		t, _, _ := strings.Cut(strings.ToLower(typ), ",")
		if r, ok := typRolle[strings.TrimSpace(t)]; ok {
			out = append(out, r)
		}
	}
	return out
}
