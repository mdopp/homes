package pages

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/appversion"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/jellyfin"
)

// gastFrageAPI asks below the link as the app does: the value in the header,
// no cookie.
type gastFrageAPI struct {
	t     *testing.T
	h     http.HandlerFunc
	token string
	wert  string
	ip    string
}

func (g gastFrageAPI) frag(method, weg, body string) (int, map[string]any, *httptest.ResponseRecorder) {
	g.t.Helper()
	req := httptest.NewRequest(method, GastPrefix+g.token+weg, strings.NewReader(body))
	req.Header.Set("X-Forwarded-For", g.ip)
	req.Header.Set("Accept-Language", "de")
	if g.wert != "" {
		req.Header.Set("Authorization", "Bearer "+g.wert)
	}
	rec := httptest.NewRecorder()
	g.h.ServeHTTP(rec, req)
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec
}

// gastAppHaus is gastMitMusik with songs, for the app.
func gastAppHaus(t *testing.T, musik gast.Musik) (*hafake.HA, *StartConfig, gastFrageAPI, string) {
	t.Helper()
	fake, cfg, token, nord := gastMitMusik(t, musik)
	fake.ApplyCalls(true)
	m := cfg.GastMusik
	m.Lieder = func(_ context.Context, ids []string) (out []jellyfin.Stueck) {
		for _, id := range ids {
			out = append(out, jellyfin.Stueck{ID: id, Titel: "Lied " + id, Von: "Nordlicht", AlbumID: "a" + id, Dauer: 200, Mal: 7, Zuletzt: 1, Herz: true})
		}
		return out
	}
	m.Bild = func(_ context.Context, album string) ([]byte, error) { return []byte("bild von " + album), nil }
	m.Welle = func(context.Context, string) ([]byte, error) { return []byte{10, 100}, nil }
	m.Text = func(context.Context, string) ([]jellyfin.Zeile, error) { return []jellyfin.Zeile{{Text: "La"}}, nil }
	m.Ton = func(_ context.Context, id string, _ bool, bereich string) (*http.Response, error) {
		rec := httptest.NewRecorder()
		rec.Header().Set("Content-Type", "audio/mpeg")
		if bereich != "" {
			rec.WriteHeader(http.StatusPartialContent)
		}
		rec.WriteString("ton von " + id)
		return rec.Result(), nil
	}
	cfg.Favorites = favoriten.Open(t.TempDir())
	_, wert, _ := strings.Cut(gastKekse[token], "=")
	return fake, &cfg, gastFrageAPI{t, Gast(cfg), token, wert, zuhauseIP}, nord
}

func ids(o map[string]any, liste string) (out []string) {
	for _, x := range o[liste].([]any) {
		m := x.(map[string]any)
		out = append(out, fmt.Sprint(m["entity_id"]))
	}
	return out
}

// Every route /napi has, by the golden list and by the source: whatever is not
// in gastWege is not there for a guest, and gastWege holds nothing else.
func TestGastHatNurSeineWege(t *testing.T) {
	_, _, g, _ := gastAppHaus(t, alleMusik)
	alle := map[string]bool{}
	raw, err := os.ReadFile("../../cmd/homes/testdata/routen_klassen.golden")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(raw), "\n") {
		if f := strings.Fields(l); len(f) >= 3 && strings.HasPrefix(f[2], "/napi/") {
			alle[f[1]+" "+f[2]] = true
		}
	}
	dateien, _ := filepath.Glob("../napi/*.go")
	muster := regexp.MustCompile(`"((?:GET|POST|PUT|PATCH|DELETE) /napi/[^"]+)"`)
	for _, d := range dateien {
		if strings.HasSuffix(d, "_test.go") {
			continue
		}
		src, _ := os.ReadFile(d)
		for _, m := range muster.FindAllStringSubmatch(string(src), -1) {
			alle[m[1]] = true
		}
	}
	if len(alle) < 90 || !alle["GET /napi/hoeren/musik/lied/{id}"] {
		t.Fatalf("only %d routes found", len(alle))
	}
	erlaubt := []string{"GET /napi/assistent", "GET /napi/start", "GET /napi/kann", "GET /napi/jetzt", "GET /napi/box/home", "GET /napi/portal/favorites", "GET /napi/portal/state",
		"GET /napi/geraete", "POST /napi/geraete", "POST /napi/ha/call", "GET /napi/hoeren/podcasts", "GET /napi/hoeren/radio", "GET /napi/hoeren/ueber", "GET /napi/hoeren/lautsprecher", "POST /napi/hoeren/lautsprecher",
		"POST /napi/hoeren/lautsprecher/steuern", "POST /napi/hoeren/lautsprecher/holen", "GET /napi/hoeren/musik", "GET /napi/hoeren/musik/lied/{id}", "GET /napi/hoeren/musik/bild/{id}",
		"GET /napi/hoeren/musik/welle/{id}", "GET /napi/hoeren/musik/text/{id}", "GET /napi/hoeren/musik/lautsprecher", "POST /napi/hoeren/musik/lautsprecher",
		"POST /napi/hoeren/musik/lautsprecher/steuern", "POST /napi/hoeren/musik/playlist"}
	freund := []string{"GET /napi/dateien", "GET /napi/dateien/{name}", "PUT /napi/dateien/{name}", "DELETE /napi/dateien/{name}", "GET /napi/fotos"} // ADR 0012: no guest's
	for m := range gastWege {
		if slices.Contains(freund, m) {
			method, weg, _ := strings.Cut(m, " ")
			if code, _, rec := g.frag(method, strings.Replace(weg, "{name}", "x", 1), "{}"); code != http.StatusNotFound {
				t.Errorf("%s for a guest: %d %s", m, code, rec.Body)
			}
			continue
		}
		if !slices.Contains(erlaubt, m) {
			t.Errorf("a new way for guests, not agreed here: %s", m)
		}
		if !alle[m] {
			t.Errorf("%s is no route of the app's", m)
		}
	}
	platz := regexp.MustCompile(`\{[^}]+\}`)
	n := 0
	for m := range alle {
		if slices.Contains(erlaubt, m) {
			continue
		}
		method, weg, _ := strings.Cut(m, " ")
		code, o, rec := g.frag(method, platz.ReplaceAllString(weg, "x"), "{}")
		// a pattern with a place in it may meet an allowed one of another method
		if code != http.StatusNotFound && code != http.StatusMethodNotAllowed {
			t.Errorf("%s: %d %s", m, code, rec.Body)
		}
		if o["ok"] == true {
			t.Errorf("%s was answered: %s", m, rec.Body)
		}
		if n++; n%300 == 0 {
			g.h = Gast(StartConfig{}) // never reached: the bucket holds 400
		}
	}
	for _, weg := range []string{"/napi/", "/napi", "/napi/../../start", "/napi//kann", "/napi/hoeren/musik/bild/../../kann"} {
		if code, o, _ := g.frag("GET", weg, ""); code == http.StatusOK && o != nil {
			t.Errorf("%s: answered %v", weg, o)
		}
	}
}

// Only at home, only who is in, on every one of the guest's ways.
func TestGastWegePruefenJedesMal(t *testing.T) {
	_, cfg, g, _ := gastAppHaus(t, alleMusik)
	alle := func(was string, g gastFrageAPI, will int) {
		t.Helper()
		for m := range gastWege {
			method, weg, _ := strings.Cut(m, " ")
			if code, _, rec := g.frag(method, strings.Replace(weg, "{id}", "l1", 1), "{}"); code != will {
				t.Errorf("%s: %s: %d %s", was, m, code, rec.Body)
			}
		}
	}
	draussen, fremd, falsch := g, g, g
	draussen.ip = draussenIP
	alle("outside", draussen, http.StatusForbidden)
	fremd.wert = ""
	alle("no name said", fremd, http.StatusUnauthorized)
	falsch.wert = strings.Repeat("x", 43)
	alle("a made-up value", falsch, http.StatusUnauthorized)
	rec := gastReq(t, g.h, "POST", GastPrefix+g.token, zuhauseIP, url.Values{"name": {"Zoe"}}, map[string]string{"Cookie": "x=y"}) // no yes yet
	_, wert, _ := strings.Cut(strings.SplitN(rec.Header().Get("Set-Cookie"), ";", 2)[0], "=")
	wartet := g
	wartet.wert = wert
	alle("waits", wartet, http.StatusUnauthorized)

	e, p, err := cfg.Gaeste.Gast(g.wert)
	if err != nil {
		t.Fatal(err)
	}
	if code, _, _ := g.frag("GET", "/napi/kann", ""); code != http.StatusOK {
		t.Fatalf("in: %d", code)
	}
	cfg.Gaeste.Hinaus(e.ID, p.ID)
	alle("shown out", g, http.StatusUnauthorized)
}

// A page elsewhere cannot use the guest's cookie.
func TestGastWegeNurVonHier(t *testing.T) {
	fake, _, g, _ := gastAppHaus(t, alleMusik)
	req := httptest.NewRequest("POST", GastPrefix+g.token+"/napi/ha/call", strings.NewReader(`{"entity_id":"light.flur","service":"light.turn_on"}`))
	req.Header.Set("X-Forwarded-For", zuhauseIP)
	req.Header.Set("Cookie", gastKekse[g.token])
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	g.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || len(fake.Calls()) != 0 {
		t.Errorf("%d, %v", rec.Code, fake.Calls())
	}
}

// Start shows what the inviter pinned, in their order, and only what the
// invitation allows; without any of it, what it allows.
func TestGastFavoriten(t *testing.T) {
	_, cfg, g, _ := gastAppHaus(t, alleMusik)
	_, o, rec := g.frag("GET", "/napi/portal/favorites", "")
	if got := ids(o, "favorites"); !slices.Contains(got, "light.flur") || slices.Contains(got, "media_player.bad_ma") || slices.Contains(got, "light.bad") {
		t.Fatalf("none pinned: %s", rec.Body)
	}
	// light.bad is not the guest's; the Küche's speaker is pinned as Cast knows it
	for _, id := range []string{"light.bad", "media_player.kueche", "light.flur", "lock.haustuer", "cover.garage"} {
		if err := cfg.Favorites.Set("anna", id, true); err != nil {
			t.Fatal(err)
		}
	}
	cfg.Favorites.Set("ben", "light.flur", true)
	_, o, rec = g.frag("GET", "/napi/portal/favorites", "")
	if got := ids(o, "favorites"); !slices.Equal(got, []string{"media_player.kueche_ma", "light.flur"}) {
		t.Errorf("%v\n%s", got, rec.Body)
	}
	for _, not := range []string{`"page"`, "media_title", "brightness"} {
		if strings.Contains(rec.Body.String(), not) {
			t.Errorf("a guest reads %s: %s", not, rec.Body)
		}
	}
}

// All devices and a single one: the invitation's, nothing else.
func TestGastGeraeteUndStand(t *testing.T) {
	fake, _, g, _ := gastAppHaus(t, alleMusik)
	fake.Set("media_player.kueche_ma", "playing", map[string]any{"friendly_name": "Küchenbox", "media_title": "Geheimes Lied", "supported_features": 512.0})
	_, o, rec := g.frag("GET", "/napi/geraete", "")
	s := rec.Body.String()
	if o["ok"] != true || o["lichter"] != 0.0 || !strings.Contains(s, "light.flur") || !strings.Contains(s, "media_player.kueche_ma") {
		t.Errorf("%s", s)
	}
	for _, not := range []string{"light.bad", "bad_ma", "haustuer", "garage", "Geheimes Lied", "versteckt", "automation"} {
		if strings.Contains(s, not) {
			t.Errorf("the guest sees %s", not)
		}
	}
	for id, will := range map[string]int{"light.flur": 200, "light.bad": 404, "lock.haustuer": 404, "cover.garage": 404, "": 404, "x": 404} {
		if code, _, _ := g.frag("GET", "/napi/portal/state?entity_id="+id, ""); code != will {
			t.Errorf("state of %q: %d", id, code)
		}
	}
}

// A tap switches the invitation's things only, a lamp with one level, white or
// colour, a blind to a height, nothing else in data, no confirmation; never the
// lock or the garage, though somebody named them.
func TestGastTippt(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	_, wert, _ := strings.Cut(gastKekse[token], "=")
	g := gastFrageAPI{t, Gast(cfg), token, wert, zuhauseIP}
	for _, c := range []struct {
		id, dienst, rest string
		will             int
	}{
		{"light.flur", "light.turn_on", "", 200},
		{"light.flur", "light.toggle", "", 200}, // on by now: off
		{"cover.kueche", "cover.close_cover", "", 200},
		{"light.bad", "light.turn_on", "", 404},
		{"light.bad", "light.toggle", "", 404},
		{"light.versteckt", "light.turn_on", "", 404},
		{"light.flur", "light.turn_on", `,"data":{"brightness_pct":50}`, 200},
		{"light.flur", "light.turn_on", `,"data":{"color_temp_kelvin":2700}`, 200},
		{"light.flur", "light.turn_on", `,"data":{"rgb_color":[255,0,0]}`, 200},
		{"cover.kueche", "cover.set_cover_position", `,"data":{"position":50}`, 200},
		{"light.bad", "light.turn_on", `,"data":{"brightness_pct":50}`, 404},
		{"cover.garage", "cover.set_cover_position", `,"data":{"position":50}`, 404},
		{"light.flur", "light.turn_on", `,"data":{"brightness_pct":50,"entity_id":"light.bad"}`, 404},
		{"light.flur", "light.turn_on", `,"data":{"brightness_pct":50,"flash":"long"}`, 404},
		{"light.flur", "light.turn_on", `,"data":{"effect":"disco"}`, 404},
		{"light.flur", "light.turn_off", `,"data":{"transition":300}`, 404},
		{"cover.kueche", "cover.open_cover", `,"data":{"position":50}`, 404},
		{"cover.kueche", "cover.set_cover_position", "", 404},
		{"cover.garage", "cover.open_cover", `,"confirmed":true`, 404},
		{"lock.haustuer", "lock.unlock", `,"confirmed":true`, 400},
		{"light.flur", "switch.turn_on", "", 400},
		{"light.flur", "homeassistant.restart", "", 400},
	} {
		vorher := len(fake.Calls())
		g.h = Gast(cfg) // each with the full allowance of taps
		code, o, rec := g.frag("POST", "/napi/ha/call", fmt.Sprintf(`{"entity_id":%q,"service":%q%s}`, c.id, c.dienst, c.rest))
		if code != c.will || (o["ok"] == true) != (c.will == 200) || (len(fake.Calls()) > vorher) != (c.will == 200) {
			t.Errorf("%s on %s: %d %s", c.dienst, c.id, code, rec.Body)
		}
	}
	if st := fake.Calls(); st[1].Service != "turn_off" {
		t.Errorf("the second tap: %+v", st[1])
	}
}

// What the family's tile and sheet read of a lamp and a blind is there for a
// guest too, turned over for a blind wired the wrong way round; for a player still nothing.
func TestGastSiehtStufeUndFarbe(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	cfg.Inverted = map[string]bool{"cover.kueche": true}
	_, wert, _ := strings.Cut(gastKekse[token], "=")
	g := gastFrageAPI{t, Gast(cfg), token, wert, zuhauseIP}
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht", "brightness": 128.0, "supported_color_modes": []any{"hs", "color_temp"}, "color_mode": "hs", "rgb_color": []any{255.0, 0.0, 0.0}})
	fake.Set("cover.kueche", "open", map[string]any{"friendly_name": "Küchenrollo", "device_class": "shutter", "supported_features": 15.0, "current_position": 30.0})
	fake.Set("media_player.radio", "playing", map[string]any{"friendly_name": "Radio", "media_title": "Geheimes Lied", "volume_level": 0.4, "supported_features": 5.0})
	karte := func(id string) map[string]any {
		_, o, rec := g.frag("GET", "/napi/portal/state?entity_id="+id, "")
		k, _ := o["card"].(map[string]any)
		if k == nil {
			t.Fatalf("%s: %s", id, rec.Body)
		}
		return k
	}
	if k := karte("light.kueche"); k["brightness"] != 128.0 || k["color_mode"] != "hs" || len(k["rgb_color"].([]any)) != 3 || len(k["supported_color_modes"].([]any)) != 2 || k["page"] != nil {
		t.Errorf("the lamp: %v", k)
	}
	if k := karte("cover.kueche"); k["current_position"] != 70.0 || k["supported_features"] != 15.0 {
		t.Errorf("the blind: %v", k)
	}
	if k := karte("media_player.radio"); k["volume_level"] != nil || k["media_title"] != nil {
		t.Errorf("the player: %v", k)
	}
	g.frag("POST", "/napi/ha/call", `{"entity_id":"cover.kueche","service":"cover.set_cover_position","data":{"position":80}}`)
	if c := fake.Calls(); len(c) != 1 || fmt.Sprint(c[0].Data["position"]) != "20" {
		t.Errorf("the blind heard %+v", c)
	}
}

// A guest's favourites begin with the inviter's; the first change makes them
// their own: added at the end, taken off, only things of the invitation, nobody
// else's changed, gone with the guest.
func TestGastEigeneFavoriten(t *testing.T) {
	_, cfg, g, _ := gastAppHaus(t, alleMusik)
	for _, id := range []string{"light.bad", "light.flur"} {
		cfg.Favorites.Set("anna", id, true)
	}
	vorn := func(g gastFrageAPI) string {
		_, o, _ := g.frag("GET", "/napi/portal/favorites", "")
		return strings.Join(ids(o, "favorites"), " ")
	}
	stern := func(id string, an bool, will int) {
		t.Helper()
		if code, _, rec := g.frag("POST", "/napi/geraete", fmt.Sprintf(`{"tun":"stern","entity_id":%q,"an":%v}`, id, an)); code != will {
			t.Errorf("%s %v: %d %s", id, an, code, rec.Body)
		}
	}
	if s := vorn(g); s != "light.flur" {
		t.Fatalf("at first: %s", s)
	}
	stern("light.bad", true, 404)
	stern("lock.haustuer", true, 404)
	stern("media_player.kueche_ma", true, 200)
	stern("media_player.kueche_ma", true, 200)
	if s := vorn(g); s != "light.flur media_player.kueche_ma" {
		t.Errorf("added: %s", s)
	}
	_, _, rec := g.frag("GET", "/napi/geraete", "")
	if s := rec.Body.String(); strings.Count(s, `"stern":true`) != 2 {
		t.Errorf("the stars: %s", s)
	}
	stern("light.flur", false, 200)
	if s := vorn(g); s != "media_player.kueche_ma" {
		t.Errorf("taken off: %s", s)
	}
	stern("media_player.kueche_ma", false, 200)
	if s := vorn(g); s != "" { // none is a choice, not the inviter's again
		t.Errorf("none: %s", s)
	}
	if code, _, _ := g.frag("POST", "/napi/geraete", `{"tun":"licht_aus"}`); code != 404 {
		t.Errorf("all lights off: %d", code)
	}
	if meine, _ := cfg.Favorites.For("anna"); strings.Join(meine, " ") != "light.bad light.flur" {
		t.Errorf("the inviter's: %v", meine)
	}
	delete(gastKekse, g.token)
	_, zwei, _ := strings.Cut(gastDrin(t, *cfg, g.token, "Ben"), "=")
	if s := vorn(gastFrageAPI{t, g.h, g.token, zwei, zuhauseIP}); s != "light.flur" {
		t.Errorf("another guest: %s", s)
	}
}

// As on the family's Geräte: no app's Jellyfin session, no group that nobody
// named; a room's lamps before its blinds, players and switches.
func TestGastListeWieDieFamilie(t *testing.T) {
	e := gast.Einladung{Raeume: []string{"Küche"}}
	reg := ha.Registry{Rooms: map[string]string{}, Platforms: map[string]string{"media_player.app": "jellyfin"}}
	var states []ha.State
	for _, id := range []string{"switch.a", "media_player.app", "media_player.box", "light.z", "light.gruppe", "cover.r"} {
		reg.Rooms[id] = "Küche"
		s := ha.State{EntityID: id, State: "on", Attributes: map[string]any{"friendly_name": id, "device_class": "shutter"}}
		if id == "light.gruppe" {
			s.Attributes["entity_id"] = []any{"light.z"}
		}
		states = append(states, s)
	}
	if got := kennungen(gastDinge(states, reg, e)[0].dinge); !slices.Equal(got, []string{"light.z", "cover.r", "media_player.box", "switch.a"}) {
		t.Errorf("%v", got)
	}
	e.Geraete = []string{"light.gruppe"}
	if got := kennungen(gastDinge(states, reg, e)[0].dinge); !slices.Contains(got, "light.gruppe") {
		t.Errorf("the group named: %v", got)
	}
}

// „Kann“ names Hören with what the invitation has, and nothing else.
func TestGastKann(t *testing.T) {
	for name, c := range map[string]struct {
		musik gast.Musik
		will  string
	}{
		"all":       {alleMusik, "hoeren musik radio"},
		"radio":     {gast.Musik{Radio: true}, "hoeren radio"},
		"playlists": {gast.Musik{Listen: alleMusik.Listen}, "hoeren musik"},
		"podcasts":  {gast.Musik{Podcasts: true}, "hoeren podcasts"},
		"none":      {gast.Musik{}, ""},
	} {
		_, _, g, _ := gastAppHaus(t, c.musik)
		_, o, rec := g.frag("GET", "/napi/kann", "")
		var got []string
		bs, _ := o["bereiche"].([]any)
		for _, b := range bs {
			got = append(got, b.(map[string]any)["id"].(string))
		}
		if strings.Join(got, " ") != c.will || len(o["module"].([]any)) != 0 {
			t.Errorf("%s: %s", name, rec.Body)
		}
		for liste, v := range o["app"].(map[string]any) {
			if len(v.([]any)) != 0 {
				t.Errorf("%s: the app is offered %s", name, liste)
			}
		}
	}
}

// The music is the invited playlists', without anybody's hearts and plays;
// a song outside them has no sound, no wave, no words, no cover.
func TestGastMusikNurDieListen(t *testing.T) {
	_, _, g, _ := gastAppHaus(t, alleMusik)
	_, o, rec := g.frag("GET", "/napi/hoeren/musik", "")
	if n := len(o["lieder"].([]any)); n != 2 || strings.Contains(rec.Body.String(), "Nur für mich") || strings.Contains(rec.Body.String(), `"l3"`) {
		t.Errorf("%s", rec.Body)
	}
	for _, not := range []string{`"mal"`, `"zuletzt_ms"`, `"herz":true`, `"mix"`, `"eigen":true`} {
		if strings.Contains(rec.Body.String(), not) {
			t.Errorf("a guest reads the family's %s", not)
		}
	}
	for weg, will := range map[string]int{"lied/l1": 200, "lied/l3": 404, "welle/l2": 200, "welle/l3": 404, "text/l1": 200, "text/l3": 404, "bild/al1": 200, "bild/al3": 404} {
		if code, _, rec := g.frag("GET", "/napi/hoeren/musik/"+weg, ""); code != will {
			t.Errorf("%s: %d %s", weg, code, rec.Body)
		}
	}
	if _, _, rec := g.frag("GET", "/napi/hoeren/musik/lied/l1", ""); rec.Body.String() != "ton von l1" || rec.Header().Get("Content-Type") != "audio/mpeg" {
		t.Errorf("the sound: %v %q", rec.Header(), rec.Body)
	}
	_, _, nurRadio, _ := gastAppHaus(t, gast.Musik{Radio: true})
	if code, _, _ := nurRadio.frag("GET", "/napi/hoeren/musik/lied/l1", ""); code != http.StatusNotFound {
		t.Errorf("a song without a playlist: %d", code)
	}
	_, _, ohneRadio, nord := gastAppHaus(t, gast.Musik{Listen: alleMusik.Listen})
	if _, o, _ := ohneRadio.frag("GET", "/napi/hoeren/radio", ""); len(o["sender"].([]any)) != 0 {
		t.Errorf("stations nobody gave: %v", o)
	}
	if code, _, _ := ohneRadio.frag("POST", "/napi/hoeren/lautsprecher", `{"entity_id":"media_player.kueche_ma","url":"`+nord+`"}`); code != http.StatusNotFound {
		t.Errorf("a station nobody gave: %d", code)
	}
}

// Music on a speaker: the invitation's songs, stations and speakers; steered
// only while it is this invitation's, and the family's is never said.
func TestGastSpieltInDerApp(t *testing.T) {
	fake, _, g, nord := gastAppHaus(t, alleMusik)
	const box, musik, radio = "media_player.kueche_ma", "/napi/hoeren/musik/lautsprecher", "/napi/hoeren/lautsprecher"
	spielt := func(titel, inhalt string) {
		fake.Set(box, "playing", map[string]any{"friendly_name": "Küchenbox", "supported_features": 512.0 + 1 + 2 + 4 + 4096, "media_title": titel, "media_artist": "Nordlicht", "media_content_id": inhalt, "volume_level": 0.4, "media_position": 30.0, "media_position_updated_at": time.Now().UTC().Format(time.RFC3339)})
	}
	for _, weg := range []string{musik, radio} {
		if _, o, _ := g.frag("GET", weg, ""); !slices.Equal(ids(o, "lautsprecher"), []string{box}) {
			t.Errorf("%s: %v", weg, o)
		}
	}
	spielt("Geheimes Lied", "x")
	for _, weg := range []string{musik, radio} {
		for _, was := range []string{"stand", "pause", "laut"} {
			vorher := len(fake.Calls())
			_, o, rec := g.frag("POST", weg+"/steuern", `{"entity_id":"`+box+`","url":"`+nord+`","was":"`+was+`"}`)
			if o["da"] != false || strings.Contains(rec.Body.String(), "Geheim") || len(fake.Calls()) != vorher {
				t.Errorf("the family's music, %s: %s", was, rec.Body)
			}
		}
	}
	for body, will := range map[string]int{
		`{"entity_id":"media_player.bad_ma","lieder":["l1"]}`:     404,
		`{"entity_id":"` + box + `","lieder":["l1","l3"]}`:        404,
		`{"entity_id":"` + box + `","lieder":[]}`:                 404,
		`{"entity_id":"media_player.kueche_ma2","lieder":["l1"]}`: 404,
	} {
		if code, _, _ := g.frag("POST", musik, body); code != will || gespielt(fake) != 0 {
			t.Errorf("%s: %d", body, code)
		}
	}
	if code, _, rec := g.frag("POST", radio, `{"entity_id":"`+box+`","url":"https://anderswo.example/x"}`); code != 404 || gespielt(fake) != 0 {
		t.Errorf("a station the house has not: %d %s", code, rec.Body)
	}
	if code, _, rec := g.frag("POST", musik, `{"entity_id":"`+box+`","lieder":["l1","l2"]}`); code != 200 || gespielt(fake) != 1 {
		t.Fatalf("%d %s", code, rec.Body)
	}
	spielt("Lied l2", "x")
	if _, o, rec := g.frag("POST", musik+"/steuern", `{"entity_id":"`+box+`","was":"stand"}`); o["da"] != true || o["titel"] != "Lied l2" {
		t.Errorf("the guest's own: %s", rec.Body)
	}
	if code, _, _ := g.frag("POST", musik+"/steuern", `{"entity_id":"`+box+`","was":"vor"}`); code != 200 || fake.Calls()[len(fake.Calls())-1].Service != "media_next_track" {
		t.Errorf("next: %d %+v", code, fake.Calls())
	}
	spielt("Geheimes Lied", "x") // somebody at home took over
	vorher := len(fake.Calls())
	if _, o, rec := g.frag("POST", musik+"/steuern", `{"entity_id":"`+box+`","was":"pause"}`); o["da"] != false || len(fake.Calls()) != vorher || strings.Contains(rec.Body.String(), "Geheim") {
		t.Errorf("taken over: %s", rec.Body)
	}
	if code, o, rec := g.frag("POST", radio, `{"entity_id":"`+box+`","url":"`+nord+`"}`); code != 200 || o["sprung"] == nil {
		t.Errorf("the station: %d %s", code, rec.Body)
	}
	stopps := func() (n int) {
		for _, c := range fake.Calls() {
			if strings.HasPrefix(c.Service, "media_") && c.Service != "media_next_track" {
				n++
			}
		}
		return n
	}
	vorher = stopps() // back to the phone: only what this invitation started is stopped
	if code, _, rec := g.frag("POST", radio+"/holen", `{"entity_id":"`+box+`","url":"https://anderswo.example/x"}`); code != 200 || stopps() != vorher {
		t.Errorf("not the guest's station: %d %s", code, rec.Body)
	}
	spielt("Welle Nord", nord)
	if code, _, rec := g.frag("POST", radio+"/holen", `{"entity_id":"`+box+`","url":"`+nord+`"}`); code != 200 || stopps() != vorher+1 {
		t.Errorf("back to the phone: %d %s %+v", code, rec.Body, fake.Calls())
	}
}

// A guest's app hears of a newer release as the family's does (owner 2026-12-27).
func TestGastKannSaysTheAppsNewestRelease(t *testing.T) {
	_, cfg, g, _ := gastAppHaus(t, alleMusik)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"tag_name":"v4.1.47","assets":[{"name":"app-release.apk"}]}`))
	}))
	defer srv.Close()
	cfg.AppVersion = appversion.New(abruf.Fetcher{AllowPrivate: true})
	cfg.AppVersion.Adresse = srv.URL
	g.h = Gast(*cfg)
	for range 200 {
		if _, o, _ := g.frag("GET", "/napi/kann", ""); o["app_version"] == "4.1.47" {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Error("never said")
}
