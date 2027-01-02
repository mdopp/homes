// Package ha is Homes' client for Home Assistant: its REST API for states,
// history and service calls, its WebSocket for state_changed and the area
// registry. URL and long-lived token come from the environment (HOMES_HA_URL,
// HOMES_HA_TOKEN), never from a file in the repo. Homes reads and relays; the
// rules about what may be switched live in internal/napi (haus#10).
package ha

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/protokoll"
)

// Client talks to one Home Assistant.
type Client struct {
	URL   string // http://host.containers.internal:8123
	Token string // a long-lived access token
	HTTP  *http.Client

	registry registryCache // CachedRegistry; shared by everyone holding this client
}

// FromEnv reads HOMES_HA_URL and HOMES_HA_TOKEN. Unset URL means no HA: the
// house paths and the event stream are 404.
func FromEnv() (*Client, error) {
	u := strings.TrimRight(os.Getenv("HOMES_HA_URL"), "/")
	if u == "" {
		return nil, nil
	}
	if p, err := url.Parse(u); err != nil || (p.Scheme != "http" && p.Scheme != "https") || p.Host == "" {
		return nil, protokoll.Errorf("HOMES_HA_URL %q: want http(s)://host[:port]", u)
	}
	tok := os.Getenv("HOMES_HA_TOKEN")
	if tok == "" {
		// the template names the address; the token is the admin's one step
		protokoll.Printf("homes: HOMES_HA_TOKEN is not set: the house paths are off (laib secret set HOMES_HA_TOKEN)")
		return nil, nil
	}
	return &Client{URL: u, Token: tok}, nil
}

// State is one entity's state as HA reports it.
type State struct {
	EntityID    string         `json:"entity_id"`
	State       string         `json:"state"`
	Attributes  map[string]any `json:"attributes"`
	LastUpdated string         `json:"last_updated"`
	LastChanged string         `json:"last_changed"`
	// LastReported is when the entity last wrote its state, also one that
	// changed nothing (HA ≥ 2024.3); "" from an older HA
	LastReported string `json:"last_reported,omitempty"`
}

// EntityRE is an entity id's shape, domain.object_id; anything else is
// never asked of HA.
var EntityRE = regexp.MustCompile(`^[a-z_]+\.[a-z0-9_]+$`)

// ErrNotFound is HA's 404 for an entity.
var ErrNotFound = protokoll.Errorf("ha: unknown entity")

// Error is an HA answer >= 400.
type Error struct {
	Status int
	Detail string
}

func (e *Error) Error() string { return fmt.Sprintf("HA %d: %s", e.Status, e.Detail) }

var defaultHTTP = &http.Client{Timeout: 15 * time.Second}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return defaultHTTP
}

// do is every REST call but speech and pictures; what is no reading needs
// the permission to act on the house (package daheim), before HA is asked.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	return c.doMit(ctx, c.http(), method, path, query, body, out)
}

// doMit is do with a client of its own patience.
func (c *Client) doMit(ctx context.Context, hc *http.Client, method, path string, query url.Values, body, out any) error {
	if method != http.MethodGet {
		if err := daheim.Ziel(ctx, ziele(path, body)...); err != nil {
			return err
		}
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	u := strings.TrimRight(c.URL, "/") + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return &Error{Status: resp.StatusCode, Detail: strings.TrimSpace(string(b))}
	}
	if out == nil {
		io.Copy(io.Discard, resp.Body)
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Ping asks whether HA's API answers (GET /api/).
func (c *Client) Ping(ctx context.Context) error {
	return c.do(ctx, "GET", "/api/", nil, nil, nil)
}

// State reads one entity (ErrNotFound when HA does not know it).
func (c *Client) State(ctx context.Context, entityID string) (State, error) {
	var s State
	if !daheim.Zeigt(ctx, entityID) {
		return s, ErrNotFound
	}
	err := c.do(ctx, "GET", "/api/states/"+url.PathEscape(entityID), nil, nil, &s)
	var he *Error
	if errors.As(err, &he) && he.Status == http.StatusNotFound {
		return s, ErrNotFound
	}
	return s, err
}

// States reads every entity in one call; a child's are only what it may see.
func (c *Client) States(ctx context.Context) ([]State, error) {
	var out []State
	err := c.do(ctx, "GET", "/api/states", nil, nil, &out)
	return slices.DeleteFunc(out, func(s State) bool { return !daheim.Zeigt(ctx, s.EntityID) }), err
}

// Call runs domain.service with payload (which names the target) and
// says HA's context id for it: the context of the states it changed, ""
// when none changed or HA did not say (haus#89). An answer it cannot read
// is no failed call.
func (c *Client) Call(ctx context.Context, domain, service string, payload map[string]any) (string, error) {
	var raw json.RawMessage
	if err := c.do(ctx, "POST", "/api/services/"+url.PathEscape(domain)+"/"+url.PathEscape(service), nil, payload, &raw); err != nil {
		return "", err
	}
	var changed []struct {
		Context struct {
			ID string `json:"id"`
		} `json:"context"`
	}
	json.Unmarshal(raw, &changed)
	for _, s := range changed {
		if s.Context.ID != "" {
			return s.Context.ID, nil
		}
	}
	return "", nil
}

// Frage runs a service that answers and reads its answer into out: by
// entity, what each says.
func (c *Client) Frage(ctx context.Context, domain, service string, payload map[string]any, out any) error {
	var a struct {
		Antwort json.RawMessage `json:"service_response"`
	}
	if err := c.do(ctx, "POST", "/api/services/"+url.PathEscape(domain)+"/"+url.PathEscape(service), url.Values{"return_response": {""}}, payload, &a); err != nil {
		return err
	}
	return json.Unmarshal(a.Antwort, out)
}

// History is one entity's states between start and end, oldest first, in
// HA's minimal form (state and last_changed per point).
func (c *Client) History(ctx context.Context, entityID string, start, end time.Time) ([]State, error) {
	q := url.Values{"filter_entity_id": {entityID}, "end_time": {end.UTC().Format(time.RFC3339)},
		"minimal_response": {"true"}, "no_attributes": {"true"}}
	var out [][]State
	if err := c.do(ctx, "GET", "/api/history/period/"+start.UTC().Format(time.RFC3339), q, nil, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return []State{}, nil
	}
	return out[0], nil
}

// STTProviderRE is a speech-to-text provider's name as HA's REST path
// takes it: an entity (stt.faster_whisper) or a platform (cloud).
var STTProviderRE = regexp.MustCompile(`^[a-z0-9_]+(\.[a-z0-9_]+)?$`)

// ErrNotUnderstood is speech HA's speech-to-text heard no words in.
var ErrNotUnderstood = protokoll.Errorf("ha: no words in the speech")

// Transcribe passes recorded speech to HA's speech-to-text (POST
// /api/stt/<provider>, haus#63): a 16-bit mono PCM WAV of rate Hz, in
// language (de, de-DE: as the provider names it). Whisper on the box hears
// it; nothing leaves the house. It returns the words, or ErrNotUnderstood.
func (c *Client) Transcribe(ctx context.Context, provider, language string, rate int, wav []byte) (string, error) {
	if !STTProviderRE.MatchString(provider) {
		return "", protokoll.Errorf("ha: %q is not a speech-to-text provider", protokoll.Wort(provider))
	}
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(c.URL, "/")+"/api/stt/"+provider, bytes.NewReader(wav))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "audio/wav")
	req.Header.Set("X-Speech-Content", fmt.Sprintf("format=wav; codec=pcm; sample_rate=%d; bit_rate=16; channel=1; language=%s", rate, language))
	resp, err := c.http().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return "", &Error{Status: resp.StatusCode, Detail: strings.TrimSpace(string(b))}
	}
	var out struct {
		Text   *string `json:"text"`
		Result string  `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil {
		return "", protokoll.Errorf("ha: speech-to-text: %w", err)
	}
	if out.Result != "success" || out.Text == nil || strings.TrimSpace(*out.Text) == "" {
		return "", ErrNotUnderstood
	}
	return strings.TrimSpace(*out.Text), nil
}

// EntryHost is a config entry's host as its integration's diagnostics say
// it (GET /api/diagnostics/config_entry/<id>, an administrator's): an IPP
// printer's address as it was set up (owner 2026-11-14), which HA's REST
// and WebSocket config_entries answers leave out. "" when it says none.
func (c *Client) EntryHost(ctx context.Context, entryID string) (string, error) {
	var out struct {
		Data struct {
			Entry struct {
				Data struct {
					Host string `json:"host"`
				} `json:"data"`
			} `json:"entry"`
		} `json:"data"`
	}
	err := c.do(ctx, "GET", "/api/diagnostics/config_entry/"+url.PathEscape(entryID), nil, nil, &out)
	return strings.TrimSpace(out.Data.Entry.Data.Host), err
}
