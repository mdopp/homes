package kontaktantwort

import (
	"github.com/mdopp/homes/internal/namen"
)

// A name is one unit, 1:1 (field bug 2026-11-30; Namen-Entwurf 2026-11-30, owner „Ja“): whatever
// decided it — a link's answer, Immich's name, Namen aufräumen, the Zusatz — it goes to the phone
// and into a card as one change of art name, the name before exactly as the phone had it and the
// name after (namen.Name), written all or none. Nothing is folded and nothing read out of a
// display name; a phone that has another name says it, and its owner decides (konflikt.go).

// ArtName is a whole name's change (VorherTeile → NachherTeile).
const ArtName = "name"

// altName is a name as answers stored it before the redesign (vorher_name, nachher_name, am_handy:
// the further given names folded into the first, the Zusatz beside it). It is read, never made:
// such a name goes to no phone, its owner looks at it again (AltesFormat, KonfliktNamen).
type altName struct {
	Vorname  string  `json:"vorname"`
	Nachname string  `json:"nachname"`
	Zusatz   *string `json:"zusatz,omitempty"`
	Anzeige  string  `json:"anzeige"`
}

// Namensaenderung is f's name 1:1 of stand and its number; false none.
func (f Frage) Namensaenderung(stand string) (Aenderung, int, bool) {
	for i, a := range f.Aenderungen {
		if a.Stand == stand && a.Art == ArtName && a.NachherTeile != nil {
			return a, i, true
		}
	}
	return Aenderung{}, -1, false
}

// HandFelder is n as its fields are set by hand on a phone: „Vorname / Nachname“ („–“ an empty
// one), the further given names with the first, a Zusatz in brackets.
func HandFelder(n namen.Name) string {
	vor, nach := namen.Form(n.Praefix+" "+n.Vorname+" "+n.Weitere), namen.Form(n.Nachname)
	t := map[bool]string{true: "–", false: vor}[vor == ""] + " / " + map[bool]string{true: "–", false: nach}[nach == ""]
	if z := namen.Form(n.Suffix); z != "" {
		return t + " (" + z + ")"
	}
	return t
}
