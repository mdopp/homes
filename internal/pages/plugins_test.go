package pages

import (
	"context"
	"testing"

	"github.com/mdopp/homes/internal/plugin"
)

// A plugin's entry (homes ADR 0003): its name, icon and link on Start, for the person whose instance it is, once it
// answered; nobody else, and nobody before it answered.
func TestPluginEintragOnlyForItsPerson(t *testing.T) {
	answer := fragen362
	anna, _ := archiv362(t, false, &answer)
	cfg := StartConfig{Plugins: plugin.Open([]plugin.Instance{anna}, "")}
	for _, c := range []struct {
		person string
		sees   bool
	}{{"anna", false}, {"ben", false}} { // not answered yet: no entry
		_, body, _ := familyPageAs(t, Start, cfg, "GET", "/start", c.person, "family")
		mustNotContain(t, body, "archiv.box.test")
	}
	cfg.Plugins.Lesen(context.Background(), "anna")
	_, body, _ := familyPageAs(t, Start, cfg, "GET", "/start", "anna", "family")
	mustContain(t, body, `href="https://archiv.box.test/tresor"`, ">Archiv<")
	_, body, _ = familyPageAs(t, Start, cfg, "GET", "/start", "ben", "family")
	mustNotContain(t, body, "archiv.box.test", ">Archiv<")
}
