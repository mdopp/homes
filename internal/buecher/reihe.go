package buecher

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"
)

// A series is what a parent chooses at once, its next volume included (owner
// 2026-12-30: „wenn neue dazu kommen, sollen bestimmte automatisch hinzu
// gefügt werden … eine gruppierung z.B. nach reihe“).

// Reihe is a series of the shelf: its books in their order.
type Reihe struct {
	ID, Name string
	Buecher  []Buch
}

var (
	reiheZahlRE = regexp.MustCompile(`^(.+?)\s+#\s*([\d.,]+)$`)                                                          // "Name #3", as Audiobookshelf wrote it
	titelZahlRE = regexp.MustCompile(`(?i)^(.*?[\p{L}?!)])[\s,:(–-]+(?:folge|band|teil|nr\.?|episode|#)?\s*#?\d{1,4}\b`) // "Name, Folge 12: …", "Name 12 - …"
	titelTeilRE = regexp.MustCompile(`^(.{4,}?)(?::\s|\s[–-]\s)`)                                                        // "Name: …", "Name - …"
	scheibeRE   = regexp.MustCompile(`(?i)^(cd|disc|disk)\s*\d*$`)
)

// reihe is the series b names and its place in it: what was written about it,
// else its folder, else how its title begins.
func (b *Buch) reihe(gesagt []string) {
	if len(gesagt) > 0 {
		b.Reihe = strings.TrimSpace(gesagt[0])
		if m := reiheZahlRE.FindStringSubmatch(b.Reihe); m != nil {
			b.Reihe, b.Band = m[1], m[2]
		}
		return
	}
	teile := strings.Split(b.Ordner, "/")
	n := len(teile)
	switch {
	case scheibeRE.MatchString(teile[n-1]):
	case n > 1 && bandRE.MatchString(teile[n-1]), n > 2:
		b.Reihe = teile[n-2]
	default:
		for _, re := range []*regexp.Regexp{titelZahlRE, titelTeilRE} {
			if m := re.FindStringSubmatch(b.Titel); m != nil {
				b.Reihe = strings.TrimSpace(m[1])
				return
			}
		}
	}
}

// reiheID is a series' id: nothing of its name is in it.
func reiheID(name string) string {
	return kennung("reihe\x00" + strings.ToLower(strings.Join(strings.Fields(name), " ")))
}

// Reihen are the series by name, each with two books at least: one alone is
// only a guess.
func Reihen(bs []Buch) (out []Reihe) {
	for _, r := range reihen(bs) {
		if len(r.Buecher) > 1 {
			out = append(out, r)
		}
	}
	return out
}

func reihen(bs []Buch) (out []Reihe) {
	wo := map[string]int{}
	for _, b := range bs {
		if b.Reihe == "" {
			continue
		}
		id := reiheID(b.Reihe)
		i, da := wo[id]
		if !da {
			i = len(out)
			wo[id] = i
			out = append(out, Reihe{ID: id, Name: b.Reihe})
		}
		out[i].Buecher = append(out[i].Buecher, b)
	}
	for _, r := range out {
		slices.SortStableFunc(r.Buecher, func(a, b Buch) int {
			if a.Band != "" && b.Band != "" {
				return nachZahlen(a.Band, b.Band)
			}
			return cmp.Or(nachZahlen(path.Base(a.Ordner), path.Base(b.Ordner)), nachZahlen(a.Titel, b.Titel))
		})
	}
	slices.SortStableFunc(out, func(a, b Reihe) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// Reihe is the series id as the shelf has it now, though only one book is left of it.
func (r *Regal) Reihe(id string) (Reihe, error) {
	bs, err := r.Alle()
	if err != nil {
		return Reihe{}, err
	}
	rs := reihen(bs)
	if i := slices.IndexFunc(rs, func(r Reihe) bool { return r.ID == id }); i >= 0 {
		return rs[i], nil
	}
	return Reihe{}, ErrKeinBuch
}
