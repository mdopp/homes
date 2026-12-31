package ha

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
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

// Assistent is who answers in this house: the one its preferred voice
// assistant uses, chosen in Home Assistant.
type Assistent struct{ ID, Name, Sprache string }

// Assistent asks Home Assistant for it.
func (c *Client) Assistent(ctx context.Context) (Assistent, error) {
	var out struct {
		Pipelines []struct {
			ID       string
			Name     string
			Engine   string `json:"conversation_engine"`
			Language string `json:"conversation_language"`
		}
		Preferred string `json:"preferred_pipeline"`
	}
	if err := c.command(ctx, map[string]any{"type": "assist_pipeline/pipeline/list"}, &out); err != nil {
		return Assistent{}, err
	}
	for _, p := range out.Pipelines {
		if p.ID == out.Preferred {
			return Assistent{ID: p.Engine, Name: p.Name, Sprache: p.Language}, nil
		}
	}
	return Assistent{}, ErrKeinAssistent
}

// geduldig waits as long as a model at home may take.
var geduldig = &http.Client{Timeout: 3 * time.Minute}

// ErrKeinAssistent is a house without a voice assistant set up.
var ErrKeinAssistent = errors.New("ha: no preferred assistant")

// Fragen hands text to a and waits as long as a model at home takes. It may
// switch the house, so it needs the permission to act, as any change does.
// gespraech is what the last answer gave, "" for a new one.
func (c *Client) Fragen(ctx context.Context, a Assistent, text, gespraech string) (satz, weiter string, err error) {
	var out struct {
		Gespraech string `json:"conversation_id"`
		Response  struct {
			Speech struct{ Plain struct{ Speech string } }
		}
	}
	body := map[string]string{"text": text, "agent_id": a.ID}
	if a.Sprache != "" && a.Sprache != "*" {
		body["language"] = a.Sprache
	}
	if gespraech != "" {
		body["conversation_id"] = gespraech
	}
	if err = c.doMit(ctx, geduldig, http.MethodPost, "/api/conversation/process", nil, body, &out); err != nil {
		return "", "", err
	}
	return strings.TrimSpace(out.Response.Speech.Plain.Speech), out.Gespraech, nil
}
