// Package wikipedia asks the German Wikipedia (open, no account) what a band,
// an author or a station is (owner 2026-12-28: „mach es so“). The name goes
// out, never who asks.
package wikipedia

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/protokoll"
)

// Client is de.wikipedia.org, and Wikidata, which knows its articles by id.
type Client struct {
	Base, Daten string // the tests' own
	Fetch       abruf.Fetcher
}

// New is Wikipedia itself.
func New(f abruf.Fetcher) *Client {
	f.Wait = 8 * time.Second
	return &Client{"https://de.wikipedia.org", "https://www.wikidata.org", f}
}

// Artikel is an article's beginning; Kurz says in a few words what it is about.
type Artikel struct {
	Titel, Kurz, Text, Link string
}

// ErrKeiner is no article, or a page that only lists what goes by the name.
var ErrKeiner = protokoll.Errorf("Wikipedia hat dazu keinen Artikel.")

func (c *Client) get(ctx context.Context, adresse string, v any) error {
	u, err := url.Parse(adresse)
	if err != nil {
		return err
	}
	_, _, raw, _, err := c.Fetch.Get(ctx, u)
	if errors.Is(err, abruf.ErrNoPage) && strings.Contains(err.Error(), "„404“") {
		return ErrKeiner
	}
	if err == nil {
		err = json.Unmarshal(raw, v)
	}
	if err != nil {
		return protokoll.Errorf("wikipedia: %w", err)
	}
	return nil
}

// Artikel is the one of that title.
func (c *Client) Artikel(ctx context.Context, titel string) (Artikel, error) {
	var out struct {
		Type, Title, Description, Extract string
		URLs                              struct {
			Mobile struct{ Page string } `json:"mobile"`
		} `json:"content_urls"`
	}
	if err := c.get(ctx, c.Base+"/api/rest_v1/page/summary/"+url.PathEscape(strings.ReplaceAll(titel, " ", "_")), &out); err != nil {
		return Artikel{}, err
	}
	text := strings.TrimSpace(strings.ReplaceAll(out.Extract, "\u00ad", ""))
	if out.Type != "standard" || text == "" {
		return Artikel{}, ErrKeiner
	}
	return Artikel{out.Title, out.Description, text, out.URLs.Mobile.Page}, nil
}

// Titel is the article about what Wikidata calls id („Q123“).
func (c *Client) Titel(ctx context.Context, id string) (string, error) {
	var out struct {
		Entities map[string]struct {
			Sitelinks map[string]struct{ Title string }
		}
	}
	q := url.Values{"action": {"wbgetentities"}, "ids": {id}, "props": {"sitelinks"}, "sitefilter": {"dewiki"}, "format": {"json"}}
	if err := c.get(ctx, c.Daten+"/w/api.php?"+q.Encode(), &out); err != nil {
		return "", err
	}
	if t := out.Entities[id].Sitelinks["dewiki"].Title; t != "" {
		return t, nil
	}
	return "", ErrKeiner
}
