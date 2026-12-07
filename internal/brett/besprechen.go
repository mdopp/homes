package brett

import (
	"context"
	"errors"
	"net/http"
	"strconv"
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
		return "", errors.New("auftragsbrett: the card has no id")
	}
	return out.Task.ID, nil
}
