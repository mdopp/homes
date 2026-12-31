package haapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// Art is a service a household may already have and Homes can use.
type Art struct {
	ID, Name, Wofuer string
	Ports            []string // where it usually listens on the Home Assistant machine
	kennt            func(ctx context.Context, basis string) bool
	schluessel       func(ctx context.Context, basis, name, passwort string) (key, person string, err error)
	umgebung         func(d Dienst) map[string]string
}

// Dienst is one that is connected. Schluessel is the service's own key, made
// for Homes; the password only where a service knows nothing else (CalDAV).
type Dienst struct {
	URL        string `json:"url"`
	Web        string `json:"web,omitempty"` // as a browser reaches it
	Name       string `json:"name,omitempty"`
	Schluessel string `json:"schluessel"`
	Person     string `json:"person,omitempty"` // a key as the person who connected, where the service tells them apart
}

var (
	// ErrAdresse, ErrAnmeldung and ErrStumm are what goes wrong, for the person who connects.
	ErrAdresse   = errors.New("Das ist keine Adresse. Sie beginnt mit http:// oder https://.")
	ErrAnmeldung = errors.New("Name oder Passwort stimmen nicht, oder das Konto darf keine Schlüssel anlegen. Nimm ein Admin-Konto.")
	ErrStumm     = errors.New("Unter dieser Adresse antwortet der Dienst nicht. Läuft er, und stimmt die Zahl am Ende der Adresse?")
)

// Arten are the services, in the page's order.
var Arten = []Art{
	{ID: "jellyfin", Name: "Jellyfin", Wofuer: "Deine Musik hören", Ports: []string{"8096"},
		kennt: func(ctx context.Context, b string) bool {
			var i struct{ ProductName string }
			return rufe(ctx, "GET", b+"/System/Info/Public", nil, nil, &i) == nil && strings.Contains(i.ProductName, "Jellyfin")
		},
		schluessel: jellyfinSchluessel,
		umgebung: func(d Dienst) map[string]string {
			return map[string]string{"HOMES_JELLYFIN_URL": d.URL, "HOMES_JELLYFIN_KEY": d.Schluessel, "HOMES_JELLYFIN_TOKEN": d.Person}
		}},
	{ID: "paperless", Name: "Paperless", Wofuer: "Dokumente finden", Ports: []string{"8000", "8010"},
		kennt: func(ctx context.Context, b string) bool {
			r, err := anruf(ctx, "GET", b+"/accounts/login/", nil, nil) // its version is told only to who is signed in
			if err != nil {
				return false
			}
			defer r.Body.Close()
			t, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
			return bytes.Contains(t, []byte("Paperless-ngx"))
		},
		schluessel: func(ctx context.Context, b, name, passwort string) (string, string, error) {
			var t struct{ Token string }
			err := rufe(ctx, "POST", b+"/api/token/", nil, map[string]string{"username": name, "password": passwort}, &t)
			return t.Token, "", err
		},
		umgebung: func(d Dienst) map[string]string {
			return map[string]string{"HOMES_PAPERLESS_URL": d.URL, "HOMES_PAPERLESS_TOKEN": d.Schluessel, "HOMES_PAPERLESS_PUBLIC_URL": d.Web}
		}},
	{ID: "radicale", Name: "Radicale", Wofuer: "Gemeinsame Kontakte", Ports: []string{"5232"},
		kennt: func(ctx context.Context, b string) bool {
			r, err := anruf(ctx, "GET", b+"/.web/", nil, nil)
			if err != nil {
				return false
			}
			defer r.Body.Close()
			t, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
			return bytes.Contains(t, []byte("Radicale"))
		},
		schluessel: func(ctx context.Context, b, name, passwort string) (string, string, error) {
			r, err := anruf(ctx, "PROPFIND", b+"/"+url.PathEscape(name)+"/", func(r *http.Request) {
				r.SetBasicAuth(name, passwort)
				r.Header.Set("Depth", "0")
			}, nil)
			if err != nil {
				return "", "", err
			}
			r.Body.Close()
			if r.StatusCode != http.StatusMultiStatus {
				return "", "", ErrAnmeldung
			}
			return passwort, "", nil
		},
		umgebung: func(d Dienst) map[string]string {
			return map[string]string{"HOMES_RADICALE_URL": d.URL, "HOMES_RADICALE_USER": d.Name, "HOMES_RADICALE_PASSWORD": d.Schluessel}
		}},
}

// jellyfinSchluessel signs in as an admin and makes a key called Homes, or
// takes the one made before. Which libraries hold music Jellyfin tells only a
// person, so the sign-in's own key goes with it.
func jellyfinSchluessel(ctx context.Context, b, name, passwort string) (string, string, error) {
	const wer = `MediaBrowser Client="Homes", Device="Home Assistant", DeviceId="homes", Version="1"`
	als := func(token string) func(*http.Request) {
		return func(r *http.Request) {
			r.Header.Set("Authorization", wer+map[bool]string{true: `, Token="` + token + `"`}[token != ""])
		}
	}
	var an struct{ AccessToken string }
	if err := rufe(ctx, "POST", b+"/Users/AuthenticateByName", als(""), map[string]string{"Username": name, "Pw": passwort}, &an); err != nil {
		return "", "", err
	}
	for neu := range 2 {
		if neu == 1 {
			if err := rufe(ctx, "POST", b+"/Auth/Keys?app=Homes", als(an.AccessToken), nil, nil); err != nil {
				return "", "", err
			}
		}
		var da struct {
			Items []struct{ AccessToken, AppName string }
		}
		if err := rufe(ctx, "GET", b+"/Auth/Keys", als(an.AccessToken), nil, &da); err != nil {
			return "", "", err
		}
		for _, k := range da.Items {
			if k.AppName == "Homes" {
				return k.AccessToken, an.AccessToken, nil
			}
		}
	}
	return "", "", ErrAnmeldung
}

var draht = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// anruf asks a service; that it is silent is ErrStumm.
func anruf(ctx context.Context, art, adresse string, mit func(*http.Request), was any) (*http.Response, error) {
	var body io.Reader
	if was != nil {
		j, err := json.Marshal(was)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(j)
	}
	r, err := http.NewRequestWithContext(ctx, art, adresse, body)
	if err != nil {
		return nil, ErrAdresse
	}
	r.Header.Set("Accept", "application/json")
	if was != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if mit != nil {
		mit(r)
	}
	a, err := draht.Do(r)
	if err != nil {
		return nil, ErrStumm
	}
	return a, nil
}

func rufe(ctx context.Context, art, adresse string, mit func(*http.Request), was, in any) error {
	a, err := anruf(ctx, art, adresse, mit, was)
	if err != nil {
		return err
	}
	defer a.Body.Close()
	switch {
	case a.StatusCode == 400 || a.StatusCode == 401 || a.StatusCode == 403:
		return ErrAnmeldung
	case a.StatusCode/100 != 2:
		return ErrStumm
	case in == nil:
		return nil
	}
	if json.NewDecoder(io.LimitReader(a.Body, 1<<20)).Decode(in) != nil {
		return ErrStumm
	}
	return nil
}

// Dienste are those connected, in a file only Homes reads.
type Dienste struct {
	datei string
	mu    sync.Mutex
	da    map[string]Dienst
}

// DiensteIn reads them from dir.
func DiensteIn(dir string) (*Dienste, error) {
	s := &Dienste{datei: path.Join(dir, "ha-dienste.json"), da: map[string]Dienst{}}
	b, err := os.ReadFile(s.datei)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &s.da)
	}
	return s, err
}

// Alle are the connected ones by their kind, without their keys.
func (s *Dienste) Alle() map[string]Dienst {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]Dienst{}
	for k, d := range s.da {
		d.Schluessel, d.Person = "", ""
		out[k] = d
	}
	return out
}

// Umgebung is what Homes reads of them when it starts.
func (s *Dienste) Umgebung() map[string]string {
	out := map[string]string{}
	for _, a := range Arten {
		if d, ok := s.da[a.ID]; ok {
			for k, v := range a.umgebung(d) {
				out[k] = v
			}
		}
	}
	return out
}

// Verbinden checks the address and the account, gets Homes its key and keeps it.
func (s *Dienste) Verbinden(ctx context.Context, id, adresse, web, name, passwort string) error {
	i := slices.IndexFunc(Arten, func(a Art) bool { return a.ID == id })
	basis, ok := sauber(adresse)
	if i < 0 || !ok {
		return ErrAdresse
	}
	if !Arten[i].kennt(ctx, basis) {
		return ErrStumm
	}
	if name == "" || passwort == "" {
		return ErrAnmeldung
	}
	k, person, err := Arten[i].schluessel(ctx, basis, name, passwort)
	if err != nil {
		return err
	}
	if k == "" {
		return ErrAnmeldung
	}
	if web, ok = sauber(web); !ok {
		web = basis
	}
	return s.aendern(func(da map[string]Dienst) {
		da[id] = Dienst{URL: basis, Web: web, Name: name, Schluessel: k, Person: person}
	})
}

// Trennen forgets a service and its key.
func (s *Dienste) Trennen(id string) error {
	return s.aendern(func(da map[string]Dienst) { delete(da, id) })
}

func (s *Dienste) aendern(f func(map[string]Dienst)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	neu := map[string]Dienst{}
	for k, d := range s.da {
		neu[k] = d
	}
	f(neu)
	if err := jsonfile.Save(s.datei, neu); err != nil { // 0600, as os.CreateTemp makes it
		return protokoll.Errorf("ha-app: keeping the services: %w", err)
	}
	s.da = neu
	return nil
}

func sauber(adresse string) (string, bool) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(adresse), "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	return u.String(), true
}

// Suchen looks for each kind on the Home Assistant machine itself, where the
// apps' ports are: its address there by kind.
func Suchen(ctx context.Context, rechner string) map[string]string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var mu sync.Mutex
	var wg sync.WaitGroup
	out := map[string]string{}
	for _, a := range Arten {
		for _, p := range a.Ports {
			wg.Go(func() {
				if b := "http://" + rechner + ":" + p; a.kennt(ctx, b) {
					mu.Lock()
					out[a.ID] = b
					mu.Unlock()
				}
			})
		}
	}
	wg.Wait()
	return out
}
