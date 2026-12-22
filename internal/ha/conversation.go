package ha

import (
	"context"
	"slices"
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

// keinSchalter are how HA's intents begin that touch no device: what it
// answers, and its lists („Setz Milch auf die Liste“ is one of them).
var keinSchalter = []string{"HassGet", "HassClimateGet", "HassTimerStatus", "HassNevermind", "HassListAdd", "HassListComplete", "HassShoppingList"}

// WillSchalten says whether HA's own conversation agent takes a sentence for
// one that acts on the house, and on which device (the first by its id, "" for
// none): its dry run, which recognises and runs nothing, not even a sentence
// that triggers an automation. An intent that only answers or writes on a
// list, a sentence it does not know, or any error is false.
func (c *Client) WillSchalten(ctx context.Context, text, language string) (geraet string, ja bool) {
	var out struct {
		Results []*struct {
			Source  string
			Match   bool
			Intent  struct{ Name string }
			Targets map[string]struct{ Matched bool }
		}
	}
	if err := c.command(ctx, map[string]any{"type": "conversation/agent/homeassistant/debug", "sentences": []string{text}, "language": language}, &out); err != nil ||
		len(out.Results) == 0 || out.Results[0] == nil {
		return "", false
	}
	r := out.Results[0]
	if r.Source == "trigger" {
		return "", true
	}
	if !r.Match || r.Intent.Name == "" || slices.ContainsFunc(keinSchalter, func(p string) bool { return strings.HasPrefix(r.Intent.Name, p) }) {
		return "", false
	}
	for id, t := range r.Targets {
		if t.Matched && (geraet == "" || id < geraet) {
			geraet = id
		}
	}
	return geraet, true
}
