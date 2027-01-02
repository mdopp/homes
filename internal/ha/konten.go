package ha

import (
	"cmp"
	"context"
	"slices"
)

// Konto is an account of Home Assistant a person signs in with.
type Konto struct {
	Login string // as the Supervisor names it to an app
	Name  string
	Admin bool
}

// Konten are the accounts of people: none that Home Assistant made for
// itself, none switched off.
func (c *Client) Konten(ctx context.Context) ([]Konto, error) {
	var l []struct {
		ID       string   `json:"id"`
		Username string   `json:"username"`
		Name     string   `json:"name"`
		Owner    bool     `json:"is_owner"`
		Active   bool     `json:"is_active"`
		System   bool     `json:"system_generated"`
		Groups   []string `json:"group_ids"`
	}
	if err := c.command(ctx, map[string]any{"type": "config/auth/list"}, &l); err != nil {
		return nil, err
	}
	var out []Konto
	for _, k := range l {
		if k.Active && !k.System {
			login := cmp.Or(k.Username, k.ID)
			out = append(out, Konto{login, cmp.Or(k.Name, login), k.Owner || slices.Contains(k.Groups, "system-admin")})
		}
	}
	return out, nil
}
