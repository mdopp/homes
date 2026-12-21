// Package rundgang is Homes' client of the Rundgang (mdopp/laib-apps apps/rundgang), which keeps the house model
// (Homes ADR 0008; owner 2026-12-21: Homes holds none): Robert's kept maps, which floor each lies on, and where
// each device sits on them. The Hauskarte draws each floor from it. Service to service on the Rundgang's own port
// with the key the two share (RUNDGANG_HOMES_TOKEN), never through Laib or Caddy.
package rundgang

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

// Client is the Rundgang's /intern/hauskarte.
type Client struct {
	URL   string // its base, http://host.containers.internal:18640
	Token string // RUNDGANG_HOMES_TOKEN, as a bearer
	HTTP  *http.Client
}

// FromEnv is the Rundgang from HOMES_RUNDGANG_URL and HOMES_RUNDGANG_TOKEN, or nil: Laib renders the token only
// while the Rundgang is installed. A token without an http(s) address is none either, said in the log.
func FromEnv() *Client {
	adr, tok := strings.TrimSpace(os.Getenv("HOMES_RUNDGANG_URL")), strings.TrimSpace(os.Getenv("HOMES_RUNDGANG_TOKEN"))
	if adr == "" || tok == "" {
		return nil
	}
	if u, err := url.Parse(adr); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return &Client{URL: strings.TrimRight(adr, "/"), Token: tok}
	}
	log.Printf("homes: HOMES_RUNDGANG_URL is not an http(s) address: the Hauskarte has no maps")
	return nil
}

// Haus is the house as the Hauskarte draws it: per HA floor its maps and the devices' places on them.
type Haus struct {
	Etagen []Etage `json:"etagen"`
}

// Etage is one HA floor: every robot map put on it, each device's place as a fraction of its map's picture.
type Etage struct {
	ID      string           `json:"id"`
	Karten  []Karte          `json:"karten"`
	Plaetze map[string]Platz `json:"plaetze"`
}

// Karte is a robot's map the Rundgang keeps: the robot, the map's name as HA names it, the picture's type, when it
// was drawn, its size in pixels, where the Rundgang serves it.
type Karte struct {
	Sauger string    `json:"sauger"`
	Karte  string    `json:"karte"`
	Typ    string    `json:"typ"`
	Stand  time.Time `json:"stand"`
	Px     [2]int    `json:"px"`
	Bild   string    `json:"bild"`
}

// Platz is a device on a map: X and Y in 0..1 of the map picture, the map's name.
type Platz struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Karte string  `json:"karte"`
}

// Von is floor id's part of the house; false for a floor the Rundgang does not name.
func (h Haus) Von(id string) (Etage, bool) {
	for _, e := range h.Etagen {
		if e.ID == id {
			return e, true
		}
	}
	return Etage{}, false
}

// ErrKeinBild is a map picture the Rundgang does not have.
var ErrKeinBild = errors.New("rundgang: no such map picture")

var (
	saugerRE = regexp.MustCompile(`^vacuum\.[a-z0-9_]{1,100}$`) // a robot's entity
	hexRE    = regexp.MustCompile(`^[0-9a-f]{1,200}$`)          // a map's name in hex, as the Rundgang names its picture
)

// Hauskarte is the house now.
func (c *Client) Hauskarte(ctx context.Context) (Haus, error) {
	var h Haus
	b, _, err := c.holen(ctx, "/intern/hauskarte.json")
	if err == nil {
		err = json.Unmarshal(b, &h)
	}
	return h, err
}

// Bild is the picture of vacuum's map whose name is id in hex, and its type; ErrKeinBild for one it does not have
// or a name that is none.
func (c *Client) Bild(ctx context.Context, vacuum, id string) ([]byte, string, error) {
	if !saugerRE.MatchString(vacuum) || !hexRE.MatchString(id) {
		return nil, "", ErrKeinBild
	}
	return c.holen(ctx, "/intern/hauskarte/karte/"+vacuum+"/"+id)
}

func (c *Client) holen(ctx context.Context, pfad string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+pfad, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	res, err := cmp.Or(c.HTTP, http.DefaultClient).Do(req)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	out, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	switch {
	case err != nil:
		return nil, "", err
	case res.StatusCode == http.StatusNotFound:
		return nil, "", ErrKeinBild
	case res.StatusCode != http.StatusOK:
		return nil, "", fmt.Errorf("rundgang: GET %s: %s %.200s", pfad, res.Status, out)
	}
	return out, res.Header.Get("Content-Type"), nil
}
