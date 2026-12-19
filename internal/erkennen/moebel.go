package erkennen

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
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
// model's, or the household model's when it merged it), the other names it was given (Auch), the
// models that named it (Von), the owner's word; Stufe: 1 when like names merged it, 2 when the
// household model did (zusammen.go), 0 for one name.
type Eintrag struct {
	Name        string
	Auch        []string
	Groesse, Wo string
	Von         []string
	Urteil      string // ja, nein, "": not judged
	Ergaenzt    bool
	Geraet      string // the owner's: the HA device it is, or Keine
	Still       bool   // the owner's: its „nicht schaltbar“ line hidden
	Stufe       int
}

// Sicher: the owner said „stimmt“ or added it, or two models named it; never after „stimmt nicht“.
func (e Eintrag) Sicher() bool {
	return e.Urteil != "nein" && (e.Urteil == "ja" || e.Ergaenzt || len(e.Von) >= 2)
}

// Liste is a room's things from its answers (owner 2026-12-19), in two stages: a thing two models
// name is one thing, by its name alike (Aehnlich: brackets, „/“, synonyms, colours), each model's
// thing paired at most once (but for both halves of the other's „A/B“), the same name exactly
// before a like one; then the household model's groups (the Zusammen answer) merge what is left.
// The owner's word (the Hand answer, and old ticks on a model's thing) goes on the thing that has
// that very name among its names and outweighs the models. A word of the owner on a thing no
// model names any more is dropped, unless he said it is there.
func Liste(as []Antwort) []Eintrag {
	l := modellListe(as)
	for _, a := range as {
		if a.Modell == Zusammen {
			l.zusammen(a.Gruppen)
		}
	}
	for _, a := range as {
		if a.Modell == Hand {
			l.antwort(a)
		}
	}
	out := []Eintrag{}
	for _, g := range l {
		if len(g.e.Von) > 0 || g.e.Sicher() {
			out = append(out, g.ende())
		}
	}
	return out
}

// modellListe is stage 1: the models' usable answers merged by their names.
func modellListe(as []Antwort) liste {
	var l liste
	for _, a := range as {
		if a.Modell != Hand && a.Modell != Zusammen && a.Brauchbar() {
			l.antwort(a)
		}
	}
	return l
}

// gruppe is one thing of Liste: the names it was given and the models that gave them.
type gruppe struct {
	e     Eintrag
	namen []mitglied
	von   map[string]bool
}

// mitglied is one name of a thing and the model that gave it ("" for the owner's, or the household model's).
type mitglied struct{ name, modell string }

type liste []*gruppe

// passend is the thing of the same name (genau), or else the likest one modell has not named yet.
// Genau: the very name (Schluessel) first, then a like one of a thing modell has not named, or
// another model's „A/B“ whose other half it named.
func (l liste) passend(name, modell string, genau bool) *gruppe {
	var best *gruppe
	bestN, k := 0, Schluessel(name)
	for _, g := range l {
		n := 0
		for _, m := range g.namen {
			a := Aehnlich(m.name, name)
			switch {
			case a == 3 && Schluessel(m.name) == k:
				a = 4
			case a == 3 && g.von[modell] && (m.modell == modell || len(formen(m.name).roh) < 2):
				a = 0
			}
			n = max(n, a)
		}
		if n > bestN && (genau && n >= 3 || !genau && n < 3 && !g.von[modell]) {
			best, bestN = g, n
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
	m := mitglied{name: d.Name}
	if von {
		m.modell = a.Modell
		if !g.von[a.Modell] {
			g.von[a.Modell], g.e.Von = true, append(g.e.Von, cmp.Or(a.Name, a.Modell))
		}
	}
	g.namen = append(g.namen, m)
	g.wort(Eintrag{Urteil: d.Urteil, Ergaenzt: d.Ergaenzt, Geraet: d.Geraet, Still: d.Still, Groesse: d.Groesse, Wo: d.Wo})
}

// wort takes e's word on the thing: the owner's, its size and place where the thing has none yet.
func (g *gruppe) wort(e Eintrag) {
	g.e.Urteil, g.e.Ergaenzt = cmp.Or(e.Urteil, g.e.Urteil), g.e.Ergaenzt || e.Ergaenzt
	g.e.Geraet, g.e.Still = cmp.Or(e.Geraet, g.e.Geraet), g.e.Still || e.Still
	g.e.Groesse, g.e.Wo = cmp.Or(g.e.Groesse, e.Groesse), cmp.Or(g.e.Wo, e.Wo)
}

// ende is the thing as Liste gives it: the models' other names (Auch), not one the name already
// says (as written, or one of its halves), each once; Stufe 1 when several names of the models made it.
func (g *gruppe) ende() Eintrag {
	e := g.e
	if e.Stufe < 2 {
		e.Name = g.haelfte()
	}
	gesagt, n := []string{geschrieben(e.Name)}, 0
	for t := range strings.FieldsFuncSeq(e.Name, func(r rune) bool { return r == '/' || r == '+' }) {
		gesagt = append(gesagt, geschrieben(t))
	}
	for _, m := range g.namen {
		if m.modell == "" {
			continue
		}
		if n++; !slices.Contains(gesagt, geschrieben(m.name)) {
			e.Auch, gesagt = append(e.Auch, m.name), append(gesagt, geschrieben(m.name))
		}
	}
	if e.Stufe == 0 && n > 1 {
		e.Stufe = 1
	}
	return e
}

// haelfte is the thing's name, but for a model's „A/B“ of which the other models named one half
// only (Einbau-Backofen/Mikrowelle, Backofen: the Mikrowelle is a thing of its own): their name.
func (g *gruppe) haelfte() string {
	f, erst := formen(g.e.Name), ""
	if len(f.roh) < 2 || len(g.namen) == 0 {
		return g.e.Name
	}
	erst = g.namen[0].modell
	halb, haelften := "", map[int]bool{}
	for _, m := range g.namen {
		for i, r := range f.roh {
			if m.modell != "" && m.modell != erst && Aehnlich(r, m.name) == 3 {
				halb, haelften[i] = cmp.Or(halb, m.name), true
			}
		}
	}
	if len(haelften) != 1 {
		return g.e.Name
	}
	return halb
}

// geschrieben is a name as written: its words singular, nothing left out.
func geschrieben(name string) string {
	var ws []string
	for _, w := range worte(name) {
		ws = append(ws, stamm(w))
	}
	return strings.Join(ws, " ")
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

// stamm is a word without its plural's or an adjective's endings, as often as one is left: Stühle →
// stuhl, Lampen → lamp, offene and offen → off.
func stamm(w string) string {
	for k := ""; k != w; {
		k = w
		for _, e := range []string{"en", "er", "e", "n", "s"} {
			if strings.HasSuffix(w, e) && len(w)-len(e) >= 3 {
				w = w[:len(w)-len(e)]
				break
			}
		}
	}
	return w
}

// form is a name as Liste compares it: its alternatives (each its words singular; alts with a
// synonym's words in their place, roh as written), their heads (as written and singular), its colour.
type form struct {
	alts, roh, koepfe []string
	farbe             string
}

// formen is name's form (owner 2026-12-19: „Einiges entdecken beide Systeme, aber nennen es
// unterschiedlich“): what stands in brackets is a count or a place and goes, but for a colour
// („Stuhl (blau)“) and the words a synonym needs („Küchenschränke (oben)“); „A/B“ and „A + B“ are
// alternatives; a colour anywhere is the thing's colour, and numbers go.
func formen(name string) form {
	haupt, klammer := strings.ToLower(name), ""
	for i := strings.IndexByte(haupt, '('); i >= 0; i = strings.IndexByte(haupt, '(') {
		j := strings.IndexByte(haupt[i:], ')')
		if j < 0 {
			j = len(haupt) - i
		}
		klammer += " " + haupt[i+1:i+j]
		haupt = haupt[:i] + " " + haupt[min(len(haupt), i+j+1):]
	}
	var f form
	for _, w := range worte(name) {
		f.farbe = cmp.Or(f.farbe, farbe(w))
	}
	var extra []string
	for _, w := range worte(klammer) {
		extra = append(extra, stamm(w))
	}
	for alt := range strings.FieldsFuncSeq(haupt, func(r rune) bool { return r == '/' || r == '+' }) {
		var ws []string
		kopf := ""
		for _, w := range worte(alt) {
			if praepositionen[w] && kopf != "" {
				break
			}
			if farbe(w) == "" && !zahl(w) {
				ws, kopf = append(ws, stamm(w)), w
			}
		}
		if len(ws) == 0 {
			continue
		}
		f.koepfe, f.roh = append(f.koepfe, kopf, stamm(kopf)), append(f.roh, strings.Join(ws, " "))
		if s := synonym(ws, extra); s != nil {
			ws, f.koepfe = s, append(f.koepfe, s[len(s)-1])
		}
		if k := strings.Join(ws, " "); !slices.Contains(f.alts, k) {
			f.alts = append(f.alts, k)
		}
	}
	return f
}

// farben are the colours a name may say, folded; a thing's colour tells two chairs apart.
var farben = []string{"blau", "grun", "rot", "gelb", "schwarz", "weiss", "grau", "braun", "beige", "orange", "rosa", "lila", "silber"}

// farbe is the colour the word w is (blauer, grün), or "".
func farbe(w string) string {
	for _, f := range farben {
		if rest, ok := strings.CutPrefix(w, f); ok && slices.Contains([]string{"", "e", "er", "en", "es", "em", "r", "n", "s", "m"}, rest) { // blauer is folded blaur
			return f
		}
	}
	return ""
}

// zahl: w counts, not names („2 Stück“, „zwei“).
func zahl(w string) bool {
	return strings.Trim(w, "0123456789") == "" || slices.Contains([]string{"zwei", "drei", "vier", "funf", "sechs", "acht", "zehn", "stuck", "stk", "paar"}, w)
}

// synonyme are names that mean the same thing (owner 2026-12-19, the kitchen's answers of Inkling
// and Qwen), as written; each is read once by formen into the words it compares.
var synonyme = [][2]string{
	{"Pendelleuchte", "Leuchte"}, {"Hängeleuchte", "Leuchte"}, {"Deckenleuchte", "Leuchte"}, {"Pendellampe", "Leuchte"}, {"Hängelampe", "Leuchte"},
	{"Radiator", "Heizkörper"}, {"Messerhalter", "Messerleiste"},
	{"Schränke oben", "Oberschränke"}, {"Hängeschränke", "Oberschränke"}, {"Schränke unten", "Unterschränke"},
	{"Arbeitsplatte", "Küchenzeile"}, {"Arbeitsfläche", "Küchenzeile"},
	{"Regal offen", "Offene Regale"}, {"Einbau-Backofen", "Backofen"}, {"Einbaubackofen", "Backofen"},
}

// gleich are synonyme as words: what is named, what it means; read at start, while there are none yet.
var gleich [][2][]string

func init() {
	for _, s := range synonyme {
		gleich = append(gleich, [2][]string{strings.Fields(formen(s[0]).roh[0]), strings.Fields(formen(s[1]).roh[0])})
	}
}

// synonym is the words a synonym means for ws (its head last), or nil: each of the synonym's words
// ends one of ws, its head among them (a compound's last part names it: Küchenmesserhalter); one of
// several words may stand in the brackets (extra).
func synonym(ws, extra []string) []string {
	for _, mit := range [][]string{nil, extra} {
		for _, s := range gleich {
			if (mit == nil || len(s[0]) > 1) && passt(s[0], ws, mit) {
				return s[1]
			}
		}
	}
	return nil
}

// passt: each word of von ends another word of ws or extra, and one of them ends ws's head.
func passt(von, ws, extra []string) bool {
	alle, kopf := append(slices.Clone(ws), extra...), false
	frei := make([]bool, len(alle))
	for _, v := range von {
		i := -1
		for j, w := range alle {
			if !frei[j] && strings.HasSuffix(w, v) {
				i = j
				break
			}
		}
		if i < 0 {
			return false
		}
		frei[i], kopf = true, kopf || i == len(ws)-1
	}
	return kopf
}

// Schluessel is a name as the same name: case, umlauts, the plural, brackets' counts and places
// aside, its colour kept; "" for no word. A synonym is a like name, not the same: one model's
// Hängeleuchte and Pendelleuchte may be two lamps.
func Schluessel(name string) string {
	f := formen(name)
	if len(f.roh) == 0 {
		return ""
	}
	return strings.Join(f.roh, "/") + map[bool]string{true: "·" + f.farbe}[f.farbe != ""]
}

// Aehnlich says how alike two names are: 0 for two colours, else 3 the same (an alternative of each
// alike, case, umlauts, plural and synonyms aside), 2 one head ends the other (Lampe, Stehlampe), 1
// one head begins the other (Kamin, Kaminofen) or both end alike in four letters or more (Holzbank,
// Sitzbank), 0 not alike.
func Aehnlich(a, b string) int {
	fa, fb := formen(a), formen(b)
	if fa.farbe != "" && fb.farbe != "" && fa.farbe != fb.farbe {
		return 0
	}
	for _, x := range fa.alts {
		if slices.Contains(fb.alts, x) {
			return 3
		}
	}
	best := 0
	for _, x := range fa.koepfe {
		for _, y := range fb.koepfe {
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
