package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"strconv"
	"time"
)

//go:embed wurzeln.pem
var wurzeln []byte // the Kobo's own list is of 2016

// gebaut is the day of the last change here (-ldflags, from git): so the same
// source is the same program, whenever it is built. And a Kobo whose battery was empty thinks it is
// 1970, and every certificate would be of the future.
var gebaut = "2026-12-29"

func zeit(now time.Time) time.Time {
	if b, err := time.Parse(time.DateOnly, gebaut); err == nil && now.Before(b) {
		return b
	}
	return now
}

func klient() *http.Client {
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(wurzeln)
	return &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{
		IdleConnTimeout: time.Minute, // one from before a sleep is dead, and nobody says so
		TLSClientConfig: &tls.Config{RootCAs: pool, ClientSessionCache: tls.NewLRUClientSessionCache(2), Time: func() time.Time { return zeit(time.Now()) }}}}
}

var (
	errFremd = errors.New("Homes does not know this display")
	errZahl  = errors.New("the number is not valid")
)

// homes is Homes as this display sees it: a picture, and a finger on it.
type homes struct {
	c         *http.Client
	server    string
	schluesel string
	marke     string          // of the picture shown
	wach      string          // how long joining the network took, for Homes' log; said once
	ruhe      time.Duration   // so long without a finger the radio may go off; 0: never, the page has a clock
	wieder    time.Time       // when the picture is another one, zero: not said
	wecken    time.Time       // when an alarm goes, though the radio rests; zero: none
	ich       string          // the sum of the program that asks
	programm  string          // the sum of the one Homes has; "": it has none
	schild    image.Rectangle // where the picture says what the key does; empty: nowhere
	ruht      image.Rectangle // the picture is the one asleep, and here is room to say it wakes up; empty: it is not
}

func (h *homes) fragen(art, pfad string, was any, marke string) (int, http.Header, []byte, error) {
	var b io.Reader
	if was != nil {
		j, err := json.Marshal(was)
		if err != nil {
			return 0, nil, nil, err
		}
		b = bytes.NewReader(j)
	}
	r, err := http.NewRequest(art, h.server+pfad, b)
	if err != nil {
		return 0, nil, nil, err
	}
	if h.schluesel != "" {
		r.Header.Set("Authorization", "Bearer "+h.schluesel)
	}
	r.Header.Set("X-Homes-Taste", "ja") // this Kobo has a key below its screen
	if h.ich != "" {
		r.Header.Set(programmKopf, h.ich)
		r.Header.Set("X-Homes-Programm-Vom", gebaut)
	}
	if h.wach != "" {
		r.Header.Set("X-Homes-Wach", h.wach)
		h.wach = ""
	}
	if marke != "" {
		r.Header.Set("If-None-Match", marke)
	}
	a, err := h.c.Do(r)
	if err != nil {
		return 0, nil, nil, err
	}
	defer a.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(a.Body, 4<<20))
	return a.StatusCode, a.Header, raw, err
}

// bild is Homes' picture; nil when it is the one shown.
func (h *homes) bild() (*image.Gray, error) {
	return h.lesen(h.fragen(http.MethodGet, "/napi/anzeige/bild.png", nil, h.marke))
}

// tipp is the picture after a finger was at p.
func (h *homes) tipp(p punkt) (*image.Gray, error) {
	return h.lesen(h.fragen(http.MethodPost, "/napi/anzeige/tipp", map[string]any{"x": p.X, "y": p.Y, "ruhte": !h.ruht.Empty()}, ""))
}

// taste is the picture after the key, kurz or lang.
func (h *homes) taste(wie string) (*image.Gray, error) {
	return h.lesen(h.fragen(http.MethodPost, "/napi/anzeige/tipp", map[string]string{"taste": wie}, ""))
}

func (h *homes) lesen(code int, kopf http.Header, raw []byte, err error) (*image.Gray, error) {
	h.wieder = time.Time{}
	if n, e := strconv.Atoi(kopf.Get("X-Homes-Wieder")); e == nil && n > 0 { // a map without it is nil, and says ""
		h.wieder = time.Now().Add(time.Duration(n) * time.Millisecond)
	}
	h.wecken = time.Time{}
	if n, e := strconv.Atoi(kopf.Get("X-Homes-Wecken")); e == nil && n > 0 {
		h.wecken = time.Now().Add(time.Duration(n) * time.Millisecond)
	}
	if p := kopf.Get(programmKopf); p != "" {
		h.programm = p
	}
	switch {
	case err != nil:
		return nil, err
	case code == http.StatusNotModified:
		return nil, nil
	case code == http.StatusUnauthorized:
		return nil, errFremd
	case code != http.StatusOK:
		return nil, fmt.Errorf("Homes answers %d", code)
	}
	m, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	h.marke = kopf.Get("ETag")
	h.schild, h.ruht = stelle(kopf, "X-Homes-Schild"), stelle(kopf, "X-Homes-Ruht")
	s, _ := strconv.Atoi(kopf.Get("X-Homes-Schlaf"))
	h.ruhe = time.Duration(s) * time.Second
	g := leer()
	draw.Draw(g, g.Bounds(), m, m.Bounds().Min, draw.Src)
	return g, nil
}

func stelle(kopf http.Header, name string) (r image.Rectangle) {
	fmt.Sscan(kopf.Get(name), &r.Min.X, &r.Min.Y, &r.Max.X, &r.Max.Y)
	return r
}

// warten says on neu whenever Homes has something new for this display, until
// ende. A Homes that does not know the question is not asked again.
func (h *homes) warten(neu chan<- struct{}, ende <-chan struct{}, pause time.Duration) {
	f := &homes{c: h.c, server: h.server, schluesel: h.schluesel} // its own: the other one is the player's
	stand := uint64(0)
	for {
		code, _, raw, err := f.fragen(http.MethodGet, "/napi/anzeige/warten?stand="+strconv.FormatUint(stand, 10), nil, "")
		if code == http.StatusNotFound || code == http.StatusUnauthorized {
			return
		}
		var a struct{ Stand uint64 }
		if err != nil || code != http.StatusOK || json.Unmarshal(raw, &a) != nil {
			select {
			case <-ende:
				return
			case <-time.After(pause):
			}
			continue
		}
		if a.Stand != stand {
			stand = a.Stand
			select {
			case neu <- struct{}{}:
			default: // it is told already
			}
		}
		select {
		case <-ende:
			return
		default:
		}
	}
}

// koppeln trades the number for this display's own key.
func (h *homes) koppeln(zahl string) error {
	code, _, raw, err := h.fragen(http.MethodPost, "/napi/anzeige/koppeln", map[string]string{"code": zahl}, "")
	if err != nil {
		return err
	}
	if code == http.StatusGone || code == http.StatusTooManyRequests {
		return errZahl
	}
	var a struct{ Token string }
	if code != http.StatusOK || json.Unmarshal(raw, &a) != nil || a.Token == "" {
		return fmt.Errorf("Homes answers %d", code)
	}
	h.schluesel, h.marke = a.Token, ""
	return nil
}

func (h *homes) akku(prozent int) {
	h.fragen(http.MethodPost, "/napi/anzeige", map[string]any{"tun": "akku", "prozent": prozent}, "")
}
