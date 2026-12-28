// Package appversion knows the newest fixed release of the Homes app
// (owner 2026-12-27: the app says when there is a newer one and updates
// itself on a tap). The box asks GitHub, so that no phone has to only to look:
// by itself, every hour (a test version: every quarter), so the first look at the app has it. Nothing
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
	gilt      = time.Hour
	giltVorab = 15 * time.Minute
	nochmal   = time.Hour // after GitHub did not answer
	datei     = "app-release.apk"
)

var (
	fest  = regexp.MustCompile(`^v(\d+\.\d+\.\d+)$`)
	jeder = regexp.MustCompile(`^v(\d+\.\d+\.\d+(?:-dev\.\d+)?)$`)
)

// Quelle asks for the releases and keeps what it heard.
type Quelle struct {
	Adresse string // GitHub's list of the releases; its /latest is the newest fixed one
	Fetch   abruf.Fetcher
	Now     func() time.Time
	Neu     func() // a newer release than the last one known came; set before the first question, nil: nobody listens

	mu         sync.Mutex
	neu, vorab stand
}

type stand struct {
	version string
	naech   time.Time // when to ask next
}

// New asks GitHub for the app's releases (app.Quelle).
func New(f abruf.Fetcher) *Quelle {
	return &Quelle{Adresse: strings.Replace(app.Quelle, "https://github.com/", "https://api.github.com/repos/", 1) + "/releases", Fetch: f, Now: time.Now}
}

// Neueste is the newest fixed release, „4.1.47“; "" while none is known. It
// never waits: what is old is asked for behind the answer. A nil Quelle knows none.
func (q *Quelle) Neueste() string {
	if q == nil {
		return ""
	}
	return q.sagen(&q.neu, gilt, q.lesen)
}

// Vorab is the newest release of any kind, „4.1.48-dev.1121“, for the phones
// that follow the test versions (owner 2026-12-27: „zusätzlich zu prod auch dev“).
func (q *Quelle) Vorab() string {
	if q == nil {
		return ""
	}
	return q.sagen(&q.vorab, giltVorab, q.lesenVorab)
}

// Datei is where the newest release's file is, a test version too: what a new display gets.
func (q *Quelle) Datei() string {
	if v := q.Vorab(); v != "" {
		return app.Quelle + "/releases/download/v" + v + "/" + datei
	}
	return app.Quelle + "/releases/latest/download/" + datei
}

// Laufen looks by itself until ctx ends, so nobody opens the app to an old answer.
func (q *Quelle) Laufen(ctx context.Context, every time.Duration) {
	for t := time.NewTicker(every); ; {
		q.Neueste()
		q.Vorab()
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
	}
}

func (q *Quelle) sagen(s *stand, gilt time.Duration, lesen func(context.Context) (string, error)) string {
	q.mu.Lock()
	defer q.mu.Unlock()
	if now := q.Now(); !now.Before(s.naech) {
		s.naech = now.Add(nochmal)
		go func() {
			v, err := lesen(context.Background())
			if err != nil {
				protokoll.Printf("homes: app version: %v", err)
				return
			}
			q.mu.Lock()
			neu := s.version != "" && s.version != v
			s.version, s.naech = v, q.Now().Add(gilt)
			q.mu.Unlock()
			if neu && q.Neu != nil {
				q.Neu()
			}
		}()
	}
	return s.version
}

type release struct {
	Tag    string `json:"tag_name"`
	Vorab  bool   `json:"prerelease"`
	Assets []struct {
		Name string `json:"name"`
	} `json:"assets"`
}

// version is the release's by its name, with the app's file there; else "".
func (r release) version(name *regexp.Regexp) string {
	m := name.FindStringSubmatch(r.Tag)
	for _, a := range r.Assets {
		if m != nil && a.Name == datei {
			return m[1]
		}
	}
	return ""
}

func (q *Quelle) holen(ctx context.Context, adresse string, out any) error {
	u, err := url.Parse(adresse)
	if err != nil {
		return err
	}
	_, _, raw, _, err := q.Fetch.Get(ctx, u)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

// lesen reads GitHub's latest release, which is never a pre-release; one
// without the app's file or with another kind of name is an error.
func (q *Quelle) lesen(ctx context.Context) (string, error) {
	var r release
	if err := q.holen(ctx, q.Adresse+"/latest", &r); err != nil {
		return "", err
	}
	if v := r.version(fest); v != "" && !r.Vorab {
		return v, nil
	}
	return "", protokoll.Errorf("no fixed release with %s: %q", datei, protokoll.Wort(r.Tag))
}

// lesenVorab reads the newest few, the newest first; one whose file is not there yet is passed over.
func (q *Quelle) lesenVorab(ctx context.Context) (string, error) {
	var rs []release
	if err := q.holen(ctx, q.Adresse+"?per_page=5", &rs); err != nil {
		return "", err
	}
	for _, r := range rs {
		if v := r.version(jeder); v != "" {
			return v, nil
		}
	}
	return "", protokoll.Errorf("no release with %s among %d", datei, len(rs))
}
