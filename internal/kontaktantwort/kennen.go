package kontaktantwort

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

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
	as, err := ohneNamen(as) // Schutz 2026-11-30 (sperre.go): ErrNamen when it was a name only
	if err != nil {
		return Frage{}, err
	}
	id, err := s.random(8)
	if err != nil {
		return Frage{}, err
	}
	now := s.now()
	for i := range as {
		as[i].Stand = Angenommen
	}
	f := Frage{ID: hex.EncodeToString(id), Wer: wer, Buch: Privat, UID: ct.UID, Vorher: FelderGefaltet(ct), Am: now, Bis: now, Beantwortet: &now, Entschieden: &now, Aenderungen: as}
	err = s.change(func(all []Frage) ([]Frage, error) { return append(all, f), nil })
	s.melden(f, err)
	return f, err
}

// Gesandt is where the newest change gleich matches stands of those Homes decided for wer's own
// Handy-Kontakt uid (Angenommen while it waits for the phone, then the phone's Uebernommen or
// Uebersprungen); "" none (or no longer kept, Aufbewahren).
func (s *Store) Gesandt(wer, uid string, gleich func(Aenderung) bool) string {
	var am time.Time
	out := ""
	for _, f := range s.read() {
		if f.Wer != wer || f.Buch != Privat || f.UID != uid || uid == "" || f.Entschieden == nil || f.Entschieden.Before(am) {
			continue
		}
		for _, a := range f.Aenderungen {
			if a.Stand != Offen && a.Stand != Abgelehnt && gleich(a) {
				am, out = *f.Entschieden, a.Stand
			}
		}
	}
	return out
}

// Vorschlag is one contact's suggestion in Namen aufräumen (owner 2026-11-29), taken only with a
// tap: the first and last name, Zusatz and group it would get, and a remark that was in the name
// as a note (owner 2026-11-30). Anpassen sets all her groups after (Gruppen).
type Vorschlag struct {
	caldav.Contact
	Vorname, Nachname, Zusatz, Gruppe, Notiz string
	Gruppen                                  []string // her groups after, all of them; nil: the card's and Gruppe
}

// GruppenNachher are the contact's groups once v is taken.
func (v Vorschlag) GruppenNachher() []string {
	if v.Gruppen != nil {
		return v.Gruppen
	}
	gs := haushalt.Gruppen(v.Contact)
	if v.Gruppe != "" && !haushalt.InGruppe(v.Contact, v.Gruppe) {
		gs = append(gs, v.Gruppe)
	}
	return gs
}

// GruppenAenderung are the groups v adds and takes away (owner 2026-11-30: only the change).
func (v Vorschlag) GruppenAenderung() (dazu, weg []string) {
	nach := v.GruppenNachher()
	for _, g := range nach {
		if !haushalt.InGruppe(v.Contact, g) && !slices.ContainsFunc(dazu, func(d string) bool { return strings.EqualFold(d, g) }) {
			dazu = append(dazu, g)
		}
	}
	for _, g := range haushalt.Gruppen(v.Contact) {
		if !slices.ContainsFunc(nach, func(n string) bool { return strings.EqualFold(n, g) }) {
			weg = append(weg, g)
		}
	}
	return dazu, weg
}

// Aenderungen are the changes v takes: the name 1:1 with its Zusatz as its suffix (always: it marks
// the change as Namen aufräumen's; Namen-Entwurf 2026-11-30), the groups taken away and added, the note.
func (v Vorschlag) Aenderungen() []Aenderung {
	alt := TeileVon(v.Contact)
	neu := namen.Name{Vorname: v.Vorname, Nachname: v.Nachname, Suffix: v.Zusatz, PhonVorname: alt.PhonVorname, PhonWeitere: alt.PhonWeitere, PhonNachname: alt.PhonNachname}
	as := []Aenderung{{Art: ArtName, Vorher: alt.Text(), Nachher: neu.Text(), VorherTeile: &alt, NachherTeile: &neu}}
	dazu, weg := v.GruppenAenderung()
	for _, g := range weg {
		as = append(as, Aenderung{Art: ArtGruppe, Vorher: g})
	}
	for _, g := range dazu {
		as = append(as, Aenderung{Art: ArtGruppe, Nachher: g})
	}
	if v.Notiz != "" {
		as = append(as, Aenderung{Art: "notiz", Nachher: v.Notiz})
	}
	return as
}

// Gefaltet is ct's first and last name as Namen aufräumen has read them so far: the further given
// names in the first, a card without N its FN split at its last word. Until Namen aufräumen
// suggests a name 1:1 (Namen-Entwurf PR 7).
func Gefaltet(ct caldav.Contact) Felder {
	f := Felder{Vorname: eineZeile(ct.Given + " " + ct.Teile.Weitere), Nachname: eineZeile(ct.Family)}
	if ws := strings.Fields(eineZeile(ct.Name)); f.Vorname+f.Nachname == "" && len(ws) > 0 && eineZeile(ct.Name) != eineZeile(ct.Company) {
		f.Vorname, f.Nachname = strings.Join(ws[:len(ws)-1], " "), ws[len(ws)-1]
	}
	return f
}

// FelderGefaltet are ct's fields with its first and last name as Gefaltet reads them, no name 1:1:
// a new person's answer merged into a card (Ergaenzung, NeuAnlegen) changes them field by field.
func FelderGefaltet(ct caldav.Contact) Felder {
	f, g := FelderVon(ct), Gefaltet(ct)
	f.Vorname, f.Nachname, f.Weitere, f.Praefix, f.Teile = g.Vorname, g.Nachname, "", "", nil
	return f
}

// Aendert says whether v changes anything at all (Anpassen may set it back to the card as it is).
func (v Vorschlag) Aendert() bool {
	return slices.ContainsFunc(v.Aenderungen(), func(a Aenderung) bool {
		if a.NachherTeile != nil {
			return !a.NachherTeile.Gleich(*a.VorherTeile) || a.VorherTeile.NurAnzeige() && a.Vorher != a.Nachher
		}
		return a.Vorher != a.Nachher
	})
}

// GrenzeNotiz is how long a note from Namen aufräumen may be.
const GrenzeNotiz = 500

// Bemerkung says whether a name's tail reads like a remark, not a short label (owner 2026-11-30:
// „Alexander Block, Lasertag OS aber wann?“): a „?“ or „!“, more than three words, or longer
// than 25 characters. Such a tail is suggested as a note, never as a Zusatz.
func Bemerkung(s string) bool {
	return strings.ContainsAny(s, "?!") || len(strings.Fields(s)) > 3 || utf8.RuneCountInString(s) > 25
}

// Aufraeumen are the suggestions for all (one's own contacts), by name, conservative (field bug
// 2026-11-29, surnames proposed as groups; better miss one than propose nonsense): see zusatzIm. A
// tail that reads like a remark (Bemerkung) becomes a note. A Zusatz equal to N's family or first
// name is a name; the group only when two share the Zusatz or it is a group already. A contact
// with a Zusatz, one in lassen and a firm's are left alone.
func Aufraeumen(all []caldav.Contact, lassen map[string]bool) []Vorschlag {
	out, geteilt, schwanz := []Vorschlag(nil), map[string]int{}, letzteWoerter(all)
	for _, ct := range all {
		if ct.UID == "" || lassen[ct.UID] || ct.Suffix != "" || ct.IsFirm() {
			continue
		}
		name, zusatz := zusatzIm(ct, schwanz)
		notiz := ""
		if Bemerkung(zusatz) {
			notiz, zusatz = zusatz, ""
		}
		z := namen.Plain(zusatz)
		if notiz == "" && (z == "" || !Zusatzform(zusatz) || z == namen.Plain(ct.Family) || z == namen.Plain(ct.Given)) || utf8.RuneCountInString(notiz) > GrenzeNotiz {
			continue
		}
		ws := strings.Fields(name)
		v := Vorschlag{Contact: ct, Vorname: strings.Join(ws[:max(1, len(ws)-1)], " "), Zusatz: zusatz, Notiz: notiz}
		if len(ws) > 1 {
			v.Nachname = ws[len(ws)-1]
		}
		if z != "" {
			geteilt[z]++
		}
		out = append(out, v)
	}
	gruppen := haushalt.AlleGruppen(all)
	for i, v := range out {
		if z := namen.Plain(v.Zusatz); z != "" && (geteilt[z] >= 2 || slices.ContainsFunc(gruppen, func(g string) bool { return namen.Plain(g) == z })) {
			out[i].Gruppe = v.Zusatz
		}
	}
	slices.SortFunc(out, func(a, b Vorschlag) int { return strings.Compare(namen.Plain(a.Name), namen.Plain(b.Name)) })
	return out
}

// letzteWoerter counts the last words of all's names of several words, none a contact's family name.
func letzteWoerter(all []caldav.Contact) map[string]int {
	nachnamen, out := map[string]bool{}, map[string]int{}
	for _, ct := range all {
		nachnamen[namen.Plain(ct.Family)] = true
	}
	for _, ct := range all {
		if ws := strings.Fields(eineZeile(ct.Name)); len(ws) > 1 && !nachnamen[namen.Plain(ws[len(ws)-1])] {
			out[namen.Plain(ws[len(ws)-1])]++
		}
	}
	return out
}

// zusatzIm splits ct's name into the name and its Zusatz ("" none): a trailing parenthesis or
// bracket („Alex (Griche Haren)“), what follows a separator („Thomas - Kita“, „/“, „,“; the comma
// only on a card with N, else „Müller, Thomas“ is one name), or a third or later last word three
// names end in (schwanz: „Thomas Müller Kita“). „Vorname Nachname“ carries none.
func zusatzIm(ct caldav.Contact, schwanz map[string]int) (string, string) {
	name := eineZeile(ct.Name)
	for _, m := range [][2]string{{" (", ")"}, {" [", "]"}, {" - ", ""}, {" – ", ""}, {" / ", ""}, {", ", ""}} {
		if i := strings.LastIndex(name, m[0]); i > 0 && strings.HasSuffix(name, m[1]) && (m[0] != ", " || ct.Given+ct.Family != "") {
			return strings.TrimSpace(name[:i]), strings.TrimSpace(name[i+len(m[0]) : len(name)-len(m[1])])
		}
	}
	if ws := strings.Fields(name); len(ws) > 2 && schwanz[namen.Plain(ws[len(ws)-1])] >= 3 {
		return strings.Join(ws[:len(ws)-1], " "), ws[len(ws)-1]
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

// Oeffnen takes the contact uid out of wer's „So lassen“ (owner 2026-11-30: „Doch anpassen“).
func (s *Store) Oeffnen(wer, uid string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	alle := s.lassenLesen()
	if !slices.Contains(alle[wer], uid) {
		return nil
	}
	alle[wer] = slices.DeleteFunc(alle[wer], func(u string) bool { return u == uid })
	return jsonfile.Save(s.lassenDatei(), alle)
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
