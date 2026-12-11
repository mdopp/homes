package laib_test

import (
	"context"
	"testing"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
)

// A service's check says per login whether it has seen that person's app
// (laib docs/DATA.md, flow 40): a login in „gesehen“ is yes, one missing is
// no; a status without the field was not measured and is an error, never a
// no; a status of another service tells nothing of this one.
func TestGesehen(t *testing.T) {
	fake := laibfake.New()
	srv := fake.Server()
	defer srv.Close()
	c := &laib.Client{URL: srv.URL, Token: "t"}
	ctx := context.Background()
	fake.Status("immich", `{"gesehen":{"anna":"2026-11-04","ben":""}}`)
	fake.Status("vaultwarden", `{"gesehen":{}}`)
	fake.Status("bote", `{"andere":1}`)
	for _, tc := range []struct {
		service, person string
		want, fails     bool
	}{
		{"immich", "anna", true, false},
		{"immich", "ben", true, false}, // a day not noted is still a yes
		{"immich", "clara", false, false},
		{"vaultwarden", "anna", false, false},
		{"bote", "anna", false, true},     // not measured
		{"jellyfin", "anna", false, true}, // no status at all
	} {
		got, err := c.GesehenVon(tc.service)(ctx, tc.person)
		if got != tc.want || (err != nil) != tc.fails {
			t.Errorf("%s %s: %v, %v; want %v, error %v", tc.service, tc.person, got, err, tc.want, tc.fails)
		}
	}
}
