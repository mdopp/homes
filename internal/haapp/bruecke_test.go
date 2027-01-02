package haapp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The integration's door lets in only who shows the key, and then takes the
// person from it, never from what a browser says about itself.
func TestTheBridge(t *testing.T) {
	var kopf http.Header
	var pfad string
	h := Bruecke("der-schluessel", "geheim", []Punkt{{Pfad: "hoeren", Name: "Hören"}}, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { kopf, pfad = r.Header, r.URL.Path }))
	frag := func(key string) int {
		kopf = nil
		r := httptest.NewRequest("GET", "/napi/einkauf", nil)
		r.Header.Set("X-Homes-Schluessel", key)
		r.Header.Set("Remote-User", "anna")
		r.Header.Set("Remote-Groups", "admins")
		r.Header.Set("X-Remote-User-Name", "ben")
		r.Header.Set("X-Remote-User-Groups", "system-users")
		r.Header.Set("X-Forwarded-For", "192.168.1.20")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for _, k := range []string{"", "falsch", "der-schluesse"} {
		if c := frag(k); c != http.StatusForbidden || kopf != nil {
			t.Errorf("%q: %d", k, c)
		}
	}
	if frag("der-schluessel") != 200 || kopf.Get("Remote-User") != "ben" || kopf.Get("Remote-Groups") != "" || kopf.Get("X-Homes-Proxy") != "geheim" ||
		kopf.Get("X-Homes-Schluessel") != "" || kopf.Get("X-Forwarded-For") != "192.168.1.20" || pfad != Pfad+"/napi/einkauf" {
		t.Error(pfad, kopf)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/bereit", nil)
	r.Header.Set("X-Homes-Schluessel", "der-schluessel")
	if h.ServeHTTP(w, r); w.Code != 200 || !strings.Contains(w.Body.String(), `"pfad":"hoeren"`) {
		t.Error("ready:", w.Code)
	}
	w = httptest.NewRecorder()
	Bruecke("", "geheim", nil, h).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != http.StatusForbidden {
		t.Error("open without a key:", w.Code)
	}
}
