package napi

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/protokoll"
)

// The household model never repeats itself (laib#1564, the field report
// 2026-12-12/13: „BAUE ES JETZT“ answered five times with the same
// paragraph and „Du kannst mit ‚Los‘ starten“): once it has answered, his
// push or a line he wrote before is „Los“, and so is its own los or an
// answer it gave before. The card goes to its worker with the brief as it
// stands, and the talk says so in one line.

const (
	saysEsGehtLos    = "Gut, es geht los: die Werkstatt hat den Auftrag jetzt. Was sie tut, siehst du hier auf der Karte."
	saysErstFragen   = "Bevor es losgeht: dafür müsste die Werkstatt %s. Soll sie anfangen?\nwahl: [\"Ja, los\", \"Noch nicht\"]"
	saysWartetAufJa  = "Ich habe es aufgenommen. Die Werkstatt fängt erst an, wenn du ja sagst: dafür müsste sie %s.\nwahl: [\"Ja, los\", \"Noch nicht\"]"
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
	hat := func(w ...string) bool {
		return slices.ContainsFunc(w, func(x string) bool { return slices.Contains(letzte, x) })
	}
	if hat("warum", "wieso", "weshalb") && hat("nicht") && hat("arbeitest", "machst", "fängst", "baust", "legst", "startest") || hat("worauf") && hat("wartest") {
		return true // „Warum arbeitest du nicht …?“, „Worauf wartest du?“ (measured 2026-12-14: the model waited in 5 of 5)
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
		protokoll.Printf("homes: auftraege besprechung %s: the line it goes: %v", id, err)
	}
	if ok, err := a.brett.Stand(ctx, id, "ready"); !ok {
		protokoll.Printf("homes: auftraege besprechung %s: los: %v", id, err)
		if err := a.brett.Hausmodell(ctx, id, saysLosGehtNicht); err != nil {
			protokoll.Printf("homes: auftraege besprechung %s: the line it did not: %v", id, err)
		}
	}
}

// Kurz besprechen, dann los (laib#1567, the owner's choice of 2026-12-14):
// a card goes to work by itself once the household model judges it clear
// (klar), or on his push. Before what Laib treats as a decision — a change
// to the box, a person's data, money, deleting, the GPU held long — it asks
// him once, with „Ja, los“ and „Noch nicht“; the model says which (heikel),
// and heikelWort holds his words for it, so a push without the model asks too.
var heikelWort = map[string]string{"lösch*": "loeschen", "entferne*": "loeschen", "entfernt": "loeschen", "vernicht*": "loeschen",
	"kaufe": "geld", "kaufen": "geld", "kauft": "geld", "bestell*": "geld", "bezahl*": "geld", "überweis*": "geld", "abonnier*": "geld",
	"buche": "geld", "buchen": "geld", "installier*": "box", "deinstallier*": "box", "neustart*": "box", "update": "box", "updates": "box",
	"updaten": "box", "modelltest*": "grafikkarte", "trainier*": "grafikkarte", "benchmark*": "grafikkarte", "passwort": "daten", "passwörter": "daten"}

// heikelIn is the first kind of decision his lines name, or "".
func heikelIn(s brett.Show) string {
	seine, _ := zeilen(s)
	for _, w := range slices.Concat(woerter(s.Task.Title), slices.Concat(seine...)) {
		for k, art := range heikelWort {
			if p, stern := strings.CutSuffix(k, "*"); w == k || stern && strings.HasPrefix(w, p) {
				return art
			}
		}
	}
	return ""
}

// frageVorLos is how far back the household model's last question before
// the start is: 1 the last line, 0 none.
func frageVorLos(s brett.Show) int {
	for i, c := range slices.Backward(s.Comments) {
		if c.Author == brett.Hausmodell && strings.HasPrefix(c.Body, "Bevor es losgeht:") {
			return len(s.Comments) - i
		}
	}
	return 0
}

// zugestimmt: after the question before the start, he said yes („Ja, los“, „ja“, „mach“), not „noch nicht“.
func zugestimmt(s brett.Show) bool {
	i := frageVorLos(s)
	return slices.ContainsFunc(s.Comments[len(s.Comments)-i:], func(c brett.Comment) bool {
		w := woerter(c.Body)
		ja := slices.ContainsFunc(w, func(x string) bool {
			return x == "ja" || x == "ok" || x == "okay" || x == "gern" || x == "darf" || drangKern[x]
		})
		von, _ := brett.Wer(c.Author)
		return von == "du" && ja && !slices.Contains(w, "nicht") && !slices.Contains(w, "nein")
	})
}

// losOderFragen sends the card to work, unless it is heikel and he has not
// said yes: then it asks him once (never twice in a row; after „Noch nicht“
// the model's own line is the answer).
func (a *auftraege) losOderFragen(ctx context.Context, s brett.Show, b judge.Besprochen) {
	was, heikel := judge.Heikle[cmp.Or(b.Heikel, heikelIn(s))]
	switch {
	case !heikel || zugestimmt(s):
		a.losGehen(ctx, s, b)
	case frageVorLos(s) == 2 && wartet(s) && strings.TrimSpace(b.Antwort) != "": // the question, then his „noch nicht“
		a.schreibeBesprochen(ctx, s, b)
	case frageVorLos(s) == 2: // neither yes nor wait: never „ich übergebe“ on a card that stays (laib#1564, replay 2026-12-14)
		a.neuerBrief(ctx, s, b)
		if err := a.brett.Hausmodell(ctx, s.Task.ID, fmt.Sprintf(saysWartetAufJa, was)); err != nil {
			protokoll.Printf("homes: auftraege besprechung %s: the reminder: %v", protokoll.Wort(s.Task.ID), err)
		}
	default:
		a.neuerBrief(ctx, s, b)
		if err := a.brett.Hausmodell(ctx, s.Task.ID, fmt.Sprintf(saysErstFragen, was)); err != nil {
			protokoll.Printf("homes: auftraege besprechung %s: the question before it goes: %v", protokoll.Wort(s.Task.ID), err)
		}
	}
}

// klar: the model says so, or its answer asks nothing and the brief has
// its Was, so the card would wait for nothing (measured 2026-12-14: „Ich
// habe verstanden, ich leite es weiter“ with klar false) — unless his last
// line asks to wait.
func klar(s brett.Show, b judge.Besprochen) bool {
	if b.Klar {
		return true
	}
	return !wartet(s) && !strings.Contains(b.Antwort, "?") && len(b.Wahl) == 0 && strings.TrimSpace(b.Was) != ""
}

// wartet: his last line asks to wait.
func wartet(s brett.Show) bool {
	seine, _ := zeilen(s)
	letzte := " " + strings.Join(seine[len(seine)-1], " ") + " " // offen: his line is the last
	return slices.ContainsFunc([]string{" warte", " moment ", " stopp ", " halt ", " nein ", " noch nicht ", " nicht jetzt "}, func(w string) bool {
		return strings.Contains(letzte, w)
	})
}

// besprechungRunde is how often Homes looks for cards in Besprechung that
// wait for an answer though no app opened them: a wish filed on Signal
// starts by itself once it is clear (laib#1567).
var besprechungRunde = func() *atomic.Int64 { var d atomic.Int64; d.Store(int64(30 * time.Second)); return &d }()

func (a *auftraege) runden() {
	for {
		time.Sleep(time.Duration(besprechungRunde.Load()))
		ctx, cancel := context.WithTimeout(context.Background(), auftragWait)
		b, err := a.brett.Board(ctx)
		for _, c := range b.Columns {
			for _, t := range c.Tasks {
				if c.Name != "triage" {
					break
				}
				if s, err := a.brett.Task(ctx, t.ID); err == nil && offen(s) {
					a.besprechen(s)
				}
			}
		}
		cancel()
		if err != nil {
			protokoll.Printf("homes: auftraege runde: %v", err)
		}
	}
}
