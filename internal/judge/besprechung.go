package judge

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/protokoll"
)

// Besprechung (laib ADR 0038, amendment „Besprechung als Normalfall“, owner
// 2026-12-05): before a card goes to its worker, the household model talks
// it through with the admin — it asks back, proposes, sees the pictures —
// and keeps the card's brief current. One chat completion per answer,
// held to a schema; no tools, no memory, no lease: the household model
// shares the GPU, so it answers now or says why it cannot.

// Zeile is one line of the talk, oldest first.
type Zeile struct {
	Wer, Text string // Wer: "du" (the admin) or the assistant's name
}

// Anblick is a picture on the card, by its name.
type Anblick struct {
	Name string
	Bild
}

// Gespraech is a card in Besprechung as the household model reads it.
type Gespraech struct {
	Assistent string    // the box's assistant's name: the model speaks as it
	Titel     string    // the card's title
	Brief     string    // the brief now (Was / Fertig, wenn / Grenzen)
	Zeilen    []Zeile   // the talk so far; the last is the admin's
	Bilder    []Anblick // the card's pictures, the newest few
	Dateien   []string  // the other files: a name, or a small text file's name and words
	Geraete   []string  // the house's devices the talk's words name, as Homes found them in HA: „Name“ (id), room
	Box       bool      // the talk is about the box or the Werkstatt (Claude, Laib, a service), no device of the house (laib#1564)
	Gefragt   bool      // it asked once and he answered: no second round of questions (laib#1564)
	Gedraengt bool      // his last line pushes: the card goes now, or asks once if it is heikel (laib#1567)
}

// Besprochen is the household model's answer: its line and the brief.
type Besprochen struct {
	Antwort    string   `json:"antwort"`
	Was        string   `json:"was"`
	FertigWenn string   `json:"fertig_wenn"`
	Grenzen    string   `json:"grenzen"`
	Wahl       []string `json:"wahl"` // on a real choice, two to five short answers for the app's chips
	Los        bool     `json:"los"`  // he pushes or repeats himself: the card goes to work now (laib#1564)
	Klar       bool     `json:"klar"` // what he wants is clear: the card goes to work by itself (laib#1567)
	// Heikel: what the card itself would do that he must say yes to first:
	// box, daten, geld, loeschen, grafikkarte, or "" (laib#1567).
	Heikel string `json:"heikel"`
}

// Heikle are the kinds of work that wait for his yes, in the words of the question.
var Heikle = map[string]string{"box": "an der Box etwas ändern", "daten": "die Daten einer Person anfassen", "geld": "Geld ausgeben",
	"loeschen": "etwas löschen", "grafikkarte": "die Grafikkarte lange belegen"}

const besprechungSystem = "Du bist %s, das Sprachmodell dieses Haushalts. Du besprichst mit dem Admin der Box einen Auftrag für die Werkstatt, " +
	"bevor er losgeht. Die Werkstatt (ein anderes Modell oder Claude) bekommt danach nur den Brief und die Anhänge, nicht dieses Gespräch. " +
	"Du kennst drei Bereiche: das Haus (seine Geräte in Home Assistant: Licht, Rollos, Heizung, Automationen), die Box (der Rechner des Haushalts; " +
	"Laib richtet ihn ein und ändert ihn, auf ihm laufen Dienste wie Homes, der Bote, Paperless, Immich, Jellyfin und das Sprachmodell) " +
	"und die Werkstatt (dort arbeiten Arbeiter – ein Modell der Box oder Claude in seinen Sitzungen – an Aufträgen: Seiten und kleine Programme bauen, " +
	"Fehler suchen, recherchieren, Dienste prüfen). Geht es um Claude, eine Sitzung, Laib, einen Dienst, ein Modell, eine Seite oder die Werkstatt, " +
	"ist das ein Auftrag für die Werkstatt: frag dann nicht nach Geräten im Haus, nenn keins und sag nie, das sei keine Aufgabe für dich; " +
	"die Werkstatt findet den Grund selbst. " +
	"Antworte kurz, auf Deutsch, in ganzen Sätzen, mit du und in Alltagsworten: sag Gerät, nicht Entität, und Auftrag, nicht Brief. " +
	"Frag nur, wenn seine Antwort die Arbeit ändert, und höchstens eine Runde; was die Werkstatt selbst herausfinden kann, fragst du nicht, " +
	"sondern schreibst es als ihre Aufgabe in den Brief. " +
	"Geht es um Geräte im Haus, frag ihn nie nach ihren Namen: nimm die passenden aus „Geräte im Haus“ und nenn sie mit Namen und Kennung, " +
	"z. B. „Ich nehme ‚Licht Flur‘ (light.flur) – richtig?“. Passen mehrere gleich gut, frag nur das und gib die Möglichkeiten in wahl " +
	"(zwei bis fünf kurze Antworten, die wahrscheinlichste zuerst); sonst bleibt wahl leer. Passt keines, sag das und frag nach dem Raum. " +
	"„Danach wie vorher“ oder „der vorherige Zustand“ ist in Home Assistant ein bekanntes Muster: vorher den Zustand mit scene.create " +
	"(snapshot_entities) merken, danach mit scene.turn_on wiederherstellen; frag ihn nicht, wie er das meint, sondern schreib es so in den Brief. " +
	"Halte den Brief aktuell: was (der Auftrag in ein bis drei Sätzen, mit den Kennungen der Geräte, die er bestätigt hat), fertig_wenn (woran man prüfbar sieht, " +
	"dass er fertig ist), grenzen (was nicht passieren oder nicht dazugehören darf; leer, wenn nichts gesagt ist). " +
	"Schreib in den Brief nur, was der Admin gesagt, gezeigt oder dir bestätigt hat, und bekannte Muster wie das obige. " +
	"Wiederhol dich nie: sag nichts, was du in diesem Gespräch schon gesagt hast. Drängt er, wiederholt er sich, sagt er „los“, „jetzt“ oder „bau es“ " +
	"oder fragt er, warum du nicht arbeitest oder worauf du wartest, dann setz los auf true; sonst bleibt los false. " +
	"Setz klar auf true, sobald klar ist, was er will: was die Werkstatt tun soll und woran man sieht, dass es fertig ist; Kleinigkeiten entscheidet die Werkstatt selbst. " +
	"Der Auftrag geht dann von selbst an die Werkstatt, ohne „Los“. Ist es nicht klar, stell genau eine kurze Frage, ein einziger Satz mit Fragezeichen; Möglichkeiten gehören in wahl, nicht in einen zweiten Satz; klar bleibt false. " +
	"Hast du schon gefragt und er hat geantwortet, ist es klar, außer er sagt, dass er noch warten will. " +
	"Setz heikel, wenn der Auftrag selbst an der Box etwas ändert (installieren, neu starten, ein Update, eine Einstellung der Box): box; " +
	"die Daten einer Person anfasst (ihre Kontakte, Fotos, Nachrichten, Termine oder Dokumente ändern oder weitergeben): daten; Geld ausgibt: geld; " +
	"etwas löscht: loeschen; oder die Grafikkarte lange belegt (ein Modelltest, ein Training, eine Rechnung über Stunden): grafikkarte. " +
	"Bauen, prüfen, suchen, lesen, vergleichen, einen Fehler suchen oder einen Entwurf machen ist nicht heikel, auch nicht an der Box; heikel bleibt dann leer; " +
	"was die Werkstatt danach an der Box ändern will, legt sie ihm ohnehin zur Freigabe vor. " +
	"Du änderst nichts selbst und versprichst nichts, was die Werkstatt tun wird. Antworte nur mit JSON."

func besprechungText(g Gespraech) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Auftrag: %s\n\nBrief bisher:\n%s\n", g.Titel, cmpOr(g.Brief, "(noch leer)"))
	if len(g.Dateien) > 0 {
		b.WriteString("\nAnhänge außer Bildern:\n" + strings.Join(g.Dateien, "\n") + "\n")
	}
	if len(g.Geraete) > 0 {
		b.WriteString("\nGeräte im Haus, deren Name oder Raum zu den Worten passt („Name“ (Kennung), Raum):\n" + strings.Join(g.Geraete, "\n") + "\n")
	}
	if g.Box {
		b.WriteString("\nDas Gespräch handelt von der Box oder der Werkstatt, nicht von Geräten im Haus.\n")
	}
	if g.Gedraengt {
		b.WriteString("\nSeine letzte Zeile drängt: setz los auf true.\n")
	}
	if g.Gefragt {
		b.WriteString("\nDu hast schon einmal nachgefragt, und er hat geantwortet: frag nicht noch einmal, schreib den Brief mit dem, was du weißt.\n")
	}
	b.WriteString("\nGespräch:\n")
	for _, z := range g.Zeilen {
		fmt.Fprintf(&b, "%s: %s\n", z.Wer, z.Text)
	}
	fmt.Fprintf(&b, "\nAntworte dem Admin als %s und gib den Brief zurück, als JSON: {\"antwort\", \"was\", \"fertig_wenn\", \"grenzen\", \"wahl\", \"los\", \"klar\", \"heikel\"}", g.Assistent)
	return b.String()
}

func cmpOr(s, alt string) string {
	if strings.TrimSpace(s) == "" {
		return alt
	}
	return s
}

// imHaus says whether the household model may answer now without taking
// anything: no window held, or the household model is the one loaded or one
// the window allows. Else who holds the GPU (NotLoaded).
func (c *Client) imHaus(ctx context.Context) error {
	raw, err := c.do(ctx, http.MethodGet, strings.TrimSuffix(c.URL, "/v1")+"/api/model-lease", "", nil)
	if err != nil {
		return err
	}
	var l struct {
		State   string   `json:"state"`
		Alias   string   `json:"alias"`
		Holder  string   `json:"holder"`
		Until   string   `json:"until"`
		Allowed []string `json:"allowed"`
	}
	if err := json.Unmarshal(raw, &l); err != nil {
		return protokoll.Errorf("judge: the lease: %w", err)
	}
	if l.State == "none" || l.Alias == c.Model || slices.Contains(l.Allowed, c.Model) {
		return nil
	}
	return &NotLoaded{State: l.State, Alias: l.Alias, Holder: l.Holder, Until: l.Until}
}

// Besprich asks the household model for its answer to the talk and the
// brief now. With pictures first; a model that refuses them (400: no vision
// part) is asked again with their names only. An answer that is not the
// schema's, or an empty line, is an error.
func (c *Client) Besprich(ctx context.Context, g Gespraech) (Besprochen, error) {
	if err := c.imHaus(ctx); err != nil {
		return Besprochen{}, err
	}
	out, err := c.besprich(ctx, g, true)
	if err != nil && len(g.Bilder) > 0 && strings.Contains(err.Error(), "HTTP 400") {
		for _, b := range g.Bilder {
			g.Dateien = append(g.Dateien, b.Name+" (ein Bild, das du nicht sehen kannst)")
		}
		out, err = c.besprich(ctx, g, false)
	}
	return out, err
}

func (c *Client) besprich(ctx context.Context, g Gespraech, bilder bool) (Besprochen, error) {
	text := map[string]any{"type": "text", "text": besprechungText(g)}
	inhalt := []map[string]any{text}
	if bilder {
		for _, b := range g.Bilder {
			inhalt = append(inhalt, map[string]any{"type": "image_url", "image_url": map[string]any{
				"url": "data:" + b.Type + ";base64," + base64.StdEncoding.EncodeToString(b.Data)}})
		}
	}
	feld := func(n int) map[string]any { return map[string]any{"type": "string", "maxLength": n} }
	schema := map[string]any{"type": "object", "additionalProperties": false, "required": []string{"antwort", "was", "fertig_wenn", "grenzen", "los", "klar", "heikel"},
		"properties": map[string]any{"antwort": feld(1500), "was": feld(1500), "fertig_wenn": feld(800), "grenzen": feld(800),
			"wahl": map[string]any{"type": "array", "items": feld(80), "maxItems": 5}, "los": map[string]any{"type": "boolean"},
			"klar": map[string]any{"type": "boolean"}, "heikel": map[string]any{"type": "string", "enum": []string{"", "box", "daten", "geld", "loeschen", "grafikkarte"}}}}
	body, err := json.Marshal(map[string]any{
		"model": c.Model, "temperature": 0.3, "max_tokens": 1500,
		"messages": []map[string]any{{"role": "system", "content": fmt.Sprintf(besprechungSystem, g.Assistent)},
			{"role": "user", "content": inhalt}},
		"response_format":      map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "besprechung", "schema": schema}},
		"chat_template_kwargs": map[string]any{"enable_thinking": false},
	})
	if err != nil {
		return Besprochen{}, err
	}
	raw, err := c.do(ctx, http.MethodPost, c.URL+"/chat/completions", c.Key, body)
	if err != nil {
		return Besprochen{}, err
	}
	var ans struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &ans); err != nil || len(ans.Choices) == 0 {
		return Besprochen{}, protokoll.Errorf("judge: not a chat completion: %v", err)
	}
	var b Besprochen
	if err := json.Unmarshal([]byte(ans.Choices[0].Message.Content), &b); err != nil || strings.TrimSpace(b.Antwort) == "" {
		return Besprochen{}, protokoll.Errorf("judge: the answer is no Besprechung: %q", cut(ans.Choices[0].Message.Content))
	}
	return b, nil
}
