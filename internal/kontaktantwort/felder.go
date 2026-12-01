package kontaktantwort

import (
	"cmp"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/namen"
)

// Adresse is a postal address as the page asks for it: street and house
// number apart (owner 2026-11-08). Wie is the card's street line as it was
// read, so the line is found again; the page never shows or sends it.
type Adresse struct {
	Strasse    string `json:"strasse,omitempty"`
	Hausnummer string `json:"hausnummer,omitempty"`
	PLZ        string `json:"plz,omitempty"`
	Ort        string `json:"ort,omitempty"`
	Land       string `json:"land,omitempty"`
	Wie        string `json:"wie,omitempty"`
}

// Leer says whether every part is blank.
func (a Adresse) Leer() bool { a.Wie = ""; return a == Adresse{} }

// gleich says whether a and b are the same address, however a was read.
func (a Adresse) gleich(b Adresse) bool {
	a, b = a.geteilt(), b.geteilt()
	a.Wie, b.Wie = "", ""
	return a == b
}

// geteilt is a with its house number apart from the street: a card's
// street line holds both, in either order.
func (a Adresse) geteilt() Adresse {
	if a.Hausnummer == "" && a.Strasse != "" {
		if a.Wie == "" {
			a.Wie = a.Strasse
		}
		a.Strasse, a.Hausnummer = Strassenteile(a.Strasse)
	}
	return a
}

// StrassenZeile is street and number as the address's country writes them.
func (a Adresse) StrassenZeile() string { return Strassenzeile(a.Strasse, a.Hausnummer, a.Land) }

// Zeile is the address on one line, as a letter has it.
func (a Adresse) Zeile() string {
	var ps []string
	for _, p := range []string{a.StrassenZeile(), strings.TrimSpace(a.PLZ + " " + a.Ort), a.Land} {
		if p != "" {
			ps = append(ps, p)
		}
	}
	return strings.Join(ps, ", ")
}

// dav is the address as Radicale writes it; alt: as the card has it.
func (a Adresse) dav(alt bool) *caldav.Address {
	street := a.StrassenZeile()
	if alt && a.Wie != "" {
		street = a.Wie
	}
	return &caldav.Address{Street: street, Code: a.PLZ, Locality: a.Ort, Country: a.Land}
}

// Zeilenweise is a for the phone, whose contact has one street line: the
// street and number in it (alt: the line as it was read); nil stays nil.
func (a *Adresse) Zeilenweise(alt bool) *Adresse {
	if a == nil {
		return nil
	}
	d := a.dav(alt)
	return &Adresse{Strasse: d.Street, PLZ: d.Code, Ort: d.Locality, Land: d.Country}
}

// Telefon is a number, its kind (one of Arten) and whether it is the main one.
type Telefon struct {
	Nummer string `json:"nummer"`
	Art    string `json:"art,omitempty"`
	Haupt  bool   `json:"haupt,omitempty"`
}

// Mail is an e-mail address, its kind (one of MailArten) and whether it is
// the main one.
type Mail struct {
	Adresse string `json:"adresse"`
	Art     string `json:"art,omitempty"`
	Haupt   bool   `json:"haupt,omitempty"`
}

// Arten are the kinds of numbers, MailArten of e-mail addresses (owner
// 2026-11-08); "andere" is a vCard line without one of these TYPEs.
var (
	Arten     = []string{"mobil", "privat", "geschaeftlich", Andere}
	MailArten = []string{"privat", "geschaeftlich", Andere}
)

// Andere is the kind of a number or address that has none of the others.
const Andere = "andere"

// art is kind as one of arten: a card's "" (no such TYPE) and anything else is Andere.
func art(kind string, arten []string) string {
	if slices.Contains(arten, kind) {
		return kind
	}
	return Andere
}

// Felder are the fields the page shows and the contact may check and add
// (owner 2026-11-07): first and last name, numbers with their kind, e-mail
// addresses, postal addresses, the birthday (day, month, the year if they
// like), company and position, nicknames and gamer tags (owner 2026-11-29); in an answer also their own photo and a
// message to the person who sent the link (owner 2026-11-08). Nothing
// else. In an answer each list keeps the places of the fields shown: an
// empty one at a place is that field taken away; what follows is new.
type Felder struct {
	Vorname    string    `json:"vorname,omitempty"`
	Nachname   string    `json:"nachname,omitempty"`
	Telefone   []Telefon `json:"telefone,omitempty"`
	Mails      []Mail    `json:"mails,omitempty"`
	Adressen   []Adresse `json:"adressen,omitempty"`
	Geburtstag string    `json:"geburtstag,omitempty"` // JJJJ-MM-TT, or --MM-TT without a year
	Firma      string    `json:"firma,omitempty"`
	Position   string    `json:"position,omitempty"`
	Spitznamen []string  `json:"spitznamen,omitempty"` // owner 2026-11-29, any number (spitznamen.go)
	Profile    []Profil  `json:"profile,omitempty"`    // gamer tags and profiles, each on its platform
	Foto       []byte    `json:"-"`                    // an answer's photo, a JPEG Foto made
	Nachricht  string    `json:"-"`                    // an answer's message
	// The name 1:1 (Namen-Entwurf 2026-11-30): Teile is a card's name as the phone has it, which the
	// form shows as it stands („So steht dein Name bei …“); Weitere and Praefix are the fields the
	// form shows beside Vorname and Nachname where the phone has them (NameFeld). Teile nil: no card
	// (a new person's), the two fields alone.
	Weitere string      `json:"weitere,omitempty"`
	Praefix string      `json:"praefix,omitempty"`
	Teile   *namen.Name `json:"teile,omitempty"`
}

// Name is the name as a list shows it: a card's as its Text, else first and last, else the company.
func (f Felder) Name() string {
	if f.Teile != nil && f.Teile.Text() != "" {
		return f.Teile.Text()
	}
	if n := strings.TrimSpace(f.Vorname + " " + f.Nachname); n != "" {
		return n
	}
	return f.Firma
}

// NameFeld says whether the form shows the field feld (weitere, praefix) of the name t: where the
// phone has it and the name is not known by its display name alone (Namen-Entwurf 2026-11-30,
// decision 3). The suffix — the owner's Zusatz — never.
func NameFeld(t namen.Name, feld string) bool {
	v := map[string]string{"weitere": t.Weitere, "praefix": t.Praefix}[feld]
	return !t.NurAnzeige() && strings.TrimSpace(v) != ""
}

// teileAenderung is the guest's name as one change of v, the name as the phone has it (Namen-Entwurf
// 2026-11-30): the fields they were shown over v's parts; the suffix (the owner's Zusatz) and the
// phonetic parts stay, the display name is left to the phone. A name known by its display name
// alone starts from empty fields: what is typed is the whole name then. Nothing typed, or the same
// name: none.
func teileAenderung(v namen.Name, n Felder) (Aenderung, bool) {
	if namen.Form(n.Vorname+n.Nachname+n.Weitere+n.Praefix) == "" {
		return Aenderung{}, false
	}
	neu := namen.Name{Vorname: n.Vorname, Nachname: n.Nachname, Suffix: v.Suffix, PhonVorname: v.PhonVorname, PhonWeitere: v.PhonWeitere, PhonNachname: v.PhonNachname}
	if !v.NurAnzeige() {
		neu.Weitere, neu.Praefix = v.Weitere, v.Praefix
	}
	if NameFeld(v, "weitere") {
		neu.Weitere = n.Weitere
	}
	if NameFeld(v, "praefix") {
		neu.Praefix = n.Praefix
	}
	if neu.Gleich(v) {
		return Aenderung{}, false
	}
	return Aenderung{Art: ArtName, Vorher: v.Text(), Nachher: neu.Text(), VorherTeile: &v, NachherTeile: &neu}, true
}

// Grenze is how many of each kind an answer may hold, how long a value,
// and how long the message.
const (
	GrenzeJeArt     = 12
	GrenzeWert      = 200
	GrenzeNachricht = 1000
)

// TeileVon is ct's name 1:1: as the card has it (caldav.Contact.Teile), or for a contact made in
// Homes without them its given and family name, its Zusatz and its FN.
func TeileVon(ct caldav.Contact) namen.Name {
	if ct.Teile != (namen.Name{}) {
		return ct.Teile
	}
	return namen.Name{Vorname: ct.Given, Nachname: ct.Family, Suffix: ct.Suffix, Anzeige: ct.Name}
}

// FelderVon are a card's fields. A card without N (Homes' own write FN
// only) is split: the last word the last name.
func FelderVon(ct caldav.Contact) Felder {
	t := TeileVon(ct)
	f := Felder{Firma: eineZeile(ct.Company), Position: eineZeile(ct.Title), Teile: &t}
	if !t.NurAnzeige() { // the parts as they are; a name known by its display name alone is never split (Namen-Entwurf 2026-11-30)
		f.Vorname, f.Nachname, f.Weitere, f.Praefix = eineZeile(t.Vorname), eineZeile(t.Nachname), eineZeile(t.Weitere), eineZeile(t.Praefix)
	}
	for i, p := range ct.Phones {
		if p = eineZeile(p); p != "" {
			f.Telefone = append(f.Telefone, Telefon{p, art(at(ct.PhoneKinds, i), Arten), at(ct.PhonePrefs, i)})
		}
	}
	for i, m := range ct.Emails {
		if m = eineZeile(m); m != "" {
			f.Mails = append(f.Mails, Mail{m, art(at(ct.EmailKinds, i), MailArten), at(ct.EmailPrefs, i)})
		}
	}
	if caldav.ValidBirthday(ct.Birthday) {
		f.Geburtstag = ct.Birthday
	}
	for _, a := range ct.Postal {
		f.Adressen = append(f.Adressen, Adresse{Strasse: a.Street, PLZ: a.Code, Ort: a.Locality, Land: a.Country}.geteilt())
	}
	f.Spitznamen, f.Profile = spitznamenVon(ct)
	return f
}

// eineZeile is s on one line, trimmed, without control characters and
// what shows nothing (namen.Sichtbar), at most GrenzeWert characters.
func eineZeile(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, namen.Sichtbar(s))
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > GrenzeWert {
		s = string(r[:GrenzeWert])
	}
	return s
}

// Sauber is an answer's fields as they are kept: each value on one line
// and cut to its length, each list cut to GrenzeJeArt, a kind one of its
// kinds, one main one of each list at most, the message cut to its length.
func Sauber(f Felder) Felder {
	out := Felder{Vorname: eineZeile(f.Vorname), Nachname: eineZeile(f.Nachname), Weitere: eineZeile(f.Weitere), Praefix: eineZeile(f.Praefix), Teile: f.Teile, Geburtstag: strings.TrimSpace(f.Geburtstag),
		Firma: eineZeile(f.Firma), Position: eineZeile(f.Position), Foto: f.Foto, Nachricht: nachricht(f.Nachricht)}
	haupt := false
	for _, t := range f.Telefone[:min(len(f.Telefone), GrenzeJeArt)] {
		n := eineZeile(t.Nummer)
		t.Haupt = t.Haupt && n != "" && !haupt
		haupt = haupt || t.Haupt
		out.Telefone = append(out.Telefone, Telefon{n, art(t.Art, Arten), t.Haupt})
	}
	haupt = false
	for _, m := range f.Mails[:min(len(f.Mails), GrenzeJeArt)] {
		a := eineZeile(m.Adresse)
		m.Haupt = m.Haupt && a != "" && !haupt
		haupt = haupt || m.Haupt
		out.Mails = append(out.Mails, Mail{a, art(m.Art, MailArten), m.Haupt})
	}
	for _, a := range f.Adressen[:min(len(f.Adressen), GrenzeJeArt)] {
		x := Adresse{Strasse: eineZeile(a.Strasse), Hausnummer: eineZeile(a.Hausnummer), PLZ: eineZeile(a.PLZ), Ort: eineZeile(a.Ort), Land: eineZeile(a.Land)}.geteilt()
		x.Wie = ""
		out.Adressen = append(out.Adressen, x)
	}
	out.Spitznamen, out.Profile = sauberSpitznamen(f.Spitznamen), sauberProfile(f.Profile)
	return out
}

// nachricht is the message with its lines, without control characters and what shows nothing
// (namen.Sichtbar), cut to GrenzeNachricht.
func nachricht(s string) string {
	s = strings.Map(func(r rune) rune {
		if (r < 0x20 && r != '\n') || r == 0x7f {
			return -1
		}
		return r
	}, namen.Sichtbar(strings.ReplaceAll(s, "\r\n", "\n")))
	if r := []rune(strings.TrimSpace(s)); len(r) > GrenzeNachricht {
		return string(r[:GrenzeNachricht])
	}
	return strings.TrimSpace(s)
}

// Aenderung is one field, before → after; Vorher "" is new, Nachher ""
// taken away. A number or an e-mail address carries its kind and whether
// it is the main one before and after; the photo is Bild, the message
// (Art notiz) Nachher.
type Aenderung struct {
	Art            string   `json:"art"` // name (ArtName) | vorname | nachname | telefon | mail | adresse | geburtstag | firma | position | spitzname | profil (its Art the platform) | foto | notiz | beziehung (only Store.Handy's)
	Vorher         string   `json:"vorher,omitempty"`
	Nachher        string   `json:"nachher,omitempty"`
	VorherArt      string   `json:"vorher_art,omitempty"`
	NachherArt     string   `json:"nachher_art,omitempty"`
	NachherLabel   string   `json:"nachher_label,omitempty"` // a relation's German word for a row of its own (TYPE_CUSTOM), "" its kind's type
	VorherHaupt    bool     `json:"vorher_haupt,omitempty"`
	NachherHaupt   bool     `json:"nachher_haupt,omitempty"`
	VorherAdresse  *Adresse `json:"vorher_adresse,omitempty"`
	NachherAdresse *Adresse `json:"nachher_adresse,omitempty"`
	Bild           []byte   `json:"bild,omitempty"`     // a JPEG of at most FotoKante pixels
	Hinweise       []string `json:"hinweise,omitempty"` // what the checks found
	Stand          string   `json:"stand,omitempty"`
	// A whole name (ArtName, name.go): before and after; Erzwingen writes it whatever the phone
	// has; AmHandy is the name the phone had instead when it did not write it.
	VorherName  *GanzerName `json:"vorher_name,omitempty"`
	NachherName *GanzerName `json:"nachher_name,omitempty"`
	Erzwingen   bool        `json:"erzwingen,omitempty"`
	AmHandy     *GanzerName `json:"am_handy,omitempty"`
	// A name 1:1 (namen.Name, Namen-Entwurf 2026-11-30): before as the phone had it (its row and
	// version), after; AmHandyTeile is the row as the phone has it instead when it did not write it.
	VorherTeile  *namen.Name `json:"vorher_teile,omitempty"`
	NachherTeile *namen.Name `json:"nachher_teile,omitempty"`
	AmHandyTeile *namen.Name `json:"am_handy_teile,omitempty"`
}

// Entfernen says whether the change takes a field away (owner 2026-11-08:
// only when the person ticks it).
func (a Aenderung) Entfernen() bool { return a.Vorher != "" && a.Nachher == "" }

// NurAngekreuzt says whether only a tick takes it, never „Alle übernehmen“:
// a removal, and the message added to the note.
func (a Aenderung) NurAngekreuzt() bool { return a.Entfernen() || a.Art == "notiz" }

// Vergleich is every field the answer changes, in the page's order. A
// number written another way (spaces, dashes) with the same kind is no
// change; a name or company cleared is none either (the card keeps it).
// A new number or address the card has already (a browser's autofill) is
// none. The photo and the message come last.
func Vergleich(vorher, nachher Felder) []Aenderung {
	var out []Aenderung
	einzeln := func(art, v, n string, leerErlaubt bool) {
		if v != n && (n != "" || leerErlaubt) {
			out = append(out, Aenderung{Art: art, Vorher: v, Nachher: n})
		}
	}
	if vorher.Teile != nil { // a card's name: one change, 1:1 (Namen-Entwurf 2026-11-30)
		if a, ok := teileAenderung(*vorher.Teile, nachher); ok {
			out = append(out, a)
		}
	} else {
		einzeln("vorname", vorher.Vorname, nachher.Vorname, vorher.Nachname != "" || nachher.Nachname != "")
		einzeln("nachname", vorher.Nachname, nachher.Nachname, vorher.Vorname != "" || nachher.Vorname != "")
	}
	out = append(out, telefone(vorher.Telefone, nachher.Telefone)...)
	out = append(out, mails(vorher.Mails, nachher.Mails)...)
	out = append(out, adressen(vorher.Adressen, nachher.Adressen)...)
	einzeln("geburtstag", vorher.Geburtstag, nachher.Geburtstag, true)
	einzeln("firma", vorher.Firma, nachher.Firma, true)
	einzeln("position", vorher.Position, nachher.Position, true)
	out = append(out, spitznamenVergleich(vorher, nachher)...)
	if len(nachher.Foto) > 0 {
		out = append(out, Aenderung{Art: "foto", Bild: nachher.Foto})
	}
	einzeln("notiz", "", nachher.Nachricht, false)
	return out
}

// at is the place i of vs, the zero value past its end.
func at[T any](vs []T, i int) T {
	var zero T
	if i < len(vs) {
		return vs[i]
	}
	return zero
}

// eintrag is a number or an e-mail address as Vergleich compares them.
type eintrag struct {
	wert, art string
	haupt     bool
}

// eintraege compares two lists place by place: same is one value however
// written; a new one the list has already is none.
func eintraege(was string, vorher, nachher []eintrag, arten []string, same func(string) string) []Aenderung {
	var out []Aenderung
	for i := range max(len(vorher), len(nachher)) {
		v, n := at(vorher, i), at(nachher, i)
		v.art, n.art = art(v.art, arten), art(n.art, arten)
		if same(v.wert) == same(n.wert) && (n.wert == "" || v.art == n.art && v.haupt == n.haupt) {
			continue
		}
		if i >= len(vorher) && slices.ContainsFunc(vorher, func(x eintrag) bool { return same(x.wert) == same(n.wert) }) {
			continue
		}
		a := Aenderung{Art: was, Vorher: v.wert, Nachher: n.wert, VorherHaupt: v.haupt}
		if v.wert != "" {
			a.VorherArt = v.art
		}
		if n.wert != "" {
			a.NachherArt, a.NachherHaupt = n.art, n.haupt
		}
		out = append(out, a)
	}
	return out
}

func telefone(vorher, nachher []Telefon) []Aenderung {
	e := func(ts []Telefon) (out []eintrag) {
		for _, t := range ts {
			out = append(out, eintrag{t.Nummer, t.Art, t.Haupt})
		}
		return out
	}
	return eintraege("telefon", e(vorher), e(nachher), Arten, nummer)
}

func mails(vorher, nachher []Mail) []Aenderung {
	e := func(ms []Mail) (out []eintrag) {
		for _, m := range ms {
			out = append(out, eintrag{m.Adresse, m.Art, m.Haupt})
		}
		return out
	}
	return eintraege("mail", e(vorher), e(nachher), MailArten, strings.ToLower)
}

func adressen(vorher, nachher []Adresse) []Aenderung {
	var out []Aenderung
	for i := range max(len(vorher), len(nachher)) {
		v, n := at(vorher, i).geteilt(), at(nachher, i)
		if v.gleich(n) || (i >= len(vorher) && (n.Leer() || slices.ContainsFunc(vorher, n.gleich))) {
			continue
		}
		a := Aenderung{Art: "adresse", Vorher: v.Zeile(), Nachher: n.Zeile()}
		if !v.Leer() {
			a.VorherAdresse = &v
		}
		if !n.Leer() {
			a.NachherAdresse = &n
		}
		out = append(out, a)
	}
	return out
}

func ziffern(s string) string {
	var b strings.Builder
	for i, r := range strings.TrimSpace(s) {
		if (r >= '0' && r <= '9') || (r == '+' && i == 0) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// nummer is a number as compared: 0171 … and +49 171 … are one, an autofill's other form no new one (owner 2026-11-11).
func nummer(s string) string { return caldav.Telefon(s, "") }

// davProp is each kind's vCard property.
var davProp = map[string]string{"vorname": "N-GIVEN", "nachname": "N-FAMILY", "telefon": "TEL", "mail": "EMAIL", "adresse": "ADR",
	"geburtstag": "BDAY", "firma": "ORG", "position": "TITLE", "foto": "PHOTO", "notiz": "NOTE", "spitzname": "NICKNAME", "profil": "X-SOCIALPROFILE",
	ArtZusatz: "N-SUFFIX", ArtGruppe: "CATEGORIES", ArtUeber: "UEBER"} // the last three only a phone's (FuersTelefon), and its mirror (Spiegeln)

// Korrekturen are the accepted changes as Radicale writes them, and the
// numbers of each among f's changes (a whole name's are several). A number's or address's kind goes
// along only when it changed, so a line keeps its own TYPEs otherwise.
func Korrekturen(f Frage) ([]caldav.Korrektur, [][]int) {
	var ks []caldav.Korrektur
	var nr [][]int
	name, teile, _ := f.Namensaenderung(Angenommen)
	switch { // one whole name, never half of one (field bug 2026-11-30)
	case len(teile) > 0 && name.NachherTeile != nil:
		ks = append(ks, caldav.Korrektur{Prop: "N", AltTeile: name.VorherTeile, NeuTeile: name.NachherTeile, Immer: name.Erzwingen})
		nr = append(nr, teile)
	case len(teile) > 0:
		ks = append(ks, caldav.Korrektur{Prop: "N", AltName: name.VorherName.dav(), NeuName: name.NachherName.dav(), Immer: name.Erzwingen})
		nr = append(nr, teile)
	}
	for i, a := range f.Aenderungen {
		if a.Stand != Angenommen || davProp[a.Art] == "" || slices.Contains(teile, i) { // a relation only goes to the phone (Store.Handy)
			continue
		}
		k := caldav.Korrektur{Prop: davProp[a.Art], Alt: a.Vorher, Neu: a.Nachher, Bild: a.Bild}
		if a.NachherArt != a.VorherArt {
			k.Art = a.NachherArt
		}
		if a.Art == "profil" { // its platform, the one taken away's too
			k.Art = cmp.Or(a.NachherArt, a.VorherArt)
		}
		if haupt := a.NachherHaupt; haupt != a.VorherHaupt && a.Nachher != "" {
			k.Haupt = &haupt
		}
		if a.Art == "adresse" {
			k.Alt, k.Neu = "", ""
			if a.VorherAdresse != nil {
				k.AltAdr = a.VorherAdresse.dav(true)
			}
			if a.NachherAdresse != nil {
				k.NeuAdr = a.NachherAdresse.dav(false)
			}
		}
		ks = append(ks, k)
		nr = append(nr, []int{i})
	}
	return ks, nr
}
