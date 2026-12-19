package erkennen

import (
	"slices"
	"strconv"
	"strings"
)

// Moebel is one piece of a room's furniture as the Rundgang draws it
// (owner 2026-12-19: „Auf der Darstellung sieht man nichts von den Fotos,
// also nichts von der Einrichtung“): its name, its kind, its size in
// metres, and Vermutet when no person said „stimmt“, only most models.
type Moebel struct {
	Name     string  `json:"name"`
	Art      string  `json:"art"`
	Breite   float64 `json:"breite_m"`
	Tiefe    float64 `json:"tiefe_m"`
	Hoehe    float64 `json:"hoehe_m"`
	Vermutet bool    `json:"vermutet,omitempty"`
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

// MoebelVon is a room's furniture from the models' answers: each thing a
// person said „stimmt“ to or added, sure; none a person said „stimmt
// nicht“ to; else what more than half of the models that answered named,
// Vermutet. Things are the same by their name, case aside; the size is
// the model's „B×T×H“ where it reads, else the kind's.
func MoebelVon(as []Antwort) []Moebel {
	type stimme struct {
		ding          Ding
		modelle       int
		ja, nein, neu bool
	}
	var reihe []string
	by := map[string]*stimme{}
	antworten := 0
	for _, a := range as {
		if a.Fehler != "" || a.Roh != "" {
			continue
		}
		antworten++
		gesehen := map[string]bool{}
		for _, d := range a.Dinge {
			k := strings.ToLower(strings.TrimSpace(d.Name))
			s := by[k]
			if s == nil {
				s = &stimme{ding: d}
				by[k] = s
				reihe = append(reihe, k)
			}
			if !gesehen[k] && !d.Ergaenzt {
				s.modelle++
			}
			gesehen[k] = true
			s.ja, s.nein, s.neu = s.ja || d.Urteil == "ja", s.nein || d.Urteil == "nein", s.neu || d.Ergaenzt
			if s.ding.Groesse == "" {
				s.ding.Groesse = d.Groesse
			}
		}
	}
	out := []Moebel{}
	for _, k := range reihe {
		s := by[k]
		sicher := s.ja || s.neu
		if !sicher && (s.nein || 2*s.modelle <= antworten) {
			continue
		}
		m := Moebel{Name: strings.TrimSpace(s.ding.Name), Vermutet: !sicher}
		m.Art, m.Breite, m.Tiefe, m.Hoehe = ArtVon(m.Name)
		if g := masse(s.ding.Groesse); len(g) == 3 {
			m.Breite, m.Tiefe, m.Hoehe = g[0], g[1], g[2]
		}
		out = append(out, m)
	}
	return out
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
