package kontaktantwort

import (
	"encoding/hex"
	"slices"
	"strings"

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
		case a.Art == ArtName && a.VorherName != nil && a.NachherName != nil:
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

// NameVon is ct's name as its card has it: N's first and last name, its Zusatz.
func NameVon(ct caldav.Contact) GanzerName {
	f := FelderVon(ct)
	z := ct.Suffix
	return GanzerName{Vorname: f.Vorname, Nachname: f.Nachname, Zusatz: &z}.mitAnzeige()
}

// NameKaputt says whether ct's name looks broken (field bug 2026-11-30, „Björn Siebrands)“): a
// bracket without its other half in a part or the whole, or the last name inside the first.
func NameKaputt(ct caldav.Contact) bool {
	n := NameVon(ct)
	if n.Vorname == "" || n.Nachname == "" {
		return unpaarig(ct.Name)
	}
	ws := strings.Fields(n.Vorname)
	return unpaarig(n.Vorname) || unpaarig(n.Nachname) || unpaarig(ct.Name) || len(ws) > 1 && slices.Contains(ws, n.Nachname)
}

// unpaarig says whether s has a bracket without its other half.
func unpaarig(s string) bool {
	for _, p := range []string{"()", "[]"} {
		tiefe := 0
		for _, r := range s {
			switch r {
			case rune(p[0]):
				tiefe++
			case rune(p[1]):
				tiefe--
			}
			if tiefe < 0 {
				return true
			}
		}
		if tiefe != 0 {
			return true
		}
	}
	return false
}

// NameVorschlag is the name „Name reparieren“ suggests for ct: its words without stray brackets,
// a word in brackets after the name as its Zusatz, the last other word the last name.
func NameVorschlag(ct caldav.Contact) GanzerName {
	n := NameVon(ct)
	ws := strings.Fields(n.Vorname + " " + n.Nachname)
	for i, w := range ws { // „Björn Würfel Siebrands)“: its „(“ was lost after a first and last name
		if i >= 2 && strings.HasSuffix(w, ")") && !strings.Contains(w, "(") {
			ws[i] = "(" + w
		}
	}
	ganz := strings.Join(ws, " ")
	if !unpaarig(ct.Name) && strings.Contains(ct.Name, "(") {
		ganz = ct.Name
	}
	name, zusatz := zusatzIm(caldav.Contact{Name: ganz}, nil)
	if zusatz == "" {
		zusatz = deref(n.Zusatz)
	}
	ws = strings.Fields(strings.NewReplacer("(", " ", ")", " ", "[", " ", "]", " ").Replace(name))
	out := GanzerName{Zusatz: &zusatz}
	switch len(ws) {
	case 0:
	case 1:
		out.Vorname = ws[0]
	default:
		out.Vorname, out.Nachname = strings.Join(ws[:len(ws)-1], " "), ws[len(ws)-1]
	}
	return out.mitAnzeige()
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// NameFuersTelefon keeps a whole name wer decided for their own Handy-Kontakt uid, for the phone
// to write: nachher where the phone still has vorher, or with erzwingen whatever it has („Trotzdem
// so eintragen“). Its contact page follows it (Reparatur) as it follows a link's answer; a repair
// of the same contact still waiting is replaced. ErrWeg without a contact or a name; ErrNamen while
// names do not go to the phone.
func (s *Store) NameFuersTelefon(wer, uid string, vorher, nachher GanzerName, erzwingen bool) (Frage, error) {
	nachher = nachher.mitAnzeige()
	if strings.TrimSpace(uid) == "" || nachher.Vorname+nachher.Nachname == "" {
		return Frage{}, ErrWeg
	}
	if !NamenAnsTelefon { // Schutz 2026-11-30 (sperre.go)
		return Frage{}, ErrNamen
	}
	id, err := s.random(8)
	if err != nil {
		return Frage{}, err
	}
	now := s.now()
	vorher = vorher.mitAnzeige()
	a := Aenderung{Art: ArtName, Vorher: vorher.Anzeige, Nachher: nachher.Anzeige, VorherName: &vorher, NachherName: &nachher, Erzwingen: erzwingen, Stand: Angenommen}
	f := Frage{ID: hex.EncodeToString(id), Wer: wer, Buch: Privat, UID: uid, Vorher: Felder{Vorname: vorher.Vorname, Nachname: vorher.Nachname},
		Am: now, Bis: now, Beantwortet: &now, Entschieden: &now, Aenderungen: []Aenderung{a}, Reparatur: true}
	err = s.change(func(all []Frage) ([]Frage, error) {
		all = slices.DeleteFunc(all, func(o Frage) bool { return o.Reparatur && o.Wer == wer && o.UID == uid && o.WartetAufsHandy() })
		return append(all, f), nil
	})
	s.melden(f, err)
	return f, err
}
