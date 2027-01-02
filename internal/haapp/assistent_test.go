package haapp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheAssistantsKeyIsMadeOnceAndKept(t *testing.T) {
	dir := t.TempDir()
	a, err := Schluessel(dir, "ha-assistent")
	b, err2 := Schluessel(dir, "ha-assistent")
	if err != nil || err2 != nil || a != b || len(a) < 40 {
		t.Error(len(a), a == b, err, err2)
	}
	if fi, _ := os.Stat(filepath.Join(dir, "ha-assistent.key")); fi.Mode().Perm() != 0o600 {
		t.Error("others may read it:", fi.Mode())
	}
}

func TestTheAssistantsDoorHasOnePathAndNoPerson(t *testing.T) {
	var kopf http.Header
	h := NurAssistent(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { kopf = r.Header }))
	for pfad, want := range map[string]int{AssistentPfad: 200, "/": 404, "/ha-app": 404, "/napi/kann": 404, AssistentPfad + "/": 404, "/x/.." + AssistentPfad: 404} {
		w, r := httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil)
		r.URL.Path = pfad
		r.Header.Set("Remote-User", "anna")
		r.Header.Set("X-Homes-Proxy", "x")
		r.Header.Set("X-Forwarded-For", "192.168.1.5")
		r.Header.Set("Authorization", "Bearer k")
		if h.ServeHTTP(w, r); w.Code != want {
			t.Errorf("%s: %d", pfad, w.Code)
		}
	}
	if kopf.Get("Remote-User")+kopf.Get("X-Homes-Proxy")+kopf.Get("X-Forwarded-For") != "" || kopf.Get("Authorization") != "Bearer k" {
		t.Error(kopf)
	}
}

func TestHomeAssistantIsToldWhereAndWithWhichKey(t *testing.T) {
	var was struct {
		Service string
		Config  map[string]string
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/discovery" || r.Header.Get("Authorization") != "Bearer sup" {
			t.Error(r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&was)
	}))
	defer srv.Close()
	t.Setenv("HOMES_HA_URL", srv.URL+"/core")
	t.Setenv("SUPERVISOR_TOKEN", "sup")
	Melden(t.Context(), "mcp", AssistentPort+AssistentPfad, "k")
	if was.Service != "mcp" || was.Config["token"] != "k" || !strings.HasSuffix(was.Config["url"], ":8098/mcp/haushalt") {
		t.Error(was)
	}
}
