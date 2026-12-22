// Package bote relays a sentence from Homes' Sprechen field to the Bote
// (laib ADR 0016, ADR 0015's amendment): Hermes' OpenAI-compatible API
// server in the bote pod, one chat completion per sentence. Homes decides
// nothing (haus#1): it says who is writing and shows what comes back.
//
// Hermes' API server has no field for a person (it ignores OpenAI's
// `user`), so the person is named in a system line, which Hermes layers on
// top of the Bote's SOUL for that turn, and their memory scope is the
// X-Hermes-Session-Key header (gateway/platforms/api_server*.py).
package bote

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/protokoll"
)

// Client is the Bote's API.
type Client struct {
	URL  string // the OpenAI base, http://host.containers.internal:8642/v1
	Key  string // Hermes' API_SERVER_KEY, as a bearer
	HTTP *http.Client
	// Laedt says whether the model proxy is loading the model now (laib's
	// lease, `loading`), for the step „Lädt das Sprachmodell“; nil: never
	Laedt func(context.Context) bool
	// Unterwegs is the Hermes without a switch (laib's bote-unterwegs, ADR
	// 0009 §4), for a sentence that may not act on the house; nil: none
	Unterwegs *Client

	schaltetNie bool // this is that one: no permission is needed to ask it
}

// ohneSchalter is the Hermes without a switch, or nil. It is another program,
// so the Bote's own address or key here is a mistake that would switch the
// house: refused.
func (c *Client) ohneSchalter(adresse, key string) *Client {
	l := &Client{URL: strings.TrimRight(strings.TrimSpace(adresse), "/"), Key: strings.TrimSpace(key), schaltetNie: true}
	if l.Key == "" {
		return nil
	}
	u, err := url.Parse(l.URL)
	b, _ := url.Parse(c.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || strings.EqualFold(u.Host, b.Host) || l.Key == c.Key {
		protokoll.Printf("homes: HOMES_BOTE_UNTERWEGS_URL or _KEY is unusable or the Bote's own: no Sprechen away from home")
		return nil
	}
	return l
}

// FromEnv is the Bote from HOMES_BOTE_URL and HOMES_BOTE_KEY, or nil. Laib
// renders the address always and the key only while the Bote is installed
// (laib#215): no key, no Bote, quietly. A key without an http(s) address
// is no Bote either, said in the log; never a reason not to start.
func FromEnv() *Client {
	c := &Client{URL: strings.TrimRight(strings.TrimSpace(os.Getenv("HOMES_BOTE_URL")), "/"), Key: strings.TrimSpace(os.Getenv("HOMES_BOTE_KEY"))}
	if c.Key == "" {
		return nil
	}
	u, err := url.Parse(c.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		protokoll.Printf("homes: HOMES_BOTE_KEY is set but HOMES_BOTE_URL is not an http(s)://…/v1 address: no Sprechen field")
		return nil
	}
	c.Unterwegs = c.ohneSchalter(os.Getenv("HOMES_BOTE_UNTERWEGS_URL"), os.Getenv("HOMES_BOTE_UNTERWEGS_KEY"))
	return c
}

// Person is who writes: Authelia's Remote-User and Remote-Name.
type Person struct {
	User, Name string
}

// ErrNoAnswer is a chat completion without text.
var ErrNoAnswer = protokoll.Errorf("bote: the reply has no text")

// maxReply caps what is read of one reply.
const maxReply = 1 << 20

var noRedirects = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// oneLine keeps a name on one line and short: it cannot add a line to what
// the Bote reads, nor a header.
func oneLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		s = string(r[:n])
	}
	return s
}

// who is the system line that names the person: the login first, which
// Authelia vouches for; then, quoted, the display name, which a person may
// set themselves — without quotes or brackets of its own, so it cannot
// pass as another login.
func who(p Person) string {
	user := oneLine(p.User, 64)
	name := oneLine(strings.Map(func(r rune) rune {
		if strings.ContainsRune(`"'„“”‚‘’«»‹›()[]{}`, r) {
			return -1
		}
		return r
	}, p.Name), 80)
	line := "Diese Nachricht kommt aus dem Sprechen-Feld auf der Homes-Seite. Es schreibt die Anmeldung „" + user + "“"
	if name != "" && name != user {
		line += " (Name: „" + name + "“)"
	}
	return line + "."
}

// Schalten is what the Hermes without a switch ends its reply with when it
// was asked to switch something: Homes then says where that goes. Only the
// words hang on it, never whether something is switched.
const Schalten = "[schalten]"

const unterwegs = " Die Person ist gerade nicht zu Hause. Von hier aus kannst du im Haus nichts schalten, und behauptest es nie. Soll etwas im Haus geschaltet werden, schreib als letzte Zeile nur " + Schalten + "."

// request is one chat completion for p's text; stream asks Hermes for the
// reply in pieces (OpenAI's server-sent events).
//
// The Bote switches the house when asked to, and nothing here can tell such a
// sentence from another: it needs the permission to act (package daheim).
// The Hermes without a switch needs none, as it has nothing to act with.
func (c *Client) request(ctx context.Context, p Person, text string, stream bool) (*http.Response, error) {
	system := who(p)
	if c.schaltetNie {
		system += unterwegs
	} else if err := daheim.Pruefen(ctx); err != nil {
		return nil, err
	}
	msg := map[string]any{"messages": []map[string]string{
		{"role": "system", "content": system}, {"role": "user", "content": text}}}
	if stream {
		msg["stream"] = true
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("X-Hermes-Session-Key", "homes:"+oneLine(p.User, 64))
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	}
	hc := c.HTTP
	if hc == nil {
		hc = noRedirects
	}
	return hc.Do(req)
}

// completion reads one whole chat completion's text.
func completion(resp *http.Response) (string, error) {
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxReply+1))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", protokoll.Errorf("bote: HTTP %d", resp.StatusCode)
	}
	if len(raw) > maxReply {
		return "", protokoll.Errorf("bote: the reply is over %d bytes", maxReply)
	}
	var ans struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &ans); err != nil || len(ans.Choices) == 0 {
		return "", protokoll.Errorf("bote: not a chat completion")
	}
	reply := strings.TrimSpace(ans.Choices[0].Message.Content)
	if reply == "" {
		return "", ErrNoAnswer
	}
	return reply, nil
}

// Stream sends text as p and hands each piece of the reply to piece as it
// comes (stream: true, haus#63): a long answer shows while it is written,
// and a slow first word is told from a slow whole. It returns the whole
// reply, or what came before an error with that error. A Bote that
// answers in one piece anyway (no event stream) is one piece.
//
// When a plugin of the Bote rewrote the reply after it was streamed
// (transform_llm_output), Hermes appends its notice and the whole rewrite
// as the last piece (api_server_openai_routes.py, v0.22.2: „[Response
// transformed after streaming]“, in the box's language): the rewrite is
// the reply, and neither the notice nor what came before it is returned
// (field report 2026-12-07: „OK [Response transformed …] Licht
// ausgeschaltet“). piece has already seen the streamed part; whoever
// shows pieces shows the returned reply at the end.
func (c *Client) Stream(ctx context.Context, p Person, text string, piece func(string)) (string, error) {
	return c.stream(ctx, p, text, piece, nil)
}

// stream is Stream that also tells v each step of the turn (schritte.go).
func (c *Client) stream(ctx context.Context, p Person, text string, piece func(string), v *Verlauf) (string, error) {
	resp, err := c.request(ctx, p, text, true)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if ct, _, _ := strings.Cut(resp.Header.Get("Content-Type"), ";"); resp.StatusCode != http.StatusOK || strings.TrimSpace(ct) != "text/event-stream" {
		reply, err := completion(resp)
		if err == nil && piece != nil {
			piece(reply)
		}
		return reply, err
	}
	r := &reading{piece: piece, v: v}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64<<10), maxReply)
	name := "" // the event's name: none is a chat completion chunk
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			name = "" // the blank line between events
			continue
		}
		if n, ok := strings.CutPrefix(line, "event:"); ok {
			name = strings.TrimSpace(n)
			continue
		}
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue // an id, a comment
		}
		data = strings.TrimSpace(data)
		if name != "" { // Hermes' own events: a tool call, a status (schritte.go)
			v.hermesEreignis(name, data)
			continue
		}
		if data == "[DONE]" {
			break
		}
		if err := r.event(data); err != nil {
			return r.reply(), err
		}
	}
	reply := r.reply()
	if err := sc.Err(); err != nil {
		return reply, err
	}
	if reply == "" {
		return "", ErrNoAnswer
	}
	return reply, nil
}

// rewriteRE is Hermes' notice before a rewrite of a streamed reply: a
// line in brackets alone, after a blank line, in any language.
var rewriteRE = regexp.MustCompile(`^\n\n\[[^\]\n]{1,120}\]\n`)

// reading is one streamed reply as it comes: all of it, and a last piece
// held back while it may be Hermes' rewrite (which is the last piece).
type reading struct {
	all   strings.Builder
	held  string // a piece that starts like the rewrite notice, until another follows
	piece func(string)
	v     *Verlauf // the turn's steps; nil: nobody follows them
}

// event reads one chunk of the stream.
func (r *reading) event(data string) error {
	var ev struct {
		Choices []struct {
			Delta struct {
				Content   string `json:"content"`
				Reasoning string `json:"reasoning_content"`
			} `json:"delta"`
		} `json:"choices"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal([]byte(data), &ev); err != nil {
		return protokoll.Errorf("bote: not a chat completion chunk")
	}
	if len(ev.Error) > 0 && string(ev.Error) != "null" {
		return protokoll.Errorf("bote: the run failed")
	}
	for _, ch := range ev.Choices {
		if ch.Delta.Reasoning != "" && r.v != nil {
			r.v.regt() // it thinks: a sign of life, its words are not shown
		}
		if err := r.add(ch.Delta.Content); err != nil {
			return err
		}
	}
	return nil
}

// add takes one piece: a possible rewrite is held, anything after it
// shows it was none.
func (r *reading) add(s string) error {
	if s == "" {
		return nil
	}
	if r.held != "" {
		held := r.held
		r.held = ""
		if err := r.write(held); err != nil {
			return err
		}
	}
	if r.all.Len() > 0 && rewriteRE.MatchString(s) {
		r.held = s
		return nil
	}
	return r.write(s)
}

func (r *reading) write(s string) error {
	if r.all.Len()+len(s) > maxReply {
		return protokoll.Errorf("bote: the reply is over %d bytes", maxReply)
	}
	if r.all.Len() == 0 { // the reply starts at its first word
		if s = strings.TrimLeft(s, " \t\r\n"); s == "" {
			return nil
		}
	}
	r.all.WriteString(s)
	r.v.schreibtJetzt()
	if r.piece != nil {
		r.piece(s)
	}
	return nil
}

// reply is what came: the rewrite when the last piece was one.
func (r *reading) reply() string {
	if r.held != "" {
		if tail := strings.TrimSpace(rewriteRE.ReplaceAllString(r.held, "")); tail != "" {
			return tail
		}
	}
	return strings.TrimSpace(r.all.String())
}

// Ausgang is how one turn ended: the whole reply, a reply that broke off,
// no first word in time, no answer at all, or none within the whole wait.
type Ausgang int

const (
	Ganz Ausgang = iota
	Abgebrochen
	Langsam
	Stumm
	Zeitende
)

// Waits for one turn (haus#63): the first sign of life after the model
// was reloaded takes 40–50 s, with a tool more, so two and a half minutes;
// once the Bote works (a tool, a thought, a word), ten minutes for the
// whole: a research question ran six (owner 2026-12-07, 23:34–23:40), and
// every step of it now shows (Verlauf).
const (
	ErstesWort = 150 * time.Second
	GanzerZug  = 10 * time.Minute
)

// errLangsam ends a turn whose first sign of life did not come within erstes.
var errLangsam = protokoll.Errorf("bote: no first word in time")

// Zug is one sentence to the Bote as p and what came back, for the
// Sprechen field and the app's Sprechen tile alike. Leaving the page does
// not stop the turn (Hermes runs it on): only erstes without a sign of
// life, or ganz in all, ends the wait. piece sees each part of the reply
// as it comes; v, when not nil, each step (schritte.go).
func (c *Client) Zug(ctx context.Context, p Person, text string, erstes, ganz time.Duration, v *Verlauf, piece func(string)) (string, Ausgang) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), ganz)
	defer cancel()
	ctx, slow := context.WithCancelCause(ctx)
	defer slow(nil)
	first := time.AfterFunc(erstes, func() { slow(errLangsam) })
	defer first.Stop()
	if v == nil {
		v = NeuerVerlauf()
	}
	v.mu.Lock()
	v.erstes = func() { first.Stop() }
	v.mu.Unlock()
	wctx, still := context.WithCancel(ctx)
	var wartet sync.WaitGroup
	wartet.Go(func() { v.wartet(wctx, c.Laedt) })
	defer func() { still(); wartet.Wait() }()
	reply, err := c.stream(ctx, p, text, piece, v)
	if err == nil {
		return reply, Ganz
	}
	protokoll.Printf("homes: bote as %q: %v", p.User, err)
	switch {
	case reply != "":
		return reply, Abgebrochen
	case errors.Is(context.Cause(ctx), errLangsam):
		return "", Langsam
	case errors.Is(err, context.DeadlineExceeded), errors.Is(ctx.Err(), context.DeadlineExceeded):
		if v.still() {
			return "", Langsam
		}
		return "", Zeitende
	}
	return "", Stumm
}
