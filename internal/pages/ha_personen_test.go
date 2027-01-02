package pages

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/modul"
)

type haHausTest struct {
	t    *testing.T
	m    *haapp.Menschen
	tuer http.Handler
	haus http.Handler
}

func haHaus(t *testing.T) (haHausTest, func() []string) {
	fake, cfg, _ := gastHaus(t)
	m := haapp.MenschenIn(t.TempDir())
	mux := http.NewServeMux()
	for muster, r := range map[string]modul.Route{
		"GET /ha-app":            {Klasse: modul.Person, Handler: HAPerson(cfg, m, HAAlltag(map[string]bool{"#raeume": true, "#fragen": true}))},
		"/ha-app/raeume":         {Klasse: modul.Person, Handler: HAPerson(cfg, m, HARaeume(cfg))},
		"GET /ha-app/wer":        {Klasse: modul.Person, Handler: HAPerson(cfg, m, HAWer(cfg))},
		"POST /ha-app/fragen":    {Klasse: modul.Person, Handler: HAPerson(cfg, m, HAFragen(cfg))},
		"/ha-app/personen":       {Klasse: modul.Admin, Handler: HAPersonen(cfg, m)},
		"GET /ha-app/napi/jetzt": {Klasse: modul.Person, Handler: HAPerson(cfg, m, http.NotFoundHandler())},
	} {
		mux.Handle(muster, Bewacht("g", nil, r))
	}
	geschaltet := func() (out []string) {
		for _, c := range fake.Calls() {
			out = append(out, c.Service)
		}
		return out
	}
	return haHausTest{t, m, haapp.Tuer("g", mux), haapp.Haus("g", m, mux)}, geschaltet
}

// konto asks the panel as an account of Home Assistant, from the address von.
func (h haHausTest) konto(wer, gruppen, von, art, pfad, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(art, "http://ha.test"+pfad, strings.NewReader(body))
	r.RemoteAddr = "172.30.32.2:1"
	r.Header.Set("Origin", "http://ha.test")
	r.Header.Set("X-Remote-User-Name", wer)
	r.Header.Set("X-Remote-User-Groups", gruppen)
	r.Header.Set("X-Forwarded-For", von)
	w := httptest.NewRecorder()
	h.tuer.ServeHTTP(w, r)
	return w
}

// link asks the house's door with a cookie.
func (h haHausTest) link(keks *http.Cookie, von, art, pfad, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(art, "http://192.168.1.9:8650"+pfad, strings.NewReader(body))
	r.RemoteAddr = von + ":1"
	r.Header.Set("Origin", "http://192.168.1.9:8650")
	r.Header.Set("Remote-User", "anna") // nobody's word here
	r.Header.Set("Remote-Groups", "admins")
	if keks != nil {
		r.AddCookie(keks)
	}
	w := httptest.NewRecorder()
	h.haus.ServeHTTP(w, r)
	return w
}

const hier, weg = "192.168.1.5", "203.0.113.9"

func an(id string) string { return `{"id":"` + id + `","tun":"light.turn_on"}` }

// Each row of the table of rights, by an account of Home Assistant.
func TestWhoMaySwitchWhatAndFromWhere(t *testing.T) {
	h, geschaltet := haHaus(t)
	if err := h.m.Setzen("", "kim", "Kim", haapp.Kind, []string{"Bad"}); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		wer, gruppen, von, id string
		soll                  int
	}{
		{"anna", "system-admin", hier, "light.flur", 200}, {"anna", "system-admin", weg, "light.flur", 409},
		{"ben", "system-users", hier, "light.flur", 200}, {"ben", "system-users", weg, "light.flur", 409},
		{"kim", "system-users", hier, "light.bad", 200}, {"kim", "system-users", hier, "light.flur", 403}, {"kim", "system-users", weg, "light.bad", 409},
		{"kim", "system-admin", hier, "light.flur", 200}, // an admin of Home Assistant is one here
		{"kim", "system-users", hier, "light.gibtesnicht", 403},
	} {
		vorher := len(geschaltet())
		w := h.konto(x.wer, x.gruppen, x.von, "POST", "/raeume", an(x.id))
		if w.Code != x.soll || (len(geschaltet()) > vorher) != (x.soll == 200) {
			t.Errorf("%s (%s) from %s on %s: %d, want %d: %s", x.wer, x.gruppen, x.von, x.id, w.Code, x.soll, w.Body)
		}
	}
	for _, tun := range []string{`{"id":"lock.haustuer","tun":"lock.unlock"}`, `{"id":"cover.garage","tun":"cover.open_cover"}`, `{"id":"light.bad","tun":"light.turn_on","data":{"area_id":"flur"}}`} {
		vorher := len(geschaltet())
		for _, wer := range []string{"ben", "kim"} {
			if w := h.konto(wer, "", hier, "POST", "/raeume", tun); w.Code < 400 || len(geschaltet()) != vorher {
				t.Errorf("%s: %s: %d", wer, tun, w.Code)
			}
		}
	}
	if w := h.konto("ben", "", weg, "POST", "/fragen", `{"text":"Licht aus"}`); w.Code == 200 {
		t.Error("the assistant answers from outside, and it can switch")
	}
}

// A child's limit: the shopping list is open, a speaker by its room, a group
// of speakers and everything else not.
func TestAChildsLimit(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	darf := haGrenze(t.Context(), cfg, []string{"Küche"})
	for id, soll := range map[string]bool{"todo.einkauf": true, "media_player.radio": true, "light.kueche": true, "cover.kueche": true,
		"light.versteckt": false, "automation.kueche": false, "light.flur": false, "cover.garage": false, "lock.haustuer": false, "": false} {
		if darf(id) != soll {
			t.Errorf("%q: %v", id, !soll)
		}
	}
}

// What a child sees: their rooms, no one else's things, no page of the house.
func TestAChildSeesTheirOwn(t *testing.T) {
	h, _ := haHaus(t)
	h.m.Setzen("", "kim", "Kim", haapp.Kind, []string{"Bad"})
	sieht := func(wer string) (out []string) {
		var j struct{ Raeume []haRaum }
		json.Unmarshal(h.konto(wer, "", hier, "GET", "/raeume", "").Body.Bytes(), &j)
		for _, r := range j.Raeume {
			out = append(out, r.Name)
		}
		return out
	}
	if g := sieht("kim"); !slices.Equal(g, []string{"Bad"}) {
		t.Errorf("a child sees the rooms %v", g)
	}
	if g := sieht("ben"); !slices.Contains(g, "Flur") || !slices.Contains(g, "Küche") || slices.Contains(g, "Garage") {
		t.Errorf("the family sees the rooms %v", g)
	}
	for p, soll := range map[string]int{"/wer": 403, "/napi/jetzt": 403, "/": 200} {
		if w := h.konto("kim", "", hier, "GET", p, ""); w.Code != soll {
			t.Errorf("%s for a child: %d, want %d", p, w.Code, soll)
		}
	}
	kind, familie := h.konto("kim", "", hier, "GET", "/", "").Body.String(), h.konto("ben", "", hier, "GET", "/", "").Body.String()
	for _, k := range []string{"#wer", "#notizen", "#fragen", "#rezepte", "#personen"} {
		if strings.Contains(kind, `href="`+k+`"`) || strings.Contains(familie, `href="`+k+`"`) == (k == "#personen") {
			t.Errorf("the tile %s", k)
		}
	}
}

// Somebody without an account comes in by their link, at home only, and is
// out with a new link or when removed.
func TestAPersonWithALinkOfTheirOwn(t *testing.T) {
	h, _ := haHaus(t)
	tun := func(gruppen, body string) (j struct {
		Link, QR string
		Leute    []haMensch
	}, code int) {
		w := h.konto("anna", gruppen, hier, "POST", "/personen", body)
		json.Unmarshal(w.Body.Bytes(), &j)
		return j, w.Code
	}
	const neu = `{"tun":"neu","name":"Mia","art":"kind","raeume":["Bad"],"wo":"ha.test"}`
	if _, c := tun("", neu); c != 403 {
		t.Errorf("no admin lets somebody in: %d", c)
	}
	j, c := tun("system-admin", neu)
	pfad, ok := strings.CutPrefix(j.Link, "http://ha.test:8650")
	if c != 200 || !ok || !strings.HasPrefix(j.QR, "data:image/png;base64,") || len(j.Leute) != 3 || j.Leute[2].Name != "Mia" {
		t.Fatalf("%d %+v", c, j)
	}
	if w := h.link(nil, weg, "GET", pfad, ""); w.Code != 403 || len(w.Result().Cookies()) != 0 {
		t.Errorf("the link from outside: %d", w.Code)
	}
	w := h.link(nil, hier, "GET", pfad, "")
	if w.Code != 303 || w.Header().Get("Location") != haapp.IchPfad || len(w.Result().Cookies()) != 1 {
		t.Fatal(w.Code, w.Header())
	}
	keks := w.Result().Cookies()[0]
	if !keks.HttpOnly || keks.SameSite != http.SameSiteStrictMode || keks.Path != haapp.IchPfad {
		t.Errorf("the cookie: %+v", keks)
	}
	for _, x := range []struct {
		keks      *http.Cookie
		von, art  string
		pfad, was string
		soll      int
	}{
		{keks, hier, "GET", "/ich/", "", 200}, {keks, weg, "GET", "/ich/", "", 403}, {nil, hier, "GET", "/ich/", "", 401}, {nil, hier, "GET", "/ich/raeume", "", 401},
		{keks, hier, "POST", "/ich/raeume", an("light.bad"), 200}, {keks, hier, "POST", "/ich/raeume", an("light.flur"), 403},
		{keks, hier, "GET", "/ich/wer", "", 403}, {keks, hier, "GET", "/ich/personen", "", 303}, {keks, hier, "POST", "/ich/personen", neu, 403},
		{keks, hier, "GET", "/ha-app/raeume", "", 404}, {keks, hier, "GET", "/ich/../ha-app", "", 404},
	} {
		if w := h.link(x.keks, x.von, x.art, x.pfad, x.was); w.Code != x.soll {
			t.Errorf("%s %s from %s: %d, want %d: %.120s", x.art, x.pfad, x.von, w.Code, x.soll, w.Body)
		}
	}
	id := j.Leute[2].ID
	if j, c = tun("system-admin", `{"tun":"link","id":"`+id+`","wo":"ha.test"}`); c != 200 || j.Link == "" {
		t.Fatal(c)
	}
	if w := h.link(keks, hier, "GET", "/ich/raeume", ""); w.Code != 401 {
		t.Errorf("the old link still opens: %d", w.Code)
	}
	keks = h.link(nil, hier, "GET", strings.TrimPrefix(j.Link, "http://ha.test:8650"), "").Result().Cookies()[0]
	if w := h.link(keks, hier, "GET", "/ich/raeume", ""); w.Code != 200 {
		t.Errorf("the new one does not: %d", w.Code)
	}
	if _, c = tun("system-admin", `{"tun":"weg","id":"`+id+`"}`); c != 200 || h.link(keks, hier, "GET", "/ich/raeume", "").Code != 401 {
		t.Error("removed, and still in")
	}
	for _, b := range []string{`{"tun":"setzen","konto":"anna","art":"kind"}`, `{"tun":"setzen","konto":"niemand","art":"kind"}`, `{"tun":"setzen","konto":"ben","art":"admin"}`,
		`{"tun":"setzen","konto":"ben","art":"kind","raeume":["Keller"]}`, `{"tun":"neu","name":" ","art":"kind","wo":"ha.test"}`} {
		if _, c := tun("system-admin", b); c != 400 {
			t.Errorf("%s: %d", b, c)
		}
	}
	if j, c = tun("system-admin", `{"tun":"setzen","konto":"ben","art":"kind","raeume":["Bad"]}`); c != 200 || j.Leute[1].Art != "kind" {
		t.Errorf("%d %+v", c, j.Leute)
	}
}
