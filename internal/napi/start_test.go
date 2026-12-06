package napi

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/mdopp/homes/internal/modul"
)

// TestStartIsTheOneOrder: GET /napi/start is modul.Start, the order the
// web's Start draws (owner 2026-12-06), behind the device's bearer.
func TestStartIsTheOneOrder(t *testing.T) {
	h, _ := kannBox(t)
	code, body := raw(t, h, "GET", "/napi/start", "dev1", "")
	if code != http.StatusOK {
		t.Fatalf("GET /napi/start: %d %s", code, body)
	}
	var got struct {
		Abschnitte []string `json:"abschnitte"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	if !slices.Equal(got.Abschnitte, modul.Start) {
		t.Errorf("abschnitte %v, want %v", got.Abschnitte, modul.Start)
	}
	if code, _ := raw(t, h, "GET", "/napi/start", "", ""); code != http.StatusUnauthorized {
		t.Errorf("without a device: %d, want 401", code)
	}
}
