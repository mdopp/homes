package einkauf

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
)

// The household's list is the one Home Assistant has: what stands there is
// read, and a new line, a tick and a line taken away are its own services.
func TestTheShoppingListIsHomeAssistants(t *testing.T) {
	var rufe []string
	zeilen := []map[string]any{{"uid": "1", "summary": "Brot", "status": "completed"}, {"uid": "2", "summary": "2 l Milch", "status": "needs_action"}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/states" {
			json.NewEncoder(w).Encode([]map[string]any{{"entity_id": "light.x", "state": "on"}, {"entity_id": "todo.einkauf", "state": "1"}})
			return
		}
		var was map[string]any
		json.NewDecoder(r.Body).Decode(&was)
		if was["entity_id"] != "todo.einkauf" {
			t.Errorf("another list: %v", was)
		}
		dienst := strings.TrimPrefix(r.URL.Path, "/api/services/todo/")
		if dienst == "get_items" {
			json.NewEncoder(w).Encode(map[string]any{"service_response": map[string]any{"todo.einkauf": map[string]any{"items": zeilen}}})
			return
		}
		j, _ := json.Marshal(was)
		rufe = append(rufe, dienst+" "+string(j))
		w.Write([]byte("[]"))
	}))
	defer srv.Close()
	ctx := daheim.Erlaubt(t.Context())
	l := AusHA(&ha.Client{URL: srv.URL, Token: "x"}, func() string { return "" })
	its, err := l.DAV.ListItems(ctx, l.Ref)
	if err != nil || len(its) != 2 || its[0].Summary != "2 l Milch" || its[0].Done || !its[1].Done {
		t.Fatalf("%+v %v", its, err)
	}
	if _, err := l.DAV.AddItem(ctx, l.Ref, "Käse", ""); err != nil {
		t.Fatal(err)
	}
	its[0].Done = true
	if err := l.DAV.UpdateItem(ctx, its[0]); err != nil {
		t.Fatal(err)
	}
	if err := l.DAV.DeleteItem(ctx, its[1]); err != nil {
		t.Fatal(err)
	}
	want := []string{`add_item {"entity_id":"todo.einkauf","item":"Käse"}`,
		`update_item {"entity_id":"todo.einkauf","item":"2","rename":"2 l Milch","status":"completed"}`,
		`remove_item {"entity_id":"todo.einkauf","item":"1"}`}
	if strings.Join(rufe, "\n") != strings.Join(want, "\n") {
		t.Errorf("asked:\n%s", strings.Join(rufe, "\n"))
	}
}
