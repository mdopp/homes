package haapp

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"
)

// Ausweis lets the panel's pages ask what the phone's app asks (/napi), as the
// person Home Assistant signed in: a bearer only this program can make, new
// with every start, that no browser ever sees.
type Ausweis struct{ geheim string }

// NeuerAusweis makes one.
func NeuerAusweis() *Ausweis { return &Ausweis{rand.Text() + rand.Text()} }

// Wer is the person behind a bearer Weiter wrote.
func (a *Ausweis) Wer(bearer string) (string, bool) {
	if a == nil {
		return "", false
	}
	g, p, ok := strings.Cut(bearer, ".")
	if !ok || subtle.ConstantTimeCompare([]byte(g), []byte(a.geheim)) != 1 {
		return "", false
	}
	b, err := base64.RawURLEncoding.DecodeString(p)
	return string(b), err == nil && len(b) > 0
}

// Weiter hands a request of the panel's on to napi as the signed-in person's.
// Which paths there are the caller's mux decides.
func (a *Ausweis) Weiter(napi http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r = r.Clone(r.Context())
		r.Header.Set("Authorization", "Bearer "+a.geheim+"."+base64.RawURLEncoding.EncodeToString([]byte(r.Header.Get("Remote-User"))))
		r.URL.Path, r.URL.RawPath = strings.TrimPrefix(r.URL.Path, Pfad), ""
		napi.ServeHTTP(w, r)
	}
}
