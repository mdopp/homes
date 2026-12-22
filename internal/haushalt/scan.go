package haushalt

import (
	"context"
	"errors"

	"github.com/mdopp/homes/internal/mcpserver"
	"github.com/mdopp/homes/internal/stapel"
)

// scanTools are what the assistant does with the last scan of the person who
// writes: say what became of it, and put it right (the owner's „alles gehört
// zu EINEM Antrag“, 2026-12). Who writes comes from the Bote's own code
// (laib's plugin laib-scan sets person and zitat over whatever the model
// said), so neither is in a schema: a model that names a person is not heard.
func scanTools(d *stapel.Client) []mcpserver.Tool {
	if d == nil {
		return nil
	}
	ruf := func(aktion func(map[string]any) string) func(context.Context, map[string]any) (string, error) {
		return func(ctx context.Context, a map[string]any) (string, error) {
			w := stapel.Wunsch{Person: mcpserver.Str(a, "person"), Zitat: mcpserver.Str(a, "zitat"), Aktion: aktion(a),
				Titel: mcpserver.Str(a, "titel"), Nummer: mcpserver.Str(a, "nummer")}
			if w.Aktion == "" {
				return "", errors.New("aktion: ein_dokument, wieder_trennen oder umbenennen; es ist nichts geändert")
			}
			return d.Frage(ctx, w)
		}
	}
	return []mcpserver.Tool{{
		Name:        "letzter_scan",
		Description: "Der letzte Scan der Person: wann, wie viele Seiten, welche Dokumente daraus wurden. Ändert nichts.",
		Schema:      obj(map[string]any{}),
		Call:        ruf(func(map[string]any) string { return stapel.Letzter }),
	}, {
		Name: "scan_aendern",
		Description: "Ändert den letzten Scan der Person: alles zu einem Dokument („gehört zusammen“, „eine Datei“), wieder trennen oder umbenennen. " +
			"Sofort aufrufen, ohne Rückfrage; sag danach nur, was die Antwort sagt.",
		Schema: obj(map[string]any{
			"aktion": map[string]any{"type": "string", "enum": []string{"ein_dokument", "wieder_trennen", "umbenennen"}},
			"titel":  str("Der gewünschte Titel in den Worten der Person; leer, wenn keiner genannt ist"),
			"nummer": str("nur bei umbenennen und mehreren Dokumenten: welches, wie letzter_scan sie zählt")}, "aktion"),
		Call: ruf(func(a map[string]any) string {
			return map[string]string{"ein_dokument": stapel.Zusammen, "wieder_trennen": stapel.Trennen, "umbenennen": stapel.Titel}[mcpserver.Str(a, "aktion")]
		}),
	}}
}
