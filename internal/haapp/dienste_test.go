package haapp

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// alleDrei answers as Jellyfin, Paperless and Radicale do; the account is anna, pw.
func alleDrei(t *testing.T) (*httptest.Server, *int) {
	t.Helper()
	gemacht := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gut := strings.Contains(string(b), `"anna"`) && strings.Contains(string(b), `"pw"`)
		switch r.Method + " " + r.URL.Path {
		case "GET /System/Info/Public":
			io.WriteString(w, `{"ProductName":"Jellyfin Server"}`)
		case "POST /Users/AuthenticateByName":
			if !gut {
				w.WriteHeader(401)
				return
			}
			io.WriteString(w, `{"AccessToken":"admin"}`)
		case "GET /Auth/Keys":
			if !strings.Contains(r.Header.Get("Authorization"), `Token="admin"`) {
				w.WriteHeader(401)
				return
			}
			if gemacht == 0 {
				io.WriteString(w, `{"Items":[{"AccessToken":"x","AppName":"other"}]}`)
				return
			}
			io.WriteString(w, `{"Items":[{"AccessToken":"jf-key","AppName":"Homes"}]}`)
		case "POST /Auth/Keys":
			gemacht++
			w.WriteHeader(204)
		case "GET /accounts/login/":
			io.WriteString(w, `<title>Paperless-ngx sign in</title>`)
		case "POST /api/token/":
			if !gut {
				w.WriteHeader(400)
				return
			}
			io.WriteString(w, `{"token":"pl-key"}`)
		case "GET /.web/":
			io.WriteString(w, `<title>Radicale Web Interface</title>`)
		case "PROPFIND /anna/":
			if n, p, _ := r.BasicAuth(); n != "anna" || p != "pw" {
				w.WriteHeader(401)
				return
			}
			w.WriteHeader(207)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &gemacht
}

func TestAServiceIsConnectedByNameAndPasswordAndKeepsOnlyItsKey(t *testing.T) {
	srv, gemacht := alleDrei(t)
	dir := t.TempDir()
	s, err := DiensteIn(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range Arten {
		if err := s.Verbinden(t.Context(), a.ID, srv.URL+"/", "", "anna", "falsch"); err != ErrAnmeldung {
			t.Errorf("%s with a wrong password: %v", a.ID, err)
		}
		if err := s.Verbinden(t.Context(), a.ID, srv.URL+"/", "http://ha.test:1", "anna", "pw"); err != nil {
			t.Fatalf("%s: %v", a.ID, err)
		}
	}
	s.Verbinden(t.Context(), "jellyfin", srv.URL, "", "anna", "pw")
	if *gemacht != 1 {
		t.Errorf("%d keys made, one is enough", *gemacht)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "ha-dienste.json"))
	if fi, _ := os.Stat(filepath.Join(dir, "ha-dienste.json")); fi.Mode().Perm() != 0o600 {
		t.Error("others may read the keys:", fi.Mode())
	}
	if strings.Count(string(b), `"pw"`) != 1 { // Radicale's alone
		t.Error("a password is kept that need not be")
	}
	if s, err = DiensteIn(dir); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{"HOMES_JELLYFIN_KEY": "jf-key", "HOMES_JELLYFIN_TOKEN": "admin", "HOMES_PAPERLESS_TOKEN": "pl-key", "HOMES_PAPERLESS_PUBLIC_URL": "http://ha.test:1", "HOMES_RADICALE_USER": "anna", "HOMES_RADICALE_URL": srv.URL} {
		if got := s.Umgebung()[k]; got != want {
			t.Errorf("%s = %q", k, got)
		}
	}
	if j, _ := json.Marshal(s.Alle()); strings.Contains(string(j), "key") || strings.Contains(string(j), "admin") || strings.Contains(string(j), `"pw"`) {
		t.Errorf("the page learns a key: %s", j)
	}
	if err := s.Trennen("jellyfin"); err != nil || s.Umgebung()["HOMES_JELLYFIN_URL"] != "" {
		t.Error("still there:", err)
	}
}

func TestWhatIsNoSuchServiceIsSaid(t *testing.T) {
	s, _ := DiensteIn(t.TempDir())
	leer := httptest.NewServer(http.NotFoundHandler())
	defer leer.Close()
	for adresse, want := range map[string]error{"": ErrAdresse, "jellyfin": ErrAdresse, "file:///etc/passwd": ErrAdresse, "http://a:b@c": ErrAdresse, leer.URL: ErrStumm, "http://127.0.0.1:1": ErrStumm} {
		if err := s.Verbinden(t.Context(), "jellyfin", adresse, "", "anna", "pw"); err != want {
			t.Errorf("%q: %v", adresse, err)
		}
	}
	if len(s.Alle()) != 0 {
		t.Error("kept all the same")
	}
}

func TestTheServicesOnTheSameMachineAreFound(t *testing.T) {
	srv, _ := alleDrei(t)
	u, _ := url.Parse(srv.URL)
	host, port, _ := net.SplitHostPort(u.Host)
	alt := Arten[0].Ports
	Arten[0].Ports = []string{"1", port}
	defer func() { Arten[0].Ports = alt }()
	if got := Suchen(t.Context(), host); got["jellyfin"] != srv.URL {
		t.Error(got)
	}
}
