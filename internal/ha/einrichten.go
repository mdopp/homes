package ha

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Ablauf is one step of Home Assistant setting an integration up: what its own
// dialog shows.
type Ablauf struct {
	ID      string         `json:"flow_id"`
	Art     string         `json:"type"` // form, progress, external, create_entry, abort, menu, …
	Schritt string         `json:"step_id"`
	Adresse string         `json:"url"`
	Felder  []any          `json:"data_schema"`
	Dienst  string         `json:"handler"`
	Grund   string         `json:"reason"` // why it was broken off
	Worte   map[string]any `json:"description_placeholders"`
}

const ablaeufe = "/api/config/config_entries/flow"

// ablauf reads one answer; a flow that is over is ErrNotFound.
func (c *Client) ablauf(ctx context.Context, art, pfad string, was any) (Ablauf, error) {
	var a Ablauf
	hc := c.http()
	if hc == defaultHTTP { // it may try the device first, for up to 20 seconds
		hc = &http.Client{Timeout: 45 * time.Second}
	}
	err := c.doMit(ctx, hc, art, pfad, nil, was, &a)
	var he *Error
	if errors.As(err, &he) && he.Status == http.StatusNotFound {
		err = ErrNotFound
	}
	return a, err
}

// Einrichten starts setting up dienst.
func (c *Client) Einrichten(ctx context.Context, dienst string) (Ablauf, error) {
	return c.ablauf(ctx, "POST", ablaeufe, map[string]any{"handler": dienst, "show_advanced_options": false})
}

// Ablauf is where it stands.
func (c *Client) Ablauf(ctx context.Context, id string) (Ablauf, error) {
	return c.ablauf(ctx, "GET", ablaeufe+"/"+url.PathEscape(id), nil)
}

// Weiter answers the step that is open.
func (c *Client) Weiter(ctx context.Context, id string, was map[string]any) (Ablauf, error) {
	return c.ablauf(ctx, "POST", ablaeufe+"/"+url.PathEscape(id), was)
}

// Abbrechen ends it.
func (c *Client) Abbrechen(ctx context.Context, id string) error {
	return c.do(ctx, "DELETE", ablaeufe+"/"+url.PathEscape(id), nil, nil, nil)
}

// Fund is something Home Assistant found in the network by itself.
type Fund struct {
	ID, Dienst, Name string
}

// Gefunden is what waits for a yes: found, neither set up nor refused.
func (c *Client) Gefunden(ctx context.Context) ([]Fund, error) {
	var l []struct {
		ID      string `json:"flow_id"`
		Dienst  string `json:"handler"`
		Context struct {
			Source string         `json:"source"`
			Titel  map[string]any `json:"title_placeholders"`
		} `json:"context"`
	}
	if err := c.command(ctx, map[string]any{"type": "config_entries/flow/progress"}, &l); err != nil {
		return nil, err
	}
	out := []Fund{}
	for _, f := range l {
		if slices.Contains([]string{"user", "reauth", "reconfigure", "import", "ignore"}, f.Context.Source) {
			continue
		}
		name, _ := f.Context.Titel["name"].(string)
		out = append(out, Fund{f.ID, f.Dienst, name})
	}
	return out, nil
}

// Ablehnen hides a find for good; Home Assistant lists it under „Ignoriert“.
func (c *Client) Ablehnen(ctx context.Context, id, name string) error {
	return c.command(ctx, map[string]any{"type": "config_entries/ignore_flow", "flow_id": id, "title": name}, nil)
}

// Eintrag is an integration that is set up.
type Eintrag struct {
	Stand string `json:"state"` // loaded, setup_retry, …
}

// Eintraege are dienst's.
func (c *Client) Eintraege(ctx context.Context, dienst string) ([]Eintrag, error) {
	var l []Eintrag
	err := c.do(ctx, "GET", "/api/config/config_entries/entry", url.Values{"domain": {dienst}}, nil, &l)
	return l, err
}

// Da is something the house has already: a device, or an integration without one.
type Da struct {
	Namen   []string // the one somebody gave it first
	Raum    string   // its id
	Dienste []string // what it is connected by
}

// Vorhandenes is what is set up, neither refused nor switched off.
func (c *Client) Vorhandenes(ctx context.Context) ([]Da, error) {
	var wege []struct {
		ID     string  `json:"entry_id"`
		Dienst string  `json:"domain"`
		Titel  string  `json:"title"`
		Source string  `json:"source"`
		Aus    *string `json:"disabled_by"`
	}
	if err := c.do(ctx, "GET", "/api/config/config_entries/entry", nil, nil, &wege); err != nil {
		return nil, err
	}
	out, dienst := []Da{}, map[string]string{}
	for _, w := range wege {
		if w.Source != "ignore" && w.Aus == nil {
			dienst[w.ID] = w.Dienst
			out = append(out, Da{Namen: []string{w.Titel}, Dienste: []string{w.Dienst}})
		}
	}
	var l []struct {
		Raum   string   `json:"area_id"`
		Aus    *string  `json:"disabled_by"`
		Name   string   `json:"name"`
		Eigen  string   `json:"name_by_user"`
		Modell string   `json:"model"`
		Wege   []string `json:"config_entries"`
	}
	if err := c.command(ctx, map[string]any{"type": "config/device_registry/list"}, &l); err != nil {
		return nil, err
	}
	for _, d := range l {
		g := Da{Raum: d.Raum}
		for _, n := range []string{d.Eigen, d.Name, d.Modell} {
			if n != "" {
				g.Namen = append(g.Namen, n)
			}
		}
		for _, w := range d.Wege {
			if dienst[w] != "" {
				g.Dienste = append(g.Dienste, dienst[w])
			}
		}
		if d.Aus == nil && len(g.Namen) > 0 && len(g.Dienste) > 0 {
			out = append(out, g)
		}
	}
	return out, nil
}

// Neuling is a device that stands in no room.
type Neuling struct {
	ID, Name, Modell string
}

// OhneRaum are the devices without a room: not services, and none switched off.
func (c *Client) OhneRaum(ctx context.Context) ([]Neuling, error) {
	var l []struct {
		ID         string  `json:"id"`
		Raum       *string `json:"area_id"`
		Aus        *string `json:"disabled_by"`
		Art        *string `json:"entry_type"`
		Name       string  `json:"name"`
		Eigen      string  `json:"name_by_user"`
		Hersteller string  `json:"manufacturer"`
		Modell     string  `json:"model"`
	}
	if err := c.command(ctx, map[string]any{"type": "config/device_registry/list"}, &l); err != nil {
		return nil, err
	}
	out := []Neuling{}
	for _, d := range l {
		if d.Raum != nil && *d.Raum != "" || d.Aus != nil || d.Art != nil {
			continue
		}
		name := d.Eigen
		if name == "" {
			name = d.Name
		}
		if !strings.HasPrefix(d.Modell, d.Hersteller) { // not „Homes Homes-App“
			d.Modell = strings.TrimSpace(d.Hersteller + " " + d.Modell)
		}
		out = append(out, Neuling{d.ID, name, d.Modell})
	}
	return out, nil
}

// Benennen gives a device its name; InRaum puts it in its room.
func (c *Client) Benennen(ctx context.Context, id, name string) error {
	return c.command(ctx, map[string]any{"type": "config/device_registry/update", "device_id": id, "name_by_user": name}, nil)
}

// Raeume are the rooms, by id; one without any device too.
func (c *Client) Raeume(ctx context.Context) (map[string]string, error) {
	var l []struct {
		ID   string `json:"area_id"`
		Name string `json:"name"`
	}
	err := c.command(ctx, map[string]any{"type": "config/area_registry/list"}, &l)
	out := map[string]string{}
	for _, r := range l {
		out[r.ID] = r.Name
	}
	return out, err
}

// NeuerRaum makes a room and is its id.
func (c *Client) NeuerRaum(ctx context.Context, name string) (string, error) {
	var out struct {
		ID string `json:"area_id"`
	}
	if err := c.command(ctx, map[string]any{"type": "config/area_registry/create", "name": name}, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}
