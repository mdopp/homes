package caldav

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
)

// A name 1:1 (Namen-Entwurf 2026-11-30, owner „Ja“): N's five parts and FN as the phone has them,
// nothing folded and nothing read out of FN; the phonetic parts as Apple writes them; the phone's
// name row as the app sends it.

// phonetisch are the phonetic parts' properties, by the namen.Name field each is.
var phonetisch = []string{"X-PHONETIC-FIRST-NAME", "X-PHONETIC-MIDDLE-NAME", "X-PHONETIC-LAST-NAME"}

// nameLesen reads one of a name's properties besides N and FN into n.
func nameLesen(n *namen.Name, prop, value string) {
	v := UnescapeText(value)
	switch prop {
	case phonetisch[0]:
		n.PhonVorname = v
	case phonetisch[1]:
		n.PhonWeitere = v
	case phonetisch[2]:
		n.PhonNachname = v
	case "X-HOMES-NAMENSZEILE":
		ps := append(parts(value), "", "")
		n.Zeile, _ = strconv.ParseInt(strings.TrimSpace(ps[0]), 10, 64)
		n.Version = strings.TrimSpace(ps[1])
	}
}

// NameN is n's N value, its five parts escaped.
func NameN(n namen.Name) string {
	t := n.Teile()
	esc := make([]string, len(t))
	for i, x := range t {
		esc[i] = EscapeText(x)
	}
	return strings.Join(esc, ";")
}

// AnzeigeVon is the display name a card without a phone takes for n: n's own, else its parts
// joined, the suffix (the Zusatz) after them in brackets as the household's cards have it.
func AnzeigeVon(n namen.Name) string {
	if a := namen.Form(n.Anzeige); a != "" {
		return a
	}
	name, z := n.Text(), namen.Form(n.Suffix)
	if z == "" || name == "" {
		return name
	}
	return name + " (" + z + ")"
}

// korrigiertTeile writes the name k.NeuTeile where the card's still is k.AltTeile (namen.Name.Gleich;
// or always, k.Immer): N's five parts as they are, FN its display name (AnzeigeVon), the phonetic
// parts it carries; a phonetic part it leaves empty stays as the card has it.
func korrigiertTeile(body []string, k Korrektur) ([]string, bool) {
	neu := *k.NeuTeile
	if neu.OhneTeile() {
		return body, false
	}
	cur := namen.Name{}
	i := find(body, "N", alle)
	if i >= 0 {
		p, _ := parseLine(body[i])
		n := append(parts(p.Value), "", "", "", "", "")
		cur = namen.Name{Nachname: n[0], Vorname: n[1], Weitere: n[2], Praefix: n[3], Suffix: n[4]}
	}
	switch {
	case cur.Gleich(neu):
		return body, true // so already
	case !k.Immer && (k.AltTeile == nil || !cur.Gleich(*k.AltTeile)):
		return body, false
	}
	out := slices.Clone(body)
	if i < 0 {
		out, i = append(out, "N:"), len(out)
	}
	out = withValue(out, i, NameN(neu))
	if j := find(out, "FN", alle); j >= 0 {
		out = withValue(out, j, EscapeText(AnzeigeVon(neu)))
	} else {
		out = append(out, "FN:"+EscapeText(AnzeigeVon(neu)))
	}
	for x, v := range []string{neu.PhonVorname, neu.PhonWeitere, neu.PhonNachname} {
		if v != "" {
			out = setLine(out, phonetisch[x], phonetisch[x]+":"+EscapeText(v))
		}
	}
	return out, true
}

// MirrorCard writes one card the phone sent into the mirrored address book at book, as Mirror
// would: at CardHref(UID), with the hash of the phone's text, over the version there; a card that
// is so already is left. For the phone's own report after it wrote a correction (the app's
// export of that one contact, Namen-Entwurf 2026-11-30): the next backup then finds it unchanged.
func (c *Client) MirrorCard(ctx context.Context, book string, cd RawCard) error {
	bookURL, err := c.resolve(strings.TrimRight(book, "/") + "/")
	if err != nil {
		return err
	}
	have, _, err := c.BookCards(ctx, bookURL)
	if err != nil {
		return err
	}
	u := bookURL + CardHref(cd.UID)
	etag := ""
	if i := slices.IndexFunc(have, func(bc BookCard) bool { return bc.URL == u }); i >= 0 {
		if storedInhalt(have[i].Data) == cd.inhalt() {
			return nil
		}
		etag = have[i].ETag
	}
	if err := c.PutCard(ctx, u, etag, cd.stored()); err != nil {
		return protokoll.Errorf("%s: %w", CardHref(cd.UID), err)
	}
	return nil
}
