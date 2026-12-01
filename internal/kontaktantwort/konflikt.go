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
// the redesign (field by field, folded, or a Zusatz on its own) is never sent any more: it waits
// here the same way, to be looked at again.

// AltesFormat says whether a is a name in the form before the redesign: a first or last name or a
// Zusatz on its own, or a whole name folded (no NachherTeile).
func AltesFormat(a Aenderung) bool {
	return a.Art == "vorname" || a.Art == "nachname" || a.Art == ArtZusatz || a.Art == ArtName && a.NachherTeile == nil
}

// konfliktStand says whether a change in stand is decided again: a name 1:1 the phone did not write,
// or one in the old form taken, held or not written.
func konfliktStand(a Aenderung) bool {
	if AltesFormat(a) {
		return a.Stand == Angenommen || a.Stand == Angehalten || a.Stand == Uebersprungen
	}
	return a.Art == ArtName && a.Stand == Uebersprungen
}

// Konflikt are the numbers of f's name changes its owner decides again; none for a new contact.
func (f Frage) Konflikt() []int {
	var out []int
	for i, a := range f.Aenderungen {
		if f.Buch == Privat && f.UID != "" && f.Entschieden != nil && konfliktStand(a) {
			out = append(out, i)
		}
	}
	return out
}

// KonfliktNamen are what the phone has now and what f's conflict would write over it: the phone's
// row as it said it (AmHandyTeile), else jetzt (the mirror's card); the name 1:1 after, or the old
// form's first and last name (and Zusatz) over jetzt's other parts. false: no conflict.
func (f Frage) KonfliktNamen(jetzt namen.Name) (namen.Name, namen.Name, bool) {
	nr := f.Konflikt()
	if len(nr) == 0 {
		return namen.Name{}, namen.Name{}, false
	}
	for _, i := range nr {
		if a := f.Aenderungen[i]; !AltesFormat(a) {
			if a.AmHandyTeile != nil {
				jetzt = *a.AmHandyTeile
			}
			return jetzt, *a.NachherTeile, true
		}
	}
	as := make([]Aenderung, 0, len(nr))
	for _, i := range nr {
		as = append(as, f.Aenderungen[i])
	}
	g, _ := Ziel(Gefaltet(caldav.Contact{Given: jetzt.Vorname, Family: jetzt.Nachname, Teile: jetzt}), as)
	neu := jetzt
	neu.Vorname, neu.Nachname, neu.Weitere, neu.Anzeige, neu.Zeile, neu.Version = g.Vorname, g.Nachname, "", "", 0, ""
	if g.Zusatz != nil {
		neu.Suffix = *g.Zusatz
	}
	return jetzt, neu, true
}

// Konflikte are wer's answers about their own Handy-Kontakt uid with a name to decide again, the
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
	return s.konfliktEnde(id, wer, func(f *Frage, nr []int) {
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
	return s.konfliktEnde(id, wer, func(f *Frage, nr []int) {
		for _, i := range nr {
			f.Aenderungen[i].Stand = Abgelehnt
		}
	})
}

// konfliktEnde runs fn on wer's answer id with its conflict's numbers, kept and told; ErrWeg none.
func (s *Store) konfliktEnde(id, wer string, fn func(*Frage, []int)) (Frage, error) {
	var f Frage
	err := s.change(func(all []Frage) ([]Frage, error) {
		i := slices.IndexFunc(all, func(f Frage) bool { return f.ID == id && f.Wer == wer && len(f.Konflikt()) > 0 })
		if i < 0 {
			return nil, ErrWeg
		}
		fn(&all[i], all[i].Konflikt())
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
