package ha

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/daheim"
)

// Only the named calendars are asked; a whole day and a time of day both come
// out in the house's time, the earliest first.
func TestTermine(t *testing.T) {
	berlin, _ := time.LoadLocation("Europe/Berlin")
	var was map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&was)
		w.Write([]byte(`{"service_response":{"calendar.a":{"events":[{"start":"2026-12-31T18:00:00+01:00","end":"2026-12-31T19:00:00+01:00","summary":"Essen"},{"start":"2026-12-31","end":"2027-01-01","summary":"Silvester"},{"start":"kaputt","end":"","summary":"x"}]}}}`))
	}))
	defer srv.Close()
	c := &Client{URL: srv.URL, Token: "x"}
	von := time.Date(2026, 12, 31, 0, 0, 0, 0, berlin)
	ts, err := c.Termine(daheim.Erlaubt(t.Context()), []string{"calendar.a"}, von, von.AddDate(0, 0, 1), berlin)
	if err != nil || len(ts) != 2 || ts[0].Was != "Silvester" || !ts[0].GanzerTag || !ts[0].Von.Equal(von) || ts[1].Von.Hour() != 18 || ts[1].GanzerTag {
		t.Fatalf("%+v %v", ts, err)
	}
	if k, _ := was["entity_id"].([]any); len(k) != 1 || k[0] != "calendar.a" {
		t.Errorf("asked for %v", was)
	}
	was = nil
	if ts, err := c.Termine(t.Context(), nil, von, von, berlin); err != nil || ts != nil || was != nil {
		t.Errorf("no calendar chosen, and asked all the same: %v %v %v", ts, err, was)
	}
}
