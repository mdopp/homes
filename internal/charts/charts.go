// Package charts asks Apple's open list (no account) for the songs heard
// most in Germany (owner 2026-12-27: „Auch neue Bands und Charts.“). The
// same address for everybody: nothing of the household goes out.
package charts

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/protokoll"
)

// Lied is a song of the charts.
type Lied struct {
	ID    string `json:"id"`
	Titel string `json:"name"`
	Band  string `json:"artistName"`
}

// Client is Apple's list.
type Client struct {
	Base  string // https://rss.marketingtools.apple.com; the tests' own
	Fetch abruf.Fetcher
}

// New is Apple's list itself.
func New(f abruf.Fetcher) *Client {
	return &Client{Base: "https://rss.marketingtools.apple.com", Fetch: f}
}

// Deutschland are the fifty songs heard most in Germany, the first first.
func (c *Client) Deutschland(ctx context.Context) ([]Lied, error) {
	u, err := url.Parse(c.Base + "/api/v2/de/music/most-played/50/songs.json")
	if err != nil {
		return nil, err
	}
	_, _, raw, _, err := c.Fetch.Get(ctx, u)
	if err != nil {
		return nil, err
	}
	var out struct {
		Feed struct {
			Results []Lied `json:"results"`
		} `json:"feed"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, protokoll.Errorf("charts: %w", err)
	}
	return out.Feed.Results, nil
}
