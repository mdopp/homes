package kontaktantwort

import (
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/namen"
)

// Spitznamen and Gamer-Tags & Profile (owner 2026-11-29: „Namen, die sich
// Leute selbst in einer Gruppe geben. Oder Gamer-Tags (zusätzlich). …
// Können also auch mehrere pro Person sein.“): the person enters them on
// the form — WhatsApp, Signal and Discord share no one's profile names.
// Both are sets, not places: a value the card has and the answer lacks is
// taken away (only when ticked, as every removal), one the answer has and
// the card lacks is new; the same value in another case is the same.

// Profil is a gamer tag or profile as the page and the app have it (caldav.Profil): the platform,
// one of caldav.Plattformen or any other, and the name there.
type Profil struct {
	Plattform string `json:"plattform,omitempty"`
	Name      string `json:"name"`
}

// gleich says whether p and q are one profile, case aside.
func (p Profil) gleich(q Profil) bool {
	return caldav.Profil(p).Gleich(caldav.Profil(q))
}

// Text is the profile on one line: „Steam: tom_88“, or the name alone.
func (p Profil) Text() string {
	if p.Plattform == "" {
		return p.Name
	}
	return p.Plattform + ": " + p.Name
}

// The form of a nickname or a tag's name, and of a platform: no markup, no control character, at
// most GrenzeSpitzname characters; a tag's dots, underscores, # and digits are its own.
const (
	GrenzeSpitzname = 40
	MusterSpitzname = `[\p{L}\p{M}\p{N} ._#'’\-!?&+*~@:\(\)]{1,40}`
	MusterPlattform = `[\p{L}\p{M}\p{N} ._\-+&]{1,40}`
)

var spitzForm, plattformForm = muster(MusterSpitzname), muster(MusterPlattform)

// spitznamenVon are a card's nicknames and profiles, each on one line.
func spitznamenVon(ct caldav.Contact) ([]string, []Profil) {
	var ps []Profil
	for _, p := range ct.Profile {
		ps = append(ps, Profil(p))
	}
	return sauberSpitznamen(ct.Nicknames), sauberProfile(ps)
}

// hatWert says whether vs has v, case aside.
func hatWert(vs []string, v string) bool {
	return slices.ContainsFunc(vs, func(x string) bool { return strings.EqualFold(x, v) })
}

// sauberSpitznamen are vs each on one line, without blanks and twins, GrenzeJeArt at most.
func sauberSpitznamen(vs []string) []string {
	var out []string
	for _, v := range vs {
		if v = eineZeile(v); v != "" && !hatWert(out, v) && len(out) < GrenzeJeArt {
			out = append(out, v)
		}
	}
	return out
}

// sauberProfile are ps each on one line, the platform in Homes' spelling (caldav.Plattform), without
// a nameless one and twins, GrenzeJeArt at most.
func sauberProfile(ps []Profil) []Profil {
	var out []Profil
	for _, p := range ps {
		p = Profil{caldav.Plattform(eineZeile(p.Plattform)), eineZeile(p.Name)}
		if p.Name != "" && !slices.ContainsFunc(out, p.gleich) && len(out) < GrenzeJeArt {
			out = append(out, p)
		}
	}
	return out
}

// spitznamenVergleich are the nicknames and profiles taken away, then those new.
func spitznamenVergleich(vorher, nachher Felder) []Aenderung {
	var out []Aenderung
	for _, v := range vorher.Spitznamen {
		if !hatWert(nachher.Spitznamen, v) {
			out = append(out, Aenderung{Art: "spitzname", Vorher: v})
		}
	}
	for _, n := range nachher.Spitznamen {
		if !hatWert(vorher.Spitznamen, n) {
			out = append(out, Aenderung{Art: "spitzname", Nachher: n})
		}
	}
	for _, v := range vorher.Profile {
		if !slices.ContainsFunc(nachher.Profile, v.gleich) {
			out = append(out, Aenderung{Art: "profil", Vorher: v.Name, VorherArt: v.Plattform})
		}
	}
	for _, n := range nachher.Profile {
		if !slices.ContainsFunc(vorher.Profile, n.gleich) {
			out = append(out, Aenderung{Art: "profil", Nachher: n.Name, NachherArt: n.Plattform})
		}
	}
	return out
}

// spitznamenFehler says, by the page's name and place („spitz.0“, „profil.1“, „profil-plattform.1“),
// what is wrong with the nicknames and profiles nachher adds.
func spitznamenFehler(vorher, nachher Felder, falsch func(key, msg string)) {
	for i, s := range nachher.Spitznamen {
		if !hatWert(vorher.Spitznamen, s) && !spitzForm.MatchString(s) {
			falsch("spitz."+strconv.Itoa(i), "Ein Spitzname hat höchstens 40 Zeichen: Buchstaben, Ziffern, Leerzeichen und . _ # ' - ! ? & + * ~ @ : ( ).")
		}
	}
	for i, p := range nachher.Profile {
		if slices.ContainsFunc(vorher.Profile, p.gleich) {
			continue
		}
		if !spitzForm.MatchString(p.Name) {
			falsch("profil."+strconv.Itoa(i), "Ein Name hat höchstens 40 Zeichen: Buchstaben, Ziffern, Leerzeichen und . _ # ' - ! ? & + * ~ @ : ( ).")
		}
		if p.Plattform != "" && !plattformForm.MatchString(p.Plattform) {
			falsch("profil-plattform."+strconv.Itoa(i), "Eine Plattform hat höchstens 40 Zeichen: Buchstaben, Ziffern, Leerzeichen und . _ - + &.")
		}
	}
}

// gleicherSpitzname says whether one of the nicknames or tags of n is one of the card's, as namen.Plain compares them.
func gleicherSpitzname(ct caldav.Contact, n Felder) bool {
	var ihre []string
	for _, s := range ct.Nicknames {
		ihre = append(ihre, namen.Plain(s))
	}
	for _, p := range ct.Profile {
		ihre = append(ihre, namen.Plain(p.Name))
	}
	neu := slices.Clone(n.Spitznamen)
	for _, p := range n.Profile {
		neu = append(neu, p.Name)
	}
	return slices.ContainsFunc(neu, func(s string) bool { return namen.Plain(s) != "" && slices.Contains(ihre, namen.Plain(s)) })
}
