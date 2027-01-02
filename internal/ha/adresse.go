package ha

import (
	"context"
	"encoding/json"
	"net/netip"
	"strings"
	"time"
)

// Adresse is where the device that announces itself in the network as name is, "" when it is not heard of.
func (c *Client) Adresse(ctx context.Context, name string) string {
	ctx, ab := context.WithTimeout(ctx, 4*time.Second)
	defer ab()
	w, err := c.dial(ctx)
	if err != nil || name == "" {
		return ""
	}
	defer w.close()
	defer w.closeOn(ctx)()
	if _, err := w.send(map[string]any{"type": "zeroconf/subscribe_discovery"}); err != nil {
		return ""
	}
	for {
		var m struct {
			Type  string          `json:"type"`
			Gut   *bool           `json:"success"`
			Event json.RawMessage `json:"event"`
		}
		if w.readJSON(&m) != nil || m.Gut != nil && !*m.Gut {
			return ""
		}
		var e struct {
			Add []struct {
				Name string   `json:"name"`
				Wo   []string `json:"ip_addresses"`
			} `json:"add"`
		}
		json.Unmarshal(m.Event, &e)
		for _, d := range e.Add {
			for _, wo := range d.Wo {
				if ip, err := netip.ParseAddr(wo); err == nil && ip.Is4() && ip.IsPrivate() && strings.HasPrefix(d.Name, name+".") {
					return wo
				}
			}
		}
	}
}
