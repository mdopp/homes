package pages

import (
	"net/http/httptest"
	"testing"
)

// The head is large from outside Homes and small from one of its own pages;
// the area's sign has the area's colour.
func TestKopfGrossVonAussen(t *testing.T) {
	r := httptest.NewRequest("GET", "http://www.box.test/dokumente/suche?q=x", nil)
	mustContain(t, zurueckZuStart(r), `<header class="head large">`, "Homes</span>", `class="sign paper"`)
	r.Header.Set("Referer", "http://www.box.test/start")
	mustNotContain(t, zurueckZuStart(r), "large", "class=home")
	r.Header.Set("Referer", "https://anderswo.test/")
	mustContain(t, zurueckZuStart(r), "head large")
}
