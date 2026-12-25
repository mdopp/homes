// Package jellyfin is what Homes asks of Jellyfin (laib#695): whether a song
// or an album is in the household's own music already — for the music wish
// list (a shared song that is there is "hast du schon"; a wish that has
// arrived is ticked off); what a person watched (gesehen.go) and hears, with the
// playlists Homes keeps for them, its one writing (hoeren.go).
package jellyfin

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
)

// Client is Jellyfin behind its API key.
type Client struct {
	URL   string // http://host.containers.internal:8096
	Token string
	HTTP  *http.Client
}

// FromEnv is Jellyfin from HOMES_JELLYFIN_URL and HOMES_JELLYFIN_TOKEN, or nil
// without both.
func FromEnv() *Client {
	u, t := strings.TrimRight(strings.TrimSpace(os.Getenv("HOMES_JELLYFIN_URL")), "/"), strings.TrimSpace(os.Getenv("HOMES_JELLYFIN_TOKEN"))
	if u == "" || t == "" {
		return nil
	}
	return &Client{URL: u, Token: t}
}

// Treffer is where the music has it: the album, and the song when a song
// was asked for.
type Treffer struct {
	Album, Titel string
}

// Find looks for the song (or album) title by artist in the music: a
// song or album whose name is the title and whose artist is the artist,
// both compared plain (case, accents, punctuation aside). An empty artist
// matches any.
func (c *Client) Find(ctx context.Context, artist, title string) (Treffer, bool, error) {
	q := url.Values{"searchTerm": {title}, "IncludeItemTypes": {"Audio,MusicAlbum"}, "Recursive": {"true"},
		"Fields": {"AlbumArtist,Artists,Album"}, "Limit": {"50"}}
	var out struct {
		Items []struct {
			Name        string   `json:"Name"`
			Type        string   `json:"Type"`
			Album       string   `json:"Album"`
			AlbumArtist string   `json:"AlbumArtist"`
			Artists     []string `json:"Artists"`
		} `json:"Items"`
	}
	if err := c.get(ctx, "/Items", q, &out); err != nil {
		return Treffer{}, false, err
	}
	want, by := namen.Plain(title), namen.Plain(artist)
	for _, it := range out.Items {
		if namen.Plain(it.Name) != want {
			continue
		}
		artists := append([]string{it.AlbumArtist}, it.Artists...)
		ok := by == ""
		for _, a := range artists {
			ok = ok || (namen.Plain(a) != "" && (namen.Plain(a) == by || strings.Contains(namen.Plain(a), by) || strings.Contains(by, namen.Plain(a))))
		}
		if !ok {
			continue
		}
		if it.Type == "MusicAlbum" {
			return Treffer{Album: it.Name}, true, nil
		}
		return Treffer{Album: it.Album, Titel: it.Name}, true, nil
	}
	return Treffer{}, false, nil
}

// get asks Jellyfin, with the client's token, and reads its JSON answer.
func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	return c.do(ctx, http.MethodGet, path, q, nil, out)
}

// do sends one request, in as its JSON body, and reads the answer into out; either may be nil.
func (c *Client) do(ctx context.Context, method, path string, q url.Values, in, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.URL+path+"?"+q.Encode(), body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", `MediaBrowser Token="`+c.Token+`", Client="Homes"`)
	h := c.HTTP
	if h == nil {
		h = http.DefaultClient
	}
	res, err := h.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 32<<20)) // every artist or album of the house is several MB
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNoContent {
		return protokoll.Errorf("jellyfin %d: %s", res.StatusCode, strings.TrimSpace(string(raw[:min(len(raw), 200)])))
	}
	if out == nil {
		return nil
	}
	if b, ok := out.(*[]byte); ok {
		*b = raw
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return protokoll.Errorf("jellyfin: %w", err)
	}
	return nil
}
