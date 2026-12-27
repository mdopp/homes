package napi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/party"
)

// The party (owner 2026-12-27): an administrator at home opens and closes it
// and gets the code; nobody else, and nothing reaches the door for them.
func TestEinePartyStartetEinAdminZuHause(t *testing.T) {
	an, stumm, gefragt := false, false, 0
	tuer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gefragt++
		if stumm || r.Header.Get("Authorization") != "Bearer k" || r.URL.Path != "/party" {
			w.WriteHeader(502)
			return
		}
		if raw, _ := io.ReadAll(r.Body); r.Method == "POST" {
			an = string(raw) == `{"an":true}`
		}
		out := map[string]any{"an": an, "bis": nil, "link": nil}
		if an {
			out["bis"], out["link"] = 1798434000, "https://music.example/?join=AAAA"
		}
		json.NewEncoder(w).Encode(out)
	}))
	t.Cleanup(tuer.Close)
	hafk, h := houseWith(t, func(cfg *Config) {
		cfg.Validate = StaticValidator([]string{"dev1", "dev2"})
		cfg.Whoami = func(b string) (string, bool) {
			p := map[string]string{"dev1": "anna", "dev2": "ben"}[b]
			return p, p != ""
		}
		cfg.Einrichtung = &einrichten.Quellen{Admins: einrichten.OpenAdmins(t.TempDir())}
		cfg.Einrichtung.SahAdmin("anna", true)
		cfg.Module, _ = modul.Bauen([]modul.Modul{{Name: "musik", Titel: "Musik"}})
		cfg.Party = &party.Client{URL: tuer.URL, Key: "k"}
	})
	s := spielerHaus{t: t, h: h, ha: hafk}
	const weg = "/napi/hoeren/party"
	if out := s.will(200, "GET", weg, "dev1", ""); out["an"] != false || out["link"] != nil {
		t.Errorf("before: %v", out)
	}
	if out := s.will(200, "POST", weg, "dev1", `{"an":true}`); out["an"] != true || out["bis"] != 1798434000.0 || out["link"] != "https://music.example/?join=AAAA" {
		t.Errorf("opened: %v", out)
	}
	if out := s.will(200, "POST", weg, "dev1", `{"an":false}`); out["an"] != false {
		t.Errorf("closed: %v", out)
	}
	bisher := gefragt
	s.will(400, "POST", weg, "dev1", `{}`)
	s.will(403, "GET", weg, "dev2", "")
	s.will(403, "POST", weg, "dev2", `{"an":true}`)
	if rec, _ := s.frag("POST", weg, "dev1", `{"an":true}`, "X-Forwarded-For", "203.0.113.7"); rec.Code != 409 {
		t.Errorf("from outside: %d %s", rec.Code, rec.Body)
	}
	if gefragt != bisher {
		t.Error("the door was asked for somebody who may not")
	}
	stumm = true
	if out := s.will(502, "GET", weg, "dev1", ""); !strings.Contains(out["fehler"].(string), "antwortet gerade nicht") {
		t.Errorf("silent: %v", out)
	}
	for wer, will := range map[string]bool{"dev1": true, "dev2": false} {
		if rec, _ := s.frag("GET", "/napi/kann", wer, ""); strings.Contains(rec.Body.String(), `"party"`) != will {
			t.Errorf("kann for %s: %s", wer, rec.Body)
		}
	}
}

func TestDiePartyTuerAusDerUmgebung(t *testing.T) {
	for _, f := range []struct{ url, key string }{{"", "k"}, {"http://door:1", ""}, {"door", "k"}} {
		t.Setenv("HOMES_PARTY_URL", f.url)
		t.Setenv("HOMES_PARTY_KEY", f.key)
		if party.FromEnv() != nil {
			t.Errorf("%v is a door", f)
		}
	}
	t.Setenv("HOMES_PARTY_URL", "http://door:1/")
	t.Setenv("HOMES_PARTY_KEY", "k")
	if c := party.FromEnv(); c == nil || c.URL != "http://door:1" {
		t.Errorf("%v", c)
	}
}
