package einkauf

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// What is said for the list (owner 2026-12-28: „AI soll den gesprochen Text dann auseinander nehmen, mit alten
// Bestellungen abgleichen und ergänzen“): the house model takes the sentence apart (judge.Einkauf), and this file is
// what it is compared with, what a list's ticks said was bought, and the plain way when the model is not there.

// frueher is what was bought: per list, by the thing.
type frueher struct {
	mu   sync.Mutex
	path string // "": in memory only
	am   map[string]map[string]Gekauft
}

// Gekauft is one thing ticked off before, as it was last written, without its amount.
type Gekauft struct {
	Text    string `json:"text"`
	Mal     int    `json:"mal"`
	Zuletzt int64  `json:"zuletzt"` // Unix time
}

// frueherMax is how many things a list remembers; the one not bought for longest goes first.
const frueherMax = 400

// laden reads what is kept under dir (HOMES_DATA).
func (f *frueher) laden(dir string) {
	f.path = filepath.Join(dir, "einkauf-frueher.json")
	if b, err := os.ReadFile(f.path); err == nil {
		json.Unmarshal(b, &f.am)
	}
}

// merken is a line ticked off on ref.
func (f *frueher) merken(ref caldav.ListRef, zeile string, now time.Time) {
	p := Parse(zeile)
	key := p.Key()
	if key == "" {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.am == nil {
		f.am = map[string]map[string]Gekauft{}
	}
	l := f.am[ref.ID()]
	if l == nil {
		l = map[string]Gekauft{}
		f.am[ref.ID()] = l
	}
	l[key] = Gekauft{Text: Posten{Ding: p.Ding, Rest: p.Rest}.String(), Mal: l[key].Mal + 1, Zuletzt: now.Unix()}
	for len(l) > frueherMax {
		alt := ""
		for k, g := range l {
			if alt == "" || g.Zuletzt < l[alt].Zuletzt {
				alt = k
			}
		}
		delete(l, alt)
	}
	if f.path == "" {
		return
	}
	if err := jsonfile.Save(f.path, f.am); err != nil {
		protokoll.Printf("homes: einkauf: keeping what was bought: %v", err)
	}
}

// Frueher is what was bought from this list before, what is bought most first, at most n.
func (l *Liste) Frueher(n int) []string {
	l.frueher.mu.Lock()
	defer l.frueher.mu.Unlock()
	var gs []Gekauft
	for _, g := range l.frueher.am[l.Ref.ID()] {
		gs = append(gs, g)
	}
	slices.SortFunc(gs, func(a, b Gekauft) int {
		if a.Mal != b.Mal {
			return b.Mal - a.Mal
		}
		return strings.Compare(a.Text, b.Text)
	})
	var out []string
	for _, g := range gs[:min(n, len(gs))] {
		out = append(out, g.Text)
	}
	return out
}

var (
	reTrenner = regexp.MustCompile(`(?i)\s*[;.!?\n]+\s*|\s*,\s+|\s+(?:und|sowie)\s+(?:(?:dann|auch|noch)\s+)*`)
	reVorweg  = regexp.MustCompile(`(?i)^(?:(?:also|äh|ähm|bitte|wir|ich|brauchen|brauche|noch|und|dann|auch)\s+)+`)
)

// zahlwort are the spoken numbers a line's amount begins with.
var zahlwort = map[string]string{"ein": "1", "eine": "1", "einen": "1", "zwei": "2", "drei": "3", "vier": "4", "fünf": "5", "sechs": "6", "sieben": "7", "acht": "8", "neun": "9", "zehn": "10", "zwölf": "12"}

// Zerlegen takes a sentence apart without a model: at its commas and „und“, a number spoken in front as a figure.
func Zerlegen(satz string) []string {
	var out []string
	for _, t := range reTrenner.Split(satz, -1) {
		t = strings.TrimSpace(reVorweg.ReplaceAllString(strings.TrimSpace(t)+" ", ""))
		if w, rest, ok := strings.Cut(t, " "); ok && zahlwort[strings.ToLower(w)] != "" {
			t = zahlwort[strings.ToLower(w)] + " " + rest
		}
		out = append(out, t)
	}
	return Ordentlich(out)
}

// Gesagt keeps of the model's lines those with something in them that was said, or that was bought before and is
// like it: what a model makes up never lands on the list.
func Gesagt(zeilen []string, satz string) []string {
	gesagt := woerter(satz)
	return Ordentlich(slices.DeleteFunc(slices.Clone(zeilen), func(z string) bool {
		return !slices.ContainsFunc(woerter(Parse(z).Ding), func(w string) bool {
			return slices.ContainsFunc(gesagt, func(g string) bool { return aehnlich(w, g) })
		})
	}))
}

// aehnlich: the same word, one inside the other („Hafermilch“, „Milch“), or the same beginning („Zitrone“, „Zitronen“).
func aehnlich(a, b string) bool {
	if strings.Contains(a, b) || strings.Contains(b, a) {
		return true
	}
	x, y := []rune(a), []rune(b)
	n := 0
	for n < min(len(x), len(y)) && x[n] == y[n] {
		n++
	}
	return n >= 4 && n*3 >= 2*max(len(x), len(y))
}

// woerter are s' words of three letters and more, in lower case.
func woerter(s string) []string {
	return slices.DeleteFunc(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) }), func(w string) bool { return len([]rune(w)) < 3 })
}

// Ordentlich is each line once, trimmed, begun with a capital, none empty or too long for the list.
func Ordentlich(zeilen []string) []string {
	out, da := []string{}, map[string]bool{}
	for _, z := range zeilen {
		z = strings.Trim(strings.Join(strings.Fields(z), " "), " .,;-–•")
		if r := []rune(z); len(r) > 0 {
			z = string(unicode.ToUpper(r[0])) + string(r[1:])
		}
		if z == "" || len([]rune(z)) > TextMax || da[strings.ToLower(z)] {
			continue
		}
		da[strings.ToLower(z)] = true
		out = append(out, z)
	}
	return out
}
