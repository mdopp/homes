// Package stapel asks Dokumente (mdopp/dokumente, laib's scan service) for
// what a person wants of a stack they scanned: what became of the last one,
// one document of all of it, the split again, another title, or a new stack
// that is one document from the start. Dokumente decides whose stack it is
// and says in German what it did; Homes only says who asks.
package stapel

import (
	"bytes"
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
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/protokoll"
)

// The wishes (dokumente README, POST /stapel).
const (
	Letzter  = "letzter"  // when, how many pages, which documents; changes nothing
	Zusammen = "zusammen" // the whole stack one document; of one already, its title
	Trennen  = "trennen"  // the split again, after Zusammen
	Titel    = "titel"    // another title
	Start    = "start"    // the scanner starts
	liste    = "liste"    // the person's last stacks, for the page
)

// Wunsch is what a person wants. Person is their login as Homes or the
// Bote's own code knows it, never a word a model or a document said.
type Wunsch struct {
	Person string `json:"person"`
	Aktion string `json:"aktion"`
	Titel  string `json:"titel,omitempty"`
	Nummer string `json:"nummer,omitempty"` // which of several documents, as Letzter numbers them
	Zitat  string `json:"zitat,omitempty"`  // the message they replied to: its stack, not the last
	Fuer   string `json:"fuer,omitempty"`   // Start: "person" is only theirs
	Wie    string `json:"wie,omitempty"`    // Start: "eins" is one document
}

// Client is Dokumente's listener.
type Client struct {
	URL   string // http://host.containers.internal:8720
	Token string // HOMES_HAUSHALT_TOKEN, the key the two already share
	HTTP  *http.Client
}

// FromEnv is Dokumente from HOMES_DOKUMENTE_URL and HOMES_HAUSHALT_TOKEN,
// or nil without either.
func FromEnv() *Client {
	c := &Client{URL: strings.TrimRight(strings.TrimSpace(os.Getenv("HOMES_DOKUMENTE_URL")), "/"), Token: os.Getenv("HOMES_HAUSHALT_TOKEN")}
	if c.URL == "" || c.Token == "" {
		return nil
	}
	if u, err := url.Parse(c.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		log.Printf("homes: HOMES_DOKUMENTE_URL is not an http(s) address: a scan is not changed from here")
		return nil
	}
	return c
}

// ErrStumm is a Dokumente that did not answer, for the person.
var ErrStumm = errors.New("Scannen antwortet gerade nicht. Ob sich etwas geändert hat, weiß ich nicht; frag in ein paar Minuten nach dem letzten Scan.")

// Frage hands the wish on: the German answer, or an error that is a German
// sentence, Dokumente's own when it refused.
func (c *Client) Frage(ctx context.Context, w Wunsch) (string, error) {
	if w.Aktion == Start {
		if err := daheim.Pruefen(ctx); err != nil { // the scanner is a device of the house
			return "", err
		}
	}
	out, err := c.frage(ctx, w)
	return out.Text, err
}

// Dokument is one document of a person's stack as they find it in
// Paperless: Wie is da (Link opens it), wartet (not sorted yet), fremd
// (another person's) or weg.
type Dokument struct {
	Titel string `json:"titel"`
	Link  string `json:"link"`
	Wie   string `json:"wie"`
}

// Meine are the documents of the person's last stacks, by the stack's id.
func (c *Client) Meine(ctx context.Context, person string) (map[string][]Dokument, error) {
	out, err := c.frage(ctx, Wunsch{Person: person, Aktion: liste})
	if err != nil {
		return nil, err
	}
	var m map[string][]Dokument
	return m, json.Unmarshal(out.Stapel, &m)
}

type antwort struct {
	OK     bool            `json:"ok"`
	Text   string          `json:"text"`
	Stapel json.RawMessage `json:"stapel"` // Liste: the stacks; Letzter: its id
}

func (c *Client) frage(ctx context.Context, w Wunsch) (antwort, error) {
	var out antwort
	if err := c.post(ctx, w, &out); err != nil {
		protokoll.Printf("homes: dokumente: %v: %v", protokoll.Wort(w.Aktion), err)
		return antwort{}, ErrStumm
	}
	if !out.OK {
		return antwort{}, errors.New(out.Text)
	}
	return out, nil
}

func (c *Client) post(ctx context.Context, w Wunsch, out *antwort) error {
	body, err := json.Marshal(w)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second) // it asks Paperless
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/stapel", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}
