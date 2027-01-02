// Package haapp is Homes as an app of Home Assistant OS, without Laib: what
// the Supervisor gives it instead of a box, and the two doors it has there.
//
// The panel (Tuer) is reached only through Home Assistant, which signed the
// person in. The house's door (Haus) is a port in the network for the
// displays, each with its own key; nothing else is behind it.
package haapp

import (
	"cmp"
	"maps"
	"net"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/mdopp/homes/internal/protokoll"
)

const (
	// supervisor is the only address the panel's requests come from.
	supervisor = "172.30.32.2"
	// TuerPort and HausPort are the ports of the two doors in the container.
	TuerPort, HausPort = "8099", "8650"
	// AssistentPort is where the household's assistant finds what Homes can
	// do. It is not published: only Home Assistant and its apps reach it.
	AssistentPort = "8098"
	// BrueckePort is where Homes' integration asks for its pages.
	BrueckePort = "8097"
	// AssistentPfad is what is there.
	AssistentPfad = "/mcp/haushalt"
)

// An says whether Homes runs as such an app.
func An() bool { return os.Getenv("HOMES_ALS_APP") == "1" && os.Getenv("SUPERVISOR_TOKEN") != "" }

// Umgebung sets what Homes reads from its environment, where nothing is set:
// Home Assistant behind the Supervisor, the folders an app has, and the
// services connected in the panel.
func Umgebung() {
	umgebung := map[string]string{
		"HOMES_HA_URL": "http://supervisor/core", "HOMES_HA_TOKEN": os.Getenv("SUPERVISOR_TOKEN"),
		"HOMES_DATA": "/data", "HOMES_RADIO_DIR": "/data/radio", "HOMES_NOTES_DIR": "/share/homes/notizen",
		"HOMES_HOERBUECHER_DIR": "/media/hoerbuecher",
	}
	dir := cmp.Or(os.Getenv("HOMES_DATA"), umgebung["HOMES_DATA"])
	k, err := Schluessel(dir, "ha-assistent")
	if err != nil {
		protokoll.Printf("homes: ha-app: no key for an assistant: %v", err)
	}
	umgebung["HOMES_HAUSHALT_TOKEN"] = k
	d, err := DiensteIn(dir)
	if err != nil {
		protokoll.Printf("homes: ha-app: reading the services: %v", err)
	}
	maps.Copy(umgebung, d.Umgebung())
	for k, v := range umgebung {
		if os.Getenv(k) == "" {
			os.Setenv(k, v)
		}
	}
	for _, k := range []string{"HOMES_RADIO_DIR", "HOMES_NOTES_DIR", "HOMES_HOERBUECHER_DIR"} {
		os.MkdirAll(os.Getenv(k), 0o755) // what cannot be made is said by who needs it
	}
}

func von(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	return host
}

// Tuer is the panel's door: from the Supervisor only, with the person it
// names, on to next below Pfad with secret, and from the house where every
// address on the way is one of the house's (woher).
func Tuer(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if von(r) != supervisor {
			http.Error(w, "nur über Home Assistant", http.StatusForbidden)
			return
		}
		hinein(w, r, secret, next)
	})
}

// imHaus are the paths a device in the network may ask: the displays' own,
// the page that is one, and the guests' (a link of their own each), among
// them the page that puts Homes on an e-reader.
func imHaus(p string) bool {
	return p == "/healthz" || p == "/display" || p == "/napi/anzeige" || strings.HasPrefix(p, "/napi/anzeige/") ||
		strings.HasPrefix(p, "/gast/")
}

// Haus is the network's door. There is no proxy before it, so it says itself
// where a request comes from. A person with a link of their own gets the
// panel's pages through it, with secret (ich).
func Haus(secret string, menschen *Menschen, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sauber, mensch := path.Clean("/"+r.URL.Path), strings.HasPrefix(r.URL.Path, IchPfad)
		if sauber != r.URL.Path && r.URL.Path != IchPfad || !mensch && !imHaus(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		r = r.Clone(r.Context())
		for _, k := range fremde {
			r.Header.Del(k)
		}
		r.Header.Set("X-Forwarded-For", von(r))
		if mensch {
			ich(w, r, secret, menschen, next)
			return
		}
		next.ServeHTTP(w, r)
	})
}
