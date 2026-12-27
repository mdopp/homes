package pages

import (
	"github.com/mdopp/homes/internal/kontaktantwort"
)

// What a contact on the phone will say after a correction (owner 2026-11-30: „was in welchem Feld
// landet“): field by field as the phone's contact shows it, the family's words (artText), an
// unchanged value plain, a changed or new one marked, one taken away struck through; under it the
// name as the phone's list shows it (homes-android#311: „Vorname Nachname (Zusatz)“).

// feld is one line of the preview: its kind (artText), before and after.
type feld struct {
	art, vorher, nachher string
	neu                  bool // a value added beside the others (a group): „Kita (neu)“
}

// aufraeumenFelder are v's fields before and after, as the preview shows them: the names, the
// Zusatz, each group added or taken away (owner 2026-11-30: only the change, never the groups she
// has), and the note a remark becomes.
func aufraeumenFelder(v kontaktantwort.Vorschlag) []feld {
	alt := kontaktantwort.TeileVon(v.Contact) // its parts as the phone has them; a card of FN alone has none (never a split)
	if alt.NurAnzeige() {
		alt.Vorname, alt.Nachname = "", ""
	}
	fs := []feld{{art: "vorname", vorher: alt.Vorname, nachher: v.Vorname}, {art: "nachname", vorher: alt.Nachname, nachher: v.Nachname},
		{art: kontaktantwort.ArtZusatz, vorher: v.Suffix, nachher: v.Zusatz}}
	dazu, weg := v.GruppenAenderung()
	for _, g := range weg {
		fs = append(fs, feld{art: kontaktantwort.ArtGruppe, vorher: g})
	}
	for _, g := range dazu {
		fs = append(fs, feld{art: kontaktantwort.ArtGruppe, nachher: g, neu: true})
	}
	if v.Notiz != "" {
		fs = append(fs, feld{art: "notiz", nachher: v.Notiz})
	}
	return fs
}
