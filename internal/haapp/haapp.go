// Package haapp is Homes as an app of Home Assistant OS, without Laib: what
// the Supervisor gives it instead of a box, and the two doors it has there.
//
// The panel (Tuer) is reached only through Home Assistant, which signed the
// person in. The house's door (Haus) is a port in the network for the
// displays, each with its own key; nothing else is behind it.
package haapp

import (
	"cmp"
	"crypto/subtle"
	"encoding/json"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path"
	"slices"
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
	// Rechner is the Home Assistant machine as a container sees it.
	Rechner = "172.30.32.1"
	// Pfad is where the panel's pages are among Homes' routes.
	Pfad = "/ha-app"
	// Admins is Home Assistant's group of administrators.
	Admins = "system-admin"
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

// Bruecke is the same door for Homes' integration, which puts its parts into
// Home Assistant's own menu: whoever shows the key says who asks.
// menue is what it puts there.
func Bruecke(key, secret string, menue []Punkt, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if key == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get(bruecke)), []byte(key)) != 1 {
			http.Error(w, "nur über Home Assistant", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/bereit" { // asked for nobody: Homes is there, and the key right
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string][]Punkt{"menue": menue})
			return
		}
		r.Header.Del(bruecke)
		hinein(w, r, secret, next)
	})
}

// Punkt is one entry of Home Assistant's menu: Homes' parts, or a program
// beside Homes that keeps its own door and opens in a tab of its own.
type Punkt struct {
	Pfad  string   `json:"pfad"` // the address in the browser
	Name  string   `json:"name"`
	Bild  string   `json:"bild"` // Home Assistant's name of the picture
	Teile []string `json:"teile,omitempty"`
	Link  string   `json:"link,omitempty"`
	Text  string   `json:"text,omitempty"` // one sentence beside the link
	Admin bool     `json:"admin,omitempty"`
}

// bruecke is the header with the integration's key.
const bruecke = "X-Homes-Schluessel"

// hinein hands the request on as the person Home Assistant names.
func hinein(w http.ResponseWriter, r *http.Request, secret string, next http.Handler) {
	r = r.Clone(r.Context())
	h := r.Header
	for _, k := range fremde {
		h.Del(k)
	}
	if a := woher(h.Values("X-Forwarded-For")); a != "" {
		h.Set("X-Forwarded-For", a)
	} else {
		h.Del("X-Forwarded-For")
	}
	if host := h.Get("X-Forwarded-Host"); host != "" { // the address in the browser: a change must come from it
		r.Host = host
	}
	if wer := cmp.Or(h.Get("X-Remote-User-Name"), h.Get("X-Remote-User-Id")); wer != "" && !strings.HasPrefix(wer, linkLogin) {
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
}

// woher is the asking device's address when it is in the house's network, ""
// when that is not certain. Home Assistant adds the address it sees; the
// Supervisor adds Home Assistant's own (Rechner) where the two speak over the
// network, and nothing where they share a socket (2026.12). One public address on the way, or a
// loopback (Nabu Casa's tunnel, a proxy on this machine), and it is outside.
func woher(kopf []string) string {
	wege := strings.Split(strings.Join(kopf, ","), ",")
	if n := len(wege) - 1; strings.TrimSpace(wege[n]) == Rechner {
		wege = wege[:n]
	}
	if len(wege) == 0 {
		return ""
	}
	for i, w := range wege {
		a, err := netip.ParseAddr(strings.TrimSpace(w))
		if err != nil || !a.Unmap().IsPrivate() || eigene.Contains(a.Unmap()) {
			return ""
		}
		wege[i] = a.Unmap().String()
	}
	return wege[len(wege)-1]
}

// eigene are the containers' own addresses: a proxy running as an app.
var eigene = netip.MustParsePrefix("172.30.0.0/16")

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
