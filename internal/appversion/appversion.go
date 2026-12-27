// Package appversion knows the newest fixed release of the Homes app
// (owner 2026-12-27: the app says when there is a newer one and updates
// itself on a tap). The box asks GitHub, so that no phone has to only to look:
// at most every six hours, and only while somebody uses the app. Nothing
// about anybody goes out.
package appversion

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/protokoll"
)

const (
	gilt    = 6 * time.Hour
	nochmal = time.Hour // after GitHub did not answer
	datei   = "app-release.apk"
)

var fest = regexp.MustCompile(`^v(\d+\.\d+\.\d+)$`)

// Quelle asks for the release and keeps what it heard.
type Quelle struct {
	Adresse string
	Fetch   abruf.Fetcher
	Now     func() time.Time

	mu    sync.Mutex
	neu   string
	naech time.Time // when to ask next
}

// New asks GitHub for the app's releases (app.Quelle).
func New(f abruf.Fetcher) *Quelle {
	return &Quelle{Adresse: strings.Replace(app.Quelle, "https://github.com/", "https://api.github.com/repos/", 1) + "/releases/latest", Fetch: f, Now: time.Now}
}

// Neueste is the newest fixed release, „4.1.47“; "" while none is known. It
// never waits: what is old is asked for behind the answer. A nil Quelle knows none.
func (q *Quelle) Neueste() string {
	if q == nil {
		return ""
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if now := q.Now(); !now.Before(q.naech) {
		q.naech = now.Add(nochmal)
		go q.fragen()
	}
	return q.neu
}

func (q *Quelle) fragen() {
	v, err := q.lesen(context.Background())
	if err != nil {
		protokoll.Printf("homes: app version: %v", err)
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.neu, q.naech = v, q.Now().Add(gilt)
}

// lesen reads GitHub's latest release, which is never a pre-release; one
// without the app's file or with another kind of name is an error.
func (q *Quelle) lesen(ctx context.Context) (string, error) {
	u, err := url.Parse(q.Adresse)
	if err != nil {
		return "", err
	}
	_, _, raw, _, err := q.Fetch.Get(ctx, u)
	if err != nil {
		return "", err
	}
	var r struct {
		Tag    string `json:"tag_name"`
		Vorab  bool   `json:"prerelease"`
		Assets []struct {
			Name string `json:"name"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return "", err
	}
	m := fest.FindStringSubmatch(r.Tag)
	if m == nil || r.Vorab {
		return "", protokoll.Errorf("no fixed release: %q", protokoll.Wort(r.Tag))
	}
	for _, a := range r.Assets {
		if a.Name == datei {
			return m[1], nil
		}
	}
	return "", protokoll.Errorf("release %s has no %s", m[1], datei)
}
