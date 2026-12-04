package laib

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// maxReply is the most of one answer Homes reads: an attachment of 25 MB
// as base64 (laib_auftrag anhang, laib ADR 0038) and its envelope.
const maxReply = 40 << 20

// AuftragFehler is the board's refusal: its German sentence with the next
// step, as the door says it ({"fehler":…}).
type AuftragFehler struct{ Satz string }

func (e *AuftragFehler) Error() string { return e.Satz }

// Auftrag is one laib_auftrag call (laib ADR 0038 §4, the door for Homes):
// the verb (liste, zeige, anhang, neu, schreibe, antworte, haenge-an,
// arbeiter) and its fields as the door names them. Homes holds no state and
// no logic of a card: it answers the door's JSON as it is, a refusal as an
// *AuftragFehler, a Laib without the verb as ErrNoTool.
func (c *Client) Auftrag(ctx context.Context, verb string, felder map[string]any) (json.RawMessage, error) {
	args := map[string]any{"action": verb}
	for k, v := range felder {
		args[k] = v
	}
	text, err := c.CallTyped(ctx, "auftrag", args)
	if err != nil {
		if f := fehlerIn(err.Error()); f != nil && !errors.Is(err, ErrNoTool) {
			return nil, f
		}
		return nil, err
	}
	if f := fehlerIn(text); f != nil {
		return nil, f
	}
	i := strings.IndexAny(text, "{[")
	if i < 0 || !json.Valid([]byte(text[i:])) {
		return nil, fmt.Errorf("laib auftrag %s: no JSON in %.200q", verb, text)
	}
	return json.RawMessage(text[i:]), nil
}

// fehlerIn is the refusal in a door's answer, nil without one.
func fehlerIn(text string) *AuftragFehler {
	i := strings.Index(text, "{")
	if i < 0 {
		return nil
	}
	var out struct {
		Fehler string `json:"fehler"`
	}
	if json.Unmarshal([]byte(text[i:]), &out) != nil || strings.TrimSpace(out.Fehler) == "" {
		return nil
	}
	return &AuftragFehler{Satz: strings.TrimSpace(out.Fehler)}
}
