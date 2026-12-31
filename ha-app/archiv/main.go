// The archive's door in Home Assistant (homes#702): it takes the person Home
// Assistant signed in to an archive of their own, each a process with its own
// folder, vault and ports. The archive is unchanged; it still asks for the
// person's own password before it shows anything.
package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// supervisor is the only address the menu's requests come from.
const supervisor = "172.30.32.2"

type archiv struct {
	name   string // the person's name for signing in, as the archive was started with
	port   int
	secret string
	cmd    *exec.Cmd
}

type tuer struct {
	daten, tresore, programm string // the folders kept, where open vaults are, the archive
	mu                       sync.Mutex
	da                       map[string]*archiv // by the person's id in Home Assistant
	port                     int                // the last one given
	wg                       sync.WaitGroup
}

// kennung is a person's id in Home Assistant: it names their folder.
var kennung = regexp.MustCompile(`^[0-9a-f]{32}$`)

// fuer is the person's archive, started when it is not running.
func (t *tuer) fuer(id, name string) (*archiv, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if a := t.da[id]; a != nil {
		if a.name == name {
			return a, nil
		}
		a.cmd.Process.Signal(syscall.SIGTERM) // renamed in Home Assistant: it starts anew at the next request
		return nil, io.ErrNoProgress
	}
	ordner := filepath.Join(t.daten, "personen", id)
	mnt := filepath.Join(t.tresore, id)
	for _, d := range []string{filepath.Join(ordner, "data"), filepath.Join(ordner, "eingang"), mnt} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
	}
	t.port += 2
	a := &archiv{name: name, port: t.port, secret: rand.Text(), cmd: exec.Command(t.programm)}
	a.cmd.Env = append(os.Environ(), "ARCHIV_PERSON="+name, "PROXY_SECRET="+a.secret, "DATA="+filepath.Join(ordner, "data"), "EINGANG="+filepath.Join(ordner, "eingang"),
		"TRESOR_MOUNT="+mnt, "LISTEN=127.0.0.1:"+strconv.Itoa(a.port), "MSGVAULT_PORT="+strconv.Itoa(a.port+1))
	a.cmd.Env = ohne(a.cmd.Env, "SUPERVISOR_TOKEN", "HASSIO_TOKEN")
	a.cmd.Stdout, a.cmd.Stderr = os.Stdout, os.Stderr
	if err := a.cmd.Start(); err != nil {
		return nil, err
	}
	t.da[id] = a
	t.wg.Go(func() {
		err := a.cmd.Wait()
		log.Printf("archiv: an archive ended: %v", err)
		t.mu.Lock()
		delete(t.da, id)
		t.mu.Unlock()
	})
	for range 100 { // it listens within a second
		if c, err := net.Dial("tcp", "127.0.0.1:"+strconv.Itoa(a.port)); err == nil {
			c.Close()
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return a, nil
}

func ohne(env []string, namen ...string) []string {
	var out []string
	for _, e := range env {
		k, _, _ := strings.Cut(e, "=")
		weg := false
		for _, n := range namen {
			weg = weg || k == n
		}
		if !weg {
			out = append(out, e)
		}
	}
	return out
}

func (t *tuer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if host, _, _ := net.SplitHostPort(r.RemoteAddr); host != supervisor {
		http.Error(w, "nur über Home Assistant", http.StatusForbidden)
		return
	}
	if r.URL.Path == "/healthz" {
		io.WriteString(w, "ok\n")
		return
	}
	id, vorn := r.Header.Get("X-Remote-User-Id"), strings.TrimRight(r.Header.Get("X-Ingress-Path"), "/")
	if !kennung.MatchString(id) || !strings.HasPrefix(vorn, "/api/hassio_ingress/") || strings.ContainsAny(vorn, "\"'<>\\ ") {
		http.Error(w, "Home Assistant hat niemanden angemeldet.", http.StatusForbidden)
		return
	}
	a, err := t.fuer(id, cmp.Or(r.Header.Get("X-Remote-User-Name"), id))
	if err != nil {
		log.Printf("archiv: starting an archive: %v", err)
		http.Error(w, "Dein Archiv startet gerade. Lade die Seite gleich neu.", http.StatusServiceUnavailable)
		return
	}
	ziel := &url.URL{Scheme: "http", Host: "127.0.0.1:" + strconv.Itoa(a.port)}
	p := httputil.ReverseProxy{FlushInterval: -1, ModifyResponse: func(a *http.Response) error { return umschreiben(a, vorn) }, Rewrite: func(p *httputil.ProxyRequest) {
		p.SetURL(ziel)
		h := p.Out.Header
		for k := range h {
			if strings.HasPrefix(k, "X-Remote-User") || strings.HasPrefix(k, "Remote-") || strings.HasPrefix(k, "X-Archiv-Proxy") || k == "Authorization" || k == "Cookie" {
				h.Del(k)
			}
		}
		for _, c := range p.In.Cookies() { // Home Assistant's own are none of the archive's business
			if c.Name != "ingress_session" {
				p.Out.AddCookie(c)
			}
		}
		h.Set("Accept-Encoding", "identity")
		h.Set("X-Archiv-Proxy", a.secret)
		h.Set("Remote-User", a.name)
		p.Out.Host = cmp.Or(p.In.Header.Get("X-Forwarded-Host"), p.In.Host)
		switch p.In.URL.Path {
		case "", "/":
			p.Out.URL.Path = "/tresor"
		case nachrichten:
			p.Out.URL.Path = "/"
		}
	}}
	p.ServeHTTP(w, r)
}

// nachrichten is where the archive's own root, msgvault's pages, is here: the
// menu's root is the vault's page.
const nachrichten = "/nachrichten"

// adressen are the addresses from the root in a page, a style or a script.
var adressen = regexp.MustCompile("([\"'`(=])/(tresor|api|assets|static|favicon|_app|v1)\\b")

// skripte are the scripts written into a page.
var skripte = regexp.MustCompile(`(?s)<script[^>]*>(.*?)</script>`)

func abdruck(s []byte) string {
	h := sha256.Sum256(s)
	return "'sha256-" + base64.StdEncoding.EncodeToString(h[:]) + "'"
}

// umschreiben puts the menu's address before every address from the root, and
// lets Home Assistant show the page in its frame.
func umschreiben(a *http.Response, vorn string) error {
	h := a.Header
	if l := h.Get("Location"); strings.HasPrefix(l, "/") && !strings.HasPrefix(l, "//") {
		if l == "/" {
			l = nachrichten
		}
		h.Set("Location", vorn+l)
	}
	for i, c := range h["Set-Cookie"] {
		h["Set-Cookie"][i] = strings.Replace(c, "Path=/", "Path="+vorn+"/", 1)
	}
	h.Del("X-Frame-Options")
	regeln := h["Content-Security-Policy"]
	for i, c := range regeln {
		regeln[i] = strings.Replace(c, "frame-ancestors 'none'", "frame-ancestors 'self'", 1)
	}
	art := h.Get("Content-Type")
	if !strings.HasPrefix(art, "text/html") && !strings.HasPrefix(art, "text/css") && !strings.Contains(art, "javascript") {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(a.Body, 32<<20))
	a.Body.Close()
	if err != nil {
		return err
	}
	neu := func(b []byte) []byte { return adressen.ReplaceAll(b, []byte("${1}"+vorn+"/${2}")) }
	for _, s := range skripte.FindAllSubmatch(b, -1) { // a script is allowed by its fingerprint, which changes with it
		for i := range regeln {
			regeln[i] = strings.ReplaceAll(regeln[i], abdruck(s[1]), abdruck(neu(s[1])))
		}
	}
	b = neu(b)
	b = bytes.ReplaceAll(b, []byte(`href="/"`), []byte(`href="`+vorn+nachrichten+`"`))
	a.Body, a.ContentLength = io.NopCloser(bytes.NewReader(b)), int64(len(b))
	h.Set("Content-Length", strconv.Itoa(len(b)))
	h.Del("ETag")
	return nil
}

func main() {
	t := &tuer{daten: cmp.Or(os.Getenv("DATA"), "/data"), tresore: "/run/tresor", programm: "/usr/local/bin/archiv", da: map[string]*archiv{}, port: 18000}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	srv := &http.Server{Addr: ":8099", Handler: t, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		t.mu.Lock()
		for _, a := range t.da { // each closes its vault
			a.cmd.Process.Signal(syscall.SIGTERM)
		}
		t.mu.Unlock()
		t.wg.Wait()
		srv.Close()
	}()
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
