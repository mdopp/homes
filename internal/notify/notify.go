// Package notify sends one person one message through the Bote's
// bote-notify (laib#1360, owner 2026-12-04 „Laib muss sicher und stabil
// sein“): Homes calls it itself with its own key, as it calls the Bote's
// API, instead of through Laib. bote-notify takes the person's first
// reachable channel from box.yml people (Signal, Telegram, Matrix,
// Discord) and refuses an unknown person: the recipient is a login,
// never a free address.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/protokoll"
)

// Client is bote-notify.
type Client struct {
	URL  string // its base, http://host.containers.internal:8645
	Key  string // BOTE_NOTIFY_TOKEN, as a bearer
	HTTP *http.Client
}

// FromEnv is bote-notify from HOMES_NOTIFY_URL and HOMES_NOTIFY_KEY, or
// nil: Laib renders both only while the Bote is installed. A key without
// an http(s) address is no bote-notify either, said in the log.
func FromEnv() *Client {
	c := &Client{URL: strings.TrimRight(strings.TrimSpace(os.Getenv("HOMES_NOTIFY_URL")), "/"), Key: strings.TrimSpace(os.Getenv("HOMES_NOTIFY_KEY"))}
	if c.Key == "" {
		protokoll.Printf("homes: no HOMES_NOTIFY_KEY: no messages to a person (no Bote on this box)")
		return nil
	}
	if u, err := url.Parse(c.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		protokoll.Printf("homes: HOMES_NOTIFY_KEY is set but HOMES_NOTIFY_URL is not an http(s) address: no messages to a person")
		return nil
	}
	return c
}

// MaxText is bote-notify's own cut (templates/bote notify.py max_text):
// longer is refused here, not cut there without a word.
const MaxText = 1000

// person is a login of box.yml people.
var person = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`)

// ErrKeinBote is a Homes without bote-notify: nothing was sent.
var ErrKeinBote = protokoll.Errorf("Auf dieser Box ist kein Bote, der Nachrichten zustellt; nichts wurde verschickt.")

// Sauber is text as it is sent: control characters out (line break and
// tab stay), trimmed.
func Sauber(text string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || !unicode.IsControl(r) {
			return r
		}
		return -1
	}, text))
}

// Tell sends person one message. The error is a plain German sentence;
// nil only when bote-notify took it on a channel.
func (c *Client) Tell(ctx context.Context, who, text string) error {
	text = Sauber(text)
	switch {
	case c == nil || c.URL == "" || c.Key == "":
		return ErrKeinBote
	case !person.MatchString(who):
		return protokoll.Errorf("%q ist kein Name aus box.yml people; nichts wurde verschickt.", who)
	case text == "":
		return protokoll.Errorf("Die Nachricht ist leer; nichts wurde verschickt.")
	case utf8.RuneCountInString(text) > MaxText:
		return protokoll.Errorf("Die Nachricht hat mehr als %d Zeichen; nichts wurde verschickt.", MaxText)
	}
	body, _ := json.Marshal(map[string]string{"an": who, "text": text})
	ctx, cancel := context.WithTimeout(ctx, time.Minute) // bote-notify tries every channel within 50 s
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/mitteilung", bytes.NewReader(body))
	if err != nil {
		return protokoll.Errorf("Der Bote antwortet nicht; die Nachricht an %s ist nicht verschickt.", who)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Key)
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return protokoll.Errorf("Der Bote antwortet nicht; die Nachricht an %s ist nicht verschickt.", who)
	}
	defer resp.Body.Close()
	return Satz(resp.StatusCode, who)
}

// Satz is bote-notify's answer for who in one German sentence, nil for sent.
func Satz(status int, who string) error {
	switch status {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized:
		return protokoll.Errorf("Der Bote nimmt Homes' Schlüssel nicht an; die Nachricht an %s ist nicht verschickt.", who)
	case http.StatusNotFound:
		return protokoll.Errorf("%s steht nicht mit einem Kanal in box.yml people; nichts wurde verschickt.", who)
	case http.StatusTooManyRequests:
		return protokoll.Errorf("Zu viele Nachrichten in dieser Minute; später noch einmal.")
	case http.StatusBadGateway:
		return protokoll.Errorf("Kein Kanal von %s hat die Nachricht angenommen.", who)
	}
	return protokoll.Errorf("Der Bote lehnt ab (HTTP %d); die Nachricht an %s ist nicht verschickt.", status, who)
}
