package plugin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Contract 2's example (testdata/vertrag-v2.json): every field decodes,
// the report's sign holds over its bytes with the instance's key, and a
// report changed after signing, or with a row outside the contract, is no
// answer. The archive's own test pins the same names (mdopp/archiv
// apps/archiv/homes_v2_test.go).
func TestVertragV2(t *testing.T) {
	b, err := os.ReadFile("testdata/vertrag-v2.json")
	if err != nil {
		t.Fatal(err)
	}
	var a Answer
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.DisallowUnknownFields()
	if err := d.Decode(&a); err != nil {
		t.Fatal(err)
	}
	br, err := a.bericht("k")
	if e := a.pruefen(); e != nil || err != nil || br == nil || !br.Offen || br.OffenBis == nil || len(br.Zeilen) != 4 || *br.Zeilen[0].Zahl != 252105 {
		t.Fatalf("%v %+v", err, br)
	}
	if _, err := a.bericht("anderer"); err == nil {
		t.Error("another key's sign holds")
	}
	for _, bad := range []string{
		`{"version":1,"stand":"2026-11-28T20:00:00Z","zeilen":[{"id":"x","zahl":3,"text":"<b>Anna</b>","stand":"2026-11-28T20:00:00Z"}]}`, // markup
		`{"version":1,"stand":"2026-11-28T20:00:00Z","zeilen":[{"id":"x","text":"t","stand":"2026-11-28T20:00:00Z"}]}`,                    // neither count nor date
		`{"version":1,"stand":"2026-11-28T20:00:00Z","zeilen":[{"id":"x","zahl":1,"text":"t"}]}`,                                          // undated
		`{"version":1,"stand":"2026-11-28T20:00:00Z","zeilen":[{"id":"x","datum":"gestern","text":"t","stand":"2026-11-28T20:00:00Z"}]}`,  // no date
		`{"version":1,"stand":"2026-11-28T20:00:00Z","zeilen":[{"id":"Mit Namen","zahl":1,"text":"t","stand":"2026-11-28T20:00:00Z"}]}`,   // an id is a word
		`{"version":1,"stand":"2026-11-28T20:00:00Z","zeilen":[{"id":"x","zahl":1,"text":"t","link":"http://x","stand":"2026-11-28T20:00:00Z"}]}`,
	} {
		x := Answer{Bericht: json.RawMessage(bad), Zeichen: zeichen("k", bad)}
		if _, err := x.bericht("k"); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func zeichen(key, raw string) string {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte(berichtVersion + raw))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// fake2 is an archive serving contract 2 for anna with key k: bericht
// as given, the live rows while offen, and the decisions it took.
type fake2 struct {
	mu        sync.Mutex
	bericht   string
	offen     bool
	zeilen    string
	entschied []string
	v1        bool // serves only contract 1
}

func (f *fake2) instance(t *testing.T) Instance {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Header.Get(Header) != "k" || r.URL.Query().Get("person") != "anna" && r.URL.Path != Path2+"/entscheiden" {
			http.Error(w, "nein", http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case Path:
			w.Write([]byte(`{"vertrag":1,"name":"Dein Archiv","link":"https://a.test"}`))
		case Path2:
			if f.v1 {
				http.NotFound(w, r)
				return
			}
			w.Write([]byte(`{"vertrag":2,"name":"Dein Archiv","link":"https://a.test","bericht":` + f.bericht + `,"zeichen":"` + zeichen("k", f.bericht) + `"}`))
		case Path2 + "/vorschlaege":
			if !f.offen {
				w.WriteHeader(http.StatusLocked)
				w.Write([]byte(`{"zu":true}`))
				return
			}
			w.Write([]byte(`{"zeilen":` + f.zeilen + `}`))
		case Path2 + "/entscheiden":
			if !f.offen {
				w.WriteHeader(http.StatusLocked)
				return
			}
			raw, _ := base64.RawURLEncoding.DecodeString(r.PostFormValue("d"))
			m := hmac.New(sha256.New, []byte("k"))
			m.Write([]byte(entscheidVersion + r.PostFormValue("d")))
			if base64.RawURLEncoding.EncodeToString(m.Sum(nil)) != r.PostFormValue("s") {
				http.Error(w, "unsigned", http.StatusForbidden)
				return
			}
			f.entschied = append(f.entschied, string(raw))
			w.Write([]byte(`{"ergebnis":{}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return Instance{"archiv", "anna", srv.URL, "k"}
}

const (
	offenBericht = `{"version":1,"stand":"2026-11-28T20:00:00Z","offen":true,"offen_bis":"2026-11-28T23:40:00Z","zeilen":[{"id":"nachrichten.whatsapp","zahl":900,"text":"WhatsApp-Nachrichten gesichert","stand":"2026-11-28T19:00:00Z"},{"id":"vorschlaege","zahl":12,"text":"Vorschläge aus deinem Archiv","stand":"2026-11-28T20:00:00Z"}]}`
	zuBericht    = `{"version":1,"stand":"2026-11-29T08:00:00Z","offen":false,"zeilen":[{"id":"nachrichten.whatsapp","zahl":950,"text":"WhatsApp-Nachrichten gesichert","stand":"2026-11-29T07:00:00Z"}]}`
	zeilenLive   = `[{"id":"abc","art":"beziehung","x":{"name":"Sandra Roth","handy":"u1"},"y":{"name":"Thomas Roth","haushalt":"u2"},"rolle":"partner","quelle":"nachrichten","warum":"https://a.test/tresor/kante?a=1"},{"id":"def","art":"beziehung","x":{"name":"<b>"},"quelle":"nachrichten"},{"id":"ghi","art":"naehe","x":{"name":"Kim"},"stufe":"nah"}]`
)

// Homes keeps the newest signed report, and of the last one made while
// open the rows the newest lacks, with their own date; an archive that
// serves only contract 1 still answers; a report whose sign does not hold
// is no answer.
func TestBerichtGemerkt(t *testing.T) {
	f := &fake2{bericht: offenBericht}
	file := filepath.Join(t.TempDir(), "plugins.json")
	p := Open([]Instance{f.instance(t)}, file)
	ctx := context.Background()
	s := p.Lesen(ctx, "anna")
	if len(s) != 1 || s[0].Vertrag != 2 {
		t.Fatalf("%+v", s)
	}
	f.bericht = zuBericht
	s = p.Lesen(ctx, "anna")
	neu, alt := s[0].Berichte()
	if neu == nil || neu.Offen || *neu.Zeilen[0].Zahl != 950 || len(alt) != 1 || alt[0].ID != "vorschlaege" {
		t.Fatalf("closed: %+v %+v", neu, alt)
	}
	if g := Open([]Instance{{"archiv", "anna", "http://127.0.0.1:1", "k"}}, file).Gemerkt("anna"); len(g) != 1 {
		t.Fatal("not kept")
	} else if n, a := g[0].Berichte(); n == nil || len(a) != 1 || g[0].Neu.Zeichen != zeichen("k", g[0].Neu.Bericht) {
		t.Fatalf("after a restart: %+v %+v", n, a)
	}
	// Seit dem letzten Mal: the counts she saw before
	if v := p.Gesehen("archiv", "anna", map[string]int{"nachrichten.whatsapp": 950}); v != nil {
		t.Fatalf("first time: %v", v)
	}
	if v := p.Gesehen("archiv", "anna", map[string]int{"nachrichten.whatsapp": 990}); v["nachrichten.whatsapp"] != 950 {
		t.Fatalf("seen before: %v", v)
	}
	// a planted report: the sign does not hold, so it is no answer (Still)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"vertrag":2,"name":"Dein Archiv","link":"https://a.test","bericht":` + offenBericht + `,"zeichen":"falsch"}`))
	}))
	defer srv.Close()
	q := Open([]Instance{{"archiv", "anna", srv.URL, "k"}}, "")
	if s := q.Lesen(ctx, "anna"); s != nil {
		t.Fatalf("a report without its proof was taken: %+v", s)
	}
	v1 := &fake2{v1: true}
	if s := Open([]Instance{v1.instance(t)}, "").Lesen(ctx, "anna"); len(s) != 1 || s[0].Vertrag != 1 {
		t.Fatalf("contract 1 as fallback: %+v", s)
	}
}

// The live rows (ADR 0005 §4): asked only for her own instance, only
// what the contract allows, never kept; a nein is kept as its opaque id
// and sent again when the plugin was closed.
func TestVorschlaegeLive(t *testing.T) {
	f := &fake2{bericht: offenBericht, offen: true, zeilen: zeilenLive}
	file := filepath.Join(t.TempDir(), "plugins.json")
	p := Open([]Instance{f.instance(t)}, file)
	ctx := context.Background()
	if _, err := p.Vorschlaege(ctx, "anna", "beziehung"); !errors.Is(err, ErrZu) {
		t.Fatalf("before the plugin said contract 2: %v", err)
	}
	p.Lesen(ctx, "anna")
	vs, err := p.Vorschlaege(ctx, "anna", "beziehung")
	if err != nil || len(vs) != 1 || vs[0].ID != "abc" || vs[0].Y.Haushalt != "u2" || vs[0].Plugin != "archiv" {
		t.Fatalf("%v %+v", err, vs)
	}
	if vs, err := p.Vorschlaege(ctx, "ben", "beziehung"); err == nil || vs != nil {
		t.Fatalf("ben sees anna's: %+v", vs)
	}
	if b, _ := os.ReadFile(file); strings.Contains(string(b), "Sandra") || strings.Contains(string(b), "Kim") {
		t.Fatalf("a live row was kept: %s", b)
	}
	f.offen = false
	if _, err := p.Vorschlaege(ctx, "anna", "beziehung"); !errors.Is(err, ErrZu) {
		t.Fatalf("closed: %v", err)
	}
	if err := p.Entscheiden(ctx, "archiv", "anna", []Entscheid{{"abc", "nein"}}); !errors.Is(err, ErrZu) {
		t.Fatalf("closed: %v", err)
	}
	f.offen = true
	vs, _ = p.Vorschlaege(ctx, "anna", "beziehung")
	if len(vs) != 0 || len(f.entschied) != 1 || !strings.Contains(f.entschied[0], `"id":"abc","antwort":"nein"`) {
		t.Fatalf("the nein is not kept or not sent again: %+v %v", vs, f.entschied)
	}
	if err := p.Entscheiden(ctx, "archiv", "anna", []Entscheid{{"ghi", "ja"}}); err != nil || len(f.entschied) != 2 {
		t.Fatalf("ja: %v %v", err, f.entschied)
	}
	if b, _ := os.ReadFile(file); strings.Contains(string(b), "ghi") || !strings.Contains(string(b), `"abc"`) || strings.Contains(string(b), "nachreichen") {
		t.Fatalf("kept: %s", b)
	}
}
