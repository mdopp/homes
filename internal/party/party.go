// Package party is Homes' client of the party's door beside Music Assistant
// (laib templates/music-assistant, music-assistant-party.py): it opens the
// party for guests, closes it and reads its join link, nothing else. Homes
// asks it itself with its own key, never through Laib (owner 2026-12-27:
// „Dann sollten wir zwischen Party und single Modus unterscheiden“).
package party

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// Client is the door.
type Client struct {
	URL string // its base, http://host.containers.internal:8793
	Key string // MA_PARTY_KEY, as a bearer
}

// Stand is how it stands: Bis is when it ends by itself (seconds since 1970;
// 0: the box keeps it open always), Link what a guest's camera opens.
type Stand struct {
	An   bool   `json:"an"`
	Bis  int64  `json:"bis,omitempty"`
	Link string `json:"link,omitempty"`
}

// FromEnv is the door from HOMES_PARTY_URL and HOMES_PARTY_KEY, or nil: Laib
// renders the key only while Music Assistant is installed.
func FromEnv() *Client {
	c := &Client{URL: strings.TrimRight(strings.TrimSpace(os.Getenv("HOMES_PARTY_URL")), "/"), Key: strings.TrimSpace(os.Getenv("HOMES_PARTY_KEY"))}
	if u, err := url.Parse(c.URL); c.Key == "" || err != nil || u.Scheme != "http" || u.Host == "" {
		return nil
	}
	return c
}

// Lesen is how it stands now.
func (c *Client) Lesen(ctx context.Context) (Stand, error) { return c.frage(ctx, "GET", "") }

// Setzen opens it or closes it, which throws every guest out.
func (c *Client) Setzen(ctx context.Context, an bool) (Stand, error) {
	body := `{"an":false}`
	if an {
		body = `{"an":true}`
	}
	return c.frage(ctx, "POST", body)
}

func (c *Client) frage(ctx context.Context, method, body string) (s Stand, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, c.URL+"/party", strings.NewReader(body))
	if err != nil {
		return s, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return s, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return s, protokoll.Errorf("party: HTTP %d", res.StatusCode)
	}
	return s, json.NewDecoder(io.LimitReader(res.Body, 8<<10)).Decode(&s)
}
