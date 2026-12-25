// Package listenbrainz asks ListenBrainz (open, no account) which bands
// the same people hear in one sitting (owner 2026-12-25: „welche Songs
// andere Menschen so mögen“). Only the band's MusicBrainz id goes out,
// never who asks; at most one request a second.
package listenbrainz

import (
	"cmp"
	"context"
	"encoding/json"
	"net/url"
	"slices"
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
	API   string // https://api.listenbrainz.org; the tests' own
	Fetch abruf.Fetcher
	Pause time.Duration // between requests; default 1 s

	mu   sync.Mutex
	last time.Time
}

// New is ListenBrainz itself.
func New(f abruf.Fetcher) *Client {
	return &Client{Base: "https://labs.api.listenbrainz.org", API: "https://api.listenbrainz.org", Fetch: f, Pause: time.Second}
}

// Band is a band heard along with another; Naehe is 1 for the nearest.
type Band struct {
	MBID  string  `json:"mbid"`
	Name  string  `json:"name"`
	Naehe float64 `json:"naehe"`
}

// Aehnlich are the bands heard along with mbid's, nearest first.
func (c *Client) Aehnlich(ctx context.Context, mbid string) ([]Band, error) {
	var out []struct {
		MBID  string  `json:"artist_mbid"`
		Name  string  `json:"name"`
		Score float64 `json:"score"`
	}
	if err := c.get(ctx, c.Base+"/similar-artists/json", url.Values{"artist_mbids": {mbid}, "algorithm": {verfahren}}, &out); err != nil {
		return nil, err
	}
	var bs []Band
	for _, b := range out {
		if b.Name != "" && b.MBID != mbid && out[0].Score > 0 {
			bs = append(bs, Band{b.MBID, b.Name, min(1, b.Score/out[0].Score)})
		}
	}
	return bs, nil
}

// MeistGehoert are the recordings of mbid's people hear most, by their
// MusicBrainz ids, most heard first. (The list made for this wants an
// account; the radio's does not.)
func (c *Client) MeistGehoert(ctx context.Context, mbid string) ([]string, error) {
	type lied struct {
		ID  string `json:"recording_mbid"`
		Mal int    `json:"total_listen_count"`
	}
	var out map[string][]lied
	q := url.Values{"mode": {"easy"}, "max_similar_artists": {"0"}, "max_recordings_per_artist": {"50"}, "pop_begin": {"90"}, "pop_end": {"100"}}
	if err := c.get(ctx, c.API+"/1/lb-radio/artist/"+url.PathEscape(mbid), q, &out); err != nil {
		return nil, err
	}
	ls := out[mbid]
	slices.SortStableFunc(ls, func(a, b lied) int { return cmp.Compare(b.Mal, a.Mal) })
	ids := make([]string, len(ls))
	for i, l := range ls {
		ids[i] = l.ID
	}
	return ids, nil
}

func (c *Client) get(ctx context.Context, adresse string, q url.Values, out any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(c.Pause - time.Since(c.last)):
	}
	c.last = time.Now()
	u, err := url.Parse(adresse + "?" + q.Encode())
	if err != nil {
		return err
	}
	_, _, raw, _, err := c.Fetch.Get(ctx, u)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return protokoll.Errorf("listenbrainz: %w", err)
	}
	return nil
}
