// Package haapp puts Homes' everyday pages into Home Assistant's own menu:
// the door Homes' extension there asks at, and who it asks for.
package haapp

import (
	"cmp"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"net/netip"
	"path"
	"slices"
	"strings"
)

const (
	// SetupPort is where Homes Setup answers Homes on a NAS, on that machine only.
	SetupPort = "8096"
	// Pfad is where these pages are among Homes' routes.
	Pfad = "/ha-app"
	// Admins is Home Assistant's group of administrators.
	Admins = "system-admin"
	// Rechner is the Home Assistant machine as a container of its own sees it.
	Rechner = "172.30.32.1"
	// bruecke is the header with the extension's key.
	bruecke = "X-Homes-Schluessel"
	// Nummer is the header with the number the household's sign-in gave the person.
	Nummer = "X-Remote-User-Nummer"
)

// Punkt is one entry of Home Assistant's menu: Homes' parts, or a program
// beside Homes that keeps its own door and opens in a tab of its own.
type Punkt struct {
	Pfad  string   `json:"pfad"` // the address in the browser
	Name  string   `json:"name"`
	Bild  string   `json:"bild"` // Home Assistant's name of the picture
	Teile []string `json:"teile,omitempty"`
	Seite string   `json:"seite,omitempty"` // a page of its own instead of the parts
	Link  string   `json:"link,omitempty"`
	Text  string   `json:"text,omitempty"` // one sentence beside the link
	Admin bool     `json:"admin,omitempty"`
}

// Bruecke is the door for Homes' extension: whoever shows the key says who
// asks, and from where.
type Bruecke struct {
	Key    string // empty: nobody comes in
	Secret string // what lets a request in at Weiter
	Menue  []Punkt
	Paket  []byte // the extension itself, for who installs it there
	// Wer is the person of Homes behind a user there, by its id or the number of
	// the household's sign-in, "" for nobody yet:
	// Fremd answers then, and nobody is an admin by this way. Without Wer
	// Home Assistant's own names and admins hold.
	Wer    func(id, nummer string) string
	Fremd  http.Handler
	Weiter http.Handler
}

func (b Bruecke) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if b.Key == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get(bruecke)), []byte(b.Key)) != 1 {
		http.Error(w, "nur über Home Assistant", http.StatusForbidden)
		return
	}
	switch r.URL.Path { // asked for nobody: Homes is there, and the key right
	case "/bereit":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string][]Punkt{"menue": b.Menue})
		return
	case "/integration.tar.gz":
		w.Header().Set("Content-Type", "application/gzip")
		w.Write(b.Paket)
		return
	}
	r.Header.Del(bruecke)
	if b.Wer != nil {
		wer := b.Wer(r.Header.Get("X-Remote-User-Id"), r.Header.Get(Nummer))
		if wer == "" {
			b.Fremd.ServeHTTP(w, r)
			return
		}
		r.Header.Set("X-Remote-User-Name", wer)
		r.Header.Del("X-Remote-User-Groups")
	}
	hinein(w, r, b.Secret, b.Weiter)
}

// fremde are the headers only Homes' own proxy may say.
var fremde = []string{"X-Homes-Proxy", "Remote-User", "Remote-Name", "Remote-Email", "Remote-Groups"}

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
// network, and nothing where they share a socket (2026.12). One public address
// on the way, or a loopback (Nabu Casa's tunnel, a proxy on this machine), and
// it is outside.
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
