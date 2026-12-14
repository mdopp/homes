package napi

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/judge/proxyfake"
)

// Kurz besprechen, dann los (laib#1567, the owner's choice of 2026-12-14):
// a clear card goes to work by itself, an unclear one gets the model's one
// question, a heikel one asks him first — box, a person's data, money,
// deleting, the GPU held long.

// kurzeKarte files a card in Besprechung with text and waits for the household model's first line.
func kurzeKarte(t *testing.T, antwort, text string) (*brettfake.Brett, *proxyfake.Server, string, []string, func(string) []string) {
	t.Helper()
	px, mit := mitHausmodell(t, antwort)
	bf, _, h := brettHaus(t, mit)
	_, body := raw(t, h, "POST", "/napi/auftraege", "devM", `{"titel":"Wunsch","text":"`+text+`"}`)
	id, _ := reply(t, body)["id"].(string)
	weiter := func(zeile string) []string {
		n := len(kommentare(bf, id))
		raw(t, h, "POST", "/napi/auftraege/"+id+"/nachricht", "devM", `{"text":"`+zeile+`"}`)
		return bis(t, bf, id, n+2)
	}
	return bf, px, id, bis(t, bf, id, 2), weiter
}

const fragenZeile = "hausmodell: Bevor es losgeht: dafür müsste die Werkstatt %s. Soll sie anfangen?\nwahl: [\"Ja, los\", \"Noch nicht\"]"

func frageZeile(was string) string { return strings.Replace(fragenZeile, "%s", was, 1) }

// Clear: no „Los“, the brief written, one line that it goes, the card at
// work. Unclear: the model's question, the card stays in Besprechung.
func TestKurzKlarGehtVonSelbst(t *testing.T) {
	bf, _, id, k, _ := kurzeKarte(t, `{"antwort":"Alles klar.","was":"Eine Seite mit den Abfuhrterminen.","fertig_wenn":"sie lädt.","grenzen":"","klar":true,"heikel":""}`,
		"Eine Seite mit den Abfuhrterminen")
	if k[1] != "hausmodell: "+saysEsGehtLos || status(bf, id) != "ready" {
		t.Errorf("a clear card did not go: %v, %v", k, status(bf, id))
	}
	if b := bf.Show(id)["task"].(map[string]any)["body"]; b != "Was: Eine Seite mit den Abfuhrterminen.\nFertig, wenn: sie lädt." {
		t.Errorf("the brief it goes with: %q", b)
	}
	bf, px, id, k, _ := kurzeKarte(t, `{"antwort":"Für wen ist die Seite?","was":"Eine Seite.","fertig_wenn":"","grenzen":"","klar":false,"heikel":""}`, "Eine Seite")
	if k[1] != "hausmodell: Für wen ist die Seite?" || status(bf, id) != "triage" {
		t.Errorf("an unclear card: %v, %v", k, status(bf, id))
	}
	if system, _ := chatText(t, px, 0); !strings.Contains(system, "stell genau eine kurze Frage") || !strings.Contains(system, "ohne „Los“") {
		t.Errorf("the system line lacks the clarity rule")
	}
}

// Heikel, by the model's word or his own: the card asks first, with „Ja,
// los“ and „Noch nicht“, the brief already written. „Ja, los“ sends it;
// after „Noch nicht“ the model's line answers, never the same question
// twice in a row; a later „Ja“ sends it.
func TestKurzHeikelFragtErst(t *testing.T) {
	klarGeld := `{"antwort":"Gut.","was":"Den Drucker-Toner bestellen.","fertig_wenn":"bestellt.","grenzen":"","klar":true,"heikel":"geld"}`
	bf, _, id, k, weiter := kurzeKarte(t, klarGeld, "Neuen Toner für den Drucker")
	if k[1] != frageZeile("Geld ausgeben") || status(bf, id) != "triage" {
		t.Fatalf("heikel did not ask: %v, %v", k, status(bf, id))
	}
	if b := bf.Show(id)["task"].(map[string]any)["body"]; !strings.HasPrefix(b.(string), "Was: Den Drucker-Toner bestellen.") {
		t.Errorf("the brief before the question: %q", b)
	}
	if k = weiter("Ja, los"); k[3] != "hausmodell: "+saysEsGehtLos || status(bf, id) != "ready" {
		t.Errorf("„Ja, los“: %v, %v", k, status(bf, id))
	}

	bf, px, id, _, weiter := kurzeKarte(t, klarGeld, "Neuen Toner für den Drucker")
	px.Chats()
	px.Content = `{"antwort":"Gut, ich warte, bis du ja sagst.","was":"Den Drucker-Toner bestellen.","fertig_wenn":"bestellt.","grenzen":"","klar":true,"heikel":"geld"}`
	if k = weiter("Noch nicht"); k[3] != "hausmodell: Gut, ich warte, bis du ja sagst." || status(bf, id) != "triage" {
		t.Errorf("„Noch nicht“: %v, %v", k, status(bf, id))
	}
	if k = weiter("Ja"); k[5] != "hausmodell: "+saysEsGehtLos || status(bf, id) != "ready" {
		t.Errorf("„Ja“ after „Noch nicht“: %v, %v", k, status(bf, id))
	}

	// neither yes nor wait after the question (the replay of 2026-12-14: „Es geht hier explizit um die Werkstatt …“
	// got „Ich übergebe den Auftrag nun“ on a card that stayed): a reminder with the chips, the brief taken, the card stays
	bf, px, id, _, weiter = kurzeKarte(t, klarGeld, "Neuen Toner für den Drucker")
	px.Chats()
	px.Content = `{"antwort":"Alles klar, ich übergebe den Auftrag nun.","was":"Den schwarzen Toner bestellen.","fertig_wenn":"bestellt.","grenzen":"","klar":true,"heikel":"geld"}`
	if k = weiter("Es geht um den schwarzen"); k[3] != "hausmodell: "+fmt.Sprintf(saysWartetAufJa, "Geld ausgeben") || status(bf, id) != "triage" {
		t.Errorf("a line that is neither yes nor wait: %v, %v", k, status(bf, id))
	}
	if b := bf.Show(id)["task"].(map[string]any)["body"]; !strings.HasPrefix(b.(string), "Was: Den schwarzen Toner bestellen.") {
		t.Errorf("the brief of his line: %q", b)
	}
	if k = weiter("Ja, los"); k[5] != "hausmodell: "+saysEsGehtLos || status(bf, id) != "ready" {
		t.Errorf("„Ja, los“ after the reminder: %v, %v", k, status(bf, id))
	}

	// his own words make it heikel even when the model says it is not
	bf, _, id, k, _ = kurzeKarte(t, `{"antwort":"Gut.","was":"Alte Fotos löschen.","fertig_wenn":"","grenzen":"","klar":true,"heikel":""}`, "Lösch alle Fotos von 2019")
	if k[1] != frageZeile("etwas löschen") || status(bf, id) != "triage" {
		t.Errorf("his „Lösch“: %v, %v", k, status(bf, id))
	}
}

// The words that make a card heikel without the model, and the ones that only look like them.
func TestKurzHeikelWorte(t *testing.T) {
	for text, art := range map[string]string{
		"Lösche die alten Backups": "loeschen", "Entferne Jellyfin": "loeschen", "Kauf mir den Toner, also kaufe ihn": "geld",
		"Bestell neue Batterien": "geld", "Buche den Tisch": "geld", "Installiere Immich neu": "box", "Mach ein Update der Box": "box",
		"Starte einen Modelltest für Gemma": "grafikkarte", "Zeig mir Annas Passwort": "daten",
		"Wie groß ist die Entfernung zum Bahnhof": "", "Eine Buchempfehlung bitte": "", "Lohnt sich der Kauf?": "", "Die Einkaufsliste als Seite": "",
		"Eine Seite mit den Abfuhrterminen": "", "Claude läuft nicht": "",
	} {
		s := brett.Show{Comments: []brett.Comment{{Author: "du", Body: text}}}
		if got := heikelIn(s); got != art {
			t.Errorf("%q: %q, want %q", text, got, art)
		}
	}
}

// His push works without the model (none on the box, or the GPU held): a
// clean card goes, one his words make heikel asks first.
func TestKurzDraengenOhneModell(t *testing.T) {
	for _, c := range []struct {
		wunsch, zeile string
		los           bool
	}{{"", "Los", true}, {"Lösch alle Fotos von 2019", "Los", false}} {
		bf, _, h := brettHaus(t, nil)
		if c.wunsch != "" {
			bf.Schreibt(brettfake.Besprechung, "du", c.wunsch)
			bf.Schreibt(brettfake.Besprechung, "hausmodell", "Ich kann gerade nicht antworten.")
		}
		n := len(kommentare(bf, brettfake.Besprechung))
		raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"`+c.zeile+`"}`)
		k := bis(t, bf, brettfake.Besprechung, n+2)
		if got := k[len(k)-1] == "hausmodell: "+saysEsGehtLos && status(bf, brettfake.Besprechung) == "ready"; got != c.los {
			t.Errorf("%q then %q without a model: %v", c.wunsch, c.zeile, k)
		}
		if !c.los && k[len(k)-1] != frageZeile("etwas löschen") {
			t.Errorf("a heikel push without a model did not ask: %v", k)
		}
	}
	px, mit := mitHausmodell(t, `{}`)
	px.Lease = proxyfake.Lease{State: "ready", Model: "full", Alias: "qwen4-35b-a3b", Holder: "werkstatt"}
	bf, _, h := brettHaus(t, mit)
	raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"BAUE ES JETZT"}`)
	if k := bis(t, bf, brettfake.Besprechung, 4); k[3] != "hausmodell: "+saysEsGehtLos || status(bf, brettfake.Besprechung) != "ready" {
		t.Errorf("a push while the GPU is held: %v", k)
	}
}

// A wish filed on Signal (a card in Besprechung whose last line is his, no
// app open) is answered within a round, and starts by itself when clear.
func TestKurzSignalOhneApp(t *testing.T) {
	alt := besprechungRunde.Swap(int64(20 * time.Millisecond))
	defer besprechungRunde.Store(alt)
	_, mit := mitHausmodell(t, `{"antwort":"Gut.","was":"Ein Weltraumspiel mit blauen Sternen.","fertig_wenn":"es läuft.","grenzen":"","klar":true,"heikel":""}`)
	bf, _, _ := brettHaus(t, mit)
	bf.Schreibt(brettfake.Besprechung, "du", "Mit blauen Sternen, und dann bau es")
	if k := bis(t, bf, brettfake.Besprechung, 4); k[3] != "hausmodell: "+saysEsGehtLos || status(bf, brettfake.Besprechung) != "ready" {
		t.Errorf("a Signal card without the app: %v, %v", k, status(bf, brettfake.Besprechung))
	}
}

// An answer that asks nothing, with a brief, is clear even when the model
// says klar false (measured 2026-12-14: „Ich habe verstanden, ich leite es
// weiter“): the card would wait for nothing. Not when his line asks to
// wait, and not when the answer asks or offers chips.
func TestKurzKlarOhneFrage(t *testing.T) {
	for _, c := range []struct {
		antwort, text string
		geht          bool
	}{
		{`{"antwort":"Ich habe verstanden, ich gebe es weiter.","was":"Prüfen, warum Claude nicht startet.","fertig_wenn":"","grenzen":"","klar":false,"heikel":""}`, "Claude startet nicht", true},
		{`{"antwort":"Gut, ich warte.","was":"Eine Seite.","fertig_wenn":"","grenzen":"","klar":false,"heikel":""}`, "Eine Seite, aber warte, ich schreibe gleich mehr", false},
		{`{"antwort":"Gut, dann noch nicht.","was":"Eine Seite.","fertig_wenn":"","grenzen":"","klar":false,"heikel":""}`, "Eine Seite, noch nicht anfangen", false},
		{`{"antwort":"Für wen ist sie?","was":"Eine Seite.","fertig_wenn":"","grenzen":"","klar":false,"heikel":""}`, "Eine Seite", false},
		{`{"antwort":"Welches Licht.","was":"Eine Automation.","fertig_wenn":"","grenzen":"","klar":false,"heikel":"","wahl":["Flur","Bad"]}`, "Licht", false},
		{`{"antwort":"Ich gebe es weiter.","was":"","fertig_wenn":"","grenzen":"","klar":false,"heikel":""}`, "Hm", false},
	} {
		bf, _, id, k, _ := kurzeKarte(t, c.antwort, c.text)
		if got := k[1] == "hausmodell: "+saysEsGehtLos && status(bf, id) == "ready"; got != c.geht {
			t.Errorf("%q: goes %v, want %v: %v", c.text, got, c.geht, k)
		}
	}
}

// One question at a time (measured 2026-12-14: „Was genau soll ich mit dem
// Garten machen? Soll ich A, B oder C?“): an answer with several is cut
// after the first.
func TestKurzEineFrage(t *testing.T) {
	_, _, _, k, _ := kurzeKarte(t, `{"antwort":"Gern. Was genau soll ich mit dem Garten machen? Soll ich das Licht steuern oder die Rollos?","was":"Etwas mit dem Garten.","fertig_wenn":"","grenzen":"","klar":false,"heikel":""}`,
		"Mach was mit dem Garten")
	if k[1] != "hausmodell: Gern. Was genau soll ich mit dem Garten machen?" {
		t.Errorf("two questions: %q", k[1])
	}
}
