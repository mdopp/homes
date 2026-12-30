package podcasts

import (
	"net/url"
	"testing"
)

// Jeder Vorschlag hat alles, was die Auswahl zeigt, und keiner steht zweimal da.
func TestVorschlaegeFuerKinder(t *testing.T) {
	da := map[string]bool{}
	for _, v := range FuerKinder() {
		u, err := url.Parse(v.Feed)
		if err != nil || u.Scheme != "https" || v.Titel == "" || v.Von == "" || v.Was == "" || da[v.Feed] || da[v.Titel] {
			t.Errorf("%+v", v)
		}
		da[v.Feed], da[v.Titel] = true, true
	}
	if len(da) == 0 {
		t.Error("none")
	}
}
