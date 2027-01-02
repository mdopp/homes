// homes-setup is Homes Setup (homes#702): an admin's page in Home Assistant's
// menu. As an app of Home Assistant OS it needs the Supervisor's door and
// nothing else; beside Homes on a NAS it reads the two keys Homes keeps for it.
package main

import (
	"cmp"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/allein"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/setup"
)

func main() {
	addr, tuer := ":"+haapp.TuerPort, http.Handler(nil)
	if allein.An() {
		addr, tuer = "127.0.0.1:"+haapp.SetupPort, nebenHomes(cmp.Or(os.Getenv("HOMES_ZUGANG"), "/zugang"), cmp.Or(os.Getenv("HOMES_DATA"), "/data"))
	} else {
		tuer = haapp.Tuer("", unter(&setup.Setup{Haus: &ha.Client{URL: "http://supervisor/core", Token: os.Getenv("SUPERVISOR_TOKEN")}, Dir: "/data"}))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok\n") })
	mux.Handle("/", tuer)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	protokoll.Fatalf("homes-setup: %v", srv.ListenAndServe())
}

// unter takes off the path both doors put before.
func unter(s http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = "/" + strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, haapp.Pfad), "/")
		s.ServeHTTP(w, r)
	})
}

// nebenHomes reads the keys with every request: they come with the first
// start's sign-in, after this program.
func nebenHomes(zugang, dir string) http.Handler {
	lies := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(zugang, name))
		return strings.TrimSpace(string(b))
	}
	var mu sync.Mutex
	var s *setup.Setup
	var mit string
	weiter := unter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if k := lies("ha-zugang.key"); s == nil || k != mit {
			mit, s = k, &setup.Setup{Haus: &ha.Client{URL: allein.Adresse(), Token: k}, Dir: dir, Wege: wege}
		}
		jetzt := s
		mu.Unlock()
		jetzt.ServeHTTP(w, r)
	}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		haapp.Bruecke{Key: lies("ha-integration.key"), Weiter: weiter}.ServeHTTP(w, r)
	})
}

// wege are Homes' own pages for an admin, beside it on a NAS.
var wege = [][3]string{
	{"../?teile=personen&name=Personen&von=setup#personen", "Personen", "Wer was sehen und schalten darf"},
	{"../?teile=gaeste&name=G%C3%A4ste&von=setup#gaeste", "Gäste", "Ein Link für Besuch, mit den Räumen, die du erlaubst"},
	{"../anzeigen?von=setup", "Displays", "Ein altes Tablet oder ein E-Reader als Anzeige für einen Raum"},
	{"../?teile=dienste&name=Dienste&von=setup#dienste", "Dienste", "Jellyfin, Paperless und Radicale verbinden"},
}
