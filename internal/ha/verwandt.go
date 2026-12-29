package ha

import (
	"context"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// What HA relates to a thing, and an image entity's picture: a device's
// page on Homes shows the automations that use it, the Automationen page
// groups them by room, a robot vacuum's page shows its map.

// Bezug is one thing to ask search/related about: its kind (entity,
// device, automation, area) and its id (an entity id, a device's id).
type Bezug struct{ Art, ID string }

// Verwandte are what HA relates to one Bezug, by kind: "automation" (the
// automations' entity ids that use it in a trigger, a condition or an
// action), "entity", "device", "area" (ids).
type Verwandte map[string][]string

// Verwandt asks HA's search/related (HA's own „Verwandt“, an
// administrator's, as Homes' HA user is) for each of bs over one
// connection, in their order.
func (c *Client) Verwandt(ctx context.Context, bs ...Bezug) ([]Verwandte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	w, err := c.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer w.close()
	defer w.closeOn(ctx)()
	out := make([]Verwandte, 0, len(bs))
	for _, b := range bs {
		id, err := w.send(map[string]any{"type": "search/related", "item_type": b.Art, "item_id": b.ID})
		if err != nil {
			return nil, err
		}
		v := Verwandte{}
		if err := w.result(id, &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// maxBild is the most of an image entity's picture Homes reads.
const maxBild = 5 << 20

// Bild is an image entity's picture as HA serves it (GET
// /api/image_proxy/<entity>, with the token as every call), and its
// content type; an image/… type only. ErrNotFound for an entity HA has no
// picture of.
func (c *Client) Bild(ctx context.Context, entityID string) ([]byte, string, error) {
	return c.bild(ctx, "image_proxy", entityID)
}

// Cover is the picture of what plays on a speaker, the same way.
func (c *Client) Cover(ctx context.Context, entityID string) ([]byte, string, error) {
	return c.bild(ctx, "media_player_proxy", entityID)
}

func (c *Client) bild(ctx context.Context, wo, entityID string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(c.URL, "/")+"/api/"+wo+"/"+url.PathEscape(entityID), nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, "", ErrNotFound
	case resp.StatusCode >= 400:
		return nil, "", &Error{Status: resp.StatusCode, Detail: resp.Status}
	}
	typ, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || !strings.HasPrefix(typ, "image/") {
		return nil, "", &Error{Status: http.StatusBadGateway, Detail: "not an image: " + typ}
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBild+1))
	if err == nil && len(b) > maxBild {
		return nil, "", &Error{Status: http.StatusBadGateway, Detail: "picture too large"}
	}
	return b, typ, err
}
