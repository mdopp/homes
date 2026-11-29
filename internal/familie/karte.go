// Package familie is a person's family as she states it (homes ADR 0005 §5):
// her own address book „Familie“ (<person>/privat-familie, nur für mich),
// one card per person of her tree, each linked to that person's cards in
// the household's book and on her phone, and the decisions she made about
// those links. Homes writes the book; her archive only reads it.
//
// The familie card's UID is the one key of a person for her (§7 of the
// plan): her tree is hers, so one household card is „Oma“ to her and
// „Mama“ to her mother. A link is made automatically only on a unique
// mobile number or e-mail address with a fitting name; anything else is
// asked once (Abgleichen, Antworten), never decided by a name alone, so two
// Thomases stay two.
package familie

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/netz"
)

// The books a familie card links into, as its X-HOMES-KARTE says them:
// haushalt/<uid> (0–1) and handy/<uid> (0–n: her phone may hold two cards
// of one person).
const (
	Haushalt = "haushalt"
	Handy    = "handy"
)

// The card's own lines (ADR 0005 §5): its links, her own card, a role's
// kind and its modifier beside RELATED's TYPE and German word.
const (
	propKarte = "X-HOMES-KARTE"
	propIch   = "X-HOMES-ICH"
	paramArt  = "X-HOMES-ART"
	paramMod  = "X-HOMES-MOD"
	paramWort = "X-HOMES-LABEL"
)

// Rel is one stated relation on a familie card, as vCard's RELATED says
// it: the familie card Zu is Rolle of this one (on Anna's card a parent's
// line names her mother).
type Rel struct {
	Zu    string
	Rolle netz.Rolle
}

// Karte is one person of her tree.
type Karte struct {
	UID      string
	Name     string   // FN
	Haushalt string   // the household card's UID it is; "" none
	Handy    []string // her phone cards' UIDs it is
	Ich      bool     // her own card (X-HOMES-ICH, one at most)
	Tot      string   // DEATHDATE as written (RFC 6474); "" alive
	// Tel and Mail are the numbers and addresses of the cards it was made
	// from: to know it again when a phone card's UID changes.
	Tel, Mail []string
	Rel       []Rel

	url, etag string
	rest      []string // the lines Homes does not read, kept as they are
}

// Key is the card as a node key: familie/<uid>.
func (k Karte) Key() string { return "familie/" + k.UID }

// Links are the card's links as keys: haushalt/<uid>, handy/<uid>.
func (k Karte) Links() []string {
	var out []string
	if k.Haushalt != "" {
		out = append(out, Haushalt+"/"+k.Haushalt)
	}
	for _, u := range k.Handy {
		out = append(out, Handy+"/"+u)
	}
	return out
}

// verlinkt says whether the card is linked to key (haushalt/<uid>, handy/<uid>).
func (k Karte) verlinkt(key string) bool { return slices.Contains(k.Links(), key) }

// verlinken links the card to key; a household link replaces the one before.
func (k *Karte) verlinken(key string) {
	buch, uid, _ := strings.Cut(key, "/")
	switch {
	case buch == Haushalt:
		k.Haushalt = uid
	case buch == Handy && !slices.Contains(k.Handy, uid):
		k.Handy = append(k.Handy, uid)
	}
}

// lesen is the card in data; ok false for none with a UID.
func lesen(data string) (Karte, bool) {
	root, err := caldav.Parse(data)
	if err != nil || len(root.Children) != 1 || root.Children[0].Name != "VCARD" {
		return Karte{}, false
	}
	var k Karte
	for _, p := range root.Children[0].Props {
		v := strings.TrimSpace(caldav.UnescapeText(p.Value))
		switch p.Name {
		case "BEGIN", "END", "VERSION", "PRODID", "REV":
		case "UID":
			k.UID = v
		case "FN":
			k.Name = v
		case "TEL":
			k.Tel = append(k.Tel, v)
		case "EMAIL":
			k.Mail = append(k.Mail, v)
		case "DEATHDATE":
			k.Tot = v
		case propIch:
			k.Ich = strings.EqualFold(v, "TRUE")
		case propKarte:
			k.verlinken(v)
		case "RELATED":
			if r, ok := relLesen(p); ok {
				k.Rel = append(k.Rel, r)
				continue
			}
			k.rest = append(k.rest, zeile(p))
		default:
			k.rest = append(k.rest, zeile(p))
		}
	}
	return k, k.UID != ""
}

// relLesen is a RELATED line Homes wrote (its X-HOMES-ART), to another card's UID.
func relLesen(p caldav.Prop) (Rel, bool) {
	zu := strings.TrimSpace(p.Value)
	r := netz.Rolle{Art: p.Params[paramArt]}
	switch p.Params[paramMod] {
	case "ex":
		r.Ex = true
	case "stief":
		r.Stief = true
	case "halb":
		r.Halb = true
	}
	return Rel{Zu: zu, Rolle: r}, strings.HasPrefix(zu, "urn:uuid:") && r.Gueltig()
}

// zeile is a line read back as it came, for the lines Homes keeps unread.
func zeile(p caldav.Prop) string {
	var b strings.Builder
	b.WriteString(p.Name)
	keys := make([]string, 0, len(p.Params))
	for key := range p.Params {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		b.WriteString(";" + key + "=" + param(p.Params[key]))
	}
	return b.String() + ":" + p.Value
}

// param is a parameter's value, quoted where it must be; a quote or a control character goes.
func param(v string) string {
	v = strings.Map(func(r rune) rune { return map[bool]rune{true: -1, false: r}[r < ' ' || r == '"' || r == 0x7f] }, v)
	if strings.ContainsAny(v, ";:,") || strings.TrimSpace(v) != v || strings.ContainsRune(v, ' ') {
		return `"` + v + `"`
	}
	return v
}

// relZeile is r as the card's RELATED line: TYPE as vCard says the kind,
// the kind and its modifier as Homes reads them back, and the German word.
func relZeile(r Rel) string {
	l := "RELATED;TYPE=" + r.Rolle.Typ() + ";" + paramArt + "=" + r.Rolle.Art
	switch {
	case r.Rolle.Ex:
		l += ";" + paramMod + "=ex"
	case r.Rolle.Stief:
		l += ";" + paramMod + "=stief"
	case r.Rolle.Halb:
		l += ";" + paramMod + "=halb"
	}
	return l + ";" + paramWort + "=" + param(r.Rolle.Wort()) + ":" + r.Zu
}

// text is the card as vCard 4.0, written at now.
func (k Karte) text(now time.Time) string {
	var b strings.Builder
	ls := []string{"BEGIN:VCARD", "VERSION:4.0", "PRODID:-//Homes//Familie//DE", "UID:" + k.UID, "FN:" + caldav.EscapeText(cmp.Or(k.Name, "?"))}
	for _, key := range k.Links() {
		ls = append(ls, propKarte+":"+caldav.EscapeText(key))
	}
	if k.Ich {
		ls = append(ls, propIch+":TRUE")
	}
	if k.Tot != "" {
		ls = append(ls, "DEATHDATE:"+caldav.EscapeText(k.Tot))
	}
	for _, t := range k.Tel {
		ls = append(ls, "TEL:"+caldav.EscapeText(t))
	}
	for _, m := range k.Mail {
		ls = append(ls, "EMAIL:"+caldav.EscapeText(m))
	}
	for _, r := range k.Rel {
		ls = append(ls, relZeile(r))
	}
	ls = append(append(ls, k.rest...), "REV:"+now.UTC().Format("20060102T150405Z"), "END:VCARD")
	for _, l := range ls {
		caldav.Fold(&b, l)
	}
	return b.String()
}

// neueKarte is a new familie card for ct, the card at key (haushalt/<uid>, handy/<uid>).
func neueKarte(ct caldav.Contact, key string) Karte {
	k := Karte{UID: caldav.NewUUID(), Name: ct.Name, Tel: slices.Clone(ct.Phones), Mail: slices.Clone(ct.Emails)}
	k.verlinken(key)
	return k
}
