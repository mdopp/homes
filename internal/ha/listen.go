package ha

import (
	"context"
	"slices"
	"strings"
	"time"
)

// Home Assistant's own lists (todo) and calendars, for a house whose
// shopping and dates live there (Homes as its app). Asking for
// them is a service call too, so it needs the leave every call needs.

// Posten is one line of a list.
type Posten struct {
	UID    string `json:"uid"`
	Text   string `json:"summary"`
	Status string `json:"status"` // needs_action | completed
}

// Listen are the lists there are, by entity id.
func (c *Client) Listen(ctx context.Context) ([]string, error) {
	states, err := c.States(ctx)
	var out []string
	for _, s := range states {
		if strings.HasPrefix(s.EntityID, "todo.") && s.State != "unavailable" {
			out = append(out, s.EntityID)
		}
	}
	slices.Sort(out)
	return out, err
}

// Liste is what stands on a list, done or not.
func (c *Client) Liste(ctx context.Context, entity string) ([]Posten, error) {
	var out map[string]struct {
		Items []Posten `json:"items"`
	}
	err := c.Frage(ctx, "todo", "get_items", map[string]any{"entity_id": entity, "status": []string{"needs_action", "completed"}}, &out)
	return out[entity].Items, err
}

// Termin is one event of a calendar; a whole day's has dates for times.
type Termin struct {
	Was       string
	Von, Bis  time.Time
	GanzerTag bool
}

// Termine are the events of the calendars between von and bis, in loc.
func (c *Client) Termine(ctx context.Context, kalender []string, von, bis time.Time, loc *time.Location) ([]Termin, error) {
	if len(kalender) == 0 {
		return nil, nil
	}
	var raw map[string]struct {
		Events []struct {
			Start, End, Summary string
		} `json:"events"`
	}
	if err := c.Frage(ctx, "calendar", "get_events", map[string]any{"entity_id": kalender,
		"start_date_time": von.Format(time.RFC3339), "end_date_time": bis.Format(time.RFC3339)}, &raw); err != nil {
		return nil, err
	}
	var out []Termin
	for _, k := range raw {
		for _, e := range k.Events {
			t := Termin{Was: e.Summary, GanzerTag: len(e.Start) == len(time.DateOnly)}
			art := time.RFC3339
			if t.GanzerTag {
				art = time.DateOnly
			}
			var err1, err2 error
			t.Von, err1 = time.ParseInLocation(art, e.Start, loc)
			t.Bis, err2 = time.ParseInLocation(art, e.End, loc)
			if err1 == nil && err2 == nil {
				out = append(out, t)
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Termin) int { return a.Von.Compare(b.Von) })
	return out, nil
}
