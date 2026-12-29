package napi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	bildjpeg "image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/buecher/buecherfake"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/podcasts/feedfake"
	"github.com/mdopp/homes/internal/radio"
	"github.com/mdopp/homes/internal/ueber"
)

// spielerHaus is a box with audiobooks and Home Assistant: dev1 is
// anna's phone, dev2 ben's, dev3 nobody's.
type spielerHaus struct {
	t     *testing.T
	h     http.Handler
	buch  string // the shelf's folder
	regal *buecher.Regal
	ha    *hafake.HA
	feed  string
}

func hoerenHaus(t *testing.T) spielerHaus {
	t.Helper()
	regal := t.TempDir()
	for name, inhalt := range map[string][]byte{"01.mp3": buecherfake.MP3(420, "0123456789"), "02.mp3": buecherfake.MP3(300, ""), "cover.png": bildchen(t),
		"metadata.json": []byte(`{"title":"Der Wal","authors":["H. M."],"chapters":[{"start":0,"title":"An Land"},{"start":420.5,"title":"Auf See"}]}`)} {
		if err := buecherfake.Lege(regal, "h/wal/"+name, inhalt); err != nil {
			t.Fatal(err)
		}
	}
	feeds := feedfake.New()
	t.Cleanup(feeds.Close)
	feeds.Add("/lage", "Lage der Nation")
	dir := t.TempDir()
	r := buecher.Open(regal, dir)
	pods := podcasts.Open(dir)
	pods.Fetch = abruf.Fetcher{AllowPrivate: true}
	hafk, h := houseWith(t, func(cfg *Config) {
		cfg.Validate = StaticValidator([]string{"dev1", "dev2", "dev3"})
		cfg.Whoami = func(b string) (string, bool) {
			p := map[string]string{"dev1": "anna", "dev2": "ben"}[b]
			return p, p != ""
		}
		cfg.Haushalt.Podcasts, cfg.Hoeren = pods, player.Open(r, dir)
		cfg.Radio = radio.Open(t.TempDir())
		cfg.Ueber = ueber.Neu(abruf.Fetcher{AllowPrivate: true}, nil, filepath.Join(dir, "ueber.json"))
		cfg.Ueber.Wiki.Base = feeds.URL
		cfg.Radio.Fetch, cfg.Radio.Verzeichnis = abruf.Fetcher{AllowPrivate: true}, feeds.URL
	})
	hafk.ApplyCalls(true)
	hafk.Set("media_player.kueche", "idle", map[string]any{"friendly_name": "Küche", "supported_features": 512 | 2 | 4096})
	return spielerHaus{t, h, regal, r, hafk, feeds.URL + "/lage"}
}

func (s spielerHaus) frag(method, path, bearer, body string, kopf ...string) (*httptest.ResponseRecorder, map[string]any) {
	s.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("X-Forwarded-For", "192.168.178.20")
	req.Header.Set("Authorization", "Bearer "+bearer)
	for i := 0; i < len(kopf); i += 2 {
		req.Header.Set(kopf[i], kopf[i+1])
	}
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func TestDieAppAbonniertUndMerktSichDieStelle(t *testing.T) {
	s := hoerenHaus(t)
	link := fmt.Sprintf(`{"link":%q}`, s.feed)
	if rec, out := s.frag("POST", "/napi/hoeren/podcasts", "dev1", link); rec.Code != 200 || out["schon"] != false || out["titel"] != "Lage der Nation" || out["satz"] == "" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	stelle := fmt.Sprintf(`{"feed":%q,"folge":"g1","titel":"Eins","sekunden":61.5,"dauer":1800,"fertig":false,"am_ms":%d}`, s.feed, time.Now().Add(-time.Minute).UnixMilli())
	if rec, out := s.frag("POST", "/napi/hoeren/stelle", "dev1", stelle); rec.Code != 200 || out["stelle"].(map[string]any)["sekunden"] != 61.5 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	_, anna := s.frag("GET", "/napi/hoeren/podcasts", "dev1", "")
	if ps, st := anna["podcasts"].([]any), anna["stellen"].([]any); len(ps) != 1 || ps[0].(map[string]any)["feed"] != s.feed || len(st) != 1 || st[0].(map[string]any)["folge"] != "g1" {
		t.Fatalf("anna: %v", anna)
	}
	// nothing of anna's is ben's, and a phone that is nobody's has nothing
	if _, ben := s.frag("GET", "/napi/hoeren/podcasts", "dev2", ""); len(ben["podcasts"].([]any)) != 0 || len(ben["stellen"].([]any)) != 0 {
		t.Errorf("ben: %v", ben)
	}
	if rec, out := s.frag("GET", "/napi/hoeren/podcasts", "dev3", ""); rec.Code != 403 || out["fehler"] != saysNoPerson {
		t.Errorf("nobody: %d %v", rec.Code, out)
	}
	ende := fmt.Sprintf(`{"feed":%q}`, s.feed)
	if rec, out := s.frag("POST", "/napi/hoeren/podcasts/beenden", "dev2", ende); rec.Code != 400 || out["fehler"] == "" {
		t.Errorf("ben ended anna's: %d %v", rec.Code, out)
	}
	if rec, out := s.frag("POST", "/napi/hoeren/podcasts/beenden", "dev1", ende); rec.Code != 200 || out["satz"] == "" {
		t.Errorf("%d %v", rec.Code, out)
	}
	if _, anna := s.frag("GET", "/napi/hoeren/podcasts", "dev1", ""); len(anna["podcasts"].([]any)) != 0 || len(anna["stellen"].([]any)) != 0 {
		t.Errorf("after the end: %v", anna)
	}
	for path, body := range map[string]string{"stelle": `{"feed":"x"}`, "podcasts": `{"link":"kein Link"}`, "podcasts/beenden": `nonsense`} {
		if rec, out := s.frag("POST", "/napi/hoeren/"+path, "dev1", body); rec.Code != 400 || out["fehler"] == nil {
			t.Errorf("%s: %d %v", path, rec.Code, out)
		}
	}
}

// One list for the house: what one adds, the other hears and may take out.
func TestRadioFuerDasGanzeHaus(t *testing.T) {
	s := hoerenHaus(t)
	liste := func(bearer string) []any {
		t.Helper()
		rec, out := s.frag("GET", "/napi/hoeren/radio", bearer, "")
		if rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return out["sender"].([]any)
	}
	if len(liste("dev1")) != 0 {
		t.Error("a new house has stations")
	}
	neu := `{"url":"http://127.0.0.1:1/live","name":"Radio Nord"}`
	if rec, out := s.frag("POST", "/napi/hoeren/radio", "dev1", neu); rec.Code != 200 || out["satz"] != "„Radio Nord“ ist in eurer Liste." {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if l := liste("dev2"); len(l) != 1 || l[0].(map[string]any)["name"] != "Radio Nord" || l[0].(map[string]any)["strom"] != nil {
		t.Errorf("ben: %v", l)
	}
	if rec, out := s.frag("GET", "/napi/hoeren/radio/suche?q=nord", "dev1", ""); rec.Code != 400 || out["fehler"] != radio.ErrStumm.Error() {
		t.Errorf("a directory that says nonsense: %d %v", rec.Code, out)
	}
	for _, m := range []string{"GET /napi/hoeren/radio", "GET /napi/hoeren/radio/suche?q=x", "POST /napi/hoeren/radio", "POST /napi/hoeren/radio/weg"} {
		methode, pfad, _ := strings.Cut(m, " ")
		if rec, _ := s.frag(methode, pfad, "dev3", neu); rec.Code != 403 {
			t.Errorf("nobody: %s: %d", m, rec.Code)
		}
	}
	if rec, _ := s.frag("POST", "/napi/hoeren/radio/weg", "dev2", neu); rec.Code != 200 || len(liste("dev1")) != 0 {
		t.Errorf("%d, still there: %v", rec.Code, liste("dev1"))
	}
}

func bildchen(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 1000, 500))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestEinHoerbuchFuerDieApp(t *testing.T) {
	s := hoerenHaus(t)
	_, out := s.frag("GET", "/napi/hoeren/buecher", "dev1", "")
	b := out["buecher"].([]any)[0].(map[string]any)
	if b["titel"] != "Der Wal" || b["autor"] != "H. M." || int(b["dauer"].(float64)+0.5) != 720 || b["groesse"].(float64) < 1000 || b["stelle"] != nil || b["ordner"] != nil {
		t.Errorf("%v", b)
	}
	wal := "/napi/hoeren/buecher/" + b["id"].(string)
	_, out = s.frag("GET", wal, "dev1", "")
	ds := out["dateien"].([]any)
	if len(ds) != 2 || int(ds[1].(map[string]any)["dauer"].(float64)+0.5) != 300 || ds[1].(map[string]any)["name"] != nil {
		t.Fatalf("%v", out)
	}
	if ks := out["kapitel"].([]any); len(ks) != 2 || ks[1].(map[string]any)["start"] != 420.5 || ks[1].(map[string]any)["titel"] != "Auf See" {
		t.Errorf("chapters: %v", out["kapitel"])
	}
	rec, _ := s.frag("GET", wal+"/bild", "dev1", "")
	if c, err := bildjpeg.DecodeConfig(rec.Body); err != nil || c.Width != 800 || c.Height != 400 || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Errorf("cover: %d %+v %v", rec.Code, c, err)
	}
	// the whole, a part, a part of the same file as before, past its end
	erste := wal + "/datei/" + ds[0].(map[string]any)["id"].(string)
	rec, _ = s.frag("GET", erste, "dev1", "")
	etag, ganz := rec.Header().Get("ETag"), rec.Body.String()
	if rec.Code != 200 || !strings.HasSuffix(ganz, "0123456789") || etag == "" || rec.Header().Get("Content-Type") != "audio/mpeg" {
		t.Errorf("%d %d %v", rec.Code, len(ganz), rec.Header())
	}
	for _, c := range []struct {
		bereich, wenn, want string
		code                int
	}{{"bytes=-6", etag, "456789", 206}, {"bytes=0-1", "", "\xff\xfb", 206}, {"bytes=4-", `"another file"`, ganz, 200}, {"bytes=99999-", "", "", 416}} {
		rec, _ := s.frag("GET", erste, "dev1", "", "Range", c.bereich, "If-Range", c.wenn)
		if rec.Code != c.code || c.want != "" && rec.Body.String() != c.want || rec.Code == 206 && rec.Header().Get("Content-Range") == "" {
			t.Errorf("%s %s: %d", c.bereich, c.wenn, rec.Code)
		}
	}
	// nothing but a book's own audio files
	for _, p := range []string{wal + "/datei/b1-9", wal + "/datei/..%2F..%2Fme", wal + "/datei/metadata.json", "/napi/hoeren/buecher/b2/datei/x", "/napi/hoeren/buecher/..%2Fh", "/napi/hoeren/buecher/b2", "/napi/hoeren/buecher/b2/bild"} {
		if rec, out := s.frag("GET", p, "dev1", ""); rec.Code != 404 || out["fehler"] != buecher.ErrKeinBuch.Error() {
			t.Errorf("%s: %d %s", p, rec.Code, rec.Body)
		}
	}
	if rec, _ := s.frag("GET", erste, "dev3", ""); rec.Code != 403 {
		t.Errorf("nobody's phone: %d", rec.Code)
	}
	if rec, _ := s.frag("GET", erste, "falsch", ""); rec.Code != 401 {
		t.Errorf("no paired phone: %d", rec.Code)
	}
	spaeter := time.Now().Add(time.Hour)
	s.regal.Now = func() time.Time { return spaeter }
	os.RemoveAll(s.buch)
	if rec, out := s.frag("GET", "/napi/hoeren/buecher", "dev1", ""); rec.Code != 502 || !strings.HasPrefix(fmt.Sprint(out["fehler"]), "Die Hörbücher") {
		t.Errorf("the folder away: %d %v", rec.Code, out)
	}
}

func TestEineFolgeAufDemLautsprecher(t *testing.T) {
	s := hoerenHaus(t)
	const url = "https://93.184.216.34/f.mp3"
	auf := fmt.Sprintf(`{"entity_id":"media_player.kueche","url":%q,"sekunden":600}`, url)
	for _, r := range [][2]string{{"GET", ""}, {"POST", ""}, {"POST", "/holen"}, {"POST", "/steuern"}} {
		if rec, out := s.frag(r[0], "/napi/hoeren/lautsprecher"+r[1], "dev1", auf, "X-Forwarded-For", "203.0.113.9"); rec.Code != 409 || out["grund"] != "draussen" {
			t.Errorf("%v from outside: %d %v", r, rec.Code, out)
		}
	}
	if n := len(s.ha.Calls()); n != 0 {
		t.Fatalf("%d calls from outside", n)
	}
	if _, out := s.frag("GET", "/napi/hoeren/lautsprecher", "dev1", ""); len(out["lautsprecher"].([]any)) != 1 || out["lautsprecher"].([]any)[0].(map[string]any)["name"] != "Küche" {
		t.Errorf("%v", out)
	}
	if rec, out := s.frag("POST", "/napi/hoeren/lautsprecher", "dev1", auf); rec.Code != 200 || out["sprung"] != "ja" {
		t.Errorf("%d %v", rec.Code, out)
	}
	steuern := strings.Replace(auf, "}", `,"was":"stand"}`, 1)
	if rec, out := s.frag("POST", "/napi/hoeren/lautsprecher/steuern", "dev1", steuern); rec.Code != 200 || out["da"] != true || out["sekunden"] != 600.0 {
		t.Errorf("%d %v", rec.Code, out)
	}
	if rec, _ := s.frag("POST", "/napi/hoeren/lautsprecher/steuern", "dev1", strings.Replace(steuern, "stand", "x", 1)); rec.Code != 400 {
		t.Errorf("no such order: %d", rec.Code)
	}
	if rec, out := s.frag("POST", "/napi/hoeren/lautsprecher/holen", "dev1", auf); rec.Code != 200 || out["sekunden"] != 600.0 {
		t.Errorf("%d %v", rec.Code, out)
	}
	if rec, out := s.frag("POST", "/napi/hoeren/lautsprecher/holen", "dev1", auf); rec.Code != 200 || out["sekunden"] != nil {
		t.Errorf("nothing plays: %d %v", rec.Code, out)
	}
	s.ha.Down(true)
	if rec, out := s.frag("POST", "/napi/hoeren/lautsprecher", "dev1", auf); rec.Code != 502 || !strings.HasPrefix(fmt.Sprint(out["fehler"]), "Der Lautsprecher antwortet") {
		t.Errorf("Home Assistant down: %d %v", rec.Code, out)
	}
}

// Nothing known is {} and no error: the page stands without; nobody's phone asks nothing.
func TestWerIstDas(t *testing.T) {
	s := hoerenHaus(t)
	for was, code := range map[string]int{"?band=Nordlicht": 200, "?autor=Ida+Moor": 200, "?sender=http://127.0.0.1:1/fremd": 200, "": 400, "?band=" + strings.Repeat("x", 201): 400} {
		rec, out := s.frag("GET", "/napi/hoeren/ueber"+was, "dev1", "")
		if rec.Code != code || code == 200 && len(out) != 0 || code != 200 && out["fehler"] == nil {
			t.Errorf("%.20s: %d %v", was, rec.Code, out)
		}
	}
	if rec, _ := s.frag("GET", "/napi/hoeren/ueber?band=Nordlicht", "dev3", ""); rec.Code != 403 {
		t.Errorf("nobody: %d", rec.Code)
	}
}

// Nobody answered is said as that, or the phone keeps for days that there is
// nothing (owner 2026-12-28: „Ich sehe hier nichts zur Band“).
func TestWerIstDasStille(t *testing.T) {
	u := ueber.Neu(abruf.Fetcher{AllowPrivate: true}, nil, filepath.Join(t.TempDir(), "ueber.json"))
	u.Wiki.Base = "http://127.0.0.1:1"
	rec := httptest.NewRecorder()
	if err := SagUeber(rec, httptest.NewRequest("GET", "/?band=Nordlicht", nil), u, nil); err != nil || rec.Code != 503 || !strings.Contains(rec.Body.String(), "gerade nicht") {
		t.Errorf("%v %d %s", err, rec.Code, rec.Body)
	}
}
