// Package abs is what Homes asks of Audiobookshelf: the audiobooks, their
// files and covers, and how far a person is in them. One API key (a user
// Laib makes for Homes, laib#676), as a bearer; ABS's routes as its server
// code has them (ApiRouter.js).
package abs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Client is Audiobookshelf behind its API key.
type Client struct {
	URL   string // http://host.containers.internal:13378
	Token string
	HTTP  *http.Client
}

// FromEnv is ABS from HOMES_ABS_URL and HOMES_ABS_TOKEN, or nil without both.
func FromEnv() *Client {
	u, t := strings.TrimRight(strings.TrimSpace(os.Getenv("HOMES_ABS_URL")), "/"), strings.TrimSpace(os.Getenv("HOMES_ABS_TOKEN"))
	if u == "" || t == "" {
		return nil
	}
	return &Client{URL: u, Token: t}
}

// Error is ABS saying no.
type Error struct {
	Status int
	Detail string
}

func (e *Error) Error() string { return fmt.Sprintf("audiobookshelf %d: %s", e.Status, e.Detail) }

func (c *Client) do(ctx context.Context, method, p string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, c.URL+p, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	h := c.HTTP
	if h == nil {
		h = http.DefaultClient
	}
	res, err := h.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if res.StatusCode >= 300 {
		return &Error{res.StatusCode, strings.TrimSpace(string(raw[:min(len(raw), 200)]))}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}
