// Package listenbrainz asks ListenBrainz (open, no account) which bands
// the same people hear in one sitting (owner 2026-12-25: „welche Songs
// andere Menschen so mögen“). Only the band's MusicBrainz id goes out,
// never who asks; at most one request a second.
package listenbrainz

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/protokoll"
)

// verfahren is how ListenBrainz finds them, one of those its page offers.
const verfahren = "session_based_days_7500_session_300_contribution_5_threshold_10_limit_100_filter_True_skip_30"

// Client is ListenBrainz's data service.
type Client struct {
	Base  string // https://labs.api.listenbrainz.org; the tests' own
	Fetch abruf.Fetcher
	Pause time.Duration // between requests; default 1 s

	mu   sync.Mutex
	last time.Time
}

// New is ListenBrainz itself.
func New(f abruf.Fetcher) *Client {
	return &Client{Base: "https://labs.api.listenbrainz.org", Fetch: f, Pause: time.Second}
}

// Band is a band heard along with another; Naehe is 1 for the nearest.
type Band struct {
	MBID  string  `json:"mbid"`
	Name  string  `json:"name"`
	Naehe float64 `json:"naehe"`
}

// Aehnlich are the bands heard along with mbid's, nearest first.
func (c *Client) Aehnlich(ctx context.Context, mbid string) ([]Band, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(c.Pause - time.Since(c.last)):
	}
	c.last = time.Now()
	u, err := url.Parse(strings.TrimRight(c.Base, "/") + "/similar-artists/json?" + url.Values{"artist_mbids": {mbid}, "algorithm": {verfahren}}.Encode())
	if err != nil {
		return nil, err
	}
	_, _, raw, _, err := c.Fetch.Get(ctx, u)
	if err != nil {
		return nil, err
	}
	var out []struct {
		MBID  string  `json:"artist_mbid"`
		Name  string  `json:"name"`
		Score float64 `json:"score"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, protokoll.Errorf("listenbrainz: %w", err)
	}
	var bs []Band
	for _, b := range out {
		if b.Name != "" && b.MBID != mbid && out[0].Score > 0 {
			bs = append(bs, Band{b.MBID, b.Name, min(1, b.Score/out[0].Score)})
		}
	}
	return bs, nil
}
