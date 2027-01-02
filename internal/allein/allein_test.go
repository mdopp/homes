package allein

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha"
)

func paket(t *testing.T, text string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	for _, n := range []string{"manifest.json", "www/teil.js"} {
		w.WriteHeader(&tar.Header{Name: "custom_components/homes/" + n, Mode: 0o644, Size: int64(len(text))})
		w.Write([]byte(text))
	}
	w.Close()
	z.Close()
	return b.Bytes()
}

// assistent is a Home Assistant that answers what the first start asks.
func assistent(t *testing.T, konto bool, eintraege *[]string) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/onboarding", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]any{{"step": "user", "done": konto}})
	})
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"state":"RUNNING"}`)) })
	mux.HandleFunc("GET /api/config/config_entries/entry", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`[]`)) })
	mux.HandleFunc("POST /api/config/config_entries/flow", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"type":"form","flow_id":"f","step_id":"user"}`))
	})
	mux.HandleFunc("POST /api/config/config_entries/flow/f", func(w http.ResponseWriter, r *http.Request) {
		var j map[string]any
		json.NewDecoder(r.Body).Decode(&j)
		*eintraege = append(*eintraege, j["url"].(string)+" "+j["token"].(string))
		w.Write([]byte(`{"type":"create_entry"}`))
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	t.Setenv("HOMES_HA_URL", s.URL)
	return s
}

func frag(a *Anfang, pfad, von string, keks *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "http://nas:8650"+pfad, nil)
	r.Header.Set("X-Forwarded-For", von)
	if keks != nil {
		r.AddCookie(keks)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}

func TestTheFirstStartWaitsForAnAdministrator(t *testing.T) {
	assistent(t, true, nil)
	neu := 0
	a := &Anfang{Dir: t.TempDir(), Neu: func() { neu++ }}
	if w := frag(a, "/stand", "192.168.1.7", nil); !strings.Contains(w.Body.String(), `"stand":"anmeld"`) || !strings.Contains(w.Body.String(), "http://nas:") {
		t.Error(w.Body)
	}
	for _, p := range []string{"/", "/stand", "/anmelden", "/zurueck"} {
		if w := frag(a, p, "203.0.113.9", nil); w.Code != 403 {
			t.Errorf("from outside %s: %d", p, w.Code)
		}
	}
	w := frag(a, "/anmelden", "192.168.1.7", nil)
	u, _ := url.Parse(w.Header().Get("Location"))
	q, keks := u.Query(), w.Result().Cookies()[0]
	if u.Path != "/auth/authorize" || q.Get("redirect_uri") != "http://nas:8650/zurueck" || q.Get("code_challenge_method") != "S256" || len(q.Get("code_challenge")) != 43 {
		t.Error(u)
	}
	// another browser than the one that began, and a code nobody gave
	if w := frag(a, "/zurueck?code=x&state="+q.Get("state"), "192.168.1.7", nil); w.Header().Get("Location") != "/?sagt=nochmal" {
		t.Error("without the cookie:", w.Header())
	}
	w = frag(a, "/anmelden", "192.168.1.7", nil)
	u, _ = url.Parse(w.Header().Get("Location"))
	keks = w.Result().Cookies()[0]
	if w := frag(a, "/zurueck?code=falsch&state="+u.Query().Get("state"), "192.168.1.7", keks); w.Header().Get("Location") != "/?sagt=nochmal" {
		t.Error("a wrong code:", w.Header())
	}
	if neu != 0 || Zugang(a.Dir) != "" {
		t.Error("let in without an administrator")
	}
}

func TestWithoutAnAccountNobodySignsIn(t *testing.T) {
	assistent(t, false, nil)
	a := &Anfang{Dir: t.TempDir()}
	if w := frag(a, "/stand", "192.168.1.7", nil); !strings.Contains(w.Body.String(), konto) {
		t.Error(w.Body)
	}
	if w := frag(a, "/anmelden", "192.168.1.7", nil); w.Header().Get("Location") != "/" {
		t.Error(w.Header())
	}
}

func TestIntoTheMenuOnce(t *testing.T) {
	var da []string
	s := assistent(t, true, &da)
	a := &Anfang{Dir: t.TempDir(), Ziel: t.TempDir(), Paket: paket(t, "eins"), Bruecke: "http://127.0.0.1:8097", Key: "k"}
	c := &ha.Client{URL: s.URL, Token: "t"}
	// the files lie there already: no restart is needed
	if neu, err := a.auspacken(); !neu || err != nil {
		t.Fatal(neu, err)
	}
	a.Eintragen(context.Background(), c)
	a.Eintragen(context.Background(), c)
	if len(da) != 1 || da[0] != "http://127.0.0.1:8097 k" || a.jetzt(context.Background()) != fertig {
		t.Error(da, a.stand)
	}
	a.Paket = paket(t, "zwei")
	a.Eintragen(context.Background(), c)
	if b, _ := os.ReadFile(filepath.Join(a.Ziel, "www/teil.js")); string(b) != "zwei" || len(da) != 1 {
		t.Errorf("a new Homes: %q %v", b, da)
	}
}
