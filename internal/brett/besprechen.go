package brett

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/protokoll"
)

// Besprechen is POST /tasks with Hermes' own idempotency_key inbox-<n>
// (laib#1429): the card that talks Laib's Inbox entry n through, ready for
// the box's lane at once. The same n gives the same card until it is
// archived — Hermes answers with that card and leaves its title and body as
// they are — so a second tap opens it instead of filing another.
func (c *Client) Besprechen(ctx context.Context, n int, titel, text string) (string, error) {
	if n <= 0 {
		return "", ErrID
	}
	var out struct {
		Task Task `json:"task"`
	}
	in := map[string]any{"title": titel, "body": text, "assignee": "qwen", "idempotency_key": "inbox-" + strconv.Itoa(n)}
	if err := c.call(ctx, http.MethodPost, "/tasks", in, &out); err != nil {
		return "", err
	}
	if out.Task.ID == "" {
		return "", protokoll.Errorf("auftragsbrett: the card has no id")
	}
	return out.Task.ID, nil
}

// Inbox is the Laib Inbox entry a card talks through (its key inbox-<n>), 0 for any other card.
func (t Task) Inbox() int {
	if t.IdempotencyKey == nil {
		return 0
	}
	rest, ok := strings.CutPrefix(*t.IdempotencyKey, "inbox-")
	if n, err := strconv.Atoi(rest); ok && err == nil && n > 0 {
		return n
	}
	return 0
}

// WissenKey is the key of the Werkstatt's standing card „Wissen“ (laib werkstatt/wissen.py KEY), always blocked to be talked to.
const WissenKey = "werkstatt-wissen"

// Wissen is the knowledge on that card, from its first heading on; "" on a board without the card.
func (c *Client) Wissen(ctx context.Context) (string, error) {
	b, err := c.Board(ctx)
	if err != nil {
		return "", err
	}
	for _, t := range b.tasks() {
		if wert(t.IdempotencyKey) == WissenKey {
			s, err := c.Task(ctx, t.ID)
			_, text, _ := strings.Cut(wert(s.Task.Body), "\n## ")
			if text != "" {
				text = "## " + text
			}
			return text, err
		}
	}
	return "", nil
}

// Steht says whether s is that card asking him nothing: the Werkstatt's newest line on it has no chips (laib#1558).
func (s Show) Steht() bool {
	steht := true                  // before its first question
	for _, c := range s.Comments { // oldest first, as Hermes lists them
		if c.Author == "werkstatt" {
			_, wahl := WahlAus(vorsatz.ReplaceAllString(c.Body, ""))
			steht = len(wahl) == 0
		}
	}
	return steht && wert(s.Task.IdempotencyKey) == WissenKey
}
