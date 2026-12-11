package laib

import (
	"context"
	"encoding/json"
	"fmt"
)

// Gesehen is whether service's own check has seen the person's app signed in
// (owner 2026-12-11: „Homes darf sehen, ob deine Fotos-, Tresor- und
// Signal-Apps angemeldet sind“): `laib status <service>`'s field „gesehen“,
// {login: "JJJJ-MM-TT"} for each person with a phone app signed in to
// Immich, or who has written to the Bote (laib docs/DATA.md, flow 40;
// Vaultwarden has none: no second program reads its database, owner
// 2026-12-11). A login that is missing has none. A status without the field
// was not measured (LLDAP or the service silent): an error, so nothing is
// read from a check that did not look.
func (c *Client) Gesehen(ctx context.Context, service, person string) (bool, error) {
	_, own, err := c.ServiceStatus(ctx, service)
	if err != nil {
		return false, err
	}
	var st struct {
		Gesehen map[string]string `json:"gesehen"`
	}
	if len(own) == 0 || json.Unmarshal(own, &st) != nil || st.Gesehen == nil {
		return false, fmt.Errorf("laib status %s: nicht gemessen, wessen App angemeldet ist", service)
	}
	_, ok := st.Gesehen[person]
	return ok, nil
}

// GesehenVon is Gesehen for one service, the shape a module's setup check takes.
func (c *Client) GesehenVon(service string) func(context.Context, string) (bool, error) {
	return func(ctx context.Context, person string) (bool, error) { return c.Gesehen(ctx, service, person) }
}
