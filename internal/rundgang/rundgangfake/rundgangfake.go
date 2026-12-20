// Package rundgangfake is a fake of the Rundgang's /intern/erkennen for tests and the demo (ADR 0008 step 3): it
// wants the key, answers the Sicht it holds, plays a run as a list of steps and then puts Ergebnis into the room,
// and keeps the owner's word on its list the way the Rundgang does it, in short: a „stimmt nicht“ takes the
// thing's device line away, a device chosen is no longer offered to another thing, which is then not switchable.
package rundgangfake

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/rundgang"
)

// Schritt is one step of a run: what the Rundgang says while it lasts.
type Schritt struct {
	Stand rundgang.Stand
	Dauer time.Duration
}

// Server is the fake.
type Server struct {
	*httptest.Server
	Token string

	mu       sync.Mutex
	sicht    rundgang.Sicht
	lauf     []Schritt
	ergebnis rundgang.Raum
	starts   []string
	worte    []rundgang.Wort
}

// New starts a fake that wants token, can recognise, and has looked at no room yet.
func New(token string) *Server {
	s := &Server{Token: token, sicht: rundgang.Sicht{ZeitMin: 4, Kann: true, Raeume: map[string]rundgang.Raum{}}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	return s
}

// Client is Homes' client of the fake.
func (s *Server) Client() *rundgang.Client { return &rundgang.Client{URL: s.URL, Token: s.Token} }

// Setze makes the fake answer sicht from now on.
func (s *Server) Setze(sicht rundgang.Sicht) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sicht = kopie(sicht)
}

// kopie is a deep copy, so what the fake changes never reaches the caller's value.
func kopie[T any](v T) T {
	var k T
	b, _ := json.Marshal(v)
	_ = json.Unmarshal(b, &k)
	return k
}

// Spiele makes the next start play lauf, then put ergebnis into its room.
func (s *Server) Spiele(lauf []Schritt, ergebnis rundgang.Raum) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lauf, s.ergebnis = lauf, kopie(ergebnis)
}

// Starts are the starts so far: the room and its photos' ids.
func (s *Server) Starts() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.starts)
}

// Worte are the owner's words so far.
func (s *Server) Worte() []rundgang.Wort {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.worte)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+s.Token {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch r.Method + " " + r.URL.Path {
	case "GET /intern/erkennen":
		json.NewEncoder(w).Encode(s.sicht)
	case "POST /intern/erkennen/start":
		var q struct {
			Raum  string
			Fotos []string
		}
		json.NewDecoder(r.Body).Decode(&q)
		switch {
		case s.sicht.Stand != nil:
			w.WriteHeader(http.StatusConflict)
		case !s.sicht.Kann:
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			s.starts = append(s.starts, q.Raum+" "+join(q.Fotos))
			go s.spielen(q.Raum, slices.Clone(s.lauf), kopie(s.ergebnis))
			w.WriteHeader(http.StatusAccepted)
		}
	case "POST /intern/erkennen/wort":
		var q rundgang.Wort
		json.NewDecoder(r.Body).Decode(&q)
		s.worte = append(s.worte, q)
		w.WriteHeader(s.sagen(q))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func join(xs []string) string {
	b, _ := json.Marshal(xs)
	return string(b)
}

// spielen plays a run: each step for its time, then the result in the room.
func (s *Server) spielen(raum string, lauf []Schritt, ergebnis rundgang.Raum) {
	for _, st := range append(lauf, Schritt{}) {
		s.mu.Lock()
		if st.Dauer == 0 {
			s.sicht.Stand, s.sicht.Raeume[raum] = nil, ergebnis
		} else {
			stand := st.Stand
			stand.Raum = raum
			s.sicht.Stand = &stand
		}
		s.mu.Unlock()
		time.Sleep(st.Dauer)
	}
}

// sagen keeps q on the room's list; 404 for a room or thing that is not there, 400 for an empty name.
func (s *Server) sagen(q rundgang.Wort) int {
	r, da := s.sicht.Raeume[q.Raum]
	i := slices.IndexFunc(r.Dinge, func(d rundgang.Ding) bool { return d.Name == q.Name })
	v := slices.IndexFunc(r.Verbindungen, func(v rundgang.Verbindung) bool { return v.Ding == q.Name })
	switch {
	case !da:
		return http.StatusNotFound
	case q.Tun == "dazu":
		r.Dinge = append(r.Dinge, rundgang.Ding{Name: q.Name, Ergaenzt: true, Sicher: true})
	case q.Tun == "umbenennen" && strings.ContainsAny(q.Neu, "\n\r"):
		return http.StatusBadRequest
	case q.Tun == "umbenennen" && i >= 0 && q.Neu == "": // the models' name back
		if d := &r.Dinge[i]; d.Umbenannt {
			d.Name, d.Auch, d.Umbenannt = d.Auch[0], d.Auch[1:], false
		}
	case q.Tun == "umbenennen" && i >= 0:
		d := &r.Dinge[i]
		if !d.Umbenannt {
			d.Auch = append([]string{d.Name}, d.Auch...)
		}
		d.Name, d.Umbenannt = q.Neu, true
		if v >= 0 {
			r.Verbindungen[v].Ding = q.Neu
		}
	case q.Tun == "urteil" && i >= 0:
		r.Dinge[i].Urteil, r.Dinge[i].Sicher = q.Urteil, q.Urteil == "ja"
		if q.Urteil == "nein" && v >= 0 {
			r.Verbindungen = slices.Delete(r.Verbindungen, v, v+1)
		}
	case q.Tun == "ausblenden" && v >= 0:
		r.Verbindungen[v].Still = true
	case q.Tun == "verbinden" && v >= 0:
		verbinden(r.Verbindungen, v, q.Geraet)
	default:
		return http.StatusNotFound
	}
	s.sicht.Raeume[q.Raum] = r
	return http.StatusOK
}

// verbinden links thing v to geraet (or none): no other thing is offered that device any more.
func verbinden(vs []rundgang.Verbindung, v int, geraet string) {
	k := slices.IndexFunc(vs[v].Wahl, func(k rundgang.Kandidat) bool { return k.ID == geraet })
	vs[v].Geraet, vs[v].Hand, vs[v].Frage, vs[v].Nicht = "", true, false, k < 0
	if k >= 0 {
		vs[v].Geraet, vs[v].GeraetName = geraet, vs[v].Wahl[k].Name
	}
	for i := range vs {
		if i != v && vs[i].Frage {
			vs[i].Wahl = slices.DeleteFunc(slices.Clone(vs[i].Wahl), func(k rundgang.Kandidat) bool { return k.ID == geraet })
			vs[i].Frage, vs[i].Nicht = len(vs[i].Wahl) > 0, len(vs[i].Wahl) == 0
		}
	}
}
