package napi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/protokoll"
)

// inboxGespraech is „Mit der Box besprechen“ (laib#1429, Ablauf L-110): an
// entry of Laib's Inbox talked through on a card of the Auftragsbrett. Laib's
// Inbox card links to <homes>/auftraege/besprechen/<n>, which the app opens
// and sends here. Homes reads the entry with its homes hand (`inbox <n>`),
// files one card through the door with Hermes' idempotency key inbox-<n> —
// the same entry opens the same card — and answers its id. The card's brief
// asks its worker to explain, never to decide: the decision stays in Laib's
// Inbox (haus#1), and the worker's hand cannot approve (laib#1402).
type inboxGespraech struct {
	a       *auftraege
	laib    *laib.Client
	laibURL string // Laib's page, for „Zur Entscheidung“
}

const (
	saysEintragFalsch   = "Welche Entscheidung? Öffne „Mit der Box besprechen“ noch einmal auf ihrer Karte in der Inbox."
	saysEintragWeg      = "Diese Entscheidung gibt es in Laibs Inbox nicht (mehr). Sieh in der Inbox nach."
	saysInboxStumm      = "Laib antwortet gerade nicht, darum kann Homes die Entscheidung nicht lesen. Versuch es gleich noch einmal."
	saysInboxVerboten   = "Homes darf Laibs Inbox nicht lesen: Homes' Zugang zu Laib fehlt das Lesen der Inbox. Sieh auf Laibs Seite nach."
	maxKontextZeichen   = 12000 // the entry's part of the brief; the door takes 20,000 in all
	inboxPersonHinweis  = "Die Werte betreffen eine Person oder die Adresse des Haushalts; sie stehen nur in der Inbox, nicht hier."
	inboxNichtsGeheimes = "steht nur in der Inbox"
)

func (g *inboxGespraech) routes(gs gruppen) {
	gs.add("auftraege", "POST /napi/auftraege/besprechen", g.a.nur(brettZeit(g.besprechen)))
}

// POST /napi/auftraege/besprechen {"inbox": n}: the card that talks entry n
// through, filed now or the one filed before; {"id"}.
func (g *inboxGespraech) besprechen(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Inbox int `json:"inbox"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, auftragFeldGrenze)).Decode(&body); err != nil || body.Inbox <= 0 || body.Inbox > 999999999 {
		sagFehler(w, http.StatusBadRequest, saysEintragFalsch)
		return
	}
	e, err := g.laib.InboxEintrag(r.Context(), body.Inbox)
	switch {
	case errors.Is(err, laib.ErrKeinEintrag):
		sagFehler(w, http.StatusNotFound, saysEintragWeg)
		return
	case errors.Is(err, laib.ErrNoTool):
		sagFehler(w, http.StatusServiceUnavailable, saysInboxVerboten)
		return
	case errors.Is(err, context.DeadlineExceeded):
		sagFehler(w, http.StatusGatewayTimeout, saysInboxStumm)
		return
	case err != nil:
		protokoll.Printf("homes: auftraege besprechen #%d: laib: %v", body.Inbox, err)
		sagFehler(w, http.StatusBadGateway, saysInboxStumm)
		return
	}
	id, err := g.a.brett.Besprechen(r.Context(), body.Inbox, gespraechTitel(e), g.brief(e))
	if err != nil {
		gescheitert(w, "besprechen", err)
		return
	}
	sag(w, map[string]string{"id": id})
}

// gespraechTitel is the card's title: the entry's number and headline.
func gespraechTitel(e laib.Eintrag) string {
	t := fmt.Sprintf("Besprechen: #%d · %s", e.ID, strings.Join(strings.Fields(cmp.Or(e.Card.Summary, e.Reason, "Vorschlag")), " "))
	if r := []rune(geheim(t)); len(r) > maxTitel {
		return string(r[:maxTitel-1]) + "…"
	}
	return geheim(t)
}

// entscheidung is the entry's place in Laib's Inbox.
func (g *inboxGespraech) entscheidung(n int) string {
	return fmt.Sprintf("%s/inbox#%d", strings.TrimRight(g.laibURL, "/"), n)
}

// brief is the card's body (its brief: Was, Fertig wenn, Grenzen): the ask
// to explain for someone who sees it the first time, then the entry as Laib's
// card says it, then the bounds — explain, never decide.
func (g *inboxGespraech) brief(e laib.Eintrag) string {
	wege := "Freigeben oder Ablehnen"
	if len(e.Wahl) > 0 {
		wege = "jeden der Wege, die die Karte anbietet, oder Ablehnen"
	}
	link := g.entscheidung(e.ID)
	var b strings.Builder
	fmt.Fprintf(&b, "Was: Erkläre mir den Vorschlag #%d aus Laibs Inbox so, dass ihn jemand versteht, der zum ersten Mal davon hört – "+
		"etwa eine Chefin oder ein Technikchef, die kurz vorbeischauen: zuerst in zwei, drei Sätzen, was hier entschieden wird; dann warum es ansteht; "+
		"dann für %s, was danach im Haus anders ist, was es kostet oder riskiert, und ob es sich zurücknehmen lässt. "+
		"Danach beantworte meine Fragen dazu.\n", e.ID, wege)
	b.WriteString(kontext(e))
	fmt.Fprintf(&b, "Fertig, wenn: Die Erklärung steht auf dieser Karte, in einfachen Worten, ohne Fachbegriffe, die Antwort zuerst; jede meiner Fragen ist beantwortet. "+
		"Jede Antwort endet mit dem Link [Zur Entscheidung](%s) und einer Frage an mich (Rückfrage), nie mit „fertig“, solange ich frage.\n", link)
	fmt.Fprintf(&b, "Grenzen: Du entscheidest nichts: nicht freigeben, nicht ablehnen, nichts vorschlagen, nichts an der Box ändern – entschieden wird nur in der Inbox (%s). "+
		"Sag deine Empfehlung, wenn ich sie will, und woraus du sie ableitest. "+
		"Folge dem Skill fuehre-mich, wenn die Werkstatt ihn hat; sonst diesem Brief. "+
		"Den ganzen Eintrag zeigt `laib inbox %d`. Keine Daten der Familie (ADR 0032).", link, e.ID)
	return b.String()
}

// kontext is what Laib's card says of the entry, as lines under „Was“, a
// person's values left out (they stay in the Inbox), capped.
func kontext(e laib.Eintrag) string {
	var b strings.Builder
	zeile := func(was string, v ...string) {
		var teile []string
		for _, s := range v {
			if s = strings.Join(strings.Fields(s), " "); s != "" {
				teile = append(teile, s)
			}
		}
		if len(teile) > 0 {
			b.WriteString("- " + was + ": " + strings.Join(teile, " · ") + "\n")
		}
	}
	b.WriteString("Die Karte in der Inbox sagt:\n")
	zeile("Worum es geht", e.Card.Summary)
	zeile("Stand", map[string]string{"open": "offen, wartet auf die Entscheidung", "approved": "schon freigegeben", "rejected": "schon abgelehnt", "stale": "veraltet"}[e.Status])
	zeile("Wer will das und warum", cmp.Or(e.Card.Why, e.Reason))
	if person(e) {
		zeile("Was sich ändert", inboxPersonHinweis)
	} else {
		var ch []string
		for _, c := range e.Card.Changes {
			op := strings.TrimPrefix(c.Op, "=")
			ch = append(ch, strings.TrimSpace(op+" "+c.Text))
		}
		zeile("Was sich ändert", ch...)
		zeile("Was das für euch bedeutet", e.Card.Impact...)
	}
	zeile("Gewicht", e.Card.Risk, e.Card.RiskWhy)
	zeile("Rückgängig", e.Card.Reversible)
	for _, w := range e.Wahl {
		empf := ""
		if w.Label == e.Empfehlung && e.Empfehlung != "" {
			empf = "(Laib empfiehlt diesen Weg)"
		}
		zeile("Weg „"+w.Label+"“", w.Folge, empf)
	}
	for _, w := range e.Wartet {
		zeile("Wartet auf", w.Text)
	}
	zeile("Hinweise", e.Card.Warnings...)
	zeile("Was es neu bringt", e.News...)
	var quellen []string
	if len(e.Files) > 0 {
		quellen = append(quellen, "Dateien: "+strings.Join(e.Files, ", "))
	}
	if e.PR != "" {
		quellen = append(quellen, "Pull Request "+e.PR)
	}
	if e.Actor != "" {
		quellen = append(quellen, "vorgeschlagen von "+e.Actor)
	}
	zeile("Quellen", quellen...)
	out := geheim(strings.ReplaceAll(b.String(), "\r", ""))
	if r := []rune(out); len(r) > maxKontextZeichen {
		out = string(r[:maxKontextZeichen]) + "…\n- Gekürzt: den Rest zeigt `laib inbox " + fmt.Sprint(e.ID) + "`.\n"
	}
	return out
}

// person says the entry changes a person's values or the household's
// address (box.yml people.*, zuhause): those never go on a card (ADR 0032;
// laib DATA.md row 37).
func person(e laib.Eintrag) bool {
	for _, c := range e.Changes {
		for _, k := range []string{c.Key, c.Path} {
			if strings.HasPrefix(k, "people") || strings.HasPrefix(k, "zuhause") {
				return true
			}
		}
	}
	for _, f := range e.Files {
		if strings.Contains(f, "zuhause") {
			return true
		}
	}
	return strings.Contains(e.Reason, "zuhause") || strings.Contains(e.Reason, "Signal-Nummer")
}

// geheimMuster are a phone number in international form and a mail address:
// a person's, which the card does not carry wherever they appear.
var geheimMuster = regexp.MustCompile(`\+[0-9][0-9 ]{6,}[0-9]|[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)

func geheim(s string) string { return geheimMuster.ReplaceAllString(s, "["+inboxNichtsGeheimes+"]") }
