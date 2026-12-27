package napi

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// The headers between Homes and a phone that acts from outside: Homes hands
// out an Aufgabe with the refusal (and Jedes when it wants the finger for
// this very act), the phone asks again with it and its signature.
const (
	kopfAufgabe      = "X-Homes-Aufgabe"
	kopfJedes        = "X-Homes-Jedes"
	kopfUnterschrift = "X-Homes-Unterschrift"
)

const (
	aufgabeGilt    = 2 * time.Minute
	meisteOffen    = 16      // Aufgaben a phone may have open
	meisterKoerper = 1 << 20 // of a signed request
)

// Unterwegs lets a phone act on the house from outside with its owner's
// finger (ADR 0009 §8). The keys are made in the phone's keystore and handed
// over at home; each Aufgabe is good for one request, the one signed.
type Unterwegs struct {
	Store *devices.Store

	mu    sync.Mutex
	offen map[string]map[string]time.Time // phone → Aufgabe → until
}

// text is what the phone signs: this request and no other.
func (u *Unterwegs) text(aufgabe string, r *http.Request, body []byte) string {
	h := sha256.Sum256(body)
	return strings.Join([]string{"homes-unterwegs-1", aufgabe, r.Method, r.URL.RequestURI(), hex.EncodeToString(h[:])}, "\n")
}

// pruefen is r with what its phone proved, and what hands out the next
// Aufgabe; r as it is and nil for a phone without keys.
func (u *Unterwegs) pruefen(r *http.Request, bearer string) (*http.Request, func() string) {
	d, ok := u.Store.Lookup(bearer)
	if !ok || d.Unterwegs == nil {
		return r, nil
	}
	return r.WithContext(daheim.Unterwegs(r.Context(), u.stufe(r, d))), func() string { return u.neu(d.ID) }
}

func (u *Unterwegs) stufe(r *http.Request, d devices.Device) daheim.Stufe {
	aufgabe := r.Header.Get(kopfAufgabe)
	unterschrift, err := base64.StdEncoding.DecodeString(r.Header.Get(kopfUnterschrift))
	if aufgabe == "" || err != nil || len(unterschrift) == 0 || !u.einloesen(d.ID, aufgabe) {
		return daheim.Kann
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, meisterKoerper+1))
	if err != nil || len(body) > meisterKoerper {
		return daheim.Kann
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	switch text := u.text(aufgabe, r, body); {
	case devices.Passt(d.Unterwegs.Jedes, text, unterschrift):
		return daheim.Jedes
	case devices.Passt(d.Unterwegs.Kurz, text, unterschrift):
		return daheim.Alltaeglich
	}
	protokoll.Printf("homes: unterwegs: a signature of phone %s does not fit", protokoll.Wort(d.ID))
	return daheim.Kann
}

// neu is a fresh Aufgabe for phone id; the oldest open one makes room.
func (u *Unterwegs) neu(id string) string {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.offen == nil {
		u.offen = map[string]map[string]time.Time{}
	}
	m := u.offen[id]
	if m == nil {
		m = map[string]time.Time{}
		u.offen[id] = m
	}
	now := time.Now()
	alt := ""
	for a, bis := range m {
		if now.After(bis) {
			delete(m, a)
		} else if alt == "" || bis.Before(m[alt]) {
			alt = a
		}
	}
	if len(m) >= meisteOffen {
		delete(m, alt)
	}
	a := rand.Text()
	m[a] = now.Add(aufgabeGilt)
	return a
}

// einloesen takes the Aufgabe back: it is good once.
func (u *Unterwegs) einloesen(id, aufgabe string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	bis, ok := u.offen[id][aufgabe]
	delete(u.offen[id], aufgabe)
	return ok && time.Now().Before(bis)
}

func (u *Unterwegs) routes(add func(string, http.HandlerFunc)) {
	if u == nil {
		return
	}
	add("GET /napi/unterwegs", u.get)
	add("POST /napi/unterwegs", u.post)
}

// sagen: {daheim, geraete: [{id, name, seit, dieses?}]}, the person's phones
// that may act from outside, and whether this one is at home, where it is switched on.
func (u *Unterwegs) sagen(w http.ResponseWriter, r *http.Request, dies devices.Device) {
	rows := []map[string]any{}
	for _, d := range u.Store.List() {
		if d.UID == dies.UID && d.Unterwegs != nil {
			row := map[string]any{"id": d.ID, "name": d.Name, "seit": d.Unterwegs.Seit.Unix()}
			if d.ID == dies.ID {
				row["dieses"] = true
			}
			rows = append(rows, row)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, map[string]any{"daheim": daheim.Zuhause(r), "geraete": rows})
}

func (u *Unterwegs) dieses(r *http.Request) devices.Device {
	b, _ := bearerOf(r)
	d, _ := u.Store.Lookup(b)
	return d
}

func (u *Unterwegs) get(w http.ResponseWriter, r *http.Request) { u.sagen(w, r, u.dieses(r)) }

// post: {kurz, jedes} (base64, PKIX) switches this phone on, at home only;
// {aus: id} switches one of the person's off, from anywhere.
func (u *Unterwegs) post(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kurz  []byte `json:"kurz"`
		Jedes []byte `json:"jedes"`
		Aus   string `json:"aus"`
	}
	dies, t := u.dieses(r), texte.Von(r)
	if liesKoerper(r, &in) != nil {
		fehler(w, http.StatusBadRequest, t.T("unterwegs.ging-nicht"))
		return
	}
	var err error
	switch {
	case in.Aus != "":
		err = u.Store.UnterwegsAus(in.Aus, dies.UID)
	case !daheim.Zuhause(r):
		fehler(w, http.StatusForbidden, t.T("unterwegs.nur-daheim"))
		return
	default:
		err = u.Store.UnterwegsAn(dies.ID, in.Kurz, in.Jedes)
	}
	if err != nil {
		protokoll.Printf("homes: unterwegs: phone %s: %v", protokoll.Wort(dies.ID), err)
		fehler(w, http.StatusBadRequest, t.T("unterwegs.ging-nicht"))
		return
	}
	u.sagen(w, r, u.dieses(r))
}

// alltag is a route that does nothing more than everyday, whatever is asked
// of it: from outside the five-minute key is enough.
func alltag(f personRoute) personRoute {
	return func(w http.ResponseWriter, r *http.Request, person string) error {
		return f(w, r.WithContext(daheim.Alltag(r.Context())), person)
	}
}
