package erkennen

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Moebel is one piece of a room's furniture as the Rundgang draws it
// (owner 2026-12-19: „Auf der Darstellung sieht man nichts von den Fotos,
// also nichts von der Einrichtung“): its name, its kind, its size in
// metres, and Vermutet when only one model named it and no person said „stimmt“.
type Moebel struct {
	Name     string  `json:"name"`
	Art      string  `json:"art"`
	Breite   float64 `json:"breite_m"`
	Tiefe    float64 `json:"tiefe_m"`
	Hoehe    float64 `json:"hoehe_m"`
	Vermutet bool    `json:"vermutet,omitempty"`
	Wo       string  `json:"wo,omitempty"`     // where in the room the models saw it
	Geraet   string  `json:"geraet,omitempty"` // the HA device it is (Verbinden)
}

// arten are the kinds the Rundgang knows, each found by a word in the
// name, with its usual width, depth and height in metres.
var arten = []struct {
	art, worte string
	b, t, h    float64
}{
	{"bett", "bett", 1.6, 2.0, 0.5},
	{"sofa", "sofa couch", 2.0, 0.9, 0.8},
	{"sessel", "sessel", 0.8, 0.8, 0.9},
	{"schreibtisch", "schreibtisch", 1.4, 0.7, 0.75},
	{"tisch", "tisch", 1.4, 0.8, 0.75},
	{"stuhl", "stuhl hocker", 0.45, 0.5, 0.9},
	{"schrank", "schrank", 1.2, 0.6, 2.0},
	{"regal", "regal", 0.9, 0.35, 1.8},
	{"kommode", "kommode sideboard", 1.2, 0.45, 0.9},
	{"fernseher", "fernseher tv", 1.2, 0.1, 0.7},
	{"herd", "herd ofen spüle kühlschrank geschirrspüler waschmaschine trockner", 0.6, 0.6, 0.9},
	{"pflanze", "pflanze", 0.4, 0.4, 1.0},
	{"teppich", "teppich", 2.0, 1.4, 0.02},
	{"lampe", "lampe lampen leuchte leuchten leuchter spot spots strahler", 0.4, 0.4, 1.6},
}

// ArtVon is the kind of a thing by its name, and its usual size: the
// first word of the name that ends in a kind's word (a German compound's
// last part names it: Esstisch, Schreibtischstuhl); a name of no known
// kind is „ding“, half a metre each way.
func ArtVon(name string) (art string, b, t, h float64) {
	for n := range strings.FieldsSeq(strings.ToLower(name)) {
		for _, a := range arten {
			for w := range strings.FieldsSeq(a.worte) {
				if strings.HasSuffix(strings.Trim(n, ".,;:()"), w) {
					return a.art, a.b, a.t, a.h
				}
			}
		}
	}
	return "ding", 0.5, 0.5, 0.5
}

// Eintrag is one thing of a room as the models and the owner see it together: its name (the first
// model's), the other names it was given (Auch), the models that named it (Von), the owner's word.
type Eintrag struct {
	Name        string
	Auch        []string
	Groesse, Wo string
	Von         []string
	Urteil      string // ja, nein, "": not judged
	Ergaenzt    bool
	Geraet      string // the owner's: the HA device it is, or Keine
	Still       bool   // the owner's: its „nicht schaltbar“ line hidden
}

// Sicher: the owner said „stimmt“ or added it, or two models named it; never after „stimmt nicht“.
func (e Eintrag) Sicher() bool {
	return e.Urteil != "nein" && (e.Urteil == "ja" || e.Ergaenzt || len(e.Von) >= 2)
}

// Liste is a room's things from its answers (owner 2026-12-19): a thing two models name is one
// thing, by its name alike (Aehnlich), each model's thing paired at most once, the same name
// exactly before a like one; the owner's word (the Hand answer, and old ticks on a model's thing)
// goes on the thing of that very name and outweighs the models. A word of the owner on a thing
// no model names any more is dropped, unless he said it is there.
func Liste(as []Antwort) []Eintrag {
	var l liste
	hand := slices.IndexFunc(as, func(a Antwort) bool { return a.Modell == Hand })
	if hand >= 0 { // the owner's word last: it outweighs
		as = append(slices.Delete(slices.Clone(as), hand, hand+1), as[hand])
	}
	for _, a := range as {
		if a.Brauchbar() {
			l.antwort(a)
		}
	}
	out := []Eintrag{}
	for _, g := range l {
		if len(g.e.Von) > 0 || g.e.Sicher() {
			out = append(out, g.e)
		}
	}
	return out
}

// gruppe is one thing of Liste: the names it was given and the models that gave them.
type gruppe struct {
	e     Eintrag
	namen []string
	von   map[string]bool
}

type liste []*gruppe

// passend is the thing of the same name, or (genau false) the likest one modell has not named yet.
func (l liste) passend(name, modell string, genau bool) *gruppe {
	var best *gruppe
	bestN := 0
	for _, g := range l {
		for _, n := range g.namen {
			if a := Aehnlich(n, name); a == 3 && genau && best == nil || !genau && a > bestN && !g.von[modell] {
				best, bestN = g, a
			}
		}
	}
	return best
}

// antwort takes one answer's things: the same name first, then (a model's, not the owner's) a like
// one or a thing of its own; the owner's word on a thing none named is a thing of its own if he said it is there.
func (l *liste) antwort(a Antwort) {
	offen := slices.Clone(a.Dinge)
	for runde := range 2 {
		for i, d := range offen {
			von := a.Modell != Hand && !d.Ergaenzt
			g := l.passend(d.Name, a.Modell, true)
			switch {
			case d.Name == "" || g == nil && (runde == 0 || !von):
				continue
			case g == nil:
				if g = l.passend(d.Name, a.Modell, false); g == nil {
					g = &gruppe{e: Eintrag{Name: d.Name}, von: map[string]bool{}}
					*l = append(*l, g)
				}
			}
			g.nimm(a, d, von)
			offen[i].Name = ""
		}
	}
	for _, d := range offen {
		if d.Name != "" && (d.Ergaenzt || d.Urteil == "ja") {
			g := &gruppe{e: Eintrag{Name: d.Name}, von: map[string]bool{}}
			*l = append(*l, g)
			g.nimm(a, d, false)
		}
	}
}

// nimm puts d of a on the thing: its name beside the others, its model (von), the owner's word, size and place.
func (g *gruppe) nimm(a Antwort, d Ding, von bool) {
	if len(g.namen) > 0 && !slices.ContainsFunc(g.namen, func(n string) bool { return Aehnlich(n, d.Name) == 3 }) {
		g.e.Auch = append(g.e.Auch, d.Name)
	}
	g.namen = append(g.namen, d.Name)
	if von && !g.von[a.Modell] {
		g.von[a.Modell], g.e.Von = true, append(g.e.Von, cmp.Or(a.Name, a.Modell))
	}
	g.e.Urteil, g.e.Ergaenzt = cmp.Or(d.Urteil, g.e.Urteil), g.e.Ergaenzt || d.Ergaenzt
	g.e.Geraet, g.e.Still = cmp.Or(d.Geraet, g.e.Geraet), g.e.Still || d.Still
	g.e.Groesse, g.e.Wo = cmp.Or(g.e.Groesse, d.Groesse), cmp.Or(g.e.Wo, d.Wo)
}

// MoebelVon is a room's furniture for the Rundgang by Liste's rule: sure what the owner confirmed
// or added or two models named, Vermutet what one model named, none the owner said „stimmt nicht“
// to; the size is the model's „B×T×H“ where it reads, else the kind's.
func MoebelVon(as []Antwort) []Moebel {
	out := []Moebel{}
	for _, e := range Liste(as) {
		if e.Urteil == "nein" {
			continue
		}
		m := Moebel{Name: strings.TrimSpace(e.Name), Vermutet: !e.Sicher(), Wo: e.Wo}
		m.Art, m.Breite, m.Tiefe, m.Hoehe = ArtVon(m.Name)
		if g := masse(e.Groesse); len(g) == 3 {
			m.Breite, m.Tiefe, m.Hoehe = g[0], g[1], g[2]
		}
		out = append(out, m)
	}
	return out
}

// falten is a name in small letters, umlauts (also written ae, oe, ue) as their vowel, ß as ss.
var falten = strings.NewReplacer("ä", "a", "ö", "o", "ü", "u", "ae", "a", "oe", "o", "ue", "u", "ß", "ss")

// praepositionen end a name's head: „Bank aus Holz“ is a Bank, „Regal an der Wand“ a Regal.
var praepositionen = map[string]bool{"an": true, "am": true, "auf": true, "aus": true, "bei": true, "hinter": true, "im": true, "in": true, "mit": true,
	"neben": true, "ohne": true, "uber": true, "unter": true, "vor": true, "zwischen": true, "fur": true}

// stamm is a word without its plural's ending: Stühle → stuhl, Lampen → lamp, Bänke → bank.
func stamm(w string) string {
	for _, e := range []string{"en", "er", "e", "n", "s"} {
		if strings.HasSuffix(w, e) && len(w)-len(e) >= 3 {
			return w[:len(w)-len(e)]
		}
	}
	return w
}

// formen are a name's alternatives (split at „/“), each its words singular, and the head of each:
// the last word before a preposition (an adjective comes before the noun), as written and singular.
func formen(name string) (alts, koepfe []string) {
	for alt := range strings.SplitSeq(falten.Replace(strings.ToLower(name)), "/") {
		var ws []string
		kopf := ""
		for w := range strings.FieldsFuncSeq(alt, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
			if praepositionen[w] && kopf != "" {
				break
			}
			ws, kopf = append(ws, stamm(w)), w
		}
		if len(ws) > 0 {
			alts, koepfe = append(alts, strings.Join(ws, " ")), append(koepfe, kopf, stamm(kopf))
		}
	}
	return alts, koepfe
}

// Schluessel is a name as the same name: case, umlauts and the plural aside; "" for no word.
func Schluessel(name string) string {
	alts, _ := formen(name)
	return strings.Join(alts, "/")
}

// Aehnlich says how alike two names are: 3 the same (an alternative of each alike, case, umlauts
// and plural aside), 2 one head ends the other (Lampe, Stehlampe), 1 one head begins the other
// (Kamin, Kaminofen) or both end alike in four letters or more (Holzbank, Sitzbank; Pendelleuchte,
// Hängeleuchte), 0 not alike.
func Aehnlich(a, b string) int {
	aa, ka := formen(a)
	ab, kb := formen(b)
	for _, x := range aa {
		if slices.Contains(ab, x) {
			return 3
		}
	}
	best := 0
	for _, x := range ka {
		for _, y := range kb {
			k, l := x, y
			if len(k) > len(l) {
				k, l = l, k
			}
			switch {
			case len(k) >= 3 && strings.HasSuffix(l, k):
				return 2
			case len(k) >= 4 && strings.HasPrefix(l, k), gleichesEnde(x, y) >= 4:
				best = 1
			}
		}
	}
	return best
}

// gleichesEnde is how many letters a and b end alike.
func gleichesEnde(a, b string) int {
	n := 0
	for n < len(a) && n < len(b) && a[len(a)-1-n] == b[len(b)-1-n] {
		n++
	}
	return n
}

// masse reads „1,2×0,6×0,8“ (or with x, *): three sizes between 1 cm and 6 m, else none.
func masse(g string) []float64 {
	g = strings.NewReplacer(",", ".", "x", "×", "X", "×", "*", "×", "m", "", " ", "").Replace(g)
	var out []float64
	for t := range strings.SplitSeq(g, "×") {
		f, err := strconv.ParseFloat(t, 64)
		if err != nil || f < 0.01 || f > 6 {
			return nil
		}
		out = append(out, f)
	}
	return slices.Clip(out)
}
