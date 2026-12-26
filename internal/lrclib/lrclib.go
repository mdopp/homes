// Package lrclib asks lrclib.net (open, no account) for the words of a song
// whose file has none (owner 2026-12-26: „lrclib passt“). The band, the title
// and the length go out, never who listens.
package lrclib

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/protokoll"
)

// Client is lrclib.net.
type Client struct {
	Base  string // https://lrclib.net; the tests' own
	Fetch abruf.Fetcher
}

// New is lrclib itself, asked while somebody looks at the player.
func New(f abruf.Fetcher) *Client {
	f.Wait = 10 * time.Second
	return &Client{Base: "https://lrclib.net", Fetch: f}
}

// Zeile is a line and, where known, when it is sung, in seconds.
type Zeile struct {
	Ab   *float64 `json:"ab,omitempty"`
	Text string   `json:"text"`
}

// Text are the song's words; none, without an error, where lrclib has none.
func (c *Client) Text(ctx context.Context, band, titel string, dauer float64) ([]Zeile, error) {
	u, err := url.Parse(c.Base + "/api/get?" + url.Values{"artist_name": {band}, "track_name": {titel}, "duration": {strconv.Itoa(int(dauer + 0.5))}}.Encode())
	if err != nil {
		return nil, err
	}
	_, _, raw, _, err := c.Fetch.Get(ctx, u)
	if err != nil && strings.Contains(err.Error(), "„404“") {
		return nil, nil
	}
	if err != nil {
		return nil, protokoll.Errorf("lrclib: %w", err)
	}
	var out struct {
		Mit  string `json:"syncedLyrics"`
		Ohne string `json:"plainLyrics"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, protokoll.Errorf("lrclib: %w", err)
	}
	if zs := mitZeit(out.Mit); len(zs) > 0 {
		return zs, nil
	}
	var zs []Zeile
	if ohne := strings.TrimSpace(out.Ohne); ohne != "" {
		for z := range strings.SplitSeq(ohne, "\n") {
			zs = append(zs, Zeile{Text: strings.TrimSpace(z)})
		}
	}
	return zs, nil
}

var marke = regexp.MustCompile(`^\[(\d+):(\d+(?:\.\d+)?)\](.*)$`)

// mitZeit are the lines of an LRC text, „[01:02.50] words“.
func mitZeit(lrc string) (zs []Zeile) {
	for z := range strings.Lines(lrc) {
		if m := marke.FindStringSubmatch(strings.TrimSpace(z)); m != nil {
			min, _ := strconv.ParseFloat(m[1], 64)
			sek, _ := strconv.ParseFloat(m[2], 64)
			ab := 60*min + sek
			zs = append(zs, Zeile{&ab, strings.TrimSpace(m[3])})
		}
	}
	return zs
}
