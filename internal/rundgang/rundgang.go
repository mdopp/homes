// Package rundgang is Homes' client of the Rundgang (mdopp/laib-apps apps/rundgang) for „Möbel erkennen“ (ADR
// 0008 step 3, owner 2026-12-19: „Auslagern“): the Rundgang runs the recognition, keeps its results and links
// the things to the devices; Homes starts it for a room, shows its step and its list, and sends the owner's word.
// Service to service on the Rundgang's own port with the key the two share (RUNDGANG_HOMES_TOKEN), never
// through Laib or Caddy.
package rundgang

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// Client is the Rundgang's /intern/erkennen.
type Client struct {
	URL   string // its base, http://host.containers.internal:18640
	Token string // RUNDGANG_HOMES_TOKEN, as a bearer
	HTTP  *http.Client
}

// FromEnv is the Rundgang from HOMES_RUNDGANG_URL and HOMES_RUNDGANG_TOKEN, or nil: Laib renders the token only
// while the Rundgang is installed. A token without an http(s) address is none either, said in the log.
func FromEnv() *Client {
	adr, tok := strings.TrimSpace(os.Getenv("HOMES_RUNDGANG_URL")), strings.TrimSpace(os.Getenv("HOMES_RUNDGANG_TOKEN"))
	if adr == "" || tok == "" {
		return nil
	}
	if u, err := url.Parse(adr); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return &Client{URL: strings.TrimRight(adr, "/"), Token: tok}
	}
	log.Printf("homes: HOMES_RUNDGANG_URL is not an http(s) address: no „Möbel erkennen“")
	return nil
}

// Sicht is what the room sheets show: the run going now (nil: none), the minutes a model has to answer,
// whether the box can recognise at all (a model proxy), and per room its results.
type Sicht struct {
	Stand   *Stand          `json:"stand"`
	ZeitMin int             `json:"zeit_min"`
	Kann    bool            `json:"kann"`
	Raeume  map[string]Raum `json:"raeume"`
}

// Stand is the run's step: the model at I of N looking at Fotos, loading it (Laedt), asking it once more
// (Nochmal), asking again after a load that failed (Startet), or the household model merging (Ordnet).
type Stand struct {
	Raum    string `json:"raum"`
	Name    string `json:"name"`
	I       int    `json:"i"`
	N       int    `json:"n"`
	Fotos   int    `json:"fotos"`
	Laedt   bool   `json:"laedt"`
	Nochmal bool   `json:"nochmal"`
	Startet bool   `json:"startet"`
	Ordnet  bool   `json:"ordnet"`
}

// Raum is one room's results: each model's line, the one list, what of it is which device.
type Raum struct {
	Modelle      []Modell     `json:"modelle"`
	Dinge        []Ding       `json:"dinge"`
	Verbindungen []Verbindung `json:"verbindungen"`
}

// Modell is one model's answer: Fehler fehlt, besetzt (Wer has the GPU), zeit, kaputt (Grund liste, schleife,
// abgeschnitten, fehler, laden); Roh its words when they were no list.
type Modell struct {
	Modell     string  `json:"modell"`
	Name       string  `json:"name"`
	Sekunden   float64 `json:"sekunden"`
	HoeheM     float64 `json:"hoehe_m"`
	Sicherheit string  `json:"sicherheit"`
	Fehler     string  `json:"fehler"`
	Wer        string  `json:"wer"`
	Grund      string  `json:"grund"`
	Roh        string  `json:"roh"`
	Dinge      int     `json:"dinge"`
	Tuer       bool    `json:"tuer"`
	Fenster    bool    `json:"fenster"`
	Treppe     bool    `json:"treppe"`
}

// Brauchbar: the answer is a list.
func (m Modell) Brauchbar() bool { return m.Fehler == "" && m.Roh == "" }

// Ding is one thing of the list: its name (the owner's, where he named it: Umbenannt), the other names it
// was given, the models that named it, the owner's word.
type Ding struct {
	Name      string   `json:"name"`
	Auch      []string `json:"auch"`
	Groesse   string   `json:"groesse"`
	Wo        string   `json:"wo"`
	Von       []string `json:"von"`
	Urteil    string   `json:"urteil"`
	Ergaenzt  bool     `json:"ergaenzt"`
	Sicher    bool     `json:"sicher"`
	Umbenannt bool     `json:"umbenannt"`
}

// Verbindung is a thing a device could be: linked (Geraet, by the owner: Hand), asked (Frage, its choices
// Wahl), or not switchable (Nicht; its line hidden: Still); Verloren the device he chose that is gone.
type Verbindung struct {
	Ding       string     `json:"ding"`
	Art        string     `json:"art"`
	Artikel    string     `json:"artikel"`
	Mehrzahl   bool       `json:"mehrzahl"`
	Geraet     string     `json:"geraet"`
	GeraetName string     `json:"geraet_name"`
	Hand       bool       `json:"hand"`
	Frage      bool       `json:"frage"`
	Still      bool       `json:"still"`
	Nicht      bool       `json:"nicht"`
	Wahl       []Kandidat `json:"wahl"`
	Verloren   string     `json:"verloren"`
}

// Kandidat is a device a thing may be.
type Kandidat struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Keine is the owner's „keine davon“.
const Keine = "keine"

// Wort is the owner's word on a thing: Tun urteil (Urteil ja, nein), dazu, umbenennen (Neu), verbinden (Geraet),
// ausblenden.
type Wort struct {
	Raum   string `json:"raum"`
	Name   string `json:"name"`
	Tun    string `json:"tun"`
	Urteil string `json:"urteil,omitempty"`
	Neu    string `json:"neu,omitempty"`
	Geraet string `json:"geraet,omitempty"`
}

var (
	// ErrLaeuft: a run is going already.
	ErrLaeuft = errors.New("rundgang: a recognition runs")
	// ErrWeg: the room or the thing is not there (the page was old).
	ErrWeg = errors.New("rundgang: not there")
	// ErrName: a name that is none.
	ErrName = errors.New("rundgang: not a name")
	// ErrKeinModell: the box has no model proxy.
	ErrKeinModell = errors.New("rundgang: no model proxy")
)

// Sicht is the room sheets' results now.
func (c *Client) Sicht(ctx context.Context) (Sicht, error) {
	var s Sicht
	b, err := c.frage(ctx, http.MethodGet, "/intern/erkennen", nil)
	if err == nil {
		err = json.Unmarshal(b, &s)
	}
	return s, err
}

// Starten begins raum's run with its photos (Homes' ids, newest last); the Rundgang fetches them itself.
func (c *Client) Starten(ctx context.Context, raum string, fotos []string) error {
	b, _ := json.Marshal(map[string]any{"raum": raum, "fotos": fotos})
	_, err := c.frage(ctx, http.MethodPost, "/intern/erkennen/start", b)
	return err
}

// Sagen sends the owner's word.
func (c *Client) Sagen(ctx context.Context, w Wort) error {
	b, _ := json.Marshal(w)
	_, err := c.frage(ctx, http.MethodPost, "/intern/erkennen/wort", b)
	return err
}

// fehler is each refusal of the Rundgang by its status (400 only for a word: a name that is none).
var fehler = map[int]error{http.StatusConflict: ErrLaeuft, http.StatusNotFound: ErrWeg, http.StatusBadRequest: ErrName, http.StatusServiceUnavailable: ErrKeinModell}

func (c *Client) frage(ctx context.Context, method, pfad string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.URL+pfad, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header = http.Header{"Authorization": {"Bearer " + c.Token}, "Content-Type": {"application/json"}}
	res, err := cmp.Or(c.HTTP, http.DefaultClient).Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	out, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if e, ok := fehler[res.StatusCode]; ok && (res.StatusCode != http.StatusBadRequest || strings.HasSuffix(pfad, "/wort")) {
		return nil, e
	}
	if err == nil && res.StatusCode != http.StatusOK && res.StatusCode != http.StatusAccepted {
		err = fmt.Errorf("rundgang: %s %s: %s %.200s", method, pfad, res.Status, out)
	}
	return out, err
}
