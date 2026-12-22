package familie

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/uebernahme"
)

// Umzug is the archive's one-time move (homes ADR 0005 §6, decision 5):
// her stated relations, the persons she made by hand and her „verstorben“
// marks, sent once from her open archive, written into her book
// „Familie“ (and, where an end is on her phone, onto her phone) by the
// relation sheet's writer. As often as it comes, each part is written
// once: a hand person's card has a UID made from her archive's id, a
// relation already stated is left as it is, a mark already there too. It
// answers how many parts were new.
func (f *Familie) Umzug(ctx context.Context, p uebernahme.Paket) (int, error) {
	bm, err := f.Lesen(ctx, p.Person, "")
	if err != nil {
		return 0, err
	}
	key := func(e uebernahme.Ende) string { return umzugKey(p.Person, e) }
	n, err := f.umzugPersonen(ctx, p.Person, &bm, p.Personen, key)
	errs := []error{err}
	if n > 0 { // the cards just written, linked as Lesen links them
		if bm, err = f.Lesen(ctx, p.Person, ""); err != nil {
			return n, err
		}
	}
	for _, z := range p.Zeilen {
		x, y, rs := key(z.X), key(z.Y), append([]netz.Rolle{z.Rolle}, z.Auch...)
		if _, ok := bm.Von(x); !ok || x == y {
			continue // an end she has no card of any more: nothing to write it on
		}
		if _, ok := bm.Von(y); !ok || !slices.ContainsFunc(rs, func(r netz.Rolle) bool { return !slices.Contains(bm.Zwischen(x, y), r) }) {
			continue // stated already, or nothing to write it on
		}
		if _, err := f.paar(ctx, p.Person, &bm, x, y, rs, false); err != nil {
			errs = append(errs, protokoll.Errorf("%s|%s: %w", x, y, err))
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}

// handUID is the familie card's UID of the person person made by hand in
// her archive (its id hand): the same every time the move comes.
func handUID(person, hand string) string {
	b := sha256.Sum256([]byte("archiv-hand|" + person + "|" + hand))
	b[6], b[8] = b[6]&0x0f|0x50, b[8]&0x3f|0x80
	return fmt.Sprintf("urn:uuid:%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// umzugName is a hand person's name as a card takes it; "" none.
func umzugName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > 80 || strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) || strings.ContainsRune(`<>"`, r) }) {
		return ""
	}
	return s
}

// umzugTot is a „verstorben“ mark as DEATHDATE: the archive knows no date.
func umzugTot(s string) string {
	if s != "" {
		return "unbekannt"
	}
	return ""
}

// umzugKey is a move's end as a key of her cards; "" none.
func umzugKey(person string, e uebernahme.Ende) string {
	switch {
	case e.Hand != "":
		return "familie/" + handUID(person, e.Hand)
	case e.Haushalt != "":
		return Haushalt + "/" + e.Haushalt
	case e.Handy != "":
		return Handy + "/" + e.Handy
	}
	return ""
}

// umzugPersonen writes the persons she made by hand that her book lacks,
// and the „verstorben“ marks it lacks; how many were new.
func (f *Familie) umzugPersonen(ctx context.Context, person string, bm *Baum, ps []uebernahme.Person, key func(uebernahme.Ende) string) (int, error) {
	n, errs := 0, []error{}
	for _, ps := range ps {
		k := key(ps.Ende)
		if ps.Hand != "" {
			if _, da := bm.karten[k]; !da && umzugName(ps.Name) != "" {
				w, err := f.Schreiben(ctx, person, Karte{UID: handUID(person, ps.Hand), Name: umzugName(ps.Name), Tot: umzugTot(ps.Tot)})
				if errs = append(errs, err); err == nil {
					bm.karten[k], n = w, n+1
				}
			}
			continue
		}
		if kt, err := f.karteFuer(ctx, person, bm, k); err == nil && ps.Tot != "" && kt.Tot == "" {
			kt.Tot = umzugTot(ps.Tot)
			_, err := f.Schreiben(ctx, person, kt)
			if errs = append(errs, err); err == nil {
				n++
			}
		}
	}
	return n, errors.Join(errs...)
}
