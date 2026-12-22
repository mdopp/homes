package haushalt

import (
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/stapel"
	"github.com/mdopp/homes/internal/stapel/stapelfake"
)

// The assistant puts the last scan right (2026-12: three plain requests on
// Signal, none of them could be done). What a model says it wants becomes
// Dokumente's wish; the answer is Dokumente's own sentence, a refusal an error.
func TestScanTools(t *testing.T) {
	f := stapelfake.New("geheim")
	defer f.Close()
	h := Handler(Config{Token: tok, Stapel: f.Client("geheim")})
	if got := strings.Join(toolNames(t, h), ","); got != "letzter_scan,scan_aendern" {
		t.Fatalf("tools: %s", got)
	}
	f.Text = "Ich fange an, fertig ist es noch nicht."
	for _, c := range []struct {
		tool string
		args map[string]any
		want stapel.Wunsch
	}{
		{"letzter_scan", map[string]any{"person": "anna"}, stapel.Wunsch{Person: "anna", Aktion: "letzter"}},
		{"scan_aendern", map[string]any{"person": "anna", "aktion": "ein_dokument", "titel": " Antrag Kfz Versicherung "}, stapel.Wunsch{Person: "anna", Aktion: "zusammen", Titel: "Antrag Kfz Versicherung"}},
		{"scan_aendern", map[string]any{"person": "anna", "aktion": "wieder_trennen", "zitat": "Jetzt ein Dokument"}, stapel.Wunsch{Person: "anna", Aktion: "trennen", Zitat: "Jetzt ein Dokument"}},
		{"scan_aendern", map[string]any{"person": "anna", "aktion": "umbenennen", "titel": "Neu", "nummer": "2"}, stapel.Wunsch{Person: "anna", Aktion: "titel", Titel: "Neu", Nummer: "2"}},
	} {
		if text, isErr := call(t, h, c.tool, c.args); isErr || text != f.Text {
			t.Errorf("%s %v: %q, error %v", c.tool, c.args, text, isErr)
		}
		all := f.Wuensche()
		if got := all[len(all)-1]; got != c.want {
			t.Errorf("%s %v: %+v", c.tool, c.args, got)
		}
	}
	n := len(f.Wuensche())
	if text, isErr := call(t, h, "scan_aendern", map[string]any{"person": "anna", "aktion": "loeschen"}); !isErr || !strings.Contains(text, "nichts geändert") || len(f.Wuensche()) != n {
		t.Errorf("an action there is not: %q", text)
	}
	f.Nein = "Paperless antwortet gerade nicht. Es ist nichts geändert."
	if text, isErr := call(t, h, "scan_aendern", map[string]any{"person": "anna", "aktion": "ein_dokument"}); !isErr || text != f.Nein {
		t.Errorf("a refusal: %q, error %v", text, isErr)
	}
}

// Who writes is the Bote's code's word: no schema offers a person, so a
// model is not asked for one, and the tools are one sentence each.
func TestScanToolsAskNoPerson(t *testing.T) {
	for _, tool := range scanTools(&stapel.Client{}) {
		props := tool.Schema["properties"].(map[string]any)
		if props["person"] != nil || props["zitat"] != nil {
			t.Errorf("%s offers the model whose scan it is: %v", tool.Name, props)
		}
	}
}
