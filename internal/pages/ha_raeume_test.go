package pages

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/modul"
)

// Home Assistant's „Zuhause“ switches lamps, blinds and sockets at home, and
// nothing from outside; no door, garage or lock from anywhere.
func TestRoomsInHomeAssistantsMenuSwitchAtHomeOnly(t *testing.T) {
	fake, cfg, _ := gastHaus(t)
	mux := http.NewServeMux()
	mux.Handle(haapp.Pfad+"/raeume", Bewacht("g", nil, modul.Route{Klasse: modul.Person, Handler: HARaeume(cfg)}))
	tuer := haapp.Bruecke{Key: "k", Secret: "g", Wer: func(string, string) string { return "anna" }, Weiter: mux}
	frag := func(art, von, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(art, "http://homes:8653/raeume", strings.NewReader(body))
		for k, v := range map[string]string{"X-Homes-Schluessel": "k", "X-Remote-User-Id": "id-a", "X-Forwarded-For": von, "X-Forwarded-Host": "ha.test", "Origin": "http://ha.test"} {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		tuer.ServeHTTP(w, r)
		return w
	}
	const hier, weg = "192.168.1.5", "203.0.113.9"
	const an = `{"id":"light.flur","tun":"light.turn_on"}`
	if w := frag("GET", hier, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "light.flur") || !strings.Contains(w.Body.String(), `"daheim":true`) || strings.Contains(w.Body.String(), "lock.") || strings.Contains(w.Body.String(), "media_player.") {
		t.Error("the rooms:", w.Code, w.Body)
	}
	if w := frag("GET", weg, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"daheim":false`) {
		t.Error("the rooms from outside:", w.Code, w.Body)
	}
	for _, von := range []string{weg, "", "127.0.0.1", weg + ", " + hier} {
		if w := frag("POST", von, an); w.Code != http.StatusConflict || len(fake.Calls()) != 0 {
			t.Errorf("from %q: %d, switched %d", von, w.Code, len(fake.Calls()))
		}
	}
	for _, tun := range []string{`{"id":"lock.haustuer","tun":"lock.unlock"}`, `{"id":"cover.garage","tun":"cover.open_cover"}`, `{"id":"light.bad","tun":"light.turn_on","data":{"area_id":"flur"}}`, `{"id":"light.flur","tun":"cover.open_cover"}`, `{`} {
		if w := frag("POST", hier, tun); w.Code < 400 || len(fake.Calls()) != 0 {
			t.Errorf("%s: %d, switched %d", tun, w.Code, len(fake.Calls()))
		}
	}
	if w := frag("POST", hier, an); w.Code != 200 || len(fake.Calls()) != 1 {
		t.Error("at home:", w.Code, w.Body)
	}
}
