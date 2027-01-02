package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/modul"
)

// The panel of Home Assistant asks as the signed-in person, only what haNapi
// lists, the guests only for an admin; under Laib none of it is there.
func TestThePanelReachesWhatItsPagesNeedAndNoMore(t *testing.T) {
	s := leafSite(t)
	s.proxySecret = "g"
	var err error
	if s.anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	frag := func(h http.Handler, art, pfad, wer, gruppen, von string) int {
		r := httptest.NewRequest(art, "http://ha.test"+haapp.Pfad+pfad, strings.NewReader("{}"))
		r.Header.Set("X-Homes-Proxy", "g")
		r.Header.Set("Remote-User", wer)
		r.Header.Set("Remote-Groups", gruppen)
		r.Header.Set("Origin", von)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	s.napi.Einrichtung.Admins = einrichten.OpenAdmins(t.TempDir())
	laib := routes(s)
	for _, p := range []string{"", "/wer", "/displays", "/napi/einkauf"} {
		if c := frag(laib, "GET", p, "anna", "admins", ""); c != http.StatusNotFound {
			t.Errorf("under Laib %q answers %d", p, c)
		}
	}
	s.alsApp = true
	s.haAusweis = haPersonen(true, nil, &s.napi)
	s.haMenschen = haMenschen(true, t.TempDir())
	h := routes(s)
	const hier = "http://ha.test"
	for _, f := range []struct {
		art, pfad, gruppen, von string
		soll                    int
	}{
		{"GET", "", "", "", 200},
		{"GET", "/napi/einkauf", "", "", 200},
		{"GET", "/napi/hoeren/podcasts", "", "", 200},
		{"POST", "/napi/einkauf", "", hier, 200},
		{"POST", "/napi/einkauf", "", "http://boese.test", 403},
		{"GET", "/napi/gaeste", "", "", 403},
		{"GET", "/napi/gaeste", "admins", "", 200},
		{"GET", "/anzeigen", "", "", 303},
		{"GET", "/napi/kann", "admins", "", 404},
		{"POST", "/napi/ha/call", "admins", hier, 404},
	} {
		if c := frag(h, f.art, f.pfad, "anna", f.gruppen, f.von); c != f.soll {
			t.Errorf("%s %s as %q from %q: %d, want %d", f.art, f.pfad, f.gruppen, f.von, c, f.soll)
		}
	}
	// no upload folder there: Home Assistant's app only finds documents
	s.napi.UploadDir = ""
	h = routes(s)
	for _, m := range haNapi {
		if art, pfad, _ := strings.Cut(m, " "); art == "GET" && !strings.Contains(pfad, "{") && !strings.HasPrefix(pfad, "/napi/hoeren/musik") { // music has its tile only with a Jellyfin
			if c := frag(h, art, pfad, "anna", "admins", ""); c == 404 {
				t.Errorf("the panel asks for %s, and it is not there", pfad)
			}
		}
	}
	// a child gets their own parts and is refused every other, one by one
	if err := s.haMenschen.Setzen("", "kim", "Kim", haapp.Kind, nil); err != nil {
		t.Fatal(err)
	}
	h = routes(s)
	eigene := []string{"GET ", "GET /raeume", "POST /raeume", "GET /folgen"}
	for _, r := range haRouten(s, familyOf(s)) {
		art, pfad, _ := strings.Cut(r.Muster, " ")
		pfad, ok := strings.CutPrefix(pfad, haapp.Pfad)
		if !ok || r.Klasse != modul.Person {
			continue
		}
		soll := slices.Contains(eigene, art+" "+pfad) || strings.HasPrefix(pfad, "/napi/einkauf") || strings.HasPrefix(pfad, "/napi/hoeren/")
		if c := frag(h, art, strings.NewReplacer("{", "", "}", "").Replace(pfad), "kim", "", hier); (c != 403) != soll {
			t.Errorf("%s for a child: %d", r.Muster, c)
		}
	}
	if c := frag(h, "GET", "/napi/einkauf", "", "", ""); c != 403 {
		t.Errorf("nobody signed in: %d", c)
	}
}

// What an assistant may do is behind the key alone, and only on its own door.
func TestTheAssistantComesInWithItsKeyOnly(t *testing.T) {
	s := leafSite(t)
	s.alsApp, s.proxySecret, s.hh.Token = true, "g", "k"
	h := haapp.NurAssistent(routes(s))
	for key, soll := range map[string]int{"k": 200, "": 401, "g": 401} {
		r := httptest.NewRequest("POST", "http://homes:8098"+haapp.AssistentPfad, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		r.Header.Set("Authorization", "Bearer "+key)
		w := httptest.NewRecorder()
		if h.ServeHTTP(w, r); w.Code != soll || (soll == 200) != strings.Contains(w.Body.String(), `"tools"`) {
			t.Errorf("%q: %d %.200s", key, w.Code, w.Body)
		}
	}
}
