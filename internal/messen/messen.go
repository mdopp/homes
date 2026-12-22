// Package messen is the queue of measurements a phone makes for the
// Werkstatt (homes ADR 0006, owner 2026-12-03: „Baue es, aber nicht nur auf
// die Box, sondern auch das Internet.“): the Werkstatt files a request
// at /intern/messen, the person's phone fetches it at /napi/messen, asks
// her, measures and posts the result, and the Werkstatt reads it back
// (`werkstatt messen`; Laib is out of the way since laib#1359).
// The kinds are a fixed list and each request is one target (§2, §3).
// The requests live in HOMES_DATA/messungen.json (0600), the newest 200,
// none older than 30 days.
package messen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// Arten are the kinds a phone measures (ADR 0006 §2), nothing else.
var Arten = []string{"ping", "tcp", "dns", "mdns", "http", "ipp", "netinfo"}

// The states of a request; abgelehnt, gemessen and abgelaufen are final.
const (
	Wartet     = "wartet"
	Erlaubt    = "erlaubt"
	Abgelehnt  = "abgelehnt"
	Gemessen   = "gemessen"
	Abgelaufen = "abgelaufen"
)

// Limits: §3's 30 per 10 minutes, a request's longest wait, a result's
// size, what is kept, the body's cut.
const (
	ProFenster  = 30
	Fenster     = 10 * time.Minute
	MaxWarten   = 10 * time.Minute
	MaxErgebnis = 16 << 10
	behalten    = 200
	altern      = 30 * 24 * time.Hour
	messZeit    = time.Minute // after Erlauben, how long the phone has for its result
)

// Anfrage is one request.
type Anfrage struct {
	ID           string    `json:"id"`
	An           string    `json:"an"`                 // the person whose phone measures
	Geraet       string    `json:"geraet,omitempty"`   // one device of hers, "" any
	Genommen     string    `json:"genommen,omitempty"` // the device that answered
	GeraetName   string    `json:"geraetName,omitempty"`
	Von          string    `json:"von"` // who asked in the Werkstatt, as it says
	Art          string    `json:"art"`
	Ziel         string    `json:"ziel,omitempty"`
	Port         int       `json:"port,omitempty"`
	TLS          bool      `json:"tls,omitempty"`
	Kopf         bool      `json:"kopf,omitempty"`
	Beschreibung string    `json:"beschreibung"`
	Angelegt     time.Time `json:"angelegt"`
	Bis          time.Time `json:"bis"`
	Status       string    `json:"status"`
	Entschieden  time.Time `json:"entschieden,omitzero"`
	Ergebnis     *Ergebnis `json:"ergebnis,omitempty"`
}

// Ergebnis is what the phone measured (§2).
type Ergebnis struct {
	OK              bool           `json:"ok"`
	Zusammenfassung string         `json:"zusammenfassung"`
	MS              int64          `json:"ms"`
	Fehler          string         `json:"fehler,omitempty"`
	Daten           map[string]any `json:"daten,omitempty"`
}

// Store is the queue. Gemeldet is told of each new request (the live
// stream's messung frame); Now is the clock.
type Store struct {
	path     string
	Domain   string // the box's domain: its names are LAN (§3)
	Now      func() time.Time
	Gemeldet func(Anfrage)
	mu       sync.Mutex
	list     []Anfrage
	wach     chan struct{} // closed and replaced on every change
	seq      int
}

// Open loads dir/messungen.json.
func Open(dir string) (*Store, error) {
	s := &Store{path: dir + "/messungen.json", Now: time.Now, wach: make(chan struct{})}
	b, err := os.ReadFile(s.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, &s.list); err != nil {
			return nil, err
		}
	}
	for _, a := range s.list {
		if n, _ := strconv.Atoi(a.ID); n > s.seq {
			s.seq = n
		}
	}
	return s, nil
}

// Fehler a person or Laib reads: a rule of §3 (400), nobody (404), too many (429).
var (
	ErrNiemand = protokoll.Errorf("niemand")
	ErrZuViele = protokoll.Errorf("zu viele")
	ErrWeg     = protokoll.Errorf("weg")       // another phone took it, or it expired: 409
	ErrFremd   = protokoll.Errorf("unbekannt") // not this person's: 404
)

// Regel is a rule of §3 a request broke.
type Regel struct{ Grund string }

func (r Regel) Error() string { return r.Grund }

var hostRE = regexp.MustCompile(`^[A-Za-z0-9_]([A-Za-z0-9_-]{0,62})(\.[A-Za-z0-9_]([A-Za-z0-9_-]{0,62}))*\.?$`)
var dienstRE = regexp.MustCompile(`^_[a-z0-9-]{1,15}\._(tcp|udp)$`)

// Pruefe holds a request to §2 and §3; ok, or the rule it broke.
func Pruefe(art, ziel string, port int, tls, kopf bool) error {
	if !slices.Contains(Arten, art) {
		return Regel{fmt.Sprintf("%q ist keine Messung; es gibt %s", art, strings.Join(Arten, ", "))}
	}
	if port < 0 || port > 65535 {
		return Regel{"ein Port ist eine Zahl von 1 bis 65535"}
	}
	if (tls && art != "tcp") || (kopf && art != "http") {
		return Regel{"--tls gilt nur für tcp, --kopf nur für http"}
	}
	switch art {
	case "netinfo":
		if ziel != "" || port != 0 {
			return Regel{"netinfo misst das Netz des Telefons und nimmt kein Ziel"}
		}
		return nil
	case "tcp":
		if port == 0 {
			return Regel{"tcp braucht genau einen Port: --port N"}
		}
	case "ping":
	default:
		if port != 0 {
			return Regel{art + " nimmt keinen Port; der steht in der Adresse"}
		}
	}
	switch art {
	case "http", "ipp":
		return pruefeURL(art, ziel)
	case "mdns":
		if dienstRE.MatchString(ziel) || (strings.HasSuffix(strings.ToLower(ziel), ".local") && pruefeHost(ziel) == nil) {
			return nil
		}
		return Regel{"mdns nimmt einen Namen auf .local oder eine Dienstart wie _ipp._tcp"}
	}
	return pruefeHost(ziel)
}

// pruefeHost: one name or one IP literal, never the phone itself or nothing.
func pruefeHost(h string) error {
	if a, err := netip.ParseAddr(strings.Trim(h, "[]")); err == nil {
		a = a.Unmap()
		if a.IsLoopback() || a.IsUnspecified() || a.IsMulticast() || a == netip.AddrFrom4([4]byte{255, 255, 255, 255}) {
			return Regel{h + " ist keine Adresse, die man misst (das Telefon selbst, niemand oder alle)"}
		}
		return nil
	}
	labels := strings.Split(strings.TrimSuffix(h, "."), ".")
	if !hostRE.MatchString(h) || len(h) > 253 || strings.Trim(labels[len(labels)-1], "0123456789-") == "" { // 192.168.1.1-254 is a range, no name
		return Regel{fmt.Sprintf("%q ist kein Name und keine Adresse: genau ein Ziel, keine Liste, kein Bereich, kein *", h)}
	}
	if l := strings.ToLower(strings.TrimSuffix(h, ".")); l == "localhost" || strings.HasSuffix(l, ".localhost") {
		return Regel{h + " ist das Telefon selbst"}
	}
	return nil
}

func pruefeURL(art, ziel string) error {
	u, err := url.Parse(ziel)
	schemes := map[string][]string{"http": {"http", "https"}, "ipp": {"ipp", "ipps"}}[art]
	if err != nil || !slices.Contains(schemes, u.Scheme) || u.Host == "" {
		return Regel{fmt.Sprintf("%s nimmt eine Adresse %s://…", art, schemes[0])}
	}
	if u.User != nil {
		return Regel{"keine Zugangsdaten in der Adresse"}
	}
	if p := u.Port(); p != "" {
		if n, err := strconv.Atoi(p); err != nil || n < 1 || n > 65535 {
			return Regel{"ein Port ist eine Zahl von 1 bis 65535"}
		}
	}
	return pruefeHost(u.Hostname())
}

// IstLan: a private or link-local address, a .local or one-label name, the
// box's own domain (§3: only there a body is kept).
func IstLan(host, domain string) bool {
	if u, err := url.Parse(host); err == nil && u.Host != "" {
		host = u.Hostname()
	}
	if a, err := netip.ParseAddr(strings.Trim(host, "[]")); err == nil {
		a = a.Unmap()
		return a.IsPrivate() || a.IsLinkLocalUnicast() || a.IsLoopback()
	}
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	d := strings.ToLower(domain)
	return !strings.Contains(h, ".") || strings.HasSuffix(h, ".local") || (d != "" && (h == d || strings.HasSuffix(h, "."+d)))
}

// Beschreibung is the request's one German sentence, the same on the
// phone, the Box page and in Laib's answer (§5).
func Beschreibung(art, ziel string, port int, tls, kopf bool) string {
	switch art {
	case "ping":
		return "Antwortet " + ziel + " auf einen Ping?"
	case "tcp":
		s := fmt.Sprintf("Ist %s auf Port %d erreichbar", ziel, port)
		if tls {
			s += ", und welches Zertifikat zeigt er"
		}
		return s + "?"
	case "dns":
		return "Welche Adressen nennt das Telefon für " + ziel + "?"
	case "mdns":
		if dienstRE.MatchString(ziel) {
			return "Welche Geräte im Netz des Telefons bieten " + ziel + " an?"
		}
		return "Findet das Telefon " + ziel + " im Heimnetz?"
	case "http":
		if kopf {
			return "Was antwortet " + ziel + " (nur die Kopfzeilen)?"
		}
		return "Was antwortet " + ziel + "?"
	case "ipp":
		return "Wie geht es dem Drucker " + ziel + "?"
	}
	return "In welchem Netz ist das Telefon gerade?"
}

// Neu files a request for person an (and one of her devices, or "") after
// the rules; ErrZuViele when her phones had 30 in the last 10 minutes.
func (s *Store) Neu(an, geraet, von, art, ziel string, port int, tls, kopf bool, warten time.Duration) (Anfrage, error) {
	if err := Pruefe(art, ziel, port, tls, kopf); err != nil {
		return Anfrage{}, err
	}
	if warten <= 0 || warten > MaxWarten {
		warten = MaxWarten
	}
	s.mu.Lock()
	now := s.Now()
	n := 0
	for _, a := range s.list {
		if a.An == an && now.Sub(a.Angelegt) < Fenster {
			n++
		}
	}
	if n >= ProFenster {
		s.mu.Unlock()
		return Anfrage{}, ErrZuViele
	}
	s.seq++
	a := Anfrage{ID: strconv.Itoa(s.seq), An: an, Geraet: geraet, Von: von, Art: art, Ziel: ziel, Port: port, TLS: tls, Kopf: kopf,
		Beschreibung: Beschreibung(art, ziel, port, tls, kopf), Angelegt: now, Bis: now.Add(warten), Status: Wartet}
	s.list = append(s.list, a)
	err := s.saveLocked()
	s.mu.Unlock()
	if err == nil && s.Gemeldet != nil {
		s.Gemeldet(a)
	}
	return a, err
}

// zustand is a's state now: a request nobody answered in time is abgelaufen.
func (s *Store) zustand(a Anfrage, now time.Time) string {
	switch {
	case a.Status == Wartet && now.After(a.Bis), a.Status == Erlaubt && now.After(a.Bis.Add(messZeit)):
		return Abgelaufen
	}
	return a.Status
}

// Offen are the requests waiting for device geraet of person, oldest first.
func (s *Store) Offen(person, geraet string) []Anfrage {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	var out []Anfrage
	for _, a := range s.list {
		if a.An == person && (a.Geraet == "" || a.Geraet == geraet) && s.zustand(a, now) == Wartet {
			out = append(out, a)
		}
	}
	return out
}

// Antworte is the person's yes or no on device geraet (name its name):
// the first phone to answer takes the request.
func (s *Store) Antworte(id, person, geraet, name string, erlaubt bool) error {
	return s.aendere(id, person, func(a *Anfrage, now time.Time) error {
		if a.Geraet != "" && a.Geraet != geraet {
			return ErrFremd
		}
		if s.zustand(*a, now) != Wartet {
			return ErrWeg
		}
		a.Genommen, a.GeraetName, a.Entschieden, a.Status = geraet, name, now, Abgelehnt
		if erlaubt {
			a.Status = Erlaubt
		}
		return nil
	})
}

// Ergebnis keeps what device geraet measured, only after its yes; a body
// stays only from a LAN target (§3).
func (s *Store) Ergebnis(id, person, geraet string, e Ergebnis) error {
	return s.aendere(id, person, func(a *Anfrage, now time.Time) error {
		if a.Genommen != geraet {
			return ErrFremd
		}
		if s.zustand(*a, now) != Erlaubt {
			return ErrWeg
		}
		if !IstLan(a.Ziel, s.Domain) {
			delete(e.Daten, "koerper")
		}
		e.Zusammenfassung = kurz(e.Zusammenfassung, 300)
		e.Fehler = kurz(e.Fehler, 300)
		a.Ergebnis, a.Status = &e, Gemessen
		return nil
	})
}

func kurz(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func (s *Store) aendere(id, person string, f func(*Anfrage, time.Time) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.list, func(a Anfrage) bool { return a.ID == id && a.An == person })
	if i < 0 {
		return ErrFremd
	}
	if err := f(&s.list[i], s.Now()); err != nil {
		return err
	}
	return s.saveLocked()
}

// Eine is request id as it stands now.
func (s *Store) Eine(id string) (Anfrage, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	for _, a := range s.list {
		if a.ID == id {
			a.Status = s.zustand(a, now)
			return a, true
		}
	}
	return Anfrage{}, false
}

// Final: nothing will change it any more.
func Final(status string) bool { return status != Wartet && status != Erlaubt }

// Warte holds until request id is final, at most d, and answers it as it stands.
func (s *Store) Warte(ctx context.Context, id string, d time.Duration) (Anfrage, bool) {
	t := time.NewTimer(d)
	defer t.Stop()
	for {
		s.mu.Lock()
		wach := s.wach
		s.mu.Unlock()
		a, ok := s.Eine(id)
		if !ok || Final(a.Status) {
			return a, ok
		}
		nah := time.NewTimer(time.Until(a.Bis.Add(messZeit)) + time.Second) // its expiry is no change: look then too
		select {
		case <-ctx.Done():
			nah.Stop()
			return a, ok
		case <-t.C:
			nah.Stop()
			return a, ok
		case <-nah.C:
		case <-wach:
			nah.Stop()
		}
	}
}

// Letzte are the newest n requests, newest first, each as it stands now.
func (s *Store) Letzte(n int) []Anfrage {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	var out []Anfrage
	for i := len(s.list) - 1; i >= 0 && len(out) < n; i-- {
		a := s.list[i]
		a.Status = s.zustand(a, now)
		out = append(out, a)
	}
	return out
}

// saveLocked writes the newest 200 of the last 30 days and wakes the waiters.
func (s *Store) saveLocked() error {
	now := s.Now()
	s.list = slices.DeleteFunc(s.list, func(a Anfrage) bool { return now.Sub(a.Angelegt) > altern })
	if len(s.list) > behalten {
		s.list = slices.Clone(s.list[len(s.list)-behalten:])
	}
	close(s.wach)
	s.wach = make(chan struct{})
	return jsonfile.Save(s.path, s.list)
}
