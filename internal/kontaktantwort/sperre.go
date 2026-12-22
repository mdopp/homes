package kontaktantwort

import (
	"os"
	"slices"
	"time"

	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Keine Namen ans Telefon (Schutz 2026-11-30, owner „Ja, alle“): Homes split display names like
// „Björn Würfel (Geb. Siebrands)“ into „Björn (Geb.“ and „Siebrands)“, and the phone refused what
// it got. Until the redesign, no name change goes to the phone: a new one is not kept for it
// (FuersTelefon, NameFuersTelefon and Handy leave it out, a review's becomes Angehalten), one
// still waiting is held (never served, never written, not deleted), and the page says what to
// change on the phone by hand. Everything else of the same decision goes as before.
//
// Lifted (owner 2026-12-01, „Leg los“): names go to the phone again, 1:1 (name.go) and checked
// against the phone's fresh card before it writes (frisch.go). A name held during the pause is not
// sent by itself: it comes back to its owner as a conflict (konflikt.go, decision 5).

// NamenAnsTelefon says whether names go to the phone: on unless HOMES_NAMEN_ANS_TELEFON=aus, which
// holds them again as during the pause.
var NamenAnsTelefon = os.Getenv("HOMES_NAMEN_ANS_TELEFON") != "aus"

// Angehalten is a name taken while names do not go to the phone: never sent; changed by hand.
const Angehalten = "angehalten"

// ErrNamen is a change that is nothing but a name while names do not go to the phone.
var ErrNamen = protokoll.Errorf("Namen ändert Homes gerade nicht auf dem Telefon")

// Namensart says whether art is a name or one of its parts (the first or last name, the Zusatz).
func Namensart(art string) bool {
	return art == ArtName || art == "vorname" || art == "nachname" || art == ArtZusatz
}

// namensAenderung says whether a changes a name.
func namensAenderung(a Aenderung) bool {
	if a.VorherTeile != nil && a.NachherTeile != nil { // a name 1:1: its parts (its Zusatz too), not how it reads
		return a.Art == ArtName && !a.NachherTeile.Gleich(*a.VorherTeile)
	}
	return Namensart(a.Art) && a.Vorher != a.Nachher
}

// Gehalten says whether f's change i is a name the phone does not get now: Angehalten, or taken
// for it while names wait — with it a Zusatz left as it is, but sent along with a name. A new
// contact's (no UID) is no change: it goes with its name.
func (f Frage) Gehalten(i int) bool {
	a := f.Aenderungen[i]
	if konfliktAlt(f, a) { // a name in the old form: its owner looks at it again (konflikt.go), it is never sent
		return true
	}
	if a.Stand == Angehalten || NamenAnsTelefon || a.Stand != Angenommen || !Namensart(a.Art) || f.UID == "" {
		return a.Stand == Angehalten
	}
	return namensAenderung(a) || slices.ContainsFunc(f.Aenderungen, func(b Aenderung) bool {
		return b.Stand == Angenommen && b.Art != ArtZusatz && namensAenderung(b)
	})
}

// NameGehalten is the name f's held changes (Gehalten) would have given the phone; false none.
func (f Frage) NameGehalten() (namen.Name, bool) {
	var as []Aenderung
	for i, a := range f.Aenderungen {
		if f.Gehalten(i) {
			as = append(as, a)
		}
	}
	vorher := namen.Name{Vorname: f.Vorher.Vorname, Nachname: f.Vorher.Nachname}
	if f.Vorher.Teile != nil {
		vorher = *f.Vorher.Teile
	}
	return Ziel(vorher, as)
}

// Ziel is the name the name changes of as make of vorher: a name 1:1 its name after; one in the old
// form (AltesFormat) its first and last name — the further given names in them — and its Zusatz
// over vorher's other parts. false when none changes it.
func Ziel(vorher namen.Name, as []Aenderung) (namen.Name, bool) {
	n, ok := vorher, false
	for _, a := range as {
		switch {
		case !namensAenderung(a):
			continue
		case a.NachherTeile != nil:
			n = *a.NachherTeile
		case a.NachherName != nil:
			n.Vorname, n.Weitere, n.Nachname = a.NachherName.Vorname, "", a.NachherName.Nachname
			if a.NachherName.Zusatz != nil {
				n.Suffix = *a.NachherName.Zusatz
			}
		case a.Art == "vorname":
			n.Vorname, n.Weitere = a.Nachher, ""
		case a.Art == "nachname":
			n.Nachname = a.Nachher
		case a.Art == ArtZusatz:
			n.Suffix = a.Nachher
		}
		ok = true
	}
	n.Anzeige, n.Zeile, n.Version = "", 0, ""
	return n, ok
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
func (s *Store) NameGehalten(wer, uid string) (namen.Name, bool) {
	var out namen.Name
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
// what to set there by hand (HandFelder).
func NamenPause(sp texte.Sprache, n namen.Name) string {
	return sp.T(texte.NamenPause) + " " + HandFelder(n)
}
