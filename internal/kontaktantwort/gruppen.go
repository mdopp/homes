package kontaktantwort

import (
	"cmp"
	"encoding/hex"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/namen"
)

// Gruppen verwalten (owner 2026-11-30: „Gruppen sollte man auch später anpassen und
// mergen/splitten können“): the groups of one's own Handy-Kontakte — their CATEGORIES, the phone's
// own (haushalt.Systemgruppe) never among them — renamed, merged, split, emptied of someone or
// given someone, deleted. Each is one change per card that changes, a group taken away
// (ArtGruppe, Vorher) or added (Nachher), for the phone to write as Namen aufräumen's are
// (FuersTelefon): all of one action are one Auftrag, so its page can say how far the phone is.

// Gruppe is one of her groups and who is in it, by name.
type Gruppe struct {
	Name       string
	Mitglieder []caldav.Contact
}

// Gruppenliste are the groups of all, the largest first, then by name.
func Gruppenliste(all []caldav.Contact) []Gruppe {
	var out []Gruppe
	for _, g := range haushalt.AlleGruppen(all) {
		out = append(out, Gruppe{Name: g, Mitglieder: Mitglieder(all, g)})
	}
	slices.SortStableFunc(out, func(a, b Gruppe) int { return cmp.Compare(len(b.Mitglieder), len(a.Mitglieder)) })
	return out
}

// Mitglieder are the contacts of all in the group g, by name; a card without a UID is none (the
// phone could not be told).
func Mitglieder(all []caldav.Contact, g string) []caldav.Contact {
	var out []caldav.Contact
	for _, ct := range all {
		if ct.UID != "" && haushalt.InGruppe(ct, g) {
			out = append(out, ct)
		}
	}
	slices.SortFunc(out, func(a, b caldav.Contact) int { return cmp.Compare(namen.Plain(a.Name), namen.Plain(b.Name)) })
	return out
}

// Umgruppiert is one card's changes of its groups.
type Umgruppiert struct {
	Contact     caldav.Contact
	Aenderungen []Aenderung
}

// schreibweise is how ct writes the group g ("" not in it).
func schreibweise(ct caldav.Contact, g string) string {
	for _, c := range haushalt.Gruppen(ct) {
		if strings.EqualFold(c, g) {
			return c
		}
	}
	return ""
}

// Umgruppieren are the cards of all that wer picks, each taken out of the groups weg and put
// into dazu ("" none): only the cards that change, each with only what changes. A card already
// in dazu keeps it; one in weg with dazu's name but another spelling gets dazu's (a rename).
func Umgruppieren(all []caldav.Contact, wer func(caldav.Contact) bool, weg []string, dazu string) []Umgruppiert {
	var out []Umgruppiert
	for _, ct := range all {
		if ct.UID == "" || !wer(ct) {
			continue
		}
		var as []Aenderung
		hat := schreibweise(ct, dazu)
		for _, g := range weg {
			if s := schreibweise(ct, g); s != "" && s != dazu && !slices.ContainsFunc(as, func(a Aenderung) bool { return a.Vorher == s }) {
				as = append(as, Aenderung{Art: ArtGruppe, Vorher: s})
				if s == hat {
					hat = ""
				}
			}
		}
		if dazu != "" && hat == "" {
			as = append(as, Aenderung{Art: ArtGruppe, Nachher: dazu})
		}
		if len(as) > 0 {
			out = append(out, Umgruppiert{Contact: ct, Aenderungen: as})
		}
	}
	return out
}

// InEiner says whether ct is in one of the groups gs.
func InEiner(gs []string) func(caldav.Contact) bool {
	return func(ct caldav.Contact) bool {
		return slices.ContainsFunc(gs, func(g string) bool { return haushalt.InGruppe(ct, g) })
	}
}

// Zusammen counts the merge of the groups gs: the people in any of them, and of those the ones in
// more than one (doppelt), who end up in the merged group once.
func Zusammen(all []caldav.Contact, gs []string) (personen, doppelt int) {
	for _, ct := range all {
		n := 0
		for _, g := range gs {
			if ct.UID != "" && haushalt.InGruppe(ct, g) {
				n++
			}
		}
		if n > 0 {
			personen++
		}
		if n > 1 {
			doppelt++
		}
	}
	return personen, doppelt
}

// MitWartenden are all with wer's group changes that wait for the phone already applied (fs,
// FuersHandy), so a page shows the groups as they will be.
func MitWartenden(all []caldav.Contact, fs []Frage) []caldav.Contact {
	out := slices.Clone(all)
	for _, f := range fs {
		for i := range out {
			if out[i].UID == "" || out[i].UID != f.UID {
				continue
			}
			out[i].Categories = slices.Clone(out[i].Categories)
			for _, a := range f.Aenderungen {
				switch {
				case a.Art != ArtGruppe || a.Stand != Angenommen:
				case a.Vorher != "":
					out[i].Categories = slices.DeleteFunc(out[i].Categories, func(c string) bool { return c == a.Vorher })
				case schreibweise(out[i], a.Nachher) == "":
					out[i].Categories = append(out[i].Categories, a.Nachher)
				}
			}
		}
	}
	return out
}

// Auftrag keeps the cards' changes ks wer decided for the phone, one answer per card as
// FuersTelefon's, all at once and under one id; ErrWeg without a change.
func (s *Store) Auftrag(wer string, ks []Umgruppiert) (string, error) {
	if len(ks) == 0 {
		return "", ErrWeg
	}
	id, err := s.random(8)
	if err != nil {
		return "", err
	}
	auftrag, now, fs := hex.EncodeToString(id), s.now(), make([]Frage, 0, len(ks))
	for _, k := range ks {
		fid, err := s.random(8)
		if err != nil {
			return "", err
		}
		as := slices.Clone(k.Aenderungen)
		for i := range as {
			as[i].Stand = Angenommen
		}
		fs = append(fs, Frage{ID: hex.EncodeToString(fid), Wer: wer, Buch: Privat, UID: k.Contact.UID, Vorher: FelderVon(k.Contact), Am: now, Bis: now,
			Beantwortet: &now, Entschieden: &now, Aenderungen: as, Auftrag: auftrag})
	}
	err = s.change(func(all []Frage) ([]Frage, error) { return append(all, fs...), nil })
	for _, f := range fs {
		s.melden(f, err)
	}
	return auftrag, err
}

// ImAuftrag are wer's answers of the Auftrag id, none when it is not (or no longer) kept.
func (s *Store) ImAuftrag(wer, id string) []Frage {
	var out []Frage
	for _, f := range s.read() {
		if id != "" && f.Auftrag == id && f.Wer == wer {
			out = append(out, f)
		}
	}
	return out
}

// Nochmal are the group changes of fs the phone could not write (Uebersprungen), against the
// cards of all as they are now: only what is still to do, a card that is gone none.
func Nochmal(all []caldav.Contact, fs []Frage) []Umgruppiert {
	var out []Umgruppiert
	for _, f := range fs {
		i := slices.IndexFunc(all, func(ct caldav.Contact) bool { return ct.UID != "" && ct.UID == f.UID })
		if i < 0 {
			continue
		}
		var as []Aenderung
		for _, a := range f.Aenderungen {
			switch {
			case a.Art != ArtGruppe || a.Stand != Uebersprungen:
			case a.Vorher != "" && schreibweise(all[i], a.Vorher) != "":
				as = append(as, Aenderung{Art: ArtGruppe, Vorher: schreibweise(all[i], a.Vorher)})
			case a.Nachher != "" && schreibweise(all[i], a.Nachher) == "":
				as = append(as, Aenderung{Art: ArtGruppe, Nachher: a.Nachher})
			}
		}
		if len(as) > 0 {
			out = append(out, Umgruppiert{Contact: all[i], Aenderungen: as})
		}
	}
	return out
}
