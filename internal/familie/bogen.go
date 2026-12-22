package familie

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/uebernahme"
)

// The relation sheet's writer (ADR 0005 §2, §5; ported from the archive's
// beziehung.go onto netz.Rolle): what the person states about two people
// goes into her own books by the where-rule of laib DATA.md flow 20 —
// both ends household cards: both household cards (the family sees it);
// otherwise her book „Familie“, one card for each made when there is none,
// and from there a Relation row on her phone (the phone's correction);
// her own words („Andere …“) only to her phone. What one is for her over
// others („Partner/in von Thomas (Cousin/e)“) is read, never written.

// TextGrenze is the most her own words („Andere …“) may be, one line.
const TextGrenze = 40

// Neu starts the key of a person she adds by hand: neu:<name>.
const Neu = "neu:"

// Bogen is the sheet's answer about X and Y: the roles X has of Y; or
// Text, her own words; or Ueber, X's lines to others („Sandra ist
// Partnerin von Thomas“), each a fact about that pair.
type Bogen struct {
	Rollen []netz.Rolle
	Text   string
	Ueber  []Ueber
}

// Ueber is one „<Rolle> von <Von>“.
type Ueber struct {
	Rolle netz.Rolle
	Von   string
}

// The sheet's refusals, said to her as they are.
var (
	ErrPasstNicht = protokoll.Errorf("Das passt nicht zusammen: „früher“ gibt es für Partner/in und die angeheiratete Familie, „Stief-“ für Mutter/Vater, Kind und Geschwister, „Halb-“ für Geschwister.")
	ErrText       = protokoll.Errorf("Bitte schreib in „Andere …“ ein paar Worte, eine Zeile, höchstens 40 Zeichen, ohne < > \".")
	ErrNurHandy   = protokoll.Errorf("Eigene Worte kommen nur auf dein Handy, und keiner der beiden ist auf deinem Handy.")
	ErrWer        = protokoll.Errorf("Wähle zwei verschiedene Menschen aus deinen Kontakten, oder leg einen neu an.")
	ErrNichts     = protokoll.Errorf("Wähle eine Beziehung, schreib eigene Worte oder wähle „… von jemand anderem“.")
	ErrKeinHandy  = protokoll.Errorf("Für eine Beziehung, die nicht zwischen zwei Karten des Familien-Adressbuchs steht, fehlt Homes der Weg zu deinem Handy.")
)

// gueltig says why b cannot be written; nil it can.
func (b Bogen) gueltig() error {
	if t := strings.TrimSpace(b.Text); t != "" && (utf8.RuneCountInString(t) > TextGrenze ||
		strings.ContainsFunc(t, func(r rune) bool { return unicode.IsControl(r) || strings.ContainsRune(`<>"`, r) })) {
		return ErrText
	}
	for _, r := range b.Rollen {
		if !r.Gueltig() {
			return ErrPasstNicht
		}
	}
	for _, u := range b.Ueber {
		if !u.Rolle.Gueltig() {
			return ErrPasstNicht
		}
	}
	if len(b.Rollen) == 0 && strings.TrimSpace(b.Text) == "" && len(b.Ueber) == 0 {
		return ErrNichts
	}
	return nil
}

// Setzen writes what person says about x and y (keys of her cards, or
// Neu+name), and says where it went (Haushalt, "familie", Handy) and x's
// key now (a person added has one of her book's).
func (f *Familie) Setzen(ctx context.Context, person, email, x, y string, b Bogen) (wo []string, key string, err error) {
	if err := b.gueltig(); err != nil {
		return nil, x, err
	}
	bm, err := f.Lesen(ctx, person, email)
	if err != nil {
		return nil, x, err
	}
	defer func() { key = cmp.Or(bm.alias[x], x) }()
	y = cmp.Or(y, bm.Ich) // to her, unless another is named
	if len(b.Rollen) > 0 {
		w, err := f.paar(ctx, person, &bm, x, y, b.Rollen, false)
		if err != nil {
			return wo, "", err
		}
		wo = append(wo, w)
	}
	for _, u := range b.Ueber {
		w, err := f.paar(ctx, person, &bm, x, u.Von, []netz.Rolle{u.Rolle}, false)
		if err != nil {
			return wo, "", err
		}
		wo = append(wo, w)
	}
	if t := strings.TrimSpace(b.Text); t != "" {
		ex, ey, err := bm.enden(x, y)
		if err != nil {
			return wo, "", err
		}
		if ex.Handy == "" && ey.Handy == "" {
			return wo, "", ErrNurHandy
		}
		if f.Handy == nil {
			return wo, "", ErrKeinHandy
		}
		ex.Haushalt, ey.Haushalt = "", ""
		z := uebernahme.Zeile{X: ex, Y: ey, Rolle: netz.Rolle{Art: uebernahme.Andere}, Label: t}
		if err := uebernahme.Schreiben(ctx, f.Dav, f.Handy, person, z, false); err != nil {
			return wo, "", err
		}
		wo = append(wo, Handy)
	}
	return wo, "", nil
}

// IchSetzen makes the card at key her own (X-HOMES-ICH) while she has none.
func (f *Familie) IchSetzen(ctx context.Context, person, email, key string) error {
	bm, err := f.Lesen(ctx, person, email)
	if err != nil || bm.Ich != "" {
		return err
	}
	k, err := f.karteFuer(ctx, person, &bm, key)
	if err != nil {
		return err
	}
	k.Ich = true
	_, err = f.Schreiben(ctx, person, k)
	return err
}

// Entfernen takes the lines between x and y away, wherever they are written.
func (f *Familie) Entfernen(ctx context.Context, person, email, x, y string) error {
	bm, err := f.Lesen(ctx, person, email)
	if err != nil {
		return err
	}
	rs := bm.Zwischen(x, cmp.Or(y, bm.Ich))
	if len(rs) == 0 {
		return nil
	}
	_, err = f.paar(ctx, person, &bm, x, cmp.Or(y, bm.Ich), rs, true)
	return err
}

// enden are x's and y's ends for the writers: their names and their
// household and phone cards; a key she adds (Neu) has none.
func (b Baum) enden(x, y string) (ex, ey uebernahme.Ende, err error) {
	var ps [2]Person
	for i, key := range []string{x, y} {
		if a, da := b.alias[key]; da {
			key = a // a person added a moment ago
		}
		if name, neu := strings.CutPrefix(key, Neu); neu && strings.TrimSpace(name) != "" {
			ps[i] = Person{Key: key, Name: strings.Join(strings.Fields(name), " ")}
			continue
		}
		p, ok := b.Von(key)
		if !ok {
			return ex, ey, ErrWer
		}
		ps[i] = p
	}
	if ps[0].Key == ps[1].Key {
		return ex, ey, ErrWer
	}
	ende := func(p Person) uebernahme.Ende {
		e := uebernahme.Ende{Name: p.Name, Haushalt: p.Haushalt, Handy: p.Handy}
		if ct, da := b.q.cards[Handy+"/"+p.Handy]; da && p.Handy != "" {
			e.Name = ct.Name // her phone's name for the row (plan §7.2.4)
		}
		return e
	}
	return ende(ps[0]), ende(ps[1]), nil
}

// paar writes (weg: takes away) that x is rs of y: both household cards,
// or both familie cards and her phone.
func (f *Familie) paar(ctx context.Context, person string, b *Baum, x, y string, rs []netz.Rolle, weg bool) (string, error) {
	ex, ey, err := b.enden(x, y)
	if err != nil {
		return "", err
	}
	z := uebernahme.Zeile{X: ex, Y: ey, Rolle: rs[0], Auch: rs[1:]}
	if ex.Haushalt != "" && ey.Haushalt != "" {
		return Haushalt, uebernahme.Schreiben(ctx, f.Dav, f.Handy, person, z, weg)
	}
	kx, err := f.karteFuer(ctx, person, b, x)
	if err != nil {
		return "", err
	}
	ky, err := f.karteFuer(ctx, person, b, y)
	if err != nil {
		return "", err
	}
	kx.Rel = slices.DeleteFunc(kx.Rel, func(r Rel) bool { return r.Zu == ky.UID })
	ky.Rel = slices.DeleteFunc(ky.Rel, func(r Rel) bool { return r.Zu == kx.UID })
	if !weg {
		for _, r := range rs { // on Y's card: X is r of Y; on X's: Y is r's other end
			ky.Rel = append(ky.Rel, Rel{Zu: kx.UID, Rolle: r})
			kx.Rel = append(kx.Rel, Rel{Zu: ky.UID, Rolle: r.Gegen()})
		}
	}
	for _, k := range []*Karte{&kx, &ky} {
		w, err := f.Schreiben(ctx, person, *k)
		if err != nil {
			return "", err
		}
		*k = w
		b.karten[k.Key()] = w
		for _, l := range k.Links() {
			b.alias[l] = k.Key()
		}
	}
	if ex.Handy != "" || ey.Handy != "" {
		if f.Handy == nil {
			return "familie", ErrKeinHandy
		}
		ex.Haushalt, ey.Haushalt = "", ""
		z.X, z.Y = ex, ey
		return "familie", uebernahme.Schreiben(ctx, f.Dav, f.Handy, person, z, weg)
	}
	return "familie", nil
}

// karteFuer is the familie card of key, made (not yet written) from the
// card at key, or for a person she adds (Neu) by her name alone.
func (f *Familie) karteFuer(ctx context.Context, person string, b *Baum, key string) (Karte, error) {
	if a, da := b.alias[key]; da {
		key = a
	}
	if name, neu := strings.CutPrefix(key, Neu); neu {
		k := Karte{UID: caldav.NewUUID(), Name: strings.Join(strings.Fields(name), " ")}
		b.Personen = append(b.Personen, Person{Key: k.Key(), Name: k.Name})
		b.alias[key] = k.Key()
		return k, nil
	}
	if k, da := b.karten[key]; da {
		return k, nil
	}
	ct, da := b.q.cards[key]
	if !da {
		return Karte{}, ErrWer
	}
	return neueKarte(ct, key), nil
}
