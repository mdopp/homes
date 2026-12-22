package kontaktantwort

import (
	"cmp"
	"context"
	"net/url"
	"slices"
	"strings"
	"time"

	"unicode"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
)

// Kontaktdaten eintragen lassen (owner 2026-11-28, „Wie wir es schon für
// die Verbesserung von Kontaktdaten haben“): the same link, page, store and
// review as „Kontakt prüfen lassen“, for a person one has no card of yet.
// The link shows the form empty and works for FristNeu; the answer waits
// for the review of the person who sent the link, before → after with
// nothing before. It belongs to that person (owner 2026-11-28: „Warum ins
// Haushalt-Telefonbuch und nicht meins?“): a link made since goes into
// their own Handy-Kontakte (Privat), one made before into the household's
// book (Haushalt). The review first offers the cards of that book that may
// be that person (Kandidaten: the same number, e-mail address or a similar
// name), and adds the answer to the one picked, before → after as against
// that card; else it makes a new card of it. A household card is written
// here (Ergaenzen, NeuAnlegen); one's own is written by one's phone, as
// every accepted change of a Handy-Kontakt is (InsHandy, FuersHandy).
// Nothing is written without that review.

// FristNeu is how long a new person's link works.
const FristNeu = 7 * 24 * time.Hour

// Einladen makes a new person's link, started by wer (von their first name, as Link), its answer
// for wer's own Handy-Kontakte: the address basis/<token> and its Frage. Several may be open at once.
func (s *Store) Einladen(wer, von, basis string) (string, Frage, error) {
	return s.Vorgefuellt(wer, von, basis, Felder{})
}

// Vorgefuellt is Einladen with the form showing vorher (owner field test 2026-11-29: a contact of the
// phone that no book has, asked to check and complete what the phone knows of them). The answer is
// a new person's all the same: everything it gives is new (Vorgefuellt.Neu), matched against wer's
// own cards at its review.
func (s *Store) Vorgefuellt(wer, von, basis string, vorher Felder) (string, Frage, error) {
	token, f, err := s.neu(Frage{Wer: wer, Von: s.von(wer, von), Buch: Privat, Neu: true, Vorher: vorher}, FristNeu)
	return strings.TrimRight(basis, "/") + "/" + token, f, err
}

// Grundlage is what an answer to f is compared with: the card's fields as the link showed them; a
// new person's has no card, so nothing — what its form showed (Vorgefuellt) is new all the same.
func (f Frage) Grundlage() Felder {
	if f.Neu {
		return Felder{}
	}
	return f.Vorher
}

// Vorgefuellt says whether a new person's link shows what the phone knew of them.
func (f Frage) Vorgefuellt() bool {
	v := f.Vorher
	return f.Neu && (v.Vorname != "" || v.Nachname != "" || len(v.Telefone) > 0 || len(v.Mails) > 0)
}

// Eigene are person's own cards: the mirror of their phone's contacts (caldav.HandyBuch), each UID
// the phone's lookup key. No such book: none.
func Eigene(ctx context.Context, dav *caldav.Client, person string) ([]caldav.Contact, error) {
	cards, _, err := dav.BookCards(ctx, "/"+url.PathEscape(person)+"/"+caldav.HandyBuch+"/")
	var out []caldav.Contact
	for _, cd := range cards {
		if root, err := caldav.Parse(cd.Data); err == nil {
			out = append(out, caldav.Contacts(root)...)
		}
	}
	return out, err
}

// InsHandy decides a new person's answer f of one's own book (Privat) for the phone to write: into
// one's own card ct (its changes Ergaenzung against it), or with ct nil as a new contact, its name
// always; the other changes taken alle (Stand) or ticked (nimm). Nothing is written here: the
// phone writes it and says so (FuersHandy, VomHandy). ErrWeg when f is none such, or decided.
func (s *Store) InsHandy(f Frage, ct *caldav.Contact, alle bool, nimm []int) (Frage, error) {
	if f.Buch != Privat || !f.Neu || !f.ZuPruefen() {
		return Frage{}, ErrWeg
	}
	uid, vorher, g := "", Felder{}, f
	if ct != nil {
		uid, vorher, g.Aenderungen = ct.UID, FelderVon(*ct), append([]Aenderung{}, Ergaenzung(f, *ct)...) // none new: still decided, as against that card
	} else {
		g.Aenderungen = neuerName(f.Aenderungen) // a new contact on the phone: its name as one 1:1 (Namen-Entwurf 2026-11-30)
	}
	stand := Stand(g, alle, nimm)
	if ct == nil {
		stand = mitNamen(g, stand)
	}
	return s.EntscheidenNeu(f.ID, f.Wer, uid, vorher, g.Aenderungen, stand)
}

// mitNamen is stand with a new card's names taken: a card is never made without its name.
func mitNamen(f Frage, stand []string) []string {
	out := slices.Clone(stand)
	for i, a := range f.Aenderungen {
		if a.Art == "vorname" || a.Art == "nachname" || a.Art == ArtName {
			out[i] = Angenommen
		}
	}
	return out
}

// neuerName is a new person's answer as for a new contact on the phone: its first and last name as
// one name 1:1 from nothing, in the place of the first of them; the rest as it is.
func neuerName(as []Aenderung) []Aenderung {
	var out []Aenderung
	n, at := namen.Name{}, -1
	for _, a := range as {
		switch a.Art {
		case "vorname", "nachname":
			if a.Art == "vorname" {
				n.Vorname = a.Nachher
			} else {
				n.Nachname = a.Nachher
			}
			if at < 0 {
				at = len(out)
				out = append(out, Aenderung{})
			}
		default:
			out = append(out, a)
		}
	}
	if at >= 0 {
		out[at] = Aenderung{Art: ArtName, Nachher: n.Text(), VorherTeile: &namen.Name{}, NachherTeile: &n}
	}
	return out
}

// Eingetragen are the fields a new person's answer holds, as its changes say them.
func (f Frage) Eingetragen() Felder {
	var n Felder
	for _, a := range f.Aenderungen {
		switch a.Art {
		case "vorname":
			n.Vorname = a.Nachher
		case "nachname":
			n.Nachname = a.Nachher
		case ArtName: // a new contact's name 1:1 (neuerName)
			if a.NachherTeile != nil {
				n.Vorname, n.Nachname = a.NachherTeile.Vorname, a.NachherTeile.Nachname
			}
		case "telefon":
			n.Telefone = append(n.Telefone, Telefon{a.Nachher, a.NachherArt, a.NachherHaupt})
		case "mail":
			n.Mails = append(n.Mails, Mail{a.Nachher, a.NachherArt, a.NachherHaupt})
		case "adresse":
			if a.NachherAdresse != nil {
				n.Adressen = append(n.Adressen, *a.NachherAdresse)
			}
		case "geburtstag":
			n.Geburtstag = a.Nachher
		case "firma":
			n.Firma = a.Nachher
		case "position":
			n.Position = a.Nachher
		case "spitzname":
			n.Spitznamen = append(n.Spitznamen, a.Nachher)
		case "profil":
			n.Profile = append(n.Profile, Profil{a.NachherArt, a.Nachher})
		case "foto":
			n.Foto = a.Bild
		case "notiz":
			n.Nachricht = a.Nachher
		}
	}
	return n
}

// Ankunft is a new person's answer as its arrival card shows it, the app's (napi's eingang) and
// Homes' page alike (owner 2026-11-28: one card): its name, its avatar's letters, what came, and
// what became of it (Ankunft…).
type Ankunft struct {
	Name, Initialen string
	Felder          []AnkunftFeld
	Stand           string
}

// AnkunftFeld is one value that came: its kind (telefon, mail, adresse, geburtstag, firma,
// position, spitzname, profil) and one line.
type AnkunftFeld struct {
	Art  string `json:"art"`
	Wert string `json:"wert"`
}

// What became of an answer on its arrival card.
const (
	AnkunftOffen     = "offen"     // not decided
	AnkunftWartet    = "wartet"    // taken, for the phone to write
	AnkunftFertig    = "fertig"    // the phone wrote it, or nothing was new
	AnkunftVerworfen = "verworfen" // nothing taken
)

// Ankunft is f on its arrival card.
func (f Frage) Ankunft() Ankunft {
	n := f.Eingetragen()
	a := Ankunft{Name: f.Name(), Initialen: Initialen(n.Vorname + " " + n.Nachname), Felder: []AnkunftFeld{}, Stand: AnkunftVerworfen}
	add := func(art, wert string) {
		if wert = strings.TrimSpace(wert); wert != "" {
			a.Felder = append(a.Felder, AnkunftFeld{art, wert})
		}
	}
	for _, x := range n.Telefone {
		add("telefon", x.Nummer)
	}
	for _, x := range n.Mails {
		add("mail", x.Adresse)
	}
	for _, x := range n.Adressen {
		add("adresse", x.Zeile())
	}
	add("geburtstag", map[bool]string{true: haushalt.BirthdayText(n.Geburtstag)}[n.Geburtstag != ""])
	add("firma", n.Firma)
	add("position", n.Position)
	for _, x := range n.Spitznamen {
		add("spitzname", x)
	}
	for _, x := range n.Profile {
		add("profil", x.Text())
	}
	switch {
	case f.ZuPruefen():
		a.Stand = AnkunftOffen
	case f.WartetAufsHandy():
		a.Stand = AnkunftWartet
	case f.Handy != nil || !slices.ContainsFunc(f.Aenderungen, func(x Aenderung) bool { return x.Stand == Abgelehnt }):
		a.Stand = AnkunftFertig
	}
	return a
}

// Initialen are a name's letters for its avatar: the first letter or digit of its first and of
// its last word, upper case.
func Initialen(name string) string {
	ws := strings.Fields(name)
	var out []rune
	for i, w := range ws {
		if i > 0 && i < len(ws)-1 {
			continue
		}
		if j := strings.IndexFunc(w, func(c rune) bool { return unicode.IsLetter(c) || unicode.IsDigit(c) }); j >= 0 {
			out = append(out, unicode.ToUpper([]rune(w[j:])[0]))
		}
	}
	return string(out)
}

// Why a card may be the person of a new answer (owner 2026-11-28: „mit Vorschlägen,
// mit wem das gemerged werden soll“), strongest first.
const (
	GleicheMobil      = "mobil"     // one of its numbers (caldav.Telefon), a mobile one
	GleicheNummer     = "telefon"   // one of its numbers, another kind
	GleicheMail       = "mail"      // one of its e-mail addresses, in any case
	AehnlicherName    = "name"      // its name as namen.Plain compares it, in any order of the words
	GleicherSpitzname = "spitzname" // one of its nicknames or tags (owner 2026-11-29)
)

// Kandidat is a card that may be the person of a new answer, and why (Gleiche…).
type Kandidat struct {
	caldav.Contact
	Gruende []string
}

// KandidatenHoechstens is how many the review offers.
const KandidatenHoechstens = 5

// Kandidaten are the cards of all (the answer's book) that may be the person of a new answer, the most likely
// first: the same mobile number, another same number, the same e-mail address, a similar name
// (namen.Plain, the name Dieselbe Person compares), one of its nicknames or tags, each counted, at most KandidatenHoechstens;
// none: nil. A card without a UID is none: it could not be written to.
func Kandidaten(all []caldav.Contact, f Frage, land string) []Kandidat {
	n := f.Eingetragen()
	tels := map[string]bool{} // its numbers' keys, true a mobile one
	for _, t := range n.Telefone {
		if k := caldav.Telefon(t.Nummer, land); len(k) >= 6 {
			tels[k] = tels[k] || t.Art == "mobil" || mobilNummer(k)
		}
	}
	name := namenSchluessel(n.Vorname + " " + n.Nachname)
	gewicht := map[string]int{GleicheMobil: 8, GleicheNummer: 4, GleicheMail: 4, GleicherSpitzname: 3, AehnlicherName: 2}
	var out []Kandidat
	punkte := map[string]int{}
	for _, ct := range all {
		if strings.TrimSpace(ct.UID) == "" {
			continue
		}
		var gs []string
		nummer := ""
		for i, p := range ct.Phones {
			k := caldav.Telefon(p, land)
			if mobil, da := tels[k]; da && nummer != GleicheMobil {
				nummer = map[bool]string{true: GleicheMobil, false: GleicheNummer}[mobil || at(ct.PhoneKinds, i) == "mobil"]
			}
		}
		if nummer != "" {
			gs = append(gs, nummer)
		}
		if slices.ContainsFunc(ct.Emails, func(m string) bool {
			return slices.ContainsFunc(n.Mails, func(x Mail) bool { return x.Adresse != "" && strings.EqualFold(strings.TrimSpace(m), x.Adresse) })
		}) {
			gs = append(gs, GleicheMail)
		}
		if name != "" && (namenSchluessel(ct.Name) == name || namenSchluessel(ct.Given+" "+ct.Family) == name) {
			gs = append(gs, AehnlicherName)
		}
		if gleicherSpitzname(ct, n) {
			gs = append(gs, GleicherSpitzname)
		}
		if len(gs) == 0 {
			continue
		}
		for _, g := range gs {
			punkte[ct.UID] += gewicht[g]
		}
		out = append(out, Kandidat{ct, gs})
	}
	slices.SortStableFunc(out, func(a, b Kandidat) int {
		return cmp.Or(cmp.Compare(punkte[b.UID], punkte[a.UID]), cmp.Compare(namen.Plain(a.Name), namen.Plain(b.Name)))
	})
	return out[:min(len(out), KandidatenHoechstens)]
}

// namenSchluessel is a name as Kandidaten compares it: each word as namen.Plain has it, sorted, so
// „Muster Erika“ is „Erika Muster“; "" no letters.
func namenSchluessel(name string) string {
	var ws []string
	for _, w := range strings.Fields(name) {
		if p := namen.Plain(w); p != "" {
			ws = append(ws, p)
		}
	}
	slices.Sort(ws)
	return strings.Join(ws, " ")
}

// mobilNummer says whether a number's digits (caldav.Telefon) are a German mobile's (+49 15…, 16…, 17…).
func mobilNummer(k string) bool {
	return len(k) >= 12 && (strings.HasPrefix(k, "4915") || strings.HasPrefix(k, "4916") || strings.HasPrefix(k, "4917"))
}

// Ergaenzung is a new person's answer as changes of the card ct: the names it gives, the
// numbers, e-mail addresses and addresses the card lacks, the birthday, company and position it
// gives, the photo and the message; each with what the checks found about its value.
func Ergaenzung(f Frage, ct caldav.Contact) []Aenderung {
	vorher, n := FelderVon(ct), f.Eingetragen()
	nachher := vorher
	nachher.Vorname, nachher.Nachname = cmp.Or(n.Vorname, vorher.Vorname), cmp.Or(n.Nachname, vorher.Nachname)
	nachher.Telefone = append(slices.Clone(vorher.Telefone), n.Telefone...)
	nachher.Mails = append(slices.Clone(vorher.Mails), n.Mails...)
	nachher.Adressen = append(slices.Clone(vorher.Adressen), n.Adressen...)
	nachher.Geburtstag, nachher.Firma, nachher.Position = cmp.Or(n.Geburtstag, vorher.Geburtstag), cmp.Or(n.Firma, vorher.Firma), cmp.Or(n.Position, vorher.Position)
	nachher.Spitznamen, nachher.Profile = append(slices.Clone(vorher.Spitznamen), n.Spitznamen...), append(slices.Clone(vorher.Profile), n.Profile...)
	nachher.Foto, nachher.Nachricht = n.Foto, n.Nachricht
	as := Vergleich(vorher, nachher)
	for i, a := range as {
		if j := slices.IndexFunc(f.Aenderungen, func(b Aenderung) bool { return b.Art == a.Art && b.Nachher == a.Nachher }); j >= 0 {
			as[i].Hinweise = f.Aenderungen[j].Hinweise
		}
	}
	return as
}

// Ergaenzen writes the ticked (nimm) of Ergaenzung(f, ct) into the card ct: those changes, and
// what became of each (Uebernehmen).
func Ergaenzen(ctx context.Context, dav *caldav.Client, f Frage, ct caldav.Contact, nimm []int, land string) ([]Aenderung, []string, error) {
	f.UID, f.Aenderungen = ct.UID, Ergaenzung(f, ct)
	stand, err := Uebernehmen(ctx, dav, f, Stand(f, false, nimm), land)
	return f.Aenderungen, stand, err
}

// errOhneName is an answer without a name: no card is made of it.
var errOhneName = protokoll.Errorf("kontaktantwort: a new card needs a name")

// NeuAnlegen writes a new person's answer f as a new card into the household's book: its name
// always, the other changes taken in stand. The card's UID, and what became of each change.
func NeuAnlegen(ctx context.Context, dav *caldav.Client, f Frage, stand []string, land string) (string, []string, error) {
	out, genommen := mitNamen(f, stand), f
	genommen.Aenderungen = nil
	for i, a := range f.Aenderungen {
		if out[i] == Angenommen {
			genommen.Aenderungen = append(genommen.Aenderungen, a)
		}
	}
	want := genommen.Eingetragen()
	if strings.TrimSpace(want.Vorname+want.Nachname) == "" {
		return "", nil, errOhneName
	}
	ct := caldav.Contact{UID: caldav.NewUUID(), Name: want.Name()}
	if _, err := dav.PutContact(ctx, ct); err != nil {
		return "", nil, err
	}
	karte := Frage{Buch: Haushalt, UID: ct.UID, Aenderungen: Vergleich(FelderVon(ct), want)}
	alle := Stand(karte, false, nil)
	for i := range alle {
		alle[i] = Angenommen
	}
	done, err := Uebernehmen(ctx, dav, karte, alle, land)
	for i, a := range f.Aenderungen {
		if out[i] != Angenommen {
			continue
		}
		out[i] = Uebernommen
		for j, b := range karte.Aenderungen {
			name := (a.Art == "vorname" || a.Art == "nachname") && b.Art == ArtName // the card's name 1:1, made of the answer's two fields
			if (name || b.Art == a.Art && b.Nachher == a.Nachher) && (done == nil || done[j] != Uebernommen) {
				out[i] = Uebersprungen
			}
		}
	}
	return ct.UID, out, err
}
