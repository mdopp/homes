package ha_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// What is set up is a device with its names and ways; refused and switched off ones are not.
func TestWhatTheHouseHasAlready(t *testing.T) {
	mux := http.NewServeMux()
	f := hafake.New("t")
	defer f.Close()
	ziel, _ := url.Parse(f.URL)
	mux.HandleFunc("GET /api/config/config_entries/entry", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `[{"entry_id":"e1","domain":"ipp","title":"EPSON","source":"zeroconf","disabled_by":null},
			{"entry_id":"e2","domain":"fritz","title":"7590","source":"ignore","disabled_by":null},
			{"entry_id":"e3","domain":"hue","title":"Hue","source":"user","disabled_by":"user"}]`)
	})
	mux.Handle("/", httputil.NewSingleHostReverseProxy(ziel))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	f.SetRegistries(nil, []map[string]any{
		{"id": "d1", "area_id": "az", "disabled_by": nil, "name": "EPSON WF-3540", "name_by_user": "Drucker", "model": "WF-3540", "config_entries": []string{"e1", "e2"}},
		{"id": "d2", "area_id": nil, "disabled_by": nil, "name": "7590", "name_by_user": nil, "model": nil, "config_entries": []string{"e2"}},
	}, nil)
	l, err := (&ha.Client{URL: srv.URL, Token: "t"}).Vorhandenes(daheim.Erlaubt(context.Background()))
	if err != nil || len(l) != 2 || l[0].Namen[0] != "EPSON" || l[1].Namen[0] != "Drucker" || len(l[1].Namen) != 3 || l[1].Raum != "az" || len(l[1].Dienste) != 1 {
		t.Errorf("%+v %v", l, err)
	}
}
