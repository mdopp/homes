package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/samba/sambafake"
)

// laufwerkSite is a box with file-share, and anna's and ben's paired phones.
func laufwerkSite(t *testing.T) (fs *sambafake.FileShare, s site, h http.Handler, tokens map[string]string, ids map[string]string) {
	t.Helper()
	fs = sambafake.New(t, map[string]int64{"anna": 0, "ben": 0}, true)
	s = leafSite(t)
	store, err := devices.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.store, s.samba, s.sambaHost = store, &samba.Dir{Path: fs.Dir}, "192.168.1.10"
	s.napi.Geraet = nil
	tokens, ids = map[string]string{}, map[string]string{}
	for _, who := range []string{"anna", "ben"} {
		d, tok, err := store.Mint("Handy", who)
		if err != nil {
			t.Fatal(err)
		}
		tokens[who], ids[who] = tok, d.ID
	}
	laufwerkAnschliessen(t.Context(), &s, s.samba, time.Hour)
	s, _ = switched(t, s, "")
	s.napi.Validate = func(_ context.Context, b string) bool { _, ok := store.Lookup(b); return ok }
	return fs, s, routes(s), tokens, ids
}

func frage(h http.Handler, token string, xff ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/napi/netzlaufwerk", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	for _, x := range xff {
		req.Header.Add("X-Forwarded-For", x)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAPhoneGetsItsOwnAccessAtHomeOnly(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	fs, _, h, tokens, ids := laufwerkSite(t)
	// from outside, whatever the headers claim: refused in the app's word, samba hears nothing
	for _, xff := range [][]string{nil, {"203.0.113.9"}, {"192.168.1.7, 203.0.113.9"}, {"203.0.113.9", "192.168.1.7"}, {"2003:c0:1:2::20"}} {
		rec := frage(h, tokens["anna"], xff...)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), `"grund":"draussen"`) || strings.Contains(rec.Body.String(), "passwort") {
			t.Errorf("from %v: %d %s", xff, rec.Code, rec.Body)
		}
	}
	if rec := frage(h, "homes_device_fremd", "192.168.1.7"); rec.Code != http.StatusUnauthorized {
		t.Errorf("a stranger's token: %d", rec.Code)
	}
	fs.NoLine(t)
	seen := []string{}
	for _, xff := range []string{"192.168.1.7", "10.8.0.2"} { // at home, and over the VPN
		rec := frage(h, tokens["anna"], xff)
		var a struct{ Server, Benutzer, Passwort string }
		if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		if a.Server != "192.168.1.10" || a.Benutzer != "geraet-"+ids["anna"] || len(a.Passwort) < 20 || slices.Contains(seen, a.Passwort) {
			t.Errorf("%+v", a)
		}
		seen = append(seen, a.Passwort)
		if l := <-fs.Lines; !strings.HasPrefix(l, "device anna "+ids["anna"]+" ") { // the bearer's person, nobody else's
			t.Errorf("%q", l)
		}
	}
	for _, pw := range seen {
		if strings.Contains(logs.String(), pw) {
			t.Error("the password is in the log")
		}
	}
}

// Its phone gone, the account goes: removed, away for 90 days, its person gone, and what samba missed.
func TestAPhonesAccessGoesWithThePhone(t *testing.T) {
	for name, geht := range map[string]func(s site, id string){
		"removed": func(s site, id string) { s.store.Revoke(id) },
		"lapsed": func(s site, _ string) {
			s.store.Now = func() time.Time { return time.Now().Add(devices.Verfall + time.Hour) }
			s.store.Aufraeumen()
		},
		"its person gone": func(s site, _ string) {
			s.store.Fort = func(uid string) bool { return uid == "anna" }
			s.store.Aufraeumen()
			s.store.Aufraeumen()
		},
	} {
		t.Run(name, func(t *testing.T) {
			fs, s, h, tokens, ids := laufwerkSite(t)
			frage(h, tokens["anna"], "192.168.1.7")
			<-fs.Lines
			geht(s, ids["anna"])
			select {
			case l := <-fs.Lines:
				if l != "forget "+ids["anna"] {
					t.Errorf("%q", l)
				}
			case <-time.After(5 * time.Second):
				t.Error("samba never heard")
			}
			vergessen(t, s, ids["anna"])
		})
	}
	t.Run("samba was away", func(t *testing.T) {
		fs, s, h, tokens, ids := laufwerkSite(t)
		frage(h, tokens["anna"], "192.168.1.7")
		<-fs.Lines
		s.store.Weg = nil
		s.store.Revoke(ids["anna"])
		fs.NoLine(t)
		laufwerkAnschliessen(t.Context(), &s, s.samba, time.Hour) // the next look
		if l := <-fs.Lines; l != "forget "+ids["anna"] {
			t.Errorf("%q", l)
		}
		vergessen(t, s, ids["anna"])
	})
}

// vergessen waits until id's account is written down as gone too, else the
// test's folder is cleaned up under the writing.
func vergessen(t *testing.T, s site, id string) {
	t.Helper()
	for range 500 {
		if phones, err := s.samba.Phones(); err == nil {
			if _, da := phones[id]; !da {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the phone's account stays")
}
