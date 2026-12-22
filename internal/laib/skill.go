package laib

import (
	"context"
	"encoding/json"

	"github.com/mdopp/homes/internal/protokoll"
)

// Skill is one entry of `laib skill list` (laib ADR 0023, 0039 §6), as Laib
// says it: the fields of today (name, description, trigger, tools, prompt,
// status, granted) and the ones laib adds for Homes' Skills area (kind,
// hand, body, trigger_text, last_run, next_run; source laib|box instead of
// builtin|state). Every new field may be missing: the reader falls back.
type Skill struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Kind        string       `json:"kind"`   // pflicht | grundsatz | wissen; "" before laib says it
	Source      string       `json:"source"` // laib | box, or builtin | state before
	Hand        string       `json:"hand"`
	Trigger     SkillTrigger `json:"trigger"`
	TriggerText string       `json:"trigger_text"` // German, Laib's words for the trigger
	Tools       []string     `json:"tools"`
	Body        string       `json:"body"`   // Markdown
	Prompt      string       `json:"prompt"` // the body before laib says body
	Status      string       `json:"status"` // active | paused | refused
	LastRun     *SkillLauf   `json:"last_run"`
	NextRun     string       `json:"next_run"`
}

// SkillTrigger is when a Pflicht runs: the SKILL.md form (pflicht: cron,
// "takt", "ereignis: rot") or a skill.yml's (every, daily, weekly, event).
type SkillTrigger struct {
	Pflicht string `json:"pflicht"`
	Every   string `json:"every"`
	Daily   string `json:"daily"`
	Weekly  string `json:"weekly"`
	Event   string `json:"event"`
}

// SkillLauf is a Pflicht's last run.
type SkillLauf struct {
	At     string `json:"at"`
	Result string `json:"result"`
}

// Skills is every skill Laib lists for the homes hand (one MCP call).
// ErrNoTool: a Laib that does not give Homes the verb yet.
func (c *Client) Skills(ctx context.Context) ([]Skill, error) {
	text, err := c.CallTyped(ctx, "skill", map[string]any{"action": "list"})
	if err != nil {
		return nil, err
	}
	var out []Skill
	if err := decodeJSON("skill", text, &out); err != nil {
		return nil, protokoll.Errorf("laib skill: %w", err)
	}
	return out, nil
}

// UnmarshalJSON takes a trigger Laib may also send as one string (a cron
// line, "takt", "ereignis: rot").
func (t *SkillTrigger) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*t = SkillTrigger{Pflicht: s}
		return nil
	}
	type plain SkillTrigger
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*t = SkillTrigger(p)
	return nil
}
