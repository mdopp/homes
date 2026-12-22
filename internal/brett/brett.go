// Package brett is the Auftragsbrett (laib ADR 0038 §4): Hermes' Kanban
// board `haus`, through its door in the bote pod (laib templates/bote
// bote-brett), Hermes' own REST API with nine routes and nothing else.
// Not through Laib (owner 2026-12-04: „Laib muss sicher und stabil sein“).
//
// The client speaks Hermes' JSON (plugins/kanban/dashboard/plugin_api.py,
// v0.22.2; real answers pinned in brettfake/testdata); karte.go turns it
// into the app's contract (homes-android auftraege/AuftraegeClient.kt).
// Homes keeps no state of a card: every answer is the board's.
package brett

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/mdopp/homes/internal/protokoll"
)

// Client is the door.
type Client struct {
	URL  string // http://host.containers.internal:8647
	Key  string // BOTE_BRETT_KEY, as a bearer
	HTTP *http.Client
}

// Prefix is where Hermes mounts its Kanban API.
const Prefix = "/api/plugins/kanban"

// MaxAnhang is Hermes' cap of one attachment (KANBAN_ATTACHMENT_MAX_BYTES).
const MaxAnhang = 25 << 20

// maxAntwort caps what Homes reads of one JSON answer.
const maxAntwort = 8 << 20

// Lanes are the workers a card may have (ADR 0038 §3).
var Lanes = []string{"qwen", "claude"}

var (
	taskID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	fileID = regexp.MustCompile(`^[0-9]{1,18}$`)
)

// GueltigeID says whether id can be a card's: no slash, no dot, no query
// rides into the door's path.
func GueltigeID(id string) bool { return taskID.MatchString(id) }

// FromEnv is the door from HOMES_BRETT_URL and HOMES_BRETT_KEY, or nil:
// Laib renders the address always and the key only while the Bote is
// installed, so no key is no board, quietly; a key without an http(s)
// address is said in the log.
func FromEnv() *Client {
	c := &Client{URL: strings.TrimRight(strings.TrimSpace(os.Getenv("HOMES_BRETT_URL")), "/"), Key: strings.TrimSpace(os.Getenv("HOMES_BRETT_KEY"))}
	if c.Key == "" || c.URL == "" {
		return nil
	}
	if u, err := url.Parse(c.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		protokoll.Printf("homes: HOMES_BRETT_KEY is set but HOMES_BRETT_URL is not an http(s) address: no Aufträge")
		return nil
	}
	return c
}

// Fehler is the door's or Hermes' refusal: its status and Hermes' own
// words (English, for the log; a person gets a sentence from napi).
type Fehler struct {
	Status int
	Detail string
}

func (e *Fehler) Error() string { return fmt.Sprintf("auftragsbrett: %d %s", e.Status, e.Detail) }

// ErrID is a card or file id that cannot be the board's; nothing was asked.
var ErrID = protokoll.Errorf("auftragsbrett: not an id of the board")

// Status is the refusal's status, 0 for any other error.
func Status(err error) int {
	if f, ok := errors.AsType[*Fehler](err); ok {
		return f.Status
	}
	return 0
}

// KeinBrett says the board haus does not exist yet: the Werkstatt makes
// it at its start (Hermes: 404 "board 'haus' does not exist").
func KeinBrett(err error) bool {
	f, ok := errors.AsType[*Fehler](err)
	return ok && f.Status == http.StatusNotFound && strings.Contains(f.Detail, "board")
}

func (c *Client) hc() *http.Client { return cmp.Or(c.HTTP, http.DefaultClient) }

// do is one call of the door; body is JSON (any) or a ready reader with
// its type. A 2xx answer's body is returned open.
func (c *Client) do(ctx context.Context, method, path string, body io.Reader, typ string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.URL+Prefix+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	if typ != "" {
		req.Header.Set("Content-Type", typ)
	}
	resp, err := c.hc().Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 == 2 {
		return resp, nil
	}
	defer resp.Body.Close()
	var out struct {
		Detail json.RawMessage `json:"detail"`
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	detail := strings.TrimSpace(string(raw))
	if json.Unmarshal(raw, &out) == nil && len(out.Detail) > 0 {
		var s string
		if json.Unmarshal(out.Detail, &s) == nil {
			detail = s
		} else {
			detail = string(out.Detail)
		}
	}
	return nil, &Fehler{Status: resp.StatusCode, Detail: detail}
}

// call sends in as JSON (nil: no body) and decodes the answer into out (nil: dropped).
func (c *Client) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	typ := ""
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body, typ = bytes.NewReader(b), "application/json"
	}
	resp, err := c.do(ctx, method, path, body, typ)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if out == nil {
		_, err = io.Copy(io.Discard, io.LimitReader(resp.Body, maxAntwort))
		return err
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxAntwort)).Decode(out); err != nil {
		return protokoll.Errorf("auftragsbrett %s %s: %w", protokoll.Wort(method), path, err)
	}
	return nil
}

func task(id string) (string, error) {
	if !GueltigeID(id) {
		return "", ErrID
	}
	return "/tasks/" + url.PathEscape(id), nil
}

// Board is GET /board: every card, by column, archived ones of the last 14 days.
func (c *Client) Board(ctx context.Context) (Board, error) {
	var b Board
	err := c.call(ctx, http.MethodGet, "/board", nil, &b)
	return b, err
}

// Task is GET /tasks/{id}: the card, its comments, runs and files.
func (c *Client) Task(ctx context.Context, id string) (Show, error) {
	var s Show
	p, err := task(id)
	if err != nil {
		return s, err
	}
	err = c.call(ctx, http.MethodGet, p, nil, &s)
	return s, err
}

// Neu is POST /tasks: a card for lane, its id; besprechung files it in
// Hermes' triage (laib ADR 0038, amendment „Besprechung“), never dispatched
// until Los.
func (c *Client) Neu(ctx context.Context, titel, text, lane string, besprechung bool) (string, error) {
	in := map[string]any{"title": titel, "assignee": lane, "triage": besprechung}
	if text != "" {
		in["body"] = text
	}
	return c.neu(ctx, in)
}

// NeuBesprechung files an admin's wish as a card in Besprechung for the
// box's lane (laib ADR 0038 §3, its amendment „Besprechung“): wunsch is its
// brief's „Was“ and its first line, his; the household model answers that
// line when the card is opened. A first line the door did not take is
// logged: the card is there and keeps its brief.
func (c *Client) NeuBesprechung(ctx context.Context, titel, wunsch string) (string, error) {
	id, err := c.Neu(ctx, titel, Brief{Was: wunsch}.Text(), "qwen", true)
	if err != nil {
		return "", err
	}
	if err := c.Schreibe(ctx, id, wunsch); err != nil {
		protokoll.Printf("homes: auftragsbrett: %s's first line: %v", protokoll.Wort(id), err)
	}
	return id, nil
}

// Probe is a new card, ready for work, for a skill's trial (laib ADR 0039
// §6): it carries metadata {"probe": true}, by which Laib marks a proposal
// made from it „Probe“ and no approval applies it. A door that does not take
// metadata yet (422) gets the card without it (markiert false): its text
// asks for no proposal all the same.
func (c *Client) Probe(ctx context.Context, titel, text, lane string) (id string, markiert bool, err error) {
	in := map[string]any{"title": titel, "body": text, "assignee": lane, "triage": false, "metadata": map[string]any{"probe": true}}
	id, err = c.neu(ctx, in)
	if Status(err) != http.StatusUnprocessableEntity {
		return id, err == nil, err
	}
	protokoll.Printf("homes: auftragsbrett: the door takes no metadata yet, the trial %q goes without the probe flag", titel)
	delete(in, "metadata")
	id, err = c.neu(ctx, in)
	return id, false, err
}

func (c *Client) neu(ctx context.Context, in map[string]any) (string, error) {
	var out struct {
		Task Task `json:"task"`
	}
	if err := c.call(ctx, http.MethodPost, "/tasks", in, &out); err != nil {
		return "", err
	}
	if out.Task.ID == "" {
		return "", protokoll.Errorf("auftragsbrett: the new card has no id")
	}
	return out.Task.ID, nil
}

// Schreibe is POST /tasks/{id}/comments: a line, which the door files as „du“.
func (c *Client) Schreibe(ctx context.Context, id, text string) error {
	p, err := task(id)
	if err != nil {
		return err
	}
	return c.call(ctx, http.MethodPost, p+"/comments", map[string]string{"body": text}, nil)
}

// Hausmodell is the household model's line in a Besprechung: a comment by
// „hausmodell“, which the door takes only on a triage card (409 otherwise).
func (c *Client) Hausmodell(ctx context.Context, id, text string) error {
	p, err := task(id)
	if err != nil {
		return err
	}
	return c.call(ctx, http.MethodPost, p+"/comments", map[string]string{"body": text, "author": Hausmodell}, nil)
}

// Brief is PATCH /tasks/{id} {"body": …}: the card's brief, which the door
// writes only in Besprechung (409: the card is at work, nothing changed).
func (c *Client) Brief(ctx context.Context, id string, b Brief) error {
	p, err := task(id)
	if err != nil {
		return err
	}
	return c.call(ctx, http.MethodPatch, p, map[string]string{"body": b.Text()}, nil)
}

// Stand is PATCH /tasks/{id} {"status": s}: "ready" from triage is „Los“
// (from blocked a question answered), "triage" from ready, running or
// blocked is „Anhalten“. false: the door's 409, the card was elsewhere.
// Wegraeumen is "archived" (laib L-154), never a delete; 409: the card runs.
func (c *Client) Stand(ctx context.Context, id, s string) (bool, error) {
	p, err := task(id)
	if err != nil {
		return false, err
	}
	err = c.call(ctx, http.MethodPatch, p, map[string]string{"status": s}, nil)
	if Status(err) == http.StatusConflict {
		return false, nil
	}
	return err == nil, err
}

func (c *Client) Wegraeumen(ctx context.Context, id string) error {
	p, err := task(id)
	if err == nil {
		err = c.call(ctx, http.MethodPatch, p, map[string]string{"status": "archived"}, nil)
	}
	return err
}

// Modell is PATCH /tasks/{id} {"model_override": m}: the card's model,
// one of llama's or claude (the other lane); the door refuses any other
// (422, a German sentence) and changes nothing while llama is silent (503).
func (c *Client) Modell(ctx context.Context, id, m string) (Show, error) {
	var s Show
	p, err := task(id)
	if err != nil {
		return s, err
	}
	err = c.call(ctx, http.MethodPatch, p, map[string]string{"model_override": m}, &s)
	return s, err
}

// Anhaenge is GET /tasks/{id}/attachments.
func (c *Client) Anhaenge(ctx context.Context, id string) ([]Attachment, error) {
	var out struct {
		Attachments []Attachment `json:"attachments"`
	}
	p, err := task(id)
	if err != nil {
		return nil, err
	}
	err = c.call(ctx, http.MethodGet, p+"/attachments", nil, &out)
	return out.Attachments, err
}

// Haenge is POST /tasks/{id}/attachments: one file, multipart, which the
// door files as „du“.
func (c *Client) Haenge(ctx context.Context, id, name, typ string, data []byte) (Attachment, error) {
	var out struct {
		Attachment *Attachment `json:"attachment"`
	}
	p, err := task(id)
	if err != nil {
		return Attachment{}, err
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, strings.Map(sauber, name)))
	h.Set("Content-Type", typ)
	part, err := mw.CreatePart(h)
	if err == nil {
		_, err = part.Write(data)
	}
	if err = errors.Join(err, mw.Close()); err != nil {
		return Attachment{}, err
	}
	resp, err := c.do(ctx, http.MethodPost, p+"/attachments", &buf, mw.FormDataContentType())
	if err != nil {
		return Attachment{}, err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxAntwort)).Decode(&out); err != nil || out.Attachment == nil {
		return Attachment{}, errors.Join(protokoll.Errorf("auftragsbrett: the stored file is not in the answer"), err)
	}
	return *out.Attachment, nil
}

// sauber keeps a file name on one line without quotes for its header.
func sauber(r rune) rune {
	if r < ' ' || r == '"' || r == '\\' || r == 0x7f {
		return '_'
	}
	return r
}

// Datei is GET /attachments/{aid}: a file's bytes, at most MaxAnhang.
func (c *Client) Datei(ctx context.Context, aid string) ([]byte, error) {
	if !fileID.MatchString(aid) {
		return nil, ErrID
	}
	resp, err := c.do(ctx, http.MethodGet, "/attachments/"+aid, nil, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxAnhang+1))
	if err == nil && len(data) > MaxAnhang {
		err = protokoll.Errorf("auftragsbrett: the file is larger than the board's cap")
	}
	return data, err
}
