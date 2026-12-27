package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/napi"
)

const fern, nah = "203.0.113.9", "192.168.178.20"

// finger is a phone with its two keys against the whole of Homes.
type finger struct {
	t           *testing.T
	h           http.Handler
	bearer      string
	kurz, jedes *ecdsa.PrivateKey
}

func (f *finger) ask(methode, pfad, body, von string, kopf http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequest(methode, pfad, strings.NewReader(body))
	for k, v := range kopf {
		req.Header[k] = v
	}
	req.Header.Set("Authorization", "Bearer "+f.bearer)
	req.Header.Set("X-Forwarded-For", von)
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	return rec
}

func (f *finger) unterschrieben(k *ecdsa.PrivateKey, aufgabe, methode, pfad, body string) http.Header {
	b := sha256.Sum256([]byte(body))
	h := sha256.Sum256([]byte("homes-unterwegs-1\n" + aufgabe + "\n" + methode + "\n" + pfad + "\n" + hex.EncodeToString(b[:])))
	s, err := ecdsa.SignASN1(rand.Reader, k, h[:])
	if err != nil {
		f.t.Fatal(err)
	}
	return http.Header{"X-Homes-Aufgabe": {aufgabe}, "X-Homes-Unterschrift": {base64.StdEncoding.EncodeToString(s)}}
}

func (f *finger) einschalten(von string) *httptest.ResponseRecorder {
	der := func(k *ecdsa.PrivateKey) string {
		b, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
		return base64.StdEncoding.EncodeToString(b)
	}
	return f.ask("POST", "/napi/unterwegs", `{"kurz":"`+der(f.kurz)+`","jedes":"`+der(f.jedes)+`"}`, von, nil)
}

func neuerFinger(t *testing.T) (*finger, func() []string, site) {
	s, gehoert := hausHoert(t)
	_, bearer, err := s.store.Mint("Handy", "anna")
	if err != nil {
		t.Fatal(err)
	}
	s.napi.Whoami = func(b string) (string, bool) { d, ok := s.store.Lookup(b); return d.UID, ok }
	s.napi.Unterwegs = &napi.Unterwegs{Store: s.store}
	s.napi.Validate = validVon(s)
	k1, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	k2, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	return &finger{t, routes(s), bearer, k1, k2}, gehoert, s
}

const lampe, tuer = `{"entity_id":"light.decke","service":"light.turn_off"}`, `{"entity_id":"lock.tuer","service":"lock.unlock","confirmed":true}`

// Owner 2026-12-27 („Go“): from outside a lamp goes with the key a finger
// opened for five minutes, a door only with the finger for it (ADR 0009 §8).
func TestMitDemFingerVonUnterwegs(t *testing.T) {
	f, gehoert, s := neuerFinger(t)
	const call = "/napi/ha/call"
	frisch := func(body string) *httptest.ResponseRecorder {
		rec := f.ask("POST", call, body, fern, nil)
		if g := gehoert(); rec.Code != 409 || len(g) > 0 {
			t.Fatalf("unsigned %s: %d, the house heard %v", body, rec.Code, g)
		}
		return rec
	}
	if rec := frisch(lampe); rec.Header().Get("X-Homes-Aufgabe") != "" {
		t.Error("a phone without keys is given something to sign")
	}
	if rec := f.einschalten(fern); rec.Code != 403 || !strings.Contains(rec.Body.String(), "nur zu Hause") {
		t.Errorf("switched on from outside: %d %s", rec.Code, rec.Body)
	}
	if rec := f.einschalten(nah); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"dieses":true`) {
		t.Fatalf("switched on at home: %d %s", rec.Code, rec.Body)
	}

	// a lamp: the short key
	rec := frisch(lampe)
	if rec.Header().Get("X-Homes-Jedes") != "" {
		t.Error("a lamp wants the finger each time")
	}
	kopf := f.unterschrieben(f.kurz, rec.Header().Get("X-Homes-Aufgabe"), "POST", call, lampe)
	if rec := f.ask("POST", call, lampe, fern, kopf); rec.Code != 200 || !slices.Contains(gehoert(), "HA /api/services/light/turn_off") {
		t.Errorf("a signed lamp: %d %s", rec.Code, rec.Body)
	}
	for wo, versuch := range map[string]func() *httptest.ResponseRecorder{
		"the same again": func() *httptest.ResponseRecorder { return f.ask("POST", call, lampe, fern, kopf) },
		"another body": func() *httptest.ResponseRecorder {
			k := f.unterschrieben(f.jedes, frisch(lampe).Header().Get("X-Homes-Aufgabe"), "POST", call, lampe)
			return f.ask("POST", call, tuer, fern, k)
		},
		"an Aufgabe nobody gave": func() *httptest.ResponseRecorder {
			return f.ask("POST", call, lampe, fern, f.unterschrieben(f.jedes, "ausgedacht", "POST", call, lampe))
		},
		"another key": func() *httptest.ResponseRecorder {
			k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			return f.ask("POST", call, lampe, fern, f.unterschrieben(k, frisch(lampe).Header().Get("X-Homes-Aufgabe"), "POST", call, lampe))
		},
		"a door with the short key": func() *httptest.ResponseRecorder {
			return f.ask("POST", call, tuer, fern, f.unterschrieben(f.kurz, frisch(tuer).Header().Get("X-Homes-Aufgabe"), "POST", call, tuer))
		},
	} {
		if rec := versuch(); rec.Code != 409 || len(gehoert()) > 0 {
			t.Errorf("%s: %d", wo, rec.Code)
		}
	}

	// a door: asked „wirklich?“ first, then the finger for it
	if rec := f.ask("POST", call, strings.Replace(tuer, `,"confirmed":true`, "", 1), fern, nil); rec.Code != 403 {
		t.Errorf("a door is not asked for: %d", rec.Code)
	}
	rec = frisch(tuer)
	if rec.Header().Get("X-Homes-Jedes") != "1" {
		t.Error("a door does not want the finger each time")
	}
	kopf = f.unterschrieben(f.jedes, rec.Header().Get("X-Homes-Aufgabe"), "POST", call, tuer)
	if rec := f.ask("POST", call, tuer, fern, kopf); rec.Code != 200 || !slices.Contains(gehoert(), "HA /api/services/lock/unlock") {
		t.Errorf("a signed door: %d %s", rec.Code, rec.Body)
	}

	// locked from anywhere, by its person only
	id := s.store.List()[0].ID
	_, fremd, _ := s.store.Mint("Handy", "ben")
	f.bearer, fremd = fremd, f.bearer
	f.ask("POST", "/napi/unterwegs", `{"aus":"`+id+`"}`, fern, nil)
	f.bearer = fremd
	if s.store.List()[1].Unterwegs == nil && s.store.List()[0].Unterwegs == nil {
		t.Error("another person locked anna's phone")
	}
	if rec := f.ask("POST", "/napi/unterwegs", `{"aus":"`+id+`"}`, fern, nil); rec.Code != 200 || strings.Contains(rec.Body.String(), id) {
		t.Errorf("locked: %d %s", rec.Code, rec.Body)
	}
	if rec := frisch(lampe); rec.Header().Get("X-Homes-Aufgabe") != "" {
		t.Error("a locked phone may go on")
	}
}

// With the short key alone no other route acts, whatever it is asked: only
// what is marked everyday does. The network drive stays closed for both.
func TestDerKurzeSchluesselOeffnetNurAlltag(t *testing.T) {
	f, _, s := neuerFinger(t)
	fake := hafake.New("ha")
	t.Cleanup(fake.Close)
	*s.napi.HA = ha.Client{URL: fake.URL, Token: "ha"}
	f.einschalten(nah)
	darf := map[string]bool{}
	for _, r := range napi.Routen(s.napi) {
		methode, _, _ := strings.Cut(r.Muster, " ")
		if methode != "POST" || r.Muster == "POST /napi/unterwegs" {
			continue
		}
		pfad := beispiel(r.Muster).URL.Path
		const body = `{"entity_id":"light.decke","service":"light.turn_off","art":"nfc","tag":"homes-1","text":"Licht aus","was":"pause"}`
		rec := f.ask("POST", pfad, body, fern, nil)
		aufgabe := rec.Header().Get("X-Homes-Aufgabe")
		if rec.Code != 409 || aufgabe == "" {
			continue
		}
		if rec = f.ask("POST", pfad, body, fern, f.unterschrieben(f.kurz, aufgabe, "POST", pfad, body)); rec.Code != 409 {
			darf[r.Muster] = true
		}
	}
	for m := range darf {
		if m != "POST /napi/ha/call" && !strings.Contains(m, "/lautsprecher") && m != "POST /napi/geraete" {
			t.Errorf("%s acts with the five-minute key", m)
		}
	}
	if !darf["POST /napi/ha/call"] {
		t.Error("a lamp does not")
	}
}

func TestMeineHandys(t *testing.T) {
	f, _, _ := neuerFinger(t)
	f.einschalten(nah)
	var out struct {
		Daheim  bool
		Geraete []struct {
			Name   string
			Dieses bool
		}
	}
	json.Unmarshal(f.ask("GET", "/napi/unterwegs", "", fern, nil).Body.Bytes(), &out)
	if out.Daheim || len(out.Geraete) != 1 || out.Geraete[0].Name != "Handy" || !out.Geraete[0].Dieses {
		t.Errorf("%+v", out)
	}
	f.jedes = f.kurz
	if rec := f.einschalten(nah); rec.Code != 400 {
		t.Errorf("one key for both: %d", rec.Code)
	}
}

func validVon(s site) napi.Validator {
	return func(_ context.Context, b string) bool { _, ok := s.store.Lookup(b); return ok }
}
