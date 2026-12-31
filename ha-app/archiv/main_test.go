package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"
)

const seite = `<a href="/nachrichten">Nachrichten</a><form action="/tresor/anlegen"></form><a href="/x">x</a><script>fetch('/tresor/stand')</script>`

// The test's own binary is the archive when it is started as one.
func TestMain(m *testing.M) {
	if p := os.Getenv("ARCHIV_PERSON"); p != "" {
		http.ListenAndServe(os.Getenv("LISTEN"), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Archiv-Proxy") != os.Getenv("PROXY_SECRET") || r.Header.Get("Remote-User") != p {
				w.WriteHeader(401)
				return
			}
			switch r.URL.Path {
			case "/":
				http.Redirect(w, r, "/tresor", 303)
			case "/tresor":
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Content-Security-Policy", "script-src "+abdruck([]byte("fetch('/tresor/stand')"))+"; frame-ancestors 'none'")
				io.WriteString(w, seite)
			case "/tresor/oeffnen":
				w.Header().Set("Set-Cookie", "sitzung=1; Path=/; HttpOnly")
				http.Redirect(w, r, "/tresor?m=offen", 303)
			default:
				fmt.Fprint(w, p, "|", os.Getenv("DATA"), "|", r.URL.Path, "|", r.Host, "|", r.Header.Get("Cookie"), "|", os.Getenv("SUPERVISOR_TOKEN"), "|", r.Header.Get("X-Remote-User-Name"))
			}
		}))
		return
	}
	os.Exit(m.Run())
}

const (
	anna, ben = "00000000000000000000000000000001", "00000000000000000000000000000002"
	vorn      = "/api/hassio_ingress/abc"
)

func haus(t *testing.T) func(id, name, pfad, von string) *httptest.ResponseRecorder {
	t.Helper()
	t.Setenv("SUPERVISOR_TOKEN", "geheim")
	d := &tuer{daten: t.TempDir(), tresore: t.TempDir(), programm: os.Args[0], da: map[string]*archiv{}, port: 28000 + os.Getpid()%2000}
	t.Cleanup(func() {
		d.mu.Lock()
		for _, a := range d.da {
			a.cmd.Process.Signal(syscall.SIGKILL)
		}
		d.mu.Unlock()
		d.wg.Wait()
	})
	return func(id, name, pfad, von string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", pfad, nil)
		r.RemoteAddr = von + ":1"
		r.Header.Set("X-Remote-User-Id", id)
		r.Header.Set("X-Remote-User-Name", name)
		r.Header.Set("X-Ingress-Path", vorn)
		r.Header.Set("X-Forwarded-Host", "ha.test")
		r.Header.Set("Remote-User", "ben")
		r.Header.Set("X-Archiv-Proxy", "geraten")
		r.Header.Set("Cookie", "ingress_session=ha; sitzung=1")
		w := httptest.NewRecorder()
		d.ServeHTTP(w, r)
		return w
	}
}

func TestEachPersonReachesOnlyTheirOwnArchive(t *testing.T) {
	frag := haus(t)
	a, b := frag(anna, "anna", "/nachrichten", supervisor).Body.String(), frag(ben, "ben", "/wo", supervisor).Body.String()
	if !strings.HasPrefix(a, "anna|") || !strings.Contains(a, "/personen/"+anna+"/data|/nachrichten|ha.test|sitzung=1||") {
		t.Error(a)
	}
	if !strings.HasPrefix(b, "ben|") || !strings.Contains(b, "/personen/"+ben+"/data|/wo|") {
		t.Error(b)
	}
	if strings.Contains(a+b, "geheim") {
		t.Error("the archive has the Supervisor's key")
	}
	for wer, c := range map[string]int{"192.168.1.5": 403, "127.0.0.1": 403} {
		if w := frag(anna, "anna", "/", wer); w.Code != c {
			t.Errorf("from %s: %d", wer, w.Code)
		}
	}
	for _, id := range []string{"", "..", "../" + anna[3:], strings.ToUpper("a" + anna[1:])} {
		if w := frag(id, "anna", "/", supervisor); w.Code != 403 {
			t.Errorf("as %q: %d", id, w.Code)
		}
	}
}

func TestAddressesLeadBackThroughTheMenu(t *testing.T) {
	frag := haus(t)
	w := frag(anna, "anna", "/", supervisor)
	if l := w.Header().Get("Location"); l != vorn+"/tresor" {
		t.Error(l)
	}
	w = frag(anna, "anna", "/tresor", supervisor)
	s, skript := w.Body.String(), "fetch('"+vorn+"/tresor/stand')"
	for _, want := range []string{`href="` + vorn + `/nachrichten"`, `action="` + vorn + `/tresor/anlegen"`, skript, `href="/x"`} {
		if !strings.Contains(s, want) {
			t.Errorf("%s misses %s", s, want)
		}
	}
	if c := w.Header().Get("Content-Security-Policy"); c != "script-src "+abdruck([]byte(skript))+"; frame-ancestors 'self'" {
		t.Error(c)
	}
	w = frag(anna, "anna", "/tresor/oeffnen", supervisor)
	if l, c := w.Header().Get("Location"), w.Header().Get("Set-Cookie"); l != vorn+"/tresor?m=offen" || !strings.Contains(c, "Path="+vorn+"/;") {
		t.Error(l, c)
	}
}
