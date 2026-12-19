package erkennen

import (
	"slices"
	"strings"
	"unicode"
)

// What the models saw, linked to the house's real devices (owner 2026-12-19): a lamp, a blind or a
// TV in a room's list is matched to Home Assistant's devices of its kind in the same room; a single
// pair, or names that agree, is linked by Homes, anything else asked once of an admin, and a thing
// with no device left is „nicht schaltbar“. The owner's answer is kept on the thing's name (Ding.Geraet)
// and always wins, also over the next run.

// Keine is the owner's „keine davon“: the thing is none of the room's devices.
const Keine = "keine"

// Kandidat is a device of the room a thing may be: its entity id, its name, its kind (GeraetArt's).
type Kandidat struct{ ID, Name, Art string }

// Verbindung is one thing of the room that a device could be: linked (Geraet), asked (Frage, its
// choices Wahl), or not switchable (neither). Wahl is, for a linked or not switchable thing, every
// device of its kind in the room; Verloren the device the owner named that HA no longer has.
type Verbindung struct {
	Ding, Art, Geraet string
	Hand, Frage       bool
	Still             bool
	Wahl              []Kandidat
	Verloren          string
}

// Nicht says the thing is not switchable: no device is it, and none is left to ask about.
func (v Verbindung) Nicht() bool { return v.Geraet == "" && !v.Frage }

// GeraetArt is the kind of device a thing by its name could be: licht (Leuchte, Lampe, Spots,
// Strahler, LED- or Lichtleiste), rollo (a Rollo, Jalousie or Rollladen, also „Fenster mit Rollo“),
// medien (Fernseher, TV, Lautsprecher, Soundbar, Radio); "" for anything else.
func GeraetArt(name string) string {
	f := formen(name)
	alts, koepfe := f.alts, f.koepfe
	if len(koepfe) < 2 {
		return ""
	}
	voll, kopf, ganz := strings.Join(alts, " "), koepfe[1], falten.Replace(strings.ToLower(name))
	endet := func(ws ...string) bool {
		return slices.ContainsFunc(ws, func(w string) bool { return strings.HasSuffix(kopf, w) })
	}
	switch {
	case endet("lamp", "leucht", "spot", "strahl") || endet("licht") && kopf != "oberlicht" ||
		endet("leist") && (strings.Contains(voll, "led") || strings.Contains(voll, "licht")):
		return "licht"
	case strings.Contains(ganz, "rollo") || strings.Contains(ganz, "jalousie") || strings.Contains(ganz, "rollladen") || strings.Contains(ganz, "rolladen"):
		return "rollo"
	case endet("fernseh", "tv", "lautsprech", "soundbar", "radio"):
		return "medien"
	}
	return ""
}

// Verbinden links a room's things (Liste) to its devices (ks): the owner's word first, then per kind
// a pair whose names agree (each the other's only best), then one thing and one device left; a
// thing still open is asked with the devices left, or not switchable when there are none.
func Verbinden(liste []Eintrag, ks []Kandidat, raum string) []Verbindung {
	out, worte := []Verbindung{}, []string{}
	for _, e := range liste {
		if art := GeraetArt(e.Name); art != "" && e.Urteil != "nein" {
			out, worte = append(out, Verbindung{Ding: e.Name, Art: art, Still: e.Still}), append(worte, e.Geraet)
		}
	}
	for _, art := range []string{"licht", "rollo", "medien"} {
		var alle []Kandidat
		for _, k := range ks {
			if k.Art == art {
				alle = append(alle, k)
			}
		}
		frei, offen := slices.Clone(alle), []*Verbindung{}
		for i := range out {
			v, wort := &out[i], worte[i]
			if v.Art != art {
				continue
			}
			v.Wahl = alle
			switch da := slices.ContainsFunc(alle, func(k Kandidat) bool { return k.ID == wort }); {
			case wort == Keine:
				v.Hand = true
			case da:
				v.Geraet, v.Hand = wort, true
				frei = slices.DeleteFunc(frei, func(k Kandidat) bool { return k.ID == wort })
			default:
				v.Verloren, offen = wort, append(offen, v)
			}
		}
		offen, frei = paaren(offen, frei, raum)
		for _, v := range offen {
			if len(frei) > 0 {
				v.Frage, v.Wahl = true, frei
			}
		}
	}
	return out
}

// paaren links what it can: one thing and one device left, else a pair whose names agree; it
// returns the things and devices still open.
func paaren(offen []*Verbindung, frei []Kandidat, raum string) ([]*Verbindung, []Kandidat) {
	for {
		i, j := 0, 0
		if len(offen) != 1 || len(frei) != 1 {
			i, j = bestesPaar(offen, frei, raum)
		}
		if i < 0 || len(offen) == 0 || len(frei) == 0 {
			return offen, frei
		}
		offen[i].Geraet = frei[j].ID
		offen, frei = slices.Delete(offen, i, i+1), slices.Delete(frei, j, j+1)
	}
}

// bestesPaar is a thing and a device whose names agree (naehe 2 or more), each the other's only
// best; -1 for none.
func bestesPaar(offen []*Verbindung, frei []Kandidat, raum string) (int, int) {
	n := make([][]int, len(offen))
	for i, v := range offen {
		for _, k := range frei {
			n[i] = append(n[i], naehe(v.Ding, k.Name, raum))
		}
	}
	einzig := func(werte []int, w int) bool {
		gleich := 0
		for _, x := range werte {
			gleich += map[bool]int{true: 1}[x == w]
		}
		return w >= 2 && slices.Max(werte) == w && gleich == 1
	}
	for i := range offen {
		for j := range frei {
			spalte := make([]int, len(offen))
			for k := range offen {
				spalte[k] = n[k][j]
			}
			if einzig(n[i], n[i][j]) && einzig(spalte, n[i][j]) {
				return i, j
			}
		}
	}
	return -1, -1
}

// worte are a name's words in small letters, umlauts folded.
func worte(name string) []string {
	return strings.FieldsFunc(falten.Replace(strings.ToLower(name)), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// naehe is how well a device's name (its room's words aside) agrees with a thing's: Aehnlich's
// 3 or 2 („Stehlampe“, „Stehlampe Wohnzimmer“), or 2 where a word of one holds a word of the
// other („Esstisch“ in „Hängeleuchte über dem Esstisch“, „Decke“ starting „Deckenleuchte“).
func naehe(ding, geraet, raum string) int {
	rw := worte(raum)
	var rest []string
	for _, w := range worte(geraet) {
		if !slices.Contains(rw, w) {
			rest = append(rest, w)
		}
	}
	best := Aehnlich(ding, strings.Join(rest, " "))
	for _, w := range rest {
		best = max(best, Aehnlich(ding, w))
		for _, d := range worte(ding) {
			if len(d) >= 5 && !praepositionen[d] && strings.Contains(w, stamm(d)) || len(w) >= 4 && strings.HasPrefix(d, w) {
				best = max(best, 2)
			}
		}
	}
	return best
}

// Artikel is the German article a sentence puts before a thing's name, by its last part: die
// Stehlampe, der Fernseher, das Rollo; mehrzahl for a plural (die Spots).
func Artikel(name string) (artikel string, mehrzahl bool) {
	koepfe, kopf := formen(name).koepfe, ""
	if len(koepfe) > 0 {
		kopf = koepfe[0]
	}
	endet := func(ws ...string) bool {
		return slices.ContainsFunc(ws, func(w string) bool { return strings.HasSuffix(kopf, w) })
	}
	switch {
	case endet("spots", "lampen", "leuchten", "leisten", "rollos", "jalousien", "radios"):
		return "die", true
	case endet("rollo", "radio", "fenster", "licht", "tv"):
		return "das", false
	case endet("lampe", "leuchte", "leiste", "jalousie", "soundbar"):
		return "die", false
	}
	return "der", false
}
