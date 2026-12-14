package napi

import (
	"context"
	"log"
	"slices"
	"strings"
	"unicode"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/judge"
)

// The household model never repeats itself (laib#1564, the field report
// 2026-12-12/13: „BAUE ES JETZT“ answered five times with the same
// paragraph and „Du kannst mit ‚Los‘ starten“): once it has answered, his
// push or a line he wrote before is „Los“, and so is its own los or an
// answer it gave before. The card goes to its worker with the brief as it
// stands, and the talk says so in one line.

const (
	saysEsGehtLos    = "Gut, es geht los: die Werkstatt hat den Auftrag jetzt. Was sie tut, siehst du hier auf der Karte."
	saysLosGehtNicht = "Ich konnte den Auftrag gerade nicht starten: das Auftragsbrett hat nicht mitgemacht. Tipp auf „Los“, dann versuche ich es noch einmal."
)

// A push is a line of drangWort with at least one drangKern: „BAUE ES JETZT“, „Los“, „mach schon“.
var (
	drangKern = map[string]bool{"los": true, "jetzt": true, "bau": true, "baue": true, "baut": true, "mach": true, "mache": true, "macht": true,
		"start": true, "starte": true, "starten": true, "anfangen": true, "fang": true, "sofort": true, "loslegen": true}
	drangWort = map[string]bool{"es": true, "das": true, "schon": true, "bitte": true, "dann": true, "ja": true, "ok": true, "okay": true,
		"gut": true, "an": true, "leg": true, "gehts": true, "geht": true, "endlich": true, "einfach": true, "nun": true, "go": true}
)

// woerter is a line as words: lower case, letters and digits, without the household model's chips.
func woerter(text string) []string {
	text, _, _ = strings.Cut(text, "\nwahl: ")
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// zeilen are his lines and the household model's on the card, as words.
func zeilen(s brett.Show) (seine, antworten [][]string) {
	for _, c := range s.Comments {
		switch von, _ := brett.Wer(c.Author); von {
		case "du":
			seine = append(seine, woerter(c.Body))
		case brett.Hausmodell:
			antworten = append(antworten, woerter(c.Body))
		}
	}
	return seine, antworten
}

// gedraengt: his last line, on a card the household model answered, is a push or a line he wrote before.
func gedraengt(s brett.Show) bool {
	seine, antworten := zeilen(s)
	if len(antworten) == 0 || len(seine) == 0 {
		return false
	}
	letzte, kern := seine[len(seine)-1], false
	if len(letzte) > 0 && slices.ContainsFunc(seine[:len(seine)-1], func(w []string) bool { return slices.Equal(w, letzte) }) {
		return true
	}
	for _, w := range letzte {
		kern = kern || drangKern[w]
		if !drangKern[w] && !drangWort[w] {
			return false
		}
	}
	return kern
}

// schonGesagt: the household model said this before on the card, the same
// words or nine in ten of them, or it points to „Los“ a second time.
func schonGesagt(s brett.Show, antwort string) bool {
	neu := woerter(antwort)
	_, antworten := zeilen(s)
	return len(neu) > 0 && slices.ContainsFunc(antworten, func(alt []string) bool {
		gleich := len(slices.DeleteFunc(slices.Clone(neu), func(w string) bool { return !slices.Contains(alt, w) }))
		return gleich*10 >= max(len(neu), len(alt))*9 || slices.Contains(neu, "los") && slices.Contains(alt, "los")
	})
}

// gefragt: the household model asked him something on the card already (and he answered: the last line is his).
func gefragt(s brett.Show) bool {
	return slices.ContainsFunc(s.Comments, func(c brett.Comment) bool {
		von, _ := brett.Wer(c.Author)
		text, _, _ := strings.Cut(c.Body, "\nwahl: ")
		return von == brett.Hausmodell && strings.Contains(text, "?")
	})
}

// losGehen is „Los“ said for him: the brief the model last wrote, the line
// that it goes (the door takes it only in Besprechung), then triage → ready.
func (a *auftraege) losGehen(ctx context.Context, s brett.Show, b judge.Besprochen) {
	id := s.Task.ID
	a.neuerBrief(ctx, s, b)
	if err := a.brett.Hausmodell(ctx, id, saysEsGehtLos); err != nil {
		log.Printf("homes: auftraege besprechung %s: the line it goes: %v", id, err)
	}
	if ok, err := a.brett.Stand(ctx, id, "ready"); !ok {
		log.Printf("homes: auftraege besprechung %s: los: %v", id, err)
		if err := a.brett.Hausmodell(ctx, id, saysLosGehtNicht); err != nil {
			log.Printf("homes: auftraege besprechung %s: the line it did not: %v", id, err)
		}
	}
}
