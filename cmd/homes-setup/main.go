// homes-setup is Homes Setup as an app of Home Assistant OS (homes#702): an
// admin's page in the menu. It needs Home Assistant's door and nothing else.
package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/setup"
)

func main() {
	s := &setup.Setup{Haus: &ha.Client{URL: "http://supervisor/core", Token: os.Getenv("SUPERVISOR_TOKEN")}, Dir: "/data"}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok\n") })
	mux.Handle("/", haapp.Tuer("", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = "/" + strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, haapp.Pfad), "/")
		s.ServeHTTP(w, r)
	})))
	srv := &http.Server{Addr: ":" + haapp.TuerPort, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
