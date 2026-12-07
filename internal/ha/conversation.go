package ha

import (
	"context"
	"strings"
)

// Erledigt is what Home Assistant's own intents made of a sentence: its
// answer („Licht ausgeschaltet“), and whether it switched something
// (action_done) rather than answered a question (query_answer).
type Erledigt struct {
	Satz     string
	Geschalt bool
}

// Verstehen hands a sentence to Home Assistant's own conversation agent
// (conversation.home_assistant, POST /api/conversation/process): HA's
// local intents, no model, well under a second — the Bote's directory
// asks it first the same way (laib#520, ADR 0015). ok only when HA did
// it or answered it; not understood (no_intent_match, no_valid_targets
// …) or any error is not ok, and the sentence is somebody else's.
func (c *Client) Verstehen(ctx context.Context, text, language string) (Erledigt, bool) {
	var out struct {
		Response struct {
			Type   string `json:"response_type"`
			Speech struct {
				Plain struct {
					Speech string `json:"speech"`
				} `json:"plain"`
			} `json:"speech"`
		} `json:"response"`
	}
	body := map[string]string{"text": text, "language": language, "agent_id": "conversation.home_assistant"}
	if err := c.do(ctx, "POST", "/api/conversation/process", nil, body, &out); err != nil {
		return Erledigt{}, false
	}
	kind := out.Response.Type
	if kind != "action_done" && kind != "query_answer" {
		return Erledigt{}, false
	}
	satz := strings.TrimSpace(out.Response.Speech.Plain.Speech)
	if satz == "" {
		satz = "Erledigt."
	}
	return Erledigt{Satz: satz, Geschalt: kind == "action_done"}, true
}
