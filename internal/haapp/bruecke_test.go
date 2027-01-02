package haapp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTheExtensionsDoor(t *testing.T) {
	var da *http.Request
	b := Bruecke{Key: "schluessel", Secret: "geheim", Menue: []Punkt{{Pfad: "hoeren", Name: "Hören"}}, Paket: []byte("paket"),
		Weiter: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { da = r })}
	frag := func(b Bruecke, pfad string, kopf ...string) *httptest.ResponseRecorder {
		da = nil
		r := httptest.NewRequest("GET", pfad, nil)
		r.Header.Set(bruecke, "schluessel")
		for i := 0; i < len(kopf); i += 2 {
			r.Header.Set(kopf[i], kopf[i+1])
		}
		w := httptest.NewRecorder()
		b.ServeHTTP(w, r)
		return w
	}
	if w := frag(b, "/bereit"); w.Code != 200 || !strings.Contains(w.Body.String(), `"pfad":"hoeren"`) || da != nil {
		t.Error("ready:", w.Code, w.Body)
	}
	if w := frag(b, "/integration.tar.gz"); w.Body.String() != "paket" {
		t.Error("the extension:", w.Body)
	}
	for _, k := range []string{"", "falsch"} {
		for _, p := range []string{"/", "/bereit", "/integration.tar.gz"} {
			if w := frag(b, p, bruecke, k); w.Code != http.StatusForbidden || da != nil {
				t.Errorf("key %q, %s: %d", k, p, w.Code)
			}
		}
	}
	if w := frag(Bruecke{Weiter: b.Weiter}, "/", bruecke, ""); w.Code != http.StatusForbidden {
		t.Error("no key set lets somebody in")
	}
	frag(b, "/napi/../napi/einkauf", "X-Remote-User-Name", "anna", "X-Remote-User-Groups", "system-users,"+Admins, "Remote-User", "ben", "X-Forwarded-For", "192.168.1.9", "X-Forwarded-Host", "ha.test")
	if h := da.Header; h.Get("Remote-User") != "anna" || h.Get("Remote-Groups") != "admins" || h.Get("X-Homes-Proxy") != "geheim" || h.Get(bruecke) != "" || h.Get("X-Forwarded-For") != "192.168.1.9" || da.Host != "ha.test" || da.URL.Path != Pfad+"/napi/einkauf" {
		t.Error(da.Host, da.URL, h)
	}
	for _, von := range []string{"", "127.0.0.1", "203.0.113.5", "203.0.113.5, 192.168.1.9", "172.30.33.4"} {
		if frag(b, "/", "X-Remote-User-Name", "anna", "X-Forwarded-For", von); da.Header.Get("X-Forwarded-For") != "" {
			t.Errorf("%q counts as home", von)
		}
	}
	// beside Home Assistant its names and admins say nothing
	fremd := 0
	b.Wer = func(id, _ string) string { return map[string]string{"id-a": "anna"}[id] }
	b.Fremd = http.HandlerFunc(func(http.ResponseWriter, *http.Request) { fremd++ })
	if frag(b, "/", "X-Remote-User-Name", "anna", "X-Remote-User-Id", "id-b"); da != nil || fremd != 1 {
		t.Error("taken by the name")
	}
	if frag(b, "/", "X-Remote-User-Name", "ben", "X-Remote-User-Id", "id-a", "X-Remote-User-Groups", Admins); da.Header.Get("Remote-User") != "anna" || da.Header.Get("Remote-Groups") != "" {
		t.Error(da.Header)
	}
}
