package pages

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ablage"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/modul"
)

const unterwegsIP = "203.0.113.9"

// freundHaus is gastAppHaus with a friend: the kitchen, all music, a folder
// and the photos. immich writes down what reached it.
func freundHaus(t *testing.T) (fake *hafake.HA, cfg *StartConfig, f gastFrageAPI, immich *[]string) {
	t.Helper()
	fake, cfg, _, _ = gastAppHaus(t, alleMusik)
	mitPodcasts(t, cfg)
	immich = &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*immich = append(*immich, r.Method+" "+r.URL.RequestURI()+" "+string(b))
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, "immich")
	}))
	t.Cleanup(srv.Close)
	cfg.Immich, _ = url.Parse(srv.URL)
	cfg.Freunde = &ablage.Ablage{Dir: t.TempDir(), Platz: 1000}
	cfg.PublicURL = "https://www.example.org"
	musik := alleMusik
	musik.Podcasts, musik.Alles = true, true
	token, _, err := cfg.Gaeste.NeuerFreund(gast.Einladung{Von: "anna", Name: "Kim", Raeume: []string{"Küche"}, Geraete: []string{"light.flur"}, Musik: musik, Fern: &gast.Fern{Ordner: true, Fotos: true}})
	if err != nil {
		t.Fatal(err)
	}
	gastDrin(t, *cfg, token, "Kim")
	_, wert, _ := strings.Cut(gastKekse[token], "=")
	return fake, cfg, gastFrageAPI{t, Gast(*cfg), token, wert, unterwegsIP}, immich
}

// freundFrag asks at the friend's door.
func (g gastFrageAPI) freundFrag(method, weg, body string) (int, string) {
	g.t.Helper()
	req := httptest.NewRequest(method, FreundPrefix+g.token+weg, strings.NewReader(body))
	req.Header.Set("X-Forwarded-For", g.ip)
	req.Header.Set("Accept-Language", "de")
	if g.wert != "" {
		req.Header.Set("Authorization", "Bearer "+g.wert)
	}
	rec := httptest.NewRecorder()
	g.h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

// Unterwegs hört das Haus nichts, auf keinem Weg, den ein Gast hat, und keine
// Antwort nennt einen Raum, ein Gerät oder einen Lautsprecher.
func TestFreundUnterwegsRuehrtDasHausNichtAn(t *testing.T) {
	fake, _, f, _ := freundHaus(t)
	const alles = `{"entity_id":"light.flur","service":"light.turn_on","service_data":{},"box":"media_player.kueche","id":"p1","url":"x","aktion":"pause","tun":"stopp","name":"n","lieder":["l1"],"sender":"Welle Nord"}`
	vorher := len(fake.Calls())
	for weg := range gastWege {
		if strings.Contains(weg, "/napi/dateien") { // the folder gives back what was put there
			continue
		}
		m, p, _ := strings.Cut(weg, " ")
		p = strings.NewReplacer("{id}", "l1", "{name}", "n", "{datei}", "n", "{nr}", "0").Replace(p)
		_, body := f.freundFrag(m, p, alles)
		for _, zuhause := range []string{"Küche", "light.", "media_player.", "Küchenbox", "Badbox", "Sommerfest"} {
			if strings.Contains(body, zuhause) {
				t.Errorf("%s tells %q outside: %.200s", weg, zuhause, body)
			}
		}
	}
	for _, body := range []string{"entity_id=light.flur&tun=an", "box=media_player.kueche&radio=0"} {
		req := httptest.NewRequest("POST", FreundPrefix+f.token, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-Forwarded-For", unterwegsIP)
		req.Header.Set("Authorization", "Bearer "+f.wert)
		f.h.ServeHTTP(httptest.NewRecorder(), req)
	}
	if c := fake.Calls()[vorher:]; len(c) != 0 {
		t.Errorf("the house heard %v from outside", c)
	}
}

// Was er unterwegs hat: Hören mit Radio und Podcasts, seinen Ordner, seine
// Fotos. Im WLAN kommen an derselben Adresse die Küche und die Lampe dazu.
func TestFreundUnterwegsUndZuhause(t *testing.T) {
	fake, _, f, _ := freundHaus(t)
	code, body := f.freundFrag("GET", "/napi/kann", "")
	for _, da := range []string{`"radio"`, `"podcasts"`, `"dateien"`, `"fotos"`} {
		if code != 200 || !strings.Contains(body, da) {
			t.Errorf("kann outside: %d without %s: %s", code, da, body)
		}
	}
	if code, body := f.freundFrag("GET", "/napi/hoeren/podcasts", ""); code != 200 {
		t.Errorf("podcasts outside: %d %s", code, body)
	}
	f.ip = zuhauseIP
	if _, body := f.freundFrag("GET", "/napi/geraete", ""); !strings.Contains(body, "light.flur") {
		t.Errorf("at home the lamp is missing: %s", body)
	}
	vorher := len(fake.Calls())
	if code, body := f.freundFrag("POST", "/napi/ha/call", `{"entity_id":"light.flur","service":"light.turn_on"}`); code != 200 || len(fake.Calls()) == vorher {
		t.Errorf("at home the lamp does not switch: %d %s", code, body)
	}
}

// Die Tür für Freunde öffnet keine Einladung eines Gasts, und die der Gäste
// bleibt auch einem Freund von draußen zu.
func TestFreundTuerNurFuerFreunde(t *testing.T) {
	_, cfg, f, _ := freundHaus(t)
	if code, _, _ := f.frag("GET", "/napi/kann", ""); code != 403 {
		t.Errorf("/gast/ from outside: %d, want 403", code)
	}
	token, _, err := cfg.Gaeste.Neu("anna", "Paul", nil, []string{"light.flur"}, gast.Musik{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	gastDrin(t, *cfg, token, "Paul")
	_, wert, _ := strings.Cut(gastKekse[token], "=")
	for _, ip := range []string{unterwegsIP, zuhauseIP} {
		g := gastFrageAPI{t, f.h, token, wert, ip}
		a, _ := g.freundFrag("GET", "/napi/kann", "")
		g.token = strings.Repeat("x", 43)
		if b, _ := g.freundFrag("GET", "/napi/kann", ""); a == 200 || a != b {
			t.Errorf("a guest's link at the friends' door from %s: %d, an unknown one %d", ip, a, b)
		}
	}
	f.wert = ""
	if code, _ := f.freundFrag("GET", "/napi/dateien", ""); code == 200 {
		t.Error("the folder opens without having been let in")
	}
}

// Sein Ordner: ablegen, sehen, holen, löschen; der Browser zeigt nichts davon
// als Seite; ohne den Haken gibt es ihn nicht.
func TestFreundOrdner(t *testing.T) {
	_, cfg, f, _ := freundHaus(t)
	if code, body := f.freundFrag("PUT", "/napi/dateien/seite.html", "<script>"); code != 200 {
		t.Fatalf("put: %d %s", code, body)
	}
	_, body := f.freundFrag("GET", "/napi/dateien", "")
	var l struct {
		Dateien []ablage.Datei `json:"dateien"`
		Frei    int64          `json:"frei"`
	}
	if json.Unmarshal([]byte(body), &l); len(l.Dateien) != 1 || l.Frei != 992 {
		t.Errorf("the list: %s", body)
	}
	req := httptest.NewRequest("GET", FreundPrefix+f.token+"/napi/dateien/seite.html", nil)
	req.Header.Set("X-Forwarded-For", unterwegsIP)
	req.Header.Set("Authorization", "Bearer "+f.wert)
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	if h := rec.Header(); rec.Body.String() != "<script>" || !strings.HasPrefix(h.Get("Content-Disposition"), "attachment") || !strings.Contains(h.Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("read back %q with %v", rec.Body, h)
	}
	if code, _ := f.freundFrag("PUT", "/napi/dateien/gross", strings.Repeat("x", 993)); code != http.StatusInsufficientStorage {
		t.Errorf("more than there is room for: %d", code)
	}
	if code, _ := f.freundFrag("DELETE", "/napi/dateien/seite.html", ""); code != 200 {
		t.Errorf("delete: %d", code)
	}
	token, _, err := cfg.Gaeste.NeuerFreund(gast.Einladung{Von: "anna", Name: "Alex", Fern: &gast.Fern{}})
	if err != nil {
		t.Fatal(err)
	}
	gastDrin(t, *cfg, token, "Alex")
	_, wert, _ := strings.Cut(gastKekse[token], "=")
	g := gastFrageAPI{t, f.h, token, wert, unterwegsIP}
	for _, w := range []string{"/napi/dateien", "/napi/fotos"} {
		if code, _ := g.freundFrag("GET", w, ""); code == 200 {
			t.Errorf("%s without the tick: %d", w, code)
		}
	}
}

// Die Immich-App kommt mit der eigenen Adresse zu Immichs API und zu nichts
// sonst; mit der Einladung endet sie sofort.
func TestFreundFotos(t *testing.T) {
	_, cfg, f, immich := freundHaus(t)
	_, body := f.freundFrag("GET", "/napi/fotos", "")
	var a struct{ Adresse string }
	json.Unmarshal([]byte(body), &a)
	pfad, ok := strings.CutPrefix(a.Adresse, "https://www.example.org")
	if !ok || !strings.HasPrefix(pfad, FotosPrefix) || strings.Contains(pfad, f.token) || strings.Contains(pfad, f.wert) {
		t.Fatalf("the address is %q", a.Adresse)
	}
	h := Fotos(*cfg)
	ask := func(method, weg, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, weg, strings.NewReader(body))
		req.Header.Set("X-Forwarded-For", unterwegsIP)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for _, w := range []string{"GET /.well-known/immich", "GET /api/server/ping?x=1", "POST /api/assets", "GET /api/socket.io/?EIO=4"} {
		m, p, _ := strings.Cut(w, " ")
		if rec := ask(m, pfad+p, map[string]string{"POST": "bild"}[m]); rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Security-Policy"), "sandbox") {
			t.Errorf("%s: %d %v", w, rec.Code, rec.Header())
		}
	}
	if want := []string{"GET /.well-known/immich ", "GET /api/server/ping?x=1 ", "POST /api/assets bild", "GET /api/socket.io/?EIO=4 "}; !slices.Equal(*immich, want) {
		t.Errorf("Immich heard %q", *immich)
	}
	*immich = nil
	for _, w := range []string{"", "/", "/photos", "/auth/login", "/api", "/api/admin/users", "/API/Admin/users", "/api//admin/users", "/api/x/../admin/users", "/api/x/%2e%2e/admin/users",
		"/api/system-config", "/api/oauth/authorize", "/api/api-keys", "/api/jobs"} {
		if rec := ask("GET", pfad+w, ""); rec.Code == 200 || rec.Code == 502 {
			t.Errorf("%q passes: %d", w, rec.Code)
		}
	}
	for range fotosNeuPro {
		ask("POST", pfad+"/api/auth/login", "{}")
	}
	if rec := ask("POST", pfad+"/API/auth/login/", "{}"); rec.Code != http.StatusTooManyRequests {
		t.Errorf("one login more than allowed: %d", rec.Code)
	}
	*immich = nil
	ask("GET", FotosPrefix+strings.Repeat("x", 43)+"/api/server/ping", "")
	alle, _ := cfg.Gaeste.Alle()
	i := slices.IndexFunc(alle, func(e gast.Einladung) bool { return e.Name == "Kim" })
	if _, err := cfg.Gaeste.Beenden(alle[i].ID); err != nil {
		t.Fatal(err)
	}
	if rec := ask("GET", pfad+"/api/server/ping", ""); rec.Code == 200 || len(*immich) != 0 {
		t.Errorf("after the end: %d, Immich heard %q", rec.Code, *immich)
	}
	if code, _ := f.freundFrag("GET", "/napi/dateien", ""); code == 200 {
		t.Error("the folder still opens after the end")
	}
}

// „Einladen“ legt einen Freund an, ganz ohne Raum, mit Podcasts und Radio; der
// Link führt an seine Tür. Ohne den Haken bleibt es beim Gast und beim Raum.
func TestFreundEinladen(t *testing.T) {
	_, cfg, _, _ := freundHaus(t)
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"anna"}, true }}}
	neu := func(body string) (o struct {
		Link, Fehler string
		Fern         []gastWahl
	}) {
		req := httptest.NewRequest("POST", "/napi/gaeste", strings.NewReader(body))
		rec := httptest.NewRecorder()
		GaesteApp(*cfg)(rec, req, "anna")
		json.Unmarshal(rec.Body.Bytes(), &o)
		return o
	}
	o := neu(`{"tun":"neu","name":"Robin","musik":["radio","podcasts"],"fern":["ordner","fotos"]}`)
	if !strings.HasPrefix(o.Link, "https://www.example.org"+FreundPrefix) || len(o.Fern) != 3 {
		t.Fatalf("a friend without a room: %+v", o)
	}
	alle, _ := cfg.Gaeste.Alle()
	i := slices.IndexFunc(alle, func(e gast.Einladung) bool { return e.Name == "Robin" })
	if e := alle[i]; e.Fern == nil || !e.Fern.Ordner || !e.Fern.Fotos || !e.Musik.Radio || !e.Musik.Podcasts {
		t.Errorf("the invitation is %+v", e)
	}
	if o := neu(`{"tun":"neu","name":"Toni","musik":["radio"]}`); o.Link != "" {
		t.Errorf("a guest without a room got %q", o.Link)
	}
}
