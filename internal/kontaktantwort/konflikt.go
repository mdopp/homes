package kontaktantwort

import (
	"slices"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/namen"
)

// A name the phone did not write comes back to the owner (Namen-Entwurf 2026-11-30, owner „Ja“,
// decisions 4 and 5): their contact's page shows both names — what the phone has now and what was
// to be written — and one tap decides: „<B> eintragen“ (the change goes to the phone again, made
// against what it has now) or „<A> lassen“. Nothing is written by itself. A name in the form before
// the redesign (field by field, folded, or a Zusatz on its own) is never sent any more: its answer
// is an older one (Alt, frisch.go), folded on its page, never shown as current.

// AltesFormat says whether a is a name in the form before the redesign: a first or last name or a
// Zusatz on its own, or a whole name folded (no NachherTeile).
func AltesFormat(a Aenderung) bool {
	return a.Art == "vorname" || a.Art == "nachname" || a.Art == ArtZusatz || a.Art == ArtName && a.NachherTeile == nil
}

// konfliktStand says whether a change in stand is decided again: a name 1:1 the phone did not write
// or that waited while names did not go to the phone (Angehalten: the pause is lifted, owner
// 2026-12-01, decision 5: back to its owner, not sent by itself), or a value the phone's fresh card
// no longer had (frisch.go). A name in the old form never: its answer is an older one (Alt).
func konfliktStand(a Aenderung) bool {
	switch {
	case AltesFormat(a):
		return false
	case a.Art == ArtName:
		return a.NachherTeile != nil && (a.Stand == Uebersprungen || a.Stand == Angehalten)
	}
	return a.Stand == Uebersprungen && a.AmHandyWert != nil
}

// Konflikt are the numbers of f's changes its owner decides again; none for a new contact or an
// older answer (Alt).
func (f Frage) Konflikt() []int {
	if f.Buch != Privat || f.UID == "" || f.Entschieden == nil || f.Alt() {
		return nil
	}
	var out []int
	for i, a := range f.Aenderungen {
		if konfliktStand(a) {
			out = append(out, i)
		}
	}
	return out
}

// namenKonflikt are the numbers of f's conflicts that are its name.
func (f Frage) namenKonflikt() []int {
	return slices.DeleteFunc(f.Konflikt(), func(i int) bool { return f.Aenderungen[i].Art != ArtName })
}

// WertKonflikte are the numbers of f's conflicts that are a value, not its name.
func (f Frage) WertKonflikte() []int {
	return slices.DeleteFunc(f.Konflikt(), func(i int) bool { return f.Aenderungen[i].Art == ArtName })
}

// WertJetzt is what the phone has instead of change i's value before (its fresh card); "" none.
func (f Frage) WertJetzt(i int) string { return f.Aenderungen[i].jetztWert() }

// KonfliktNamen are what the phone has now and what f's conflict would write over it: the phone's
// row as it said it (AmHandyTeile), else jetzt (the mirror's card); the name 1:1 after. false: no
// conflict of its name.
func (f Frage) KonfliktNamen(jetzt namen.Name) (namen.Name, namen.Name, bool) {
	nr := f.namenKonflikt()
	if len(nr) == 0 {
		return namen.Name{}, namen.Name{}, false
	}
	a := f.Aenderungen[nr[0]]
	if a.AmHandyTeile != nil {
		jetzt = *a.AmHandyTeile
	}
	return jetzt, *a.NachherTeile, true
}

// Konflikte are wer's answers about their own Handy-Kontakt uid with a change to decide again, the
// newest first.
func (s *Store) Konflikte(wer, uid string) []Frage {
	var out []Frage
	for _, f := range s.read() {
		if f.Wer == wer && f.UID == uid && uid != "" && len(f.Konflikt()) > 0 {
			out = append(out, f)
		}
	}
	slices.SortFunc(out, func(a, b Frage) int { return b.Entschieden.Compare(*a.Entschieden) })
	return out
}

// NameNochmal is „<B> eintragen“ of wer's answer id: its name goes to the phone again as one change
// 1:1, made against jetzt — what the phone has now (KonfliktNamen) — and the rest of the answer
// stays as it was; while names do not go to the phone it is held (Angehalten). ErrWeg when there is
// no such conflict.
func (s *Store) NameNochmal(id, wer string, jetzt namen.Name) (Frage, error) {
	return s.konfliktEnde(id, wer, Frage.namenKonflikt, func(f *Frage, nr []int) {
		v, n, _ := f.KonfliktNamen(jetzt)
		for _, i := range nr {
			f.Aenderungen[i].Stand = Abgelehnt // replaced by the change below
		}
		stand := Angenommen
		if !NamenAnsTelefon {
			stand = Angehalten // Schutz 2026-11-30 (sperre.go)
		}
		f.Aenderungen = append(f.Aenderungen, Aenderung{Art: ArtName, Vorher: v.Text(), Nachher: n.Text(), VorherTeile: &v, NachherTeile: &n, Stand: stand})
		f.Handy = nil
	})
}

// NameLassen is „<A> lassen“ of wer's answer id: its name is not written, the phone's stays.
func (s *Store) NameLassen(id, wer string) (Frage, error) {
	return s.konfliktEnde(id, wer, Frage.namenKonflikt, lassen)
}

// WertNochmal is „<B> eintragen“ of change nr of wer's answer id, a value: it goes to the phone again,
// made against what the phone has now. ErrWeg when it is no such conflict.
func (s *Store) WertNochmal(id, wer string, nr int) (Frage, error) {
	return s.konfliktEnde(id, wer, wertNr(nr), func(f *Frage, nrs []int) {
		f.Aenderungen[nr].Stand = Abgelehnt // replaced by the change below
		f.Aenderungen = append(f.Aenderungen, f.Aenderungen[nr].nochmal())
		f.Handy = nil
	})
}

// WertLassen is „<A> lassen“ of change nr of wer's answer id: the phone's value stays.
func (s *Store) WertLassen(id, wer string, nr int) (Frage, error) {
	return s.konfliktEnde(id, wer, wertNr(nr), lassen)
}

// wertNr picks change nr of an answer's value conflicts.
func wertNr(nr int) func(Frage) []int {
	return func(f Frage) []int {
		return slices.DeleteFunc(f.WertKonflikte(), func(i int) bool { return i != nr })
	}
}

// lassen leaves the phone's: the changes nr are not written.
func lassen(f *Frage, nr []int) {
	for _, i := range nr {
		f.Aenderungen[i].Stand = Abgelehnt
	}
}

// konfliktEnde runs fn on wer's answer id with the numbers welche picks of its conflicts, kept and
// told; ErrWeg none.
func (s *Store) konfliktEnde(id, wer string, welche func(Frage) []int, fn func(*Frage, []int)) (Frage, error) {
	var f Frage
	err := s.change(func(all []Frage) ([]Frage, error) {
		i := slices.IndexFunc(all, func(f Frage) bool { return f.ID == id && f.Wer == wer && len(welche(f)) > 0 })
		if i < 0 {
			return nil, ErrWeg
		}
		fn(&all[i], welche(all[i]))
		now := s.now()
		all[i].Entschieden = &now
		f = all[i]
		return all, nil
	})
	s.melden(f, err)
	return f, err
}

// konfliktAlt is a name in the old form taken for the phone: held for the owner's look, never sent.
func konfliktAlt(f Frage, a Aenderung) bool {
	return f.UID != "" && a.Stand == Angenommen && AltesFormat(a)
}

// ZusatzAenderung is the owner's Zusatz z for their own contact ct as one change of its name 1:1
// (Namen-Entwurf 2026-11-30: the Zusatz is the name's suffix, no change of its own).
func ZusatzAenderung(ct caldav.Contact, z string) Aenderung {
	v := TeileVon(ct)
	n := v
	n.Suffix, n.Anzeige, n.Zeile, n.Version = z, "", 0, ""
	return Aenderung{Art: ArtName, Vorher: v.Text(), Nachher: n.Text(), VorherTeile: &v, NachherTeile: &n}
}
