// Package haapp is Homes as an app of Home Assistant OS, without Laib: what
// the Supervisor gives it instead of a box, and the two doors it has there.
//
// The panel (Tuer) is reached only through Home Assistant, which signed the
// person in. The house's door (Haus) is a port in the network for the
// displays, each with its own key; nothing else is behind it.
package haapp

import (
	"cmp"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"
)

const (
	// supervisor is the only address the panel's requests come from.
	supervisor = "172.30.32.2"
	// TuerPort and HausPort are the ports of the two doors in the container.
	TuerPort, HausPort = "8099", "8650"
	// Pfad is where the panel's pages are among Homes' routes.
	Pfad = "/ha-app"
	// Admins is Home Assistant's group of administrators.
	Admins = "system-admin"
)

// An says whether Homes runs as such an app.
func An() bool { return os.Getenv("HOMES_ALS_APP") == "1" && os.Getenv("SUPERVISOR_TOKEN") != "" }

// Wahl is what the person set on the app's page in Home Assistant.
type Wahl struct {
	Einkaufsliste string   `json:"einkaufsliste"` // a list there, todo.…; "": the first
	Kalender      []string `json:"kalender"`      // the calendars every display may show; none: none
	Name          string   `json:"name"`          // the assistant's
}

// Umgebung sets what Homes reads from its environment, where nothing is set:
// Home Assistant behind the Supervisor, and the folders an app has.
func Umgebung() {
	for k, v := range map[string]string{
		"HOMES_HA_URL": "http://supervisor/core", "HOMES_HA_TOKEN": os.Getenv("SUPERVISOR_TOKEN"),
		"HOMES_DATA": "/data", "HOMES_RADIO_DIR": "/data/radio", "HOMES_NOTES_DIR": "/share/homes/notizen",
		"HOMES_HOERBUECHER_DIR": "/media/hoerbuecher",
	} {
		if os.Getenv(k) == "" {
			os.Setenv(k, v)
		}
	}
	for _, k := range []string{"HOMES_RADIO_DIR", "HOMES_NOTES_DIR", "HOMES_HOERBUECHER_DIR"} {
		os.MkdirAll(os.Getenv(k), 0o755) // what cannot be made is said by who needs it
	}
}

// Lesen reads the person's choice from dir; none made yet is the empty one.
func Lesen(dir string) (w Wahl, err error) {
	b, err := os.ReadFile(path.Join(dir, "options.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return w, nil
	}
	if err != nil {
		return w, err
	}
	return w, json.Unmarshal(b, &w)
}

// fremde are the headers only Homes' own proxy may say.
var fremde = []string{"X-Homes-Proxy", "Remote-User", "Remote-Name", "Remote-Email", "Remote-Groups"}

func von(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	return host
}

// Tuer is the panel's door: from the Supervisor only, with the person it
// names, on to next below Pfad with secret. Whether they are at home it does
// not know, so it does not say.
func Tuer(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if von(r) != supervisor {
			http.Error(w, "nur über Home Assistant", http.StatusForbidden)
			return
		}
		r = r.Clone(r.Context())
		h := r.Header
		for _, k := range fremde {
			h.Del(k)
		}
		h.Del("X-Forwarded-For")
		if host := h.Get("X-Forwarded-Host"); host != "" { // the address in the browser: a change must come from it
			r.Host = host
		}
		if wer := cmp.Or(h.Get("X-Remote-User-Name"), h.Get("X-Remote-User-Id")); wer != "" {
			h.Set("Remote-User", wer)
			h.Set("Remote-Name", cmp.Or(h.Get("X-Remote-User-Display-Name"), wer))
			h.Set("X-Homes-Proxy", secret)
		}
		if slices.Contains(strings.Split(h.Get("X-Remote-User-Groups"), ","), Admins) {
			h.Set("Remote-Groups", "admins")
		}
		r.URL.Path = Pfad + path.Clean("/"+r.URL.Path)
		if r.URL.Path == Pfad+"/" {
			r.URL.Path = Pfad
		}
		r.URL.RawPath = ""
		next.ServeHTTP(w, r)
	})
}

// imHaus are the paths a device in the network may ask: the displays' own,
// the page that is one, and the page that puts Homes on an e-reader.
func imHaus(p string) bool {
	return p == "/healthz" || p == "/display" || p == "/napi/anzeige" || strings.HasPrefix(p, "/napi/anzeige/") ||
		p == "/gast/kobo" || strings.HasPrefix(p, "/gast/kobo/")
}

// Haus is the network's door. There is no proxy before it, so it says itself
// where a request comes from.
func Haus(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if path.Clean("/"+r.URL.Path) != r.URL.Path || !imHaus(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		r = r.Clone(r.Context())
		for _, k := range fremde {
			r.Header.Del(k)
		}
		r.Header.Set("X-Forwarded-For", von(r))
		next.ServeHTTP(w, r)
	})
}
