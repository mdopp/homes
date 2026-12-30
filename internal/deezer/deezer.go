// Package deezer asks Deezer's open catalogue (no account) for the picture of
// an audio series (owner 2026-12-30: „versuch bitte auch gute bilder für die
// reihen zur verfügung zu stellen“): it has one for the series itself, where
// others have only the volumes' covers. The name goes out, never who asks.
package deezer

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/protokoll"
)

// Client is api.deezer.com.
type Client struct {
	Base  string // the tests' own
	Fetch abruf.Fetcher
}

// New is Deezer itself.
func New(f abruf.Fetcher) *Client {
	f.Wait, f.Max = 5*time.Second, 6<<20
	return &Client{"https://api.deezer.com", f}
}

// ErrKeines is that Deezer has no picture under exactly that name.
var ErrKeines = protokoll.Errorf("Deezer hat dazu kein Bild.")

// A folder's name may hold no question mark, and says more than the series is called.
var (
	fragezeichenRE = regexp.MustCompile(`(?i)\bfragezeichen\b`)
	klammerRE      = regexp.MustCompile(`\s*[(\[][^)\]]*[)\]]\s*$`)
)

// Bild is the picture of who goes by that name, and by no other.
func (c *Client) Bild(ctx context.Context, name string) ([]byte, error) {
	name = klammerRE.ReplaceAllString(fragezeichenRE.ReplaceAllString(name, "???"), "")
	raw, err := c.get(ctx, c.Base+"/search/artist?limit=10&q="+url.QueryEscape(name))
	if err != nil {
		return nil, err
	}
	var out struct {
		Data []struct {
			Name string `json:"name"`
			Bild string `json:"picture_xl"`
		} `json:"data"`
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, protokoll.Errorf("deezer: %w", err)
	}
	if out.Error.Type != "" { // asked too often, for one
		return nil, protokoll.Errorf("deezer: %s", protokoll.Wort(out.Error.Type))
	}
	for _, x := range out.Data {
		if blank(x.Name) == blank(name) && x.Bild != "" && !strings.Contains(x.Bild, "/artist//") { // an address without a sum is the grey stand-in
			return c.get(ctx, x.Bild)
		}
	}
	return nil, ErrKeines
}

func (c *Client) get(ctx context.Context, adresse string) ([]byte, error) {
	u, err := url.Parse(adresse)
	if err != nil {
		return nil, protokoll.Errorf("deezer: no address")
	}
	_, _, raw, _, err := c.Fetch.Get(ctx, u)
	if err != nil {
		return nil, protokoll.Errorf("deezer: %w", err)
	}
	return raw, nil
}

// blank is a name without case, spaces and dashes; its question marks stay, they tell series apart.
func blank(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Pd, r) || strings.ContainsRune(".,:!'’", r) {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
}
