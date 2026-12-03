package napi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/messen"
	"github.com/mdopp/homes/internal/telefon"
)

// homes ADR 0006 §5, §6: a request for anna is a messung frame on her
// phones' streams only, waits for her phones only, the first to answer
// takes it, and only that phone's result counts.
func TestAMeasurementWaitsForThePersonsPhonesOnly(t *testing.T) {
	store, err := messen.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	geraete := map[string]telefon.Geraet{"anna1": {ID: "d1", Name: "Pixel", Person: "anna"}, "anna2": {ID: "d2", Name: "Tablet", Person: "anna"},
		"ben1": {ID: "d3", Name: "Fairphone", Person: "ben"}}
	h := Handler(Config{Validate: StaticValidator([]string{"anna1", "anna2", "ben1", "nobody1"}), Messen: store,
		Whoami: func(b string) (string, bool) { g, ok := geraete[b]; return g.Person, ok },
		Geraet: func(b string) (telefon.Geraet, bool) { g, ok := geraete[b]; return g, ok }})
	srv := httptest.NewServer(h)
	defer srv.Close()
	streams := map[string]<-chan string{}
	for _, dev := range []string{"anna1", "ben1"} {
		resp, lines := stream(t, srv.URL, dev)
		defer resp.Body.Close()
		streams[dev] = lines
	}
	time.Sleep(50 * time.Millisecond)
	a, err := store.Neu("anna", "", "claude:werkstatt", "ipp", "ipp://drucker.local/ipp/print", 0, false, false, 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	frames := func(dev string) (out []string) {
		deadline := time.After(150 * time.Millisecond)
		for {
			select {
			case l := <-streams[dev]:
				if l != "" && l[0] != ':' {
					out = append(out, l)
				}
			case <-deadline:
				return out
			}
		}
	}
	if got := frames("anna1"); len(got) != 2 || got[0] != "event: messung" || got[1] != `data: {"id":"`+a.ID+`"}` {
		t.Errorf("anna's phone: %q", got)
	}
	if got := frames("ben1"); len(got) != 0 {
		t.Errorf("ben hears anna's request: %q", got)
	}
	call := func(dev, method, path, body string) (int, map[string]any) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+dev)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	code, list := call("anna1", "GET", "/napi/messen", "")
	ms, _ := list["messungen"].([]any)
	if code != 200 || len(ms) != 1 {
		t.Fatalf("anna's list: %d %v", code, list)
	}
	m := ms[0].(map[string]any)
	for _, k := range []string{"id", "art", "ziel", "port", "tls", "kopf", "beschreibung", "von", "bis_ms"} {
		if _, ok := m[k]; !ok {
			t.Errorf("the app's key %s is missing: %v", k, m)
		}
	}
	if m["beschreibung"] != "Wie geht es dem Drucker ipp://drucker.local/ipp/print?" || m["von"] != "claude:werkstatt" {
		t.Errorf("as the app reads it: %v", m)
	}
	if _, l := call("ben1", "GET", "/napi/messen", ""); len(l["messungen"].([]any)) != 0 {
		t.Errorf("ben's list: %v", l)
	}
	if code, _ := call("nobody1", "GET", "/napi/messen", ""); code != 403 {
		t.Errorf("a device of nobody: %d", code)
	}
	if code, out := call("ben1", "POST", "/napi/messen/"+a.ID+"/antwort", `{"erlaubt":true}`); code != 404 || out["fehler"] == nil {
		t.Errorf("ben answers anna's: %d %v", code, out)
	}
	if code, _ := call("anna1", "POST", "/napi/messen/"+a.ID+"/antwort", `{}`); code != 400 {
		t.Errorf("no erlaubt: %d", code)
	}
	if code, out := call("anna1", "POST", "/napi/messen/"+a.ID+"/antwort", `{"erlaubt":true}`); code != 200 || out["ok"] != true {
		t.Fatalf("anna's yes: %d %v", code, out)
	}
	if code, out := call("anna2", "POST", "/napi/messen/"+a.ID+"/antwort", `{"erlaubt":false}`); code != 409 || out["fehler"] != saysMessungWeg {
		t.Errorf("her second phone: %d %v", code, out)
	}
	if code, _ := call("anna2", "POST", "/napi/messen/"+a.ID+"/ergebnis", `{"ok":true}`); code != 404 {
		t.Errorf("a result from the phone that did not say yes: %d", code)
	}
	if code, _ := call("anna1", "POST", "/napi/messen/"+a.ID+"/ergebnis", strings.Repeat("x", messen.MaxErgebnis+1)); code != 400 {
		t.Errorf("an oversized result: %d", code)
	}
	if code, _ := call("anna1", "POST", "/napi/messen/"+a.ID+"/ergebnis", `{"ok":true,"zusammenfassung":"bereit, Schwarz 40 %","ms":80,"daten":{"zustand":"idle"}}`); code != 200 {
		t.Fatalf("the result: %d", code)
	}
	if got, _ := store.Eine(a.ID); got.Status != messen.Gemessen || got.GeraetName != "Pixel" || got.Ergebnis.Zusammenfassung != "bereit, Schwarz 40 %" {
		t.Errorf("kept: %+v", got)
	}
	if code, out := call("anna1", "POST", "/napi/messen/"+a.ID+"/ergebnis", `{"ok":true}`); code != 409 {
		t.Errorf("a second result: %d %v", code, out)
	}
}

func messenStore(t *testing.T) *messen.Store {
	s, err := messen.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Without the queue (no HOMES_MESSEN_TOKEN) /napi/messen is the one 404.
func TestNoQueueNoMeasurements(t *testing.T) {
	h := Handler(Config{Validate: StaticValidator([]string{"anna1"})})
	req := httptest.NewRequest("GET", "/napi/messen", nil)
	req.Header.Set("Authorization", "Bearer anna1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 404 {
		t.Errorf("without the queue: %d", w.Code)
	}
}
