package kontaktantwort

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/namen"
)

// Kennengelernt über, bei, and the Zusatz (owner 2026-11-29): the owner's own notes about a person
// in their own Handy-Kontakte — never the guest form's, never the exchange's. Über is a person
// (caldav.Contact.Ueber), bei the contact's groups, the Zusatz what stands after the name in a list
// to tell two apart („Thomas Müller (Kita)“). Each change is decided where it is made, on the
// contact's own page or the review of „Namen aufräumen“, and so is a correction for the phone
// (FuersTelefon): the phone writes it (Relation TYPE_REFERRED_BY, a group membership,
// StructuredName.SUFFIX) and its mirror brings it back.

// The kinds of these changes, as the phone reads them (Aenderung.Art).
const (
	ArtUeber  = "ueber"  // Vorher the person before, Nachher the one now ("" none)
	ArtGruppe = "gruppe" // one group added (Vorher "") or taken away (Nachher "")
	ArtZusatz = "zusatz" // the Zusatz before → after
)

// GrenzeZusatz is how long a Zusatz may be.
const GrenzeZusatz = 40

// UeberVon is the contact of all that ct's Über names (namen.Plain, its name or first and last
// name; not ct itself), nil when none or several do.
func UeberVon(ct caldav.Contact, all []caldav.Contact) *caldav.Contact {
	want := namen.Plain(ct.Ueber)
	if want == "" {
		return nil
	}
	var hit *caldav.Contact
	for i, o := range all {
		if o.UID == ct.UID || o.UID == "" || (namen.Plain(o.Name) != want && namen.Plain(o.Given+" "+o.Family) != want) {
			continue
		}
		if hit != nil {
			return nil
		}
		hit = &all[i]
	}
	return hit
}

// KenntUeber are the contacts of all one met through ct (UeberVon is ct), by name.
func KenntUeber(ct caldav.Contact, all []caldav.Contact) []caldav.Contact {
	var out []caldav.Contact
	for _, o := range all {
		if u := UeberVon(o, all); u != nil && u.UID == ct.UID {
			out = append(out, o)
		}
	}
	slices.SortFunc(out, func(a, b caldav.Contact) int { return strings.Compare(namen.Plain(a.Name), namen.Plain(b.Name)) })
	return out
}

// Zusatzvorschlag is the Zusatz Homes suggests for ct: its first group, else „über <Vorname>“ of its
// Über; "" none.
func Zusatzvorschlag(ct caldav.Contact) string {
	if gs := haushalt.Gruppen(ct); len(gs) > 0 {
		return gs[0]
	}
	if ws := strings.Fields(ct.Ueber); len(ws) > 0 {
		return "über " + ws[0]
	}
	return ""
}

// Zusatzform says whether z can be a Zusatz: one line, at most GrenzeZusatz characters, no markup.
func Zusatzform(z string) bool {
	return z == eineZeile(z) && len([]rune(z)) <= GrenzeZusatz && !strings.ContainsAny(z, "<>\"")
}

// FuersTelefon keeps changes wer decided about their own Handy-Kontakt ct for the phone to write,
// decided already (Angenommen); no review page shows them, as no link was sent. ErrWeg without a
// contact or a change.
func (s *Store) FuersTelefon(wer string, ct caldav.Contact, as []Aenderung) (Frage, error) {
	if strings.TrimSpace(ct.UID) == "" || len(as) == 0 {
		return Frage{}, ErrWeg
	}
	id, err := s.random(8)
	if err != nil {
		return Frage{}, err
	}
	now := s.now()
	as = slices.Clone(as)
	for i := range as {
		as[i].Stand = Angenommen
	}
	f := Frage{ID: hex.EncodeToString(id), Wer: wer, Buch: Privat, UID: ct.UID, Vorher: FelderVon(ct), Am: now, Bis: now, Beantwortet: &now, Entschieden: &now, Aenderungen: as}
	err = s.change(func(all []Frage) ([]Frage, error) { return append(all, f), nil })
	s.melden(f, err)
	return f, err
}

// Namen aufräumen (owner 2026-11-29): a contact named „Thomas Kita“, „Anna (Yoga)“ or „Peter Müller
// Firma X“ carries in its name what is a Zusatz and a group. Aufraeumen finds such names among
// one's own contacts and suggests the name without it, the Zusatz and the group; nothing changes
// until a row is taken, and „So lassen“ keeps a row from coming back.

// Vorschlag is one contact's suggestion: its name now, and the first and last name, Zusatz and
// group it would get.
type Vorschlag struct {
	caldav.Contact
	Vorname, Nachname, Zusatz, Gruppe string
}

// Aenderungen are the changes v takes: the names that change, the Zusatz, the group the card lacks.
func (v Vorschlag) Aenderungen() []Aenderung {
	var as []Aenderung
	alt := FelderVon(v.Contact)
	if v.Vorname != alt.Vorname {
		as = append(as, Aenderung{Art: "vorname", Vorher: alt.Vorname, Nachher: v.Vorname})
	}
	if v.Nachname != alt.Nachname {
		as = append(as, Aenderung{Art: "nachname", Vorher: alt.Nachname, Nachher: v.Nachname})
	}
	as = append(as, Aenderung{Art: ArtZusatz, Vorher: v.Suffix, Nachher: v.Zusatz})
	if v.Gruppe != "" && !haushalt.InGruppe(v.Contact, v.Gruppe) {
		as = append(as, Aenderung{Art: ArtGruppe, Nachher: v.Gruppe})
	}
	return as
}

// Ortswoerter are words that say where one met a person; one at the end of a name is its Zusatz.
var Ortswoerter = strings.Fields("Kita Kindergarten Krippe Schule Grundschule Gymnasium Hort Uni Studium Arbeit Büro Firma Kollege Kollegin " +
	"Verein Sport Fußball Fussball Handball Tennis Turnen Yoga Pilates Gym Fitness Chor Musikschule Kirche Nachbar Nachbarin Urlaub Praxis Arzt Ärztin")

// Aufraeumen are the suggestions for all (one's own contacts), by name: a trailing parenthesis, a
// place word (Ortswoerter) and what follows it, or a last word that is one of the groups or the last
// word of two other contacts; a name keeps at least one word, a contact with a Zusatz already, one
// in lassen and a firm's are left alone.
func Aufraeumen(all []caldav.Contact, lassen map[string]bool) []Vorschlag {
	gruppen, letzte := map[string]bool{}, map[string]int{}
	for _, g := range haushalt.AlleGruppen(all) {
		gruppen[namen.Plain(g)] = true
	}
	for _, ct := range all {
		if ws := strings.Fields(ct.Name); len(ws) > 1 {
			letzte[namen.Plain(ws[len(ws)-1])]++
		}
	}
	var out []Vorschlag
	for _, ct := range all {
		if ct.UID == "" || lassen[ct.UID] || ct.Suffix != "" || ct.IsFirm() {
			continue
		}
		name, zusatz := zusatzIm(eineZeile(ct.Name), gruppen, letzte)
		if zusatz == "" || !Zusatzform(zusatz) {
			continue
		}
		ws := strings.Fields(name)
		v := Vorschlag{Contact: ct, Vorname: strings.Join(ws[:max(1, len(ws)-1)], " "), Zusatz: zusatz, Gruppe: zusatz}
		if len(ws) > 1 {
			v.Nachname = ws[len(ws)-1]
		}
		out = append(out, v)
	}
	slices.SortFunc(out, func(a, b Vorschlag) int { return strings.Compare(namen.Plain(a.Name), namen.Plain(b.Name)) })
	return out
}

// zusatzIm splits a name into the name and its Zusatz ("" none).
func zusatzIm(name string, gruppen map[string]bool, letzte map[string]int) (string, string) {
	if i := strings.LastIndex(name, " ("); i > 0 && strings.HasSuffix(name, ")") {
		return strings.TrimSpace(name[:i]), strings.TrimSpace(name[i+2 : len(name)-1])
	}
	ws := strings.Fields(name)
	for i := 1; i < len(ws); i++ {
		if slices.ContainsFunc(Ortswoerter, func(o string) bool { return strings.EqualFold(o, strings.TrimFunc(ws[i], unicode.IsPunct)) }) {
			return strings.Join(ws[:i], " "), strings.Join(ws[i:], " ")
		}
	}
	if n := len(ws); n > 1 {
		if l := namen.Plain(ws[n-1]); gruppen[l] || letzte[l] >= 3 { // itself and two others
			return strings.Join(ws[:n-1], " "), ws[n-1]
		}
	}
	return name, ""
}

// lassenDatei is where „So lassen“ is kept, beside the answers.
func (s *Store) lassenDatei() string {
	return filepath.Join(filepath.Dir(s.Path), "kontakt-aufraeumen.json")
}

// lassenLesen is every person's „So lassen“, under mu; none when the file is not there or broken.
func (s *Store) lassenLesen() map[string][]string {
	alle := map[string][]string{}
	if b, err := os.ReadFile(s.lassenDatei()); err == nil {
		_ = json.Unmarshal(b, &alle)
	}
	return alle
}

// Gelassen are the contacts wer said „So lassen“ to.
func (s *Store) Gelassen(wer string) map[string]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]bool{}
	for _, uid := range s.lassenLesen()[wer] {
		out[uid] = true
	}
	return out
}

// Lassen keeps that wer leaves the contact uid's name as it is.
func (s *Store) Lassen(wer, uid string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	alle := s.lassenLesen()
	if !slices.Contains(alle[wer], uid) {
		alle[wer] = append(alle[wer], uid)
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	return jsonfile.Save(s.lassenDatei(), alle)
}
