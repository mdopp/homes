package listenbrainz

import (
	"context"
	"net/url"
)

// Neu is a record that came out these days; MBIDs are its bands'.
type Neu struct {
	Band  string   `json:"artist_credit_name"`
	MBIDs []string `json:"artist_mbids"`
	Titel string   `json:"release_name"`
	Art   string   `json:"release_group_primary_type"` // Album, EP, Single …
	Am    string   `json:"release_date"`               // 2026-12-18
	ID    string   `json:"release_group_mbid"`
}

// Frisch are all records of the last two weeks, everybody's: which of
// them concern the household is found out here, so nothing goes out.
func (c *Client) Frisch(ctx context.Context) ([]Neu, error) {
	var out struct {
		Payload struct {
			Releases []Neu `json:"releases"`
		} `json:"payload"`
	}
	err := c.get(ctx, c.API+"/1/explore/fresh-releases/", url.Values{"days": {"14"}, "past": {"true"}, "future": {"false"}, "sort": {"release_date"}}, &out)
	return out.Payload.Releases, err
}
