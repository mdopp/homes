package kontaktantwort

import (
	"slices"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/namen"
)

// A name is one unit (field bug 2026-11-30: „Björn Würfel“ → „Björn“ written, „Siebrands)“ →
// „Würfel geb. Siebrands“ refused, and the contact read „Björn Siebrands)“). Whatever decided it
// per field — a link's answer, Immich's name, Namen aufräumen — it goes to the phone and into a
// card as one change of art name: the whole name before and after, written all or none. A phone
// whose name is no longer the one before says what it has (AmHandy); the owner then writes it
// anyway (Erzwingen) or adjusts it (NameFuersTelefon).

// ArtName is a whole name's change (VorherName → NachherName).
const ArtName = "name"

// GanzerName is a whole name: first name (with any further given names), last name, the Zusatz and
// the display name made of them. Zusatz nil is no part of the change: the phone's own is
// neither compared nor changed (JSON: no key "zusatz").
type GanzerName struct {
	Vorname  string  `json:"vorname"`
	Nachname string  `json:"nachname"`
	Zusatz   *string `json:"zusatz,omitempty"`
	Anzeige  string  `json:"anzeige"`
}

// dav is n as Radicale writes it.
func (n GanzerName) dav() *caldav.Namensteile {
	return &caldav.Namensteile{Vorname: n.Vorname, Nachname: n.Nachname, Zusatz: n.Zusatz}
}

// mitAnzeige is n in its normal form (namen.Form), with its display name.
func (n GanzerName) mitAnzeige() GanzerName {
	n.Vorname, n.Nachname = namen.Form(n.Vorname), namen.Form(n.Nachname)
	if n.Zusatz != nil {
		z := namen.Form(*n.Zusatz)
		n.Zusatz = &z
	}
	n.Anzeige = n.dav().Anzeige("")
	return n
}

// Text is the name as the page says it: its display name, „Name (Zusatz)“.
func (n GanzerName) Text() string { return n.mitAnzeige().Anzeige }

// Namensaenderung is f's change of the name of stand as one (ArtName) and the numbers of the
// changes it is made of; false when none changes the first or last name. Changes made field by
// field (vorname, nachname, and with them the Zusatz) are merged: the name before is f's, with
// each part's own before, and after it the parts taken. A Zusatz alone stays its own change. Of a
// name not written (Uebersprungen), a part the phone wrote before names went whole is its after.
func (f Frage) Namensaenderung(stand string) (Aenderung, []int, bool) {
	vorher := GanzerName{Vorname: f.Vorher.Vorname, Nachname: f.Vorher.Nachname}
	nachher := vorher
	var nr []int
	zusatz := -1
	for i, a := range f.Aenderungen {
		switch {
		case stand == Uebersprungen && a.Stand == Uebernommen && a.Art == "vorname": // written before names went whole: on the phone now
			vorher.Vorname, nachher.Vorname = a.Nachher, a.Nachher
		case stand == Uebersprungen && a.Stand == Uebernommen && a.Art == "nachname":
			vorher.Nachname, nachher.Nachname = a.Nachher, a.Nachher
		case a.Stand != stand:
		case a.Art == ArtName && (a.NachherTeile != nil || a.VorherName != nil && a.NachherName != nil):
			return a, []int{i}, true
		case a.Art == "vorname":
			vorher.Vorname, nachher.Vorname, nr = a.Vorher, a.Nachher, append(nr, i)
		case a.Art == "nachname":
			vorher.Nachname, nachher.Nachname, nr = a.Vorher, a.Nachher, append(nr, i)
		case a.Art == ArtZusatz:
			zusatz = i
		}
	}
	if len(nr) == 0 {
		return Aenderung{}, nil, false
	}
	if zusatz >= 0 {
		v, n := f.Aenderungen[zusatz].Vorher, f.Aenderungen[zusatz].Nachher
		vorher.Zusatz, nachher.Zusatz, nr = &v, &n, append(nr, zusatz)
		slices.Sort(nr)
	}
	a := f.Aenderungen[nr[0]]
	v, n := vorher.mitAnzeige(), nachher.mitAnzeige()
	return Aenderung{Art: ArtName, Vorher: v.Anzeige, Nachher: n.Anzeige, VorherName: &v, NachherName: &n, Stand: stand, AmHandy: a.AmHandy}, nr, true
}
