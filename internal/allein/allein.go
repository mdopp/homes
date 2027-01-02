// Package allein is Homes beside a Home Assistant in Docker, on a NAS, with
// neither Laib nor an app store (homes#702): one page at the first start. An
// administrator signs in at Home Assistant; that is the proof, Homes has no
// password and no code of its own. Then Homes puts itself into Home
// Assistant's menu and the page only leads there.
package allein

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
)

// An says whether Homes runs so.
func An() bool { return os.Getenv("HOMES_ALS_APP") == "allein" }

// Adresse is Home Assistant's, as Homes reaches it: the same machine.
func Adresse() string { return cmp.Or(os.Getenv("HOMES_HA_URL"), "http://127.0.0.1:8123") }

// Schluessel is the folder with the two keys; Homes Setup reads it, and
// nothing else of Homes'.
func Schluessel(dir string) string { return filepath.Join(dir, "zugang") }

func schluessel(dir string) string { return filepath.Join(Schluessel(dir), "ha-zugang.key") }

// Zugang is the key Home Assistant gave Homes, "" before the first start is done.
func Zugang(dir string) string {
	b, _ := os.ReadFile(schluessel(dir))
	return strings.TrimSpace(string(b))
}

// Anfang is the page, and what it waits for.
type Anfang struct {
	Dir     string // Homes' data
	Ziel    string // Home Assistant's folder for Homes' extension
	Paket   []byte // that extension
	Bruecke string // where Home Assistant finds Homes, and with which key
	Key     string
	Neu     func() // starts Homes anew, once it has its key

	mu    sync.Mutex
	offen map[string]probe // sign-ins under way, by their state
	stand string
}

type probe struct {
	wort, client string
	bis          time.Time
}

const (
	warten  = "warten" // Home Assistant does not answer
	konto   = "konto"  // it has no account yet
	anmeld  = "anmeld" // an administrator signs in
	laeuft  = "laeuft" // Homes puts itself into the menu
	fertig  = "fertig"
	hakt    = "hakt"
	frist   = 10 * time.Minute
	anteile = 20
)

func (a *Anfang) setze(s string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stand = s
}

func (a *Anfang) jetzt(ctx context.Context) string {
	a.mu.Lock()
	s := a.stand
	a.mu.Unlock()
	if s != "" {
		return s
	}
	if Zugang(a.Dir) != "" {
		return laeuft
	}
	switch da, err := ha.Eingerichtet(ctx, Adresse()); {
	case err != nil:
		return warten
	case !da:
		return konto
	}
	return anmeld
}

// Nimmt says whether the page is asked for; everything else is not its.
func Nimmt(p string) bool { return p == "/" || p == "/stand" || p == "/anmelden" || p == "/zurueck" }

func (a *Anfang) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.URL.Path == "/healthz" {
		io.WriteString(w, "ok")
		return
	}
	if !Nimmt(r.URL.Path) || r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	if !daheim.Zuhause(r) {
		http.Error(w, "Das geht nur zu Hause im WLAN.", http.StatusForbidden)
		return
	}
	switch r.URL.Path {
	case "/":
		seite(w, r.URL.Query().Get("sagt"))
	case "/stand":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"stand": a.jetzt(r.Context()), "ha": a.imBrowser(r)})
	case "/anmelden":
		a.hin(w, r)
	case "/zurueck":
		a.zurueck(w, r)
	}
}

// imBrowser is Home Assistant's address as the one who asks reaches it.
func (a *Anfang) imBrowser(r *http.Request) string {
	u, err := url.Parse(Adresse())
	if err != nil {
		return ""
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(r.Host); err == nil {
		host = h
	}
	return "http://" + net.JoinHostPort(strings.Trim(host, "[]"), cmp.Or(u.Port(), "8123"))
}

func (a *Anfang) hin(w http.ResponseWriter, r *http.Request) {
	if a.jetzt(r.Context()) != anmeld {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	state, p := rand.Text(), probe{wort: rand.Text() + rand.Text(), client: "http://" + r.Host + "/", bis: time.Now().Add(frist)}
	a.mu.Lock()
	for k, o := range a.offen {
		if time.Now().After(o.bis) {
			delete(a.offen, k)
		}
	}
	voll := len(a.offen) >= anteile
	if !voll {
		if a.offen == nil {
			a.offen = map[string]probe{}
		}
		a.offen[state] = p
	}
	a.mu.Unlock()
	if voll {
		http.Redirect(w, r, "/?sagt=spaeter", http.StatusSeeOther)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "homes_anfang", Value: state, Path: "/zurueck", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(frist.Seconds())})
	h := sha256.Sum256([]byte(p.wort))
	http.Redirect(w, r, a.imBrowser(r)+"/auth/authorize?"+url.Values{"response_type": {"code"}, "client_id": {p.client}, "redirect_uri": {p.client + "zurueck"}, "state": {state},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(h[:])}, "code_challenge_method": {"S256"}}.Encode(), http.StatusSeeOther)
}

func (a *Anfang) zurueck(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	c, err := r.Cookie("homes_anfang")
	a.mu.Lock()
	p, da := a.offen[state]
	delete(a.offen, state)
	a.mu.Unlock()
	if err != nil || !da || c.Value != state || time.Now().After(p.bis) || a.jetzt(r.Context()) != anmeld {
		http.Redirect(w, r, "/?sagt=nochmal", http.StatusSeeOther)
		return
	}
	key, err := ha.Anmelden(r.Context(), Adresse(), p.client, r.URL.Query().Get("code"), p.wort)
	if errors.Is(err, ha.ErrKeinAdmin) {
		http.Redirect(w, r, "/?sagt=admin", http.StatusSeeOther)
		return
	}
	if err == nil {
		if err = os.MkdirAll(Schluessel(a.Dir), 0o700); err == nil {
			err = os.WriteFile(schluessel(a.Dir), []byte(key), 0o600)
		}
	}
	if err != nil {
		protokoll.Printf("homes: allein: signing in at Home Assistant: %v", err)
		http.Redirect(w, r, "/?sagt=nochmal", http.StatusSeeOther)
		return
	}
	protokoll.Printf("homes: allein: an administrator of Home Assistant let Homes in")
	a.setze(laeuft)
	a.Neu()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Eintragen puts Homes into Home Assistant's menu, once: who takes it out
// there is not asked again. The extension's files follow every new Homes;
// Home Assistant takes them at its next start.
func (a *Anfang) Eintragen(ctx context.Context, c *ha.Client) {
	ctx = daheim.Erlaubt(ctx)
	marke := filepath.Join(a.Dir, "ha-eingetragen")
	neu, err := a.auspacken()
	if err != nil {
		protokoll.Printf("homes: allein: Homes' extension for Home Assistant: %v", err)
		a.setze(hakt)
		return
	}
	if _, err := os.Stat(marke); err == nil {
		a.setze(fertig)
		return
	}
	a.setze(laeuft)
	if neu {
		bereit(ctx, c)
		if err := c.Neustart(ctx); err != nil { // it answers, or is gone before it can
			protokoll.Printf("homes: allein: Home Assistant starts anew: %v", err)
		}
		schlaf(ctx, 5*time.Second)
	}
	for versuch := range 3 {
		bereit(ctx, c)
		if err = a.eintrag(ctx, c); err == nil {
			err = os.WriteFile(marke, nil, 0o600)
			break
		}
		protokoll.Printf("homes: allein: into Home Assistant's menu, try %d: %v", versuch+1, err)
		schlaf(ctx, 10*time.Second)
	}
	if err != nil {
		a.setze(hakt)
		return
	}
	protokoll.Printf("homes: allein: Homes is in Home Assistant's menu")
	a.setze(fertig)
}

func (a *Anfang) eintrag(ctx context.Context, c *ha.Client) error {
	if da, err := c.Eintraege(ctx, "homes"); err != nil || len(da) > 0 {
		return err
	}
	f, err := c.Einrichten(ctx, "homes")
	if err != nil {
		return err
	}
	if f, err = c.Weiter(ctx, f.ID, map[string]any{"url": a.Bruecke, "token": a.Key, "aussehen": true, "aufraeumen": true}); err != nil {
		return err
	}
	if f.Art != "create_entry" {
		c.Abbrechen(ctx, f.ID)
		return errors.New("Home Assistant did not take the entry: " + f.Art)
	}
	return nil
}

func bereit(ctx context.Context, c *ha.Client) {
	for ctx.Err() == nil && !c.Bereit(ctx) {
		schlaf(ctx, 2*time.Second)
	}
}

func schlaf(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// auspacken writes the extension into its folder and says whether it changed.
func (a *Anfang) auspacken() (neu bool, err error) {
	z, err := gzip.NewReader(bytes.NewReader(a.Paket))
	if err != nil {
		return false, err
	}
	wurzel, err := os.OpenRoot(a.Ziel)
	if err != nil {
		return false, err
	}
	defer wurzel.Close()
	for t := tar.NewReader(z); ; {
		k, err := t.Next()
		if err == io.EOF {
			return neu, nil
		}
		if err != nil {
			return neu, err
		}
		name := strings.TrimPrefix(k.Name, "custom_components/homes/")
		b, err := io.ReadAll(t)
		if err != nil {
			return neu, err
		}
		if da, err := wurzel.ReadFile(name); err == nil && bytes.Equal(da, b) {
			continue
		}
		if d := filepath.Dir(name); d != "." {
			if err := wurzel.MkdirAll(d, 0o755); err != nil {
				return neu, err
			}
		}
		if err := wurzel.WriteFile(name, b, 0o644); err != nil {
			return neu, err
		}
		neu = true
	}
}
