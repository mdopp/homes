package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/napi"
)

// marke stands in every field a person can fill, in a person's own name and
// in what a service answers when it fails.
const marke = "zzmarke"

type sicher struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *sicher) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *sicher) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// Whoever may read the box's journal learns from it nothing people keep in
// Homes (package protokoll). Every route there is, asked by its people with
// the marker in every field its code reads and with every action its code
// knows; the main flows on top, as people go through them; and the same
// while the services behind Homes fail and quote the marker back.
func TestTheLogNamesNothingPeopleKeep(t *testing.T) {
	var logs sicher
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	felder, taten := gelesen(t)
	kaputt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `{"message":"`+marke+` in `+r.URL.Path+`","error":"`+marke+`"}`)
	}))
	t.Cleanup(kaputt.Close)

	for _, fall := range []string{"everything answers", "the services fail"} {
		s := alleSite(t)
		s.napi.Whoami = func(b string) (string, bool) { return marke + "wer", b == "dev1" }
		s.napi.Validate = func(_ context.Context, b string) bool { return b == "dev1" }
		h := routes(s)
		vorher := len(logs.String())
		if fall == "the services fail" {
			*s.napi.HA = ha.Client{URL: kaputt.URL, Token: "x"}
			for _, c := range []*caldav.Client{s.hh.Calendar, s.hh.Contacts} {
				if c != nil {
					c.URL = kaputt.URL
				}
			}
		}
		ask := func(method, path, typ string, body io.Reader) *httptest.ResponseRecorder {
			req := httptest.NewRequest(method, path, body)
			for k, v := range map[string]string{"X-Homes-Proxy": s.proxySecret, "Remote-User": marke + "wer", "Remote-Name": marke + " Name", "Remote-Email": marke + "@example.org",
				"Remote-Groups": "family,admins", "Sec-Fetch-Site": "same-origin", "X-Forwarded-For": "192.168.178.20", "Content-Type": typ} {
				req.Header.Set(k, v)
			}
			if strings.HasPrefix(path, "/napi/") {
				req.Header.Set("Authorization", "Bearer dev1")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
			defer cancel()
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req.WithContext(ctx))
			return rec
		}
		form := func(path string, v ...string) *httptest.ResponseRecorder {
			f := url.Values{}
			for i := 0; i < len(v); i += 2 {
				f.Set(v[i], v[i+1])
			}
			return ask("POST", path, "application/x-www-form-urlencoded", strings.NewReader(f.Encode()))
		}
		js := func(method, path string, v any) *httptest.ResponseRecorder {
			b, _ := json.Marshal(v)
			return ask(method, path, "application/json", bytes.NewReader(b))
		}

		// every route, every field, every action
		alle := url.Values{}
		for _, f := range felder {
			alle.Set(f, marke+"-"+f)
		}
		for _, r := range append(tabelle(s), napi.Routen(s.napi)...) {
			if r.Klasse == modul.Intern || strings.Contains(r.Muster, "/events") {
				continue
			}
			method, path, ok := strings.Cut(r.Muster, " ")
			if !ok {
				method, path = "", r.Muster
			}
			path = regexp.MustCompile(`\{[^}]*\}`).ReplaceAllString(path, marke)
			if strings.HasSuffix(path, "/") {
				path += marke
			}
			if method == "" || method == "GET" {
				ask("GET", path+"?"+alle.Encode(), "", nil)
			}
			if method == "GET" {
				continue
			}
			if method != "" {
				voll := map[string]any{}
				for _, f := range felder {
					voll[f] = marke + "-" + f
				}
				js(method, path, voll)
				js(method, path, map[string]any{"text": marke, "name": marke, "titel": marke, "entity_id": "light." + marke, "service": "light.turn_on", "art": "nfc", "tag": marke, "satz": marke})
				continue
			}
			for _, tat := range append([]string{marke}, taten...) {
				f := url.Values{}
				for k := range alle {
					f.Set(k, alle.Get(k))
				}
				for _, k := range []string{"tun", "aktion", "was", "art"} {
					f.Set(k, tat)
				}
				ask("POST", path, "application/x-www-form-urlencoded", strings.NewReader(f.Encode()))
			}
		}

		// a note: made, changed, thrown away, back; a page kept; the wishes
		ort := form("/notizen", "tun", "neu", "titel", marke+" Lasagne", "text", marke+" Teig").Header().Get("Location")
		for _, x := range []string{"speichern", "loeschen", "zurueck"} {
			form("/notizen", "tun", x, "titel", marke+" Lasagne", "text", marke, "notiz", marke+"-lasagne.md", "name", marke+"-lasagne.md")
			if ort != "" {
				form(ort, "tun", x, "titel", marke+" Lasagne", "text", marke)
			}
		}
		for _, text := range []string{"https://" + marke + ".example/" + marke + "?q=" + marke, "http://127.0.0.1:1/" + marke, "Musik: " + marke + " – " + marke, marke} {
			js("POST", "/napi/merken", map[string]string{"text": text})
			form("/notizen", "tun", "merken", "text", text, "link", text)
		}
		// files by their names
		for _, p := range []string{"/napi/upload", "/napi/musik", "/dokumente", "/musik"} {
			var b bytes.Buffer
			m := multipart.NewWriter(&b)
			m.WriteField("filename", marke+".pdf")
			for _, name := range []string{marke + ".pdf", marke + ".mp3"} {
				w, _ := m.CreateFormFile("file", name)
				io.WriteString(w, "%PDF-1.4 "+marke)
			}
			m.Close()
			ask("POST", p, m.FormDataContentType(), &b)
		}
		// what the Bote's tools are asked
		for _, w := range haushalt.Tools(s.hh) {
			a := map[string]any{}
			for k := range w.Schema["properties"].(map[string]any) {
				a[k] = marke
				if slices.Contains([]string{"wann", "beginn", "von"}, k) {
					a[k] = "2026-12-24"
				}
			}
			w.Call(t.Context(), a)
		}
		// a guest by name
		for _, x := range []string{"neu", "einladen", "anlegen", "beenden"} {
			form("/box/gaeste", "tun", x, "name", marke+" Oma", "raum", marke, "geraet", "light."+marke, "bis", "2027-01-01")
		}
		time.Sleep(200 * time.Millisecond) // what goes on after an answer
		got := logs.String()[vorher:]
		if n := strings.Count(got, "\n"); n < 40 || !strings.Contains(got, "#") {
			t.Errorf("%s: only %d lines: the check could not fail\n%s", fall, n, got)
		}
		gesehen := map[string]bool{}
		for _, l := range strings.Split(got, "\n") {
			if kurz := regexp.MustCompile(`#[0-9a-f]{8}|\d+`).ReplaceAllString(l, ""); strings.Contains(strings.ToLower(l), marke) && !gesehen[kurz] {
				gesehen[kurz] = true
				t.Errorf("%s: %s", fall, l)
			}
		}
		t.Logf("%s: %d lines", fall, strings.Count(got, "\n"))
	}
}

// gelesen are the fields Homes' code reads from a form or an address, and
// the words it compares with (its actions among them).
func gelesen(t *testing.T) (felder, taten []string) {
	t.Helper()
	feld := regexp.MustCompile(`(?:Form\.Get|FormValue|Query\(\)\.Get|Form\[)\(?"([^"]+)"`)
	fall := regexp.MustCompile(`(?m)(?:^\s*case |tun"\) == |aktion"\) == )((?:"[a-zäöüß-]{2,24}"(?:, )?)+)`)
	f, w := map[string]bool{}, map[string]bool{}
	filepath.WalkDir("../../internal", func(p string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") && (strings.Contains(p, "/pages/") || strings.Contains(p, "/napi/")) {
			b, _ := os.ReadFile(p)
			for _, m := range feld.FindAllStringSubmatch(string(b), -1) {
				f[m[1]] = true
			}
			if strings.Contains(p, "/pages/") {
				for _, m := range fall.FindAllStringSubmatch(string(b), -1) {
					for _, x := range strings.Split(m[1], ", ") {
						w[strings.Trim(x, `"`)] = true
					}
				}
			}
		}
		return err
	})
	for k := range f {
		felder = append(felder, k)
	}
	var alle []string
	for k := range w {
		alle = append(alle, k)
	}
	slices.Sort(felder)
	slices.Sort(alle)
	if len(felder) < 60 || len(alle) < 30 {
		t.Fatalf("%d fields and %d actions found: %v", len(felder), len(alle), alle)
	}
	return felder, alle
}
