package erkennen

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"
	"time"
)

// Stage 2 of Liste (owner 2026-12-19: „Einiges entdecken beide Systeme, aber nennen es
// unterschiedlich, und dann steht es zweimal da.“): what like names did not merge, each model's
// things of its own, the household model (the text model the box always has loaded, asked only
// while it is the one in place: no lease, no swap) is asked to group; its answer is held strictly,
// and on any doubt stage 1 stands.

// Zusammen is the answer holding the household model's groups of a run (Gruppen).
const Zusammen = "zusammen"

// Gruppe is one thing the household model made of several: its name and the things' names it merged.
type Gruppe struct {
	Name  string   `json:"name"`
	Namen []string `json:"namen"`
}

// zusammen merges each group's things of the list (by their names) into its first, under the
// group's name; a group naming a thing the list does not have is left out.
func (l *liste) zusammen(gs []Gruppe) {
	for _, z := range gs {
		var teile []*gruppe
		for _, n := range z.Namen {
			i := slices.IndexFunc(*l, func(g *gruppe) bool { return g.e.Name == n })
			if i < 0 {
				teile = nil
				break
			}
			if !slices.Contains(teile, (*l)[i]) {
				teile = append(teile, (*l)[i])
			}
		}
		if len(teile) < 2 {
			continue
		}
		g := teile[0]
		for _, t := range teile[1:] {
			g.namen = append(g.namen, t.namen...)
			for _, v := range t.e.Von {
				if !slices.Contains(g.e.Von, v) {
					g.e.Von = append(g.e.Von, v)
				}
			}
			maps.Copy(g.von, t.von)
			g.wort(t.e)
			*l = slices.DeleteFunc(*l, func(x *gruppe) bool { return x == t })
		}
		g.e.Name, g.e.Stufe, g.namen = z.Name, 2, append(g.namen, mitglied{name: z.Name})
	}
}

// ordnenSystem is the household model's instruction for stage 2.
const ordnenSystem = "Zwei Modelle haben Fotos desselben Raums angesehen und je eine Liste der Möbel und festen Dinge geschrieben. " +
	"Dasselbe Ding kann in beiden Listen verschieden heißen, zum Beispiel „Radiator“ und „Heizkörper“. " +
	"Fasse nur zusammen, was sicher dasselbe Ding ist; verschiedene Dinge bleiben getrennt. " +
	"Jede Nummer steht in genau einer Gruppe, ein Ding ohne Partner als Gruppe für sich; eine Gruppe hat höchstens ein Ding aus jeder Liste. " +
	"name: der beste deutsche Name der Gruppe, aus ihren Namen. Antworte nur mit JSON."

// ordnenSchema is the answer's shape.
var ordnenSchema = map[string]any{"type": "object", "additionalProperties": false, "required": []string{"gruppen"},
	"properties": map[string]any{"gruppen": map[string]any{"type": "array", "items": map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"name", "aus", "von"},
		"properties": map[string]any{"name": map[string]any{"type": "string", "maxLength": 80},
			"aus": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
			"von": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}}}}}}}

// ordnenFrage lists a and b, numbered from 1.
func ordnenFrage(a, b []string) string {
	var s strings.Builder
	for i, l := range [][]string{a, b} {
		fmt.Fprintf(&s, "Liste %c:\n", 'A'+i)
		for j, n := range l {
			fmt.Fprintf(&s, "[%d] %s\n", j+1, n)
		}
		s.WriteString("\n")
	}
	s.WriteString(`Antworte als JSON: {"gruppen":[{"name":"…","aus":[Nummern aus Liste A],"von":[Nummern aus Liste B]}]}`)
	return s.String()
}

// pruefen holds the household model's words to the rules: JSON of groups, every number of a and of b
// in exactly one group, at most one of each list per group, nothing more, a name of words its
// things' names have; the groups of more than one thing, or why the answer does not hold.
func pruefen(roh string, a, b []string) ([]Gruppe, string) {
	var j struct {
		Gruppen []struct {
			Name     string
			Aus, Von []int
		}
	}
	if err := json.Unmarshal([]byte(roh), &j); err != nil {
		return nil, "kein JSON"
	}
	gesehen := [2]map[int]bool{{}, {}}
	var out []Gruppe
	for _, g := range j.Gruppen {
		var namen []string
		for k, l := range [][]string{a, b} {
			nrn := [][]int{g.Aus, g.Von}[k]
			if len(nrn) > 1 {
				return nil, fmt.Sprintf("zwei aus Liste %c in einer Gruppe", 'A'+k)
			}
			for _, n := range nrn {
				if n < 1 || n > len(l) || gesehen[k][n] {
					return nil, fmt.Sprintf("Nummer %d aus Liste %c fehlt oder doppelt", n, 'A'+k)
				}
				gesehen[k][n], namen = true, append(namen, l[n-1])
			}
		}
		if len(namen) == 0 || !schlicht(g.Name, namen) {
			return nil, fmt.Sprintf("Name %q nicht aus %q", g.Name, namen)
		}
		if len(namen) > 1 {
			out = append(out, Gruppe{Name: strings.TrimSpace(g.Name), Namen: namen})
		}
	}
	if len(gesehen[0]) != len(a) || len(gesehen[1]) != len(b) {
		return nil, fmt.Sprintf("%d von %d aus A, %d von %d aus B", len(gesehen[0]), len(a), len(gesehen[1]), len(b))
	}
	return out, ""
}

// schlicht: name is of the words of namen (a preposition or „und“ between them may be its own).
func schlicht(name string, namen []string) bool {
	da := map[string]bool{}
	for _, n := range namen {
		for _, w := range worte(n) {
			da[stamm(w)] = true
		}
	}
	ws := worte(name)
	for _, w := range ws {
		if !da[stamm(w)] && !praepositionen[w] && w != "und" {
			return false
		}
	}
	return len(ws) > 0
}

// ordnen is stage 2 for a run's answers: the things only one model named, each model's apart, to
// the household model (name: as the catalogue calls it); its groups as the Zusammen answer, ok false where it has none (nothing left,
// not one model each, the model not in place, out of time, an answer that does not hold).
func (p *Probe) ordnen(raum, name string, as []Antwort) (z Antwort, ok bool) {
	var ids []string
	for _, a := range as {
		if a.Modell != Hand && a.Brauchbar() {
			ids = append(ids, a.Modell)
		}
	}
	var listen [2][]string
	for _, g := range modellListe(as) {
		if len(g.von) == 1 && len(ids) == 2 {
			i := map[bool]int{true: 0, false: 1}[g.von[ids[0]]]
			listen[i] = append(listen[i], g.e.Name)
		}
	}
	if len(listen[0]) == 0 || len(listen[1]) == 0 {
		log.Printf("homes: erkennen room %s stage 2: nothing left to merge (%d+%d)", raum, len(listen[0]), len(listen[1]))
		return z, false
	}
	p.setze(func(s *Stand) { s.Name, s.Ordnet, s.Laedt, s.Nochmal, s.Startet = name, true, false, false, false })
	ctx, cancel := context.WithTimeout(context.Background(), p.Zeit)
	defer cancel()
	los := time.Now()
	roh, err := p.KI.JSON(ctx, "gruppen", ordnenSystem, ordnenFrage(listen[0], listen[1]), ordnenSchema, 1500)
	gs, grund := pruefen(roh, listen[0], listen[1])
	if err != nil {
		grund = err.Error()
	}
	if grund != "" {
		log.Printf("homes: erkennen room %s stage 2 model %s: not used (%s) after %.0f s; stage 1 stands", raum, p.KI.Model, grund, time.Since(los).Seconds())
		return z, false
	}
	log.Printf("homes: erkennen room %s stage 2 model %s: %d+%d things left, %d groups merged, %.0f s", raum, p.KI.Model, len(listen[0]), len(listen[1]), len(gs), time.Since(los).Seconds())
	return Antwort{Modell: Zusammen, Name: name, Gruppen: gs, Sekunden: time.Since(los).Seconds()}, true
}

// erzaehlen logs the room's list once a run is done: a line per thing several names made, by which stage, and the sum.
func erzaehlen(raum string, as []Antwort) {
	sicher, stufen := 0, [3]int{}
	l := Liste(as)
	for _, e := range l {
		sicher += map[bool]int{true: 1}[len(e.Von) >= 2]
		stufen[e.Stufe]++
		if e.Stufe > 0 {
			log.Printf("homes: erkennen room %s: %q merged by stage %d from %q (%s)", raum, e.Name, e.Stufe, e.Auch, strings.Join(e.Von, "+"))
		}
	}
	log.Printf("homes: erkennen room %s: %d things, %d by both models, merged %d by stage 1 and %d by stage 2", raum, len(l), sicher, stufen[1], stufen[2])
}
