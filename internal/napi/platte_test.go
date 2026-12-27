package napi

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/platte"
)

// a house model that reads a record's label from a photo, or is busy
func modelFake(t *testing.T, busy bool) *judge.Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/model-lease" {
			if busy {
				json.NewEncoder(w).Encode(map[string]string{"state": "held", "alias": "qwen", "holder": "die Werkstatt", "until": "22:30"})
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"state": "ready", "alias": "gemma"})
			return
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"image_url"`) || !strings.Contains(string(body), "data:image/jpeg;base64,") {
			http.Error(w, "no image", 400)
			return
		}
		content, _ := json.Marshal(map[string]string{"barcode": "123", "katalognummer": "PB 011", "label": "Problembär", "kuenstler": "Wanda", "titel": "Amore"})
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": string(content)}}}})
	}))
	t.Cleanup(srv.Close)
	return &judge.Client{URL: srv.URL + "/v1", Model: "gemma", Key: "k"}
}

// Platte erfassen in the app: found by what the phone scanned, added only when confirmed and
// only to the device's person's own collection; who has not connected is told so.
func TestPlattePerViewer(t *testing.T) {
	var added []string
	dc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch p := r.URL.Path; {
		case p == "/oauth/identity":
			w.Write([]byte(`{"username":"plattenanna"}`))
		case p == "/oauth/request_token":
			w.Write([]byte("oauth_token=rt&oauth_token_secret=rs"))
		case p == "/database/search" && r.URL.Query().Get("barcode") == "4006381333931":
			w.Write([]byte(`{"results":[{"id":11,"title":"Wanda (2) - Amore","year":"2014","country":"Germany","format":["Vinyl","LP"],"label":["Problembär"],"catno":"PB 011"}]}`))
		case p == "/database/search":
			w.Write([]byte(`{"results":[]}`))
		case strings.Contains(p, "/collection/folders/1/releases/"):
			added = append(added, p)
			w.Write([]byte(`{}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer dc.Close()
	dav := davfake.New("homes", "pw")
	defer dav.Close()
	liste := einkauf.Open(&caldav.Client{URL: dav.URL, User: "homes", Password: "pw"})
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "discogs-konten.json"), []byte(`{"anna":{"name":"plattenanna","token":"at","secret":"as"}}`), 0o600)
	regale := &discogs.Regale{App: &discogs.App{Key: "k", Secret: "s", Base: dc.URL, Web: "https://discogs.test"}, Dir: dir}
	wer := func(b string) (string, bool) { return strings.TrimSuffix(b, "niemand"), true }
	h := Handler(Config{Validate: StaticValidator([]string{"anna", "ben", "niemand"}), Whoami: wer, DiscogsZurueck: "https://homes.box/discogs/zurueck",
		Haushalt: haushalt.Config{Wuensche: &einkauf.Wuensche{Listen: liste, Regale: regale, Dir: t.TempDir()}}})
	suchen := func(wer string, felder map[string]string) (int, platte.Gefunden, string) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		for k, v := range felder {
			mw.WriteField(k, v)
		}
		mw.Close()
		req := httptest.NewRequest("POST", "/napi/platte", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+wer)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var g platte.Gefunden
		var f struct{ Fehler string }
		json.Unmarshal(rec.Body.Bytes(), &g)
		json.Unmarshal(rec.Body.Bytes(), &f)
		return rec.Code, g, f.Fehler
	}
	code, g, _ := suchen("anna", map[string]string{"barcode": "4006381333931"})
	if want := (platte.Treffer{Release: 11, Name: "Wanda – Amore", Kuenstler: "Wanda", Titel: "Amore", Text: "2014 · Germany · Vinyl, LP · Problembär PB 011", Grund: "Barcode stimmt"}); code != 200 || len(g.Treffer) != 1 || g.Treffer[0] != want || g.Gelesen != "Barcode 4006381333931" {
		t.Fatalf("%d %+v", code, g)
	}
	if code, g, _ := suchen("anna", map[string]string{"katalognummer": "func TestPlattePerViewer( 1"}); code != 200 || g.Treffer == nil || len(g.Treffer) != 0 {
		t.Errorf("nothing found: %d %+v", code, g)
	}
	if code, _, f := suchen("anna", map[string]string{"barcode": "4006381333932"}); code != 400 || !strings.Contains(f, "Prüfziffer") {
		t.Errorf("a misread barcode: %d %q", code, f)
	}
	if code, _, f := suchen("ben", map[string]string{"barcode": "4006381333931"}); code != 409 || !strings.Contains(f, "Discogs-Konto") {
		t.Errorf("ben: %d %q", code, f)
	}
	var out struct {
		discogsAntwort
		Fehler string
	}
	dazu := `{"release":11,"kuenstler":"Wanda","titel":"Amore"}`
	if code := ruf(t, h, "ben", "POST", "/napi/platte/dazu", dazu, &out); code != 409 || len(added) != 0 {
		t.Errorf("ben adding: %d %v", code, added)
	}
	if code := ruf(t, h, "anna", "POST", "/napi/platte/dazu", `{}`, &out); code != 400 || len(added) != 0 {
		t.Errorf("no release: %d %v", code, added)
	}
	if code := ruf(t, h, "anna", "POST", "/napi/platte/dazu", dazu, &out); code != 200 || out.Satz != "„Wanda – Amore“ ist in deiner Discogs-Sammlung." || strings.Join(added, "") != "/users/plattenanna/collection/folders/1/releases/11" {
		t.Errorf("%d %+v %v", code, out, added)
	}
	for wer, name := range map[string]string{"anna": "plattenanna", "ben": ""} { // each their own account
		out.discogsAntwort = discogsAntwort{}
		if code := ruf(t, h, wer, "GET", "/napi/discogs", "", &out); code != 200 || out.Name != name || out.Verbunden != (name != "") {
			t.Errorf("%s: %d %+v", wer, code, out)
		}
	}
	if code := ruf(t, h, "ben", "POST", "/napi/discogs", `{"tun":"verbinden"}`, &out); code != 200 || out.Weiter != "https://discogs.test/oauth/authorize?oauth_token=rt" {
		t.Errorf("%d %+v", code, out)
	}
	if code := ruf(t, h, "ben", "POST", "/napi/discogs", `{"tun":"x"}`, &out); code != 400 {
		t.Error(code)
	}
	out.discogsAntwort = discogsAntwort{}
	if code := ruf(t, h, "anna", "POST", "/napi/discogs", `{"tun":"trennen"}`, &out); code != 200 || out.Verbunden || !strings.HasPrefix(out.Satz, "Getrennt") {
		t.Errorf("%d %+v", code, out)
	}
	if code := ruf(t, h, "niemand", "GET", "/napi/discogs", "", &out); code != http.StatusForbidden {
		t.Errorf("a phone that is nobody's: %d", code)
	}
}

// owner 2026-10-25: without a barcode the box's model reads the photo, its unsure
// barcode is dropped; a busy model says who has the card.
func TestPlatteVomFoto(t *testing.T) {
	dc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("catno") == "PB 011" {
			w.Write([]byte(`{"results":[{"id":11,"title":"Wanda (2) - Amore","year":"2014","catno":"PB 011"}]}`))
			return
		}
		w.Write([]byte(`{"results":[]}`))
	}))
	defer dc.Close()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "discogs-konten.json"), []byte(`{"anna":{"name":"plattenanna","token":"at","secret":"as"}}`), 0o600)
	regale := &discogs.Regale{App: &discogs.App{Key: "k", Secret: "s", Base: dc.URL, Web: "https://discogs.test"}, Dir: dir}
	foto := func(busy bool) (int, platte.Gefunden, string) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("foto", "rueckseite.jpg")
		fw.Write([]byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00 ein Foto"))
		mw.Close()
		req := httptest.NewRequest("POST", "/napi/platte", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("Authorization", "Bearer anna")
		rec := httptest.NewRecorder()
		Handler(Config{Validate: StaticValidator([]string{"anna"}), Whoami: jemand,
			Haushalt: haushalt.Config{Judge: modelFake(t, busy), Wuensche: &einkauf.Wuensche{Regale: regale, Dir: t.TempDir()}}}).ServeHTTP(rec, req)
		var g platte.Gefunden
		var f struct{ Fehler string }
		json.Unmarshal(rec.Body.Bytes(), &g)
		json.Unmarshal(rec.Body.Bytes(), &f)
		return rec.Code, g, f.Fehler
	}
	code, g, _ := foto(false)
	if code != 200 || len(g.Treffer) != 1 || g.Treffer[0].Grund != "Katalognummer stimmt" || g.Gelesen != "Katalognummer PB 011 · Label Problembär · Wanda – Amore" ||
		!strings.Contains(strings.Join(g.Notizen, " "), "nicht sicher gelesen") {
		t.Errorf("%d %+v", code, g)
	}
	if code, _, f := foto(true); code != 400 || !strings.Contains(f, "Die Grafikkarte nutzt gerade die Werkstatt bis 22:30.") {
		t.Errorf("busy: %d %q", code, f)
	}
}
