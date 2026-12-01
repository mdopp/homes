package kontaktantwort

import (
	"cmp"
	"errors"
	"os"
	"slices"
	"time"

	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/texte"
)

// Keine Namen ans Telefon (Schutz 2026-11-30, owner „Ja, alle“): Homes split display names like
// „Björn Würfel (Geb. Siebrands)“ into „Björn (Geb.“ and „Siebrands)“, and the phone refused what
// it got. Until the redesign, no name change goes to the phone: a new one is not kept for it
// (FuersTelefon, NameFuersTelefon and Handy leave it out, a review's becomes Angehalten), one
// still waiting is held (never served, never written, not deleted), and the page says what to
// change on the phone by hand. Everything else of the same decision goes as before.

// NamenAnsTelefon lifts the pause (HOMES_NAMEN_ANS_TELEFON=an); off by default.
var NamenAnsTelefon = os.Getenv("HOMES_NAMEN_ANS_TELEFON") == "an"

// Angehalten is a name taken while names do not go to the phone: never sent; changed by hand.
const Angehalten = "angehalten"

// ErrNamen is a change that is nothing but a name while names do not go to the phone.
var ErrNamen = errors.New("Namen ändert Homes gerade nicht auf dem Telefon")

// Namensart says whether art is a name or one of its parts (the first or last name, the Zusatz).
func Namensart(art string) bool {
	return art == ArtName || art == "vorname" || art == "nachname" || art == ArtZusatz
}

// namensAenderung says whether a changes a name.
func namensAenderung(a Aenderung) bool { return Namensart(a.Art) && a.Vorher != a.Nachher }

// Gehalten says whether f's change i is a name the phone does not get now: Angehalten, or taken
// for it while names wait — with it a Zusatz left as it is, but sent along with a name. A new
// contact's (no UID) is no change: it goes with its name.
func (f Frage) Gehalten(i int) bool {
	a := f.Aenderungen[i]
	if a.Stand == Angehalten || NamenAnsTelefon || a.Stand != Angenommen || !Namensart(a.Art) || f.UID == "" {
		return a.Stand == Angehalten
	}
	return a.Vorher != a.Nachher || slices.ContainsFunc(f.Aenderungen, func(b Aenderung) bool {
		return b.Stand == Angenommen && b.Art != ArtZusatz && namensAenderung(b)
	})
}

// NameGehalten is the name f's held changes (Gehalten) would have given the phone; false none.
func (f Frage) NameGehalten() (GanzerName, bool) {
	var as []Aenderung
	for i, a := range f.Aenderungen {
		if f.Gehalten(i) {
			as = append(as, a)
		}
	}
	return Ziel(f.Vorher, as)
}

// Ziel is the name the name changes of as make of vorher's; false when none changes it.
func Ziel(vorher Felder, as []Aenderung) (GanzerName, bool) {
	n, ok := GanzerName{Vorname: vorher.Vorname, Nachname: vorher.Nachname}, false
	for _, a := range as {
		switch {
		case !namensAenderung(a):
			continue
		case a.NachherTeile != nil: // as its fields are set by hand: the further given names with the first
			n = GanzVon(*a.NachherTeile)
		case a.NachherName != nil:
			n = *a.NachherName
		case a.Art == "vorname":
			n.Vorname = a.Nachher
		case a.Art == "nachname":
			n.Nachname = a.Nachher
		case a.Art == ArtZusatz:
			z := a.Nachher
			n.Zusatz = &z
		}
		ok = true
	}
	return n.mitAnzeige(), ok
}

// ohneNamen is a copy of as without the changes of a name while names do not go to the phone;
// ErrNamen when nothing else is left.
func ohneNamen(as []Aenderung) ([]Aenderung, error) {
	if NamenAnsTelefon {
		return slices.Clone(as), nil
	}
	out := slices.DeleteFunc(slices.Clone(as), namensAenderung)
	if len(out) < len(as) && !slices.ContainsFunc(out, func(a Aenderung) bool { return !Namensart(a.Art) }) {
		return nil, ErrNamen
	}
	return out, nil
}

// NameGehalten is the newest name held (Frage.NameGehalten) for wer's own Handy-Kontakt uid,
// for its page to say; false none.
func (s *Store) NameGehalten(wer, uid string) (GanzerName, bool) {
	var out GanzerName
	var am time.Time
	da := false
	for _, f := range s.read() {
		if f.Wer != wer || f.Buch != Privat || f.UID != uid || uid == "" || f.Entschieden == nil || f.Entschieden.Before(am) {
			continue
		}
		if n, ok := f.NameGehalten(); ok {
			out, am, da = n, *f.Entschieden, true
		}
	}
	return out, da
}

// NamenPause is the line said where a name would have gone to the phone: that it does not, and
// what to set there by hand (Felder).
func NamenPause(sp texte.Sprache, n GanzerName) string {
	return sp.T(texte.NamenPause) + " " + n.Felder()
}

// Felder is n as its fields are set by hand: „Vorname / Nachname“ („–“ an empty one), a Zusatz in brackets.
func (n GanzerName) Felder() string {
	t := cmp.Or(n.Vorname, "–") + " / " + cmp.Or(n.Nachname, "–")
	if n.Zusatz != nil && *n.Zusatz != "" {
		return t + " (" + *n.Zusatz + ")"
	}
	return t
}

// GanzVon is t as a whole name of the pages that still say one folded (the further given names with
// the first; until the conflict page, Namen-Entwurf PR 7).
func GanzVon(t namen.Name) GanzerName {
	z := t.Suffix
	return GanzerName{Vorname: namen.Form(t.Vorname + " " + t.Weitere), Nachname: t.Nachname, Zusatz: &z}.mitAnzeige()
}

// MitGanzem is a with a name 1:1 also as whole names (GanzVon), for those pages; the phone never gets them.
func MitGanzem(a Aenderung) Aenderung {
	for _, p := range []struct {
		t  *namen.Name
		gn **GanzerName
	}{{a.VorherTeile, &a.VorherName}, {a.NachherTeile, &a.NachherName}, {a.AmHandyTeile, &a.AmHandy}} {
		if p.t != nil && *p.gn == nil {
			g := GanzVon(*p.t)
			*p.gn = &g
		}
	}
	return a
}
