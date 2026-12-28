package pages

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pkcs12 "software.sslmate.com/src/go-pkcs12"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/zertifikat"
)

// A device's whole way: an admin makes it, the link shows what to do and gives
// the file once, Caddy's question lets it in, and locking it out ends that.
func TestZertifikatVomAdminBisZumGeraet(t *testing.T) {
	s, err := zertifikat.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg := StartConfig{Zertifikate: s, FotosTuer: "https://immich.example.org", PublicURL: "https://www.example.org",
		Einrichtung: &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"anna"}, true }}}}
	app := func(person, body string) (int, zertListe, string) {
		m := map[bool]string{true: "POST", false: "GET"}[body != ""]
		rec := httptest.NewRecorder()
		ZertifikateApp(cfg)(rec, httptest.NewRequest(m, "/napi/zertifikate", strings.NewReader(body)), person)
		var l zertListe
		json.Unmarshal(rec.Body.Bytes(), &l)
		return rec.Code, l, rec.Body.String()
	}
	frag := func(m, pfad, finger string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(m, pfad, nil)
		r.Header.Set("Accept-Language", "de")
		if finger != "" {
			r.Header.Set(zertifikatKopf, finger)
		}
		rec := httptest.NewRecorder()
		Zertifikat(cfg)(rec, r)
		return rec
	}
	for _, body := range []string{"", `{"tun":"neu","name":"PC"}`} { // another person and nobody: nothing
		if code, l, _ := app("ben", body); code != http.StatusForbidden || l.Link != "" {
			t.Errorf("ben: %d %+v", code, l)
		}
	}
	if code, _, _ := app("anna", `{"tun":"neu","name":" "}`); code != http.StatusBadRequest {
		t.Errorf("no name: %d", code)
	}
	code, l, _ := app("anna", `{"tun":"neu","name":"PC <von> Kim"}`)
	if code != http.StatusOK || len(l.Geraete) != 1 || !l.Geraete[0].Wartet || l.Passwort == "" || l.Adresse != cfg.FotosTuer {
		t.Fatalf("made: %d %+v", code, l)
	}
	pfad, ok := strings.CutPrefix(l.Link, "https://www.example.org")
	if !ok {
		t.Fatalf("link %q", l.Link)
	}
	for range 2 { // a messenger's preview and then the person
		rec := frag("GET", pfad, "")
		if b := rec.Body.String(); rec.Code != http.StatusOK || !strings.Contains(b, "PC &lt;von&gt; Kim") || !strings.Contains(b, cfg.FotosTuer) || strings.Contains(b, l.Passwort) {
			t.Fatalf("the page: %d %s", rec.Code, b)
		}
	}
	rec := frag("POST", pfad, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("the file: %d %v", rec.Code, rec.Header())
	}
	if _, _, err := pkcs12.Decode(rec.Body.Bytes(), l.Passwort); err != nil {
		t.Errorf("the password does not open the file: %v", err)
	}
	for _, m := range []string{"GET", "POST"} {
		if rec := frag(m, pfad, ""); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "gilt nicht mehr") {
			t.Errorf("%s again: %d", m, rec.Code)
		}
	}
	_, l, roh := app("anna", "")
	if l.Geraete[0].Wartet || l.Link != "" || l.Passwort != "" || strings.Contains(roh, "finger") {
		t.Errorf("the list later: %s", roh)
	}
	finger := s.Alle()[0].Finger
	if rec := frag("GET", ZertifikatPfad, finger); rec.Code != http.StatusNoContent {
		t.Errorf("the device: %d", rec.Code)
	}
	for _, f := range []string{"", strings.Repeat("0", 64)} {
		if rec := frag("GET", ZertifikatPfad, f); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "nicht freigeschaltet") {
			t.Errorf("%q: %d", f, rec.Code)
		}
	}
	if code, l, _ := app("anna", `{"tun":"sperren","id":"`+l.Geraete[0].ID+`"}`); code != http.StatusOK || len(l.Geraete) != 0 {
		t.Errorf("locked out: %d %+v", code, l)
	}
	if rec := frag("GET", ZertifikatPfad, finger); rec.Code != http.StatusForbidden {
		t.Errorf("a locked out device: %d", rec.Code)
	}
	if code, _, _ := app("anna", `{"tun":"sperren","id":"x"}`); code != http.StatusGone {
		t.Errorf("one that is not there: %d", code)
	}
}
