// Package bumper is Homes' client of the bumper service (mdopp/laib-apps
// templates/bumper): its bumper-wlan, which asks the robot vacuum over
// Bumper's MQTT after each clean for the Wi-Fi it measured, and keeps it
// as rectangles of three levels in the frame of Home Assistant's map
// picture of the robot (deebot-client's viewBox). Homes lays them over
// that picture on the Hauskarte (owner 2026-12-16). Homes asks it itself
// with its own key, never through Laib.
package bumper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Client is bumper-wlan.
type Client struct {
	URL  string // its base, http://host.containers.internal:18743
	Key  string // BUMPER_WLAN_KEY, as a bearer
	HTTP *http.Client
}

// FromEnv is bumper-wlan from HOMES_BUMPER_URL and HOMES_BUMPER_KEY, or
// nil: Laib renders both only while Bumper is installed. A key without an
// http(s) address is none either, said in the log.
func FromEnv() *Client {
	c := &Client{URL: strings.TrimRight(strings.TrimSpace(os.Getenv("HOMES_BUMPER_URL")), "/"), Key: strings.TrimSpace(os.Getenv("HOMES_BUMPER_KEY"))}
	if c.Key == "" {
		return nil
	}
	if u, err := url.Parse(c.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		log.Printf("homes: HOMES_BUMPER_KEY is set but HOMES_BUMPER_URL is not an http(s) address: no Wi-Fi map")
		return nil
	}
	return c
}

// Stufen are the levels, best first.
var Stufen = []string{"gut", "mittel", "schwach"}

// Ebene is the Wi-Fi the robot measured on one of its maps: the map's id
// (mid, the name HA gives a map without one) and its name where the robot
// has one, each level's rectangles [x, y, w, h] in the frame of HA's
// picture of that map.
type Ebene struct {
	Gemessen time.Time               `json:"gemessen"`
	Karte    string                  `json:"mid"`
	Name     string                  `json:"name,omitempty"`
	Stufen   map[string][][4]float64 `json:"stufen"`
}

// Fuer is the measurement of the map HA names karte (its id or its name); false for none.
func Fuer(alle []Ebene, karte string) (Ebene, bool) {
	for _, e := range alle {
		if karte != "" && (e.Karte == karte || e.Name == karte) {
			return e, true
		}
	}
	return Ebene{}, false
}

// Leer says no level has a rectangle: the robot measured nothing.
func (e Ebene) Leer() bool {
	for _, r := range e.Stufen {
		if len(r) > 0 {
			return false
		}
	}
	return true
}

// ErrNochNicht is a Bumper that has no Wi-Fi map yet: the robot has not
// cleaned since it was installed, or did not answer.
var ErrNochNicht = errors.New("bumper-wlan: noch nicht gemessen")

// WLAN is every map's measurement, newest first, the empty left out
// (laib-apps#63: one per map in `karten`; a bumper-wlan of before has only
// the newest). The error is ErrNochNicht (also for only empty ones), or
// what went wrong, for the log (the page says its own sentence).
func (c *Client) WLAN(ctx context.Context) ([]Ebene, error) {
	var e struct {
		Ebene
		Karten []Ebene `json:"karten"`
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"/wlan", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	switch {
	case err != nil:
		return nil, err
	case resp.StatusCode == http.StatusNotFound:
		return nil, ErrNochNicht
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("bumper-wlan: %s", resp.Status)
	}
	if err := json.Unmarshal(body, &e); err != nil {
		return nil, fmt.Errorf("bumper-wlan: %w", err)
	}
	if e.Karten == nil {
		e.Karten = []Ebene{e.Ebene}
	}
	var out []Ebene
	for _, k := range e.Karten {
		if !k.Leer() {
			out = append(out, k)
		}
	}
	if len(out) == 0 {
		return nil, ErrNochNicht
	}
	return out, nil
}
