package haapp

import (
	"encoding/json"
	"net/http"
	"path"
	"strings"

	"github.com/mdopp/homes/internal/daheim"
)

// IchPfad is the door of a person without an account in Home Assistant: their
// link once, then the cookie it left. In the house's network only.
const IchPfad = "/ich/"

const ichKeks = "homes_ich"

const ichWeg = "Dieser Link gilt hier nicht mehr. Lass dir von einem Admin einen neuen zeigen: in Homes unter „Personen“."

// ich answers a request below IchPfad: the panel's pages, as that person.
func ich(w http.ResponseWriter, r *http.Request, secret string, menschen *Menschen, next http.Handler) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	if !daheim.Zuhause(r) {
		http.Error(w, "Homes geht hier nur zu Hause im WLAN.", http.StatusForbidden)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, IchPfad)
	if len(rest) == 43 && !strings.Contains(rest, "/") { // the link itself
		if _, err := menschen.Zum(rest); err != nil || r.Method != http.MethodGet {
			ichNein(w, false)
			return
		}
		keks(w, rest)
		http.Redirect(w, r, IchPfad, http.StatusSeeOther)
		return
	}
	c, err := r.Cookie(ichKeks)
	if err != nil {
		ichNein(w, rest != "")
		return
	}
	m, err := menschen.Zum(c.Value)
	if err != nil {
		ichNein(w, rest != "")
		return
	}
	if rest == "" {
		keks(w, c.Value) // who uses it keeps it
	}
	r.Header.Del("Cookie") // nobody behind the door needs the key
	r.Header.Set("Remote-User", m.Login())
	r.Header.Set("Remote-Name", m.Name)
	r.Header.Set("X-Homes-Proxy", secret)
	r.URL.Path, r.URL.RawPath = path.Join(Pfad, rest), ""
	next.ServeHTTP(w, r)
}

// keks keeps the link in this browser. The house's network has no
// certificate, so it cannot be Secure; no script and no other site gets it.
func keks(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{Name: ichKeks, Value: token, Path: IchPfad, MaxAge: 400 * 24 * 3600, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

func ichNein(w http.ResponseWriter, script bool) {
	if script {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"fehler": ichWeg})
		return
	}
	http.Error(w, ichWeg, http.StatusUnauthorized)
}
