package werkstatt

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// Anmeldung is the Werkstatt's door for its Claude login (laib#1561): Box →
// „Claude neu anmelden“ starts `claude auth login` there, shows the admin its
// link and passes his code through. Its own bearer, /anmeldung only; never
// Laib. Homes keeps and logs neither the link nor the code.
type Anmeldung struct {
	URL, Token string
	HTTP       *http.Client
}

// AnmeldeStand is what the door says before and after a login.
type AnmeldeStand struct {
	BisText    string `json:"bis_text"` // „Montag, 11. Januar um 03:00“ on the box's clock; empty without a date
	Angemeldet bool   `json:"angemeldet"`
	Abgelaufen bool   `json:"abgelaufen"`
	Wartet     bool   `json:"wartet"` // a started login waits for its code
	Erreichbar int    `json:"erreichbar"`
	Sitzungen  int    `json:"sitzungen"`
}

// ErrSchweigt is a door that did not answer.
var ErrSchweigt = protokoll.Errorf("die Werkstatt antwortet nicht")

// AnmeldungFromEnv reads HOMES_WERKSTATT_ANMELDUNG_URL and _TOKEN; either empty, nil.
func AnmeldungFromEnv() *Anmeldung {
	u, t := strings.TrimRight(os.Getenv("HOMES_WERKSTATT_ANMELDUNG_URL"), "/"), os.Getenv("HOMES_WERKSTATT_ANMELDUNG_TOKEN")
	if u == "" || t == "" {
		return nil
	}
	return &Anmeldung{URL: u, Token: t}
}

// ask sends one request; out gets the JSON answer, whatever its status.
func (a *Anmeldung) ask(ctx context.Context, method, path string, body any, out any) (int, error) {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, method, a.URL+path, bytes.NewReader(b))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+a.Token)
	h := a.HTTP
	if h == nil {
		h = &http.Client{Timeout: 90 * time.Second} // a code: the door waits up to 45 s for Claude
	}
	resp, err := h.Do(req)
	if err != nil {
		return 0, ErrSchweigt
	}
	defer resp.Body.Close()
	if json.NewDecoder(resp.Body).Decode(out) != nil {
		return resp.StatusCode, ErrSchweigt
	}
	return resp.StatusCode, nil
}

// Stand is until when the login runs, and how many sessions the Claude app reaches.
func (a *Anmeldung) Stand(ctx context.Context) (AnmeldeStand, error) {
	var s AnmeldeStand
	code, err := a.ask(ctx, http.MethodGet, "/anmeldung", nil, &s)
	if err == nil && code != http.StatusOK {
		err = ErrSchweigt
	}
	return s, err
}

// Antwort is a start's or a code's answer: the link, or the sentence.
type Antwort struct {
	OK   bool   `json:"ok"`
	Link string `json:"link"`
	Satz string `json:"satz"`
}

// Starten starts a login, whose link is for the asking admin's page only;
// with a code, it types that into the waiting login.
func (a *Anmeldung) Starten(ctx context.Context, code ...string) (Antwort, error) {
	var r Antwort
	path, body := "/anmeldung", any(nil)
	if len(code) > 0 {
		path, body = "/anmeldung/code", map[string]string{"code": code[0]}
	}
	_, err := a.ask(ctx, http.MethodPost, path, body, &r)
	if err == nil && r.OK && body == nil && !strings.HasPrefix(r.Link, "https://") {
		r = Antwort{Satz: "Die Werkstatt hat keinen gültigen Anmelde-Link geschickt. Versuch es noch einmal."}
	}
	return r, err
}
