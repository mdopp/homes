package haapp

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func frage(h http.Handler, von, pfad string, kopf map[string]string) (int, *http.Request) {
	r := httptest.NewRequest("GET", pfad, nil)
	r.RemoteAddr = von + ":4711"
	for k, v := range kopf {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code, r
}

func TestThePanelTakesThePersonFromTheSupervisorAlone(t *testing.T) {
	var sah *http.Request
	h := Tuer("geheim", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { sah = r }))
	alle := map[string]string{"X-Remote-User-Id": "ab12", "X-Remote-User-Name": "anna", "X-Remote-User-Display-Name": "Anna",
		"X-Remote-User-Groups": "system-admin", "X-Forwarded-Host": "ha.test:8123", "X-Forwarded-For": "8.8.8.8", "Remote-User": "wer", "X-Homes-Proxy": "x"}
	if c, _ := frage(h, "192.168.1.5", "/", alle); c != http.StatusForbidden || sah != nil {
		t.Fatalf("another address got in: %d", c)
	}
	frage(h, supervisor, "/", alle)
	if sah == nil || sah.URL.Path != Pfad || sah.Host != "ha.test:8123" {
		t.Fatalf("%+v", sah)
	}
	for k, want := range map[string]string{"Remote-User": "anna", "Remote-Name": "Anna", "Remote-Groups": "admins", "X-Homes-Proxy": "geheim", "X-Forwarded-For": ""} {
		if got := sah.Header.Get(k); got != want {
			t.Errorf("%s: %q, want %q", k, got, want)
		}
	}
	frage(h, supervisor, "/displays", map[string]string{"X-Remote-User-Id": "cd34", "X-Remote-User-Groups": "system-users", "Remote-Groups": "admins"})
	if sah.URL.Path != Pfad+"/displays" || sah.Header.Get("Remote-User") != "cd34" || sah.Header.Get("Remote-Groups") != "" {
		t.Errorf("a person who is no admin: %s %v", sah.URL.Path, sah.Header)
	}
	frage(h, supervisor, "/", map[string]string{"Remote-User": "anna", "X-Homes-Proxy": "geheim"})
	if sah.Header.Get("Remote-User") != "" || sah.Header.Get("X-Homes-Proxy") != "" {
		t.Error("nobody named, and somebody all the same")
	}
}

func TestTheHousesDoorShowsOnlyWhatADisplayOrAGuestNeeds(t *testing.T) {
	var sah *http.Request
	h := Haus("", MenschenIn(t.TempDir()), http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { sah = r }))
	for p, darf := range map[string]bool{"/napi/anzeige": true, "/napi/anzeige/bild.png": true, "/display": true, "/gast/kobo": true, "/gast/abc": true, "/healthz": true,
		"/": false, "/start": false, "/ha-app": false, "/napi/anzeigen": false, "/napi/kann": false, "/mcp/haushalt": false, "/gast": false, "/napi/anzeige/../kann": false, "//display": false} {
		sah = nil
		c, _ := frage(h, "192.168.1.5", p, map[string]string{"Remote-User": "anna", "X-Homes-Proxy": "x", "X-Forwarded-For": "8.8.8.8"})
		if (sah != nil) != darf {
			t.Errorf("%s: %d, let in %v", p, c, sah != nil)
		}
		if sah != nil && (sah.Header.Get("Remote-User") != "" || sah.Header.Get("X-Homes-Proxy") != "" || sah.Header.Get("X-Forwarded-For") != "192.168.1.5") {
			t.Errorf("%s: %v", p, sah.Header)
		}
	}
}

func TestTheChoiceStaysAndMayBeMissing(t *testing.T) {
	dir := t.TempDir()
	s, err := Oeffnen(dir)
	if err != nil || s.Wahl().Einkaufsliste != "" || (*Speicher)(nil).Wahl().Kalender != nil {
		t.Fatal(s, err)
	}
	if err := s.Setzen(Wahl{"todo.x", []string{"calendar.y"}}); err != nil {
		t.Fatal(err)
	}
	if s, err = Oeffnen(dir); err != nil || s.Wahl().Einkaufsliste != "todo.x" || len(s.Wahl().Kalender) != 1 {
		t.Fatal(s, err)
	}
	os.WriteFile(filepath.Join(dir, "ha-wahl.json"), []byte("{"), 0o600)
	if _, err := Oeffnen(dir); err == nil {
		t.Error("a broken choice is said nowhere")
	}
}

func TestOnlyTheSupervisorsKeyAndTheAppsOwnWordMakeItAnApp(t *testing.T) {
	t.Setenv("HOMES_ALS_APP", "1")
	t.Setenv("SUPERVISOR_TOKEN", "")
	if An() {
		t.Error("without the Supervisor")
	}
	t.Setenv("SUPERVISOR_TOKEN", "x")
	if !An() {
		t.Error("with both")
	}
	t.Setenv("HOMES_ALS_APP", "")
	if An() {
		t.Error("without the app's word")
	}
}
