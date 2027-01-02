package ha

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mdopp/homes/internal/daheim"
)

// The answers are Home Assistant 2026.12's, shortened.
func TestASetupGoesStepByStep(t *testing.T) {
	gefragt := ""
	mux := http.NewServeMux()
	antwort := func(muster, body string) {
		mux.HandleFunc(muster, func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			gefragt += r.Method + string(b)
			io.WriteString(w, body)
		})
	}
	antwort("POST /api/config/config_entries/flow", `{"type":"form","flow_id":"f1","handler":"music_assistant","data_schema":[{"name":"use_app"}],"errors":null,"step_id":"on_supervisor"}`)
	antwort("GET /api/config/config_entries/flow/f1", `{"type":"external","flow_id":"f1","handler":"music_assistant","step_id":"onboarding","url":"http://ha:8123/app/x"}`)
	antwort("POST /api/config/config_entries/flow/f1", `{"type":"progress","flow_id":"f1","handler":"music_assistant","step_id":"install_app","progress_action":"install_app"}`)
	antwort("DELETE /api/config/config_entries/flow/f1", `{"message":"Flow aborted"}`)
	antwort("GET /api/config/config_entries/entry", `[{"entry_id":"e1","domain":"music_assistant","title":"Music Assistant","state":"loaded"}]`)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, ctx := &Client{URL: srv.URL, Token: "t"}, daheim.Erlaubt(context.Background())
	if a, err := c.Einrichten(ctx, "music_assistant"); err != nil || a.ID != "f1" || a.Schritt != "on_supervisor" || len(a.Felder) != 1 {
		t.Error(a, err)
	}
	if a, err := c.Weiter(ctx, "f1", map[string]any{"use_app": true}); err != nil || a.Art != "progress" || a.Schritt != "install_app" {
		t.Error(a, err)
	}
	if a, err := c.Ablauf(ctx, "f1"); err != nil || a.Adresse != "http://ha:8123/app/x" {
		t.Error(a, err)
	}
	if _, err := c.Ablauf(ctx, "weg"); !errors.Is(err, ErrNotFound) {
		t.Error("one that is over:", err)
	}
	if err := c.Abbrechen(ctx, "f1"); err != nil {
		t.Error(err)
	}
	if l, err := c.Eintraege(ctx, "music_assistant"); err != nil || len(l) != 1 || l[0].Stand != "loaded" {
		t.Error(l, err)
	}
	if want := `POST{"handler":"music_assistant","show_advanced_options":false}POST{"use_app":true}GETDELETEGET`; gefragt != want {
		t.Error(gefragt)
	}
	vorher := gefragt
	if _, err := c.Einrichten(context.Background(), "x"); err == nil || gefragt != vorher {
		t.Error("set up without leave to act on the house:", err)
	}
}
