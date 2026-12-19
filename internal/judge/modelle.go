package judge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// Modell is one preset of the box's llama as its proxy lists it (laib-lease's
// catalogue, GET /v1/models, no key): what presets.json says of it and the
// window a lease for it opens — none for the household's.
type Modell struct {
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	Short     string   `json:"short"`
	Ctx       int64    `json:"ctx"`
	Household bool     `json:"household"`
	Window    *Fenster `json:"window"`
	// Status is llama's router's word on it, passed through the catalogue: loaded, loading, unloaded; "" unknown
	Status struct {
		Value string `json:"value"`
	} `json:"status"`
}

// Fenster is the window a preset's lease opens: what it stops and where the voice runs.
type Fenster struct {
	Name  string   `json:"name"`
	Voice string   `json:"voice"` // gpu | cpu
	Stops []string `json:"stops"` // role/container: voice/whisper, model/embed
}

// Name is the preset as a chip has room for it: its short name, its label, else its id.
func (m Modell) Name() string {
	switch {
	case m.Short != "":
		return m.Short
	case m.Label != "":
		return m.Label
	}
	return m.ID
}

// Allein says the preset's window takes the GPU from the voice: Whisper
// stopped or the voice moved to the CPU.
func (m Modell) Allein() bool {
	if m.Window == nil {
		return false
	}
	for _, s := range m.Window.Stops {
		if strings.HasPrefix(s, "voice/") {
			return true
		}
	}
	return m.Window.Voice == "cpu"
}

// Katalog reads llama's models from the proxy's OpenAI base (HOMES_LLM_URL's
// shape, http://…/v1), in its order: the household's first. The one list
// of models Homes offers anywhere (laib ADR 0038, amendment 2026-12-05).
type Katalog struct {
	URL  string
	HTTP *http.Client
}

// KatalogFromEnv is llama's catalogue at HOMES_LLM_URL, or nil without one:
// the box has no model role, so a card can only go to Claude.
func KatalogFromEnv() *Katalog {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("HOMES_LLM_URL")), "/")
	if u, err := url.Parse(base); base == "" || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil
	}
	return &Katalog{URL: base}
}

// Modelle is the catalogue now.
func (k *Katalog) Modelle(ctx context.Context) ([]Modell, error) {
	raw, err := (&Client{HTTP: k.HTTP}).do(ctx, http.MethodGet, k.URL+"/models", "", nil)
	if err != nil {
		return nil, err
	}
	var out struct {
		Data []Modell `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("judge: llama's models: %w", err)
	}
	ms := out.Data[:0]
	for _, m := range out.Data {
		if m.ID != "" {
			ms = append(ms, m)
		}
	}
	return ms, nil
}
