package ha

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/daheim"
)

// ErrKeinAdmin: who signed in may not set Homes up.
var ErrKeinAdmin = errors.New("no administrator of Home Assistant")

// Anmelden turns the code Home Assistant's own sign-in page gave an
// administrator into a key of Homes' own, and gives the sign-in back.
func Anmelden(ctx context.Context, adresse, client, code, pruefwort string) (string, error) {
	hc := &http.Client{Timeout: 20 * time.Second}
	frag := func(pfad string, felder url.Values, out any) error {
		r, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(adresse, "/")+pfad, strings.NewReader(felder.Encode()))
		if err != nil {
			return err
		}
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		a, err := hc.Do(r)
		if err != nil {
			return err
		}
		defer a.Body.Close()
		if a.StatusCode != http.StatusOK {
			return &Error{Status: a.StatusCode}
		}
		if out == nil {
			return nil
		}
		return json.NewDecoder(http.MaxBytesReader(nil, a.Body, 1<<16)).Decode(out)
	}
	var t struct {
		Zugang  string `json:"access_token"`
		Dauernd string `json:"refresh_token"`
	}
	if err := frag("/auth/token", url.Values{"grant_type": {"authorization_code"}, "client_id": {client}, "code": {code}, "code_verifier": {pruefwort}}, &t); err != nil {
		return "", err
	}
	defer frag("/auth/revoke", url.Values{"token": {t.Dauernd}}, nil)
	ctx = daheim.Erlaubt(ctx)
	c := &Client{URL: adresse, Token: t.Zugang}
	var ich struct {
		Admin bool `json:"is_admin"`
	}
	if err := c.command(ctx, map[string]any{"type": "auth/current_user"}, &ich); err != nil {
		return "", err
	}
	if !ich.Admin {
		return "", ErrKeinAdmin
	}
	var key string
	err := c.command(ctx, map[string]any{"type": "auth/long_lived_access_token", "client_name": "Homes", "lifespan": 3650}, &key)
	return key, err
}

// Eingerichtet says whether Home Assistant has its first account; an error is
// a Home Assistant that does not answer (yet).
func Eingerichtet(ctx context.Context, adresse string) (bool, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(adresse, "/")+"/api/onboarding", nil)
	if err != nil {
		return false, err
	}
	a, err := (&http.Client{Timeout: 5 * time.Second}).Do(r)
	if err != nil {
		return false, err
	}
	defer a.Body.Close()
	if a.StatusCode == http.StatusNotFound { // done long ago: the way is gone
		return true, nil
	}
	if a.StatusCode != http.StatusOK {
		return false, &Error{Status: a.StatusCode}
	}
	var l []struct {
		Schritt string `json:"step"`
		Fertig  bool   `json:"done"`
	}
	if err := json.NewDecoder(a.Body).Decode(&l); err != nil {
		return false, err
	}
	for _, s := range l {
		if s.Schritt == "user" && !s.Fertig {
			return false, nil
		}
	}
	return true, nil
}

// Neustart starts Home Assistant anew: only so it takes a new extension.
func (c *Client) Neustart(ctx context.Context) error {
	return c.do(ctx, "POST", "/api/services/homeassistant/restart", nil, map[string]any{}, nil)
}

// Bereit says whether Home Assistant is up, after all its parts started.
func (c *Client) Bereit(ctx context.Context) bool {
	var k struct {
		Stand string `json:"state"`
	}
	return c.do(ctx, "GET", "/api/config", nil, nil, &k) == nil && k.Stand == "RUNNING"
}
