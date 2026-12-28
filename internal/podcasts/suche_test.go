package podcasts

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/abruf"
)

// Each directory of the list against a recorded answer of its own: a new
// entry without one fails here, and one whose names do not fit it, too.
func TestJedeQuelle(t *testing.T) {
	qs := quellen("")
	if len(qs) < 3 {
		t.Fatal(len(qs))
	}
	for _, q := range qs {
		t.Run(q.Name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("testdata", "quellen", q.Name+".json"))
			if err != nil {
				t.Fatalf("record an answer to %q: %v", q.Probe, err)
			}
			ts, err := q.lesen(raw)
			if err != nil || len(ts) == 0 {
				t.Fatalf("%v %v", ts, err)
			}
			if h := ts[0]; !webadresse(h.Feed) || !webadresse(h.Bild) || (h.Von == "" || h.Folgen == 0) && q.Name != "Podverse" || h.Zuletzt < "2020" || passend(h, woerter(q.Probe)) != len(woerter(q.Probe)) {
				t.Errorf("%+v", h)
			}
			if !strings.HasPrefix(q.Adresse, "https://") || !strings.Contains(q.Adresse, "{suche}") {
				t.Error(q.Adresse)
			}
		})
	}
}

// The box adds a directory, changes one or leaves one out, without a new Homes.
func TestQuellenDerBox(t *testing.T) {
	datei := filepath.Join(t.TempDir(), "podcasts.json")
	if len(quellen(datei)) != len(quellen("")) {
		t.Error("no file: Homes' own")
	}
	os.WriteFile(datei, []byte(`[{"name":"fyyd","aus":true},{"name":"Neu","adresse":"https://x.example/{suche}"}]`), 0o600)
	var namen []string
	for _, q := range quellen(datei) {
		namen = append(namen, q.Name)
	}
	if strings.Join(namen, " ") != "Apple Podverse Neu" {
		t.Error(namen)
	}
	os.WriteFile(datei, []byte(`{kaputt`), 0o600)
	if len(quellen(datei)) != len(quellen("")) {
		t.Error("a broken file takes nothing away")
	}
}

func TestSuchen(t *testing.T) {
	stumm := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/bild.png" {
			w.Header().Set("Content-Type", "image/png")
			w.Write([]byte("png"))
			return
		}
		if stumm || r.URL.Path == "/tot" {
			http.Error(w, "nein", http.StatusBadGateway)
			return
		}
		if r.URL.Query().Get("q") != "wald & funk" {
			t.Errorf("asked %q", r.URL.RawQuery)
		}
		if r.URL.Path == "/eins" {
			w.Write([]byte(`[{"n":"Ganz was anderes","w":{"wer":"Ute Uhu"},"f":"https://a.example/1"},{"n":"Waldfunk & Funk","w":{"wer":"Ida Falk"},"f":"https://a.example/2","b":"http://` + r.Host + `/bild.png","z":12},{"n":"Ohne Feed"}]`))
			return
		}
		w.Write([]byte(`[{"n":"WALDFUNK – Funk","w":{"wer":"Falk, Ida"},"f":"https://b.example/anders"},{"n":"Wald im Funk","f":"https://b.example/alt","d":"2012-08-09T00:00:00Z"},{"n":"Wald und Funk","f":"https://b.example/neu","d":"2999-01-01 12:00"},{"n":"Der Wald","w":{"wer":"Tom"},"f":"http://a.example/3/"}]`))
	}))
	defer srv.Close()
	q := func(name string) Quelle {
		return Quelle{Name: name, Adresse: srv.URL + "/" + name + "?q={suche}", Feed: "f", Titel: "n", Von: "w.wer", Bild: "b", Folgen: "z", Zuletzt: "d"}
	}
	f := abruf.Fetcher{AllowPrivate: true}
	ts, err := suchen(t.Context(), f, []Quelle{q("eins"), q("tot"), q("zwei")}, "wald & funk")
	if err != nil || len(ts) != 5 || ts[0].Titel != "Waldfunk & Funk" || ts[0].Folgen != 12 || ts[1].Titel != "Wald und Funk" || ts[2].Titel != "Wald im Funk" || ts[3].Titel != "Der Wald" || ts[4].Titel != "Ganz was anderes" {
		t.Errorf("the fitting ones first, the old ones after them, each once, one directory silent: %+v %v", ts, err)
	}
	s := Open(t.TempDir())
	s.Fetch = f
	k := s.bildMerken(ts[0].Bild)
	if art, raw, err := s.BildVon(t.Context(), k); err != nil || art != "image/png" || string(raw) != "png" {
		t.Errorf("%s %s %v", art, raw, err)
	}
	if _, _, err := s.BildVon(t.Context(), srv.URL+"/bild.png"); err == nil {
		t.Error("an address nobody was shown is fetched")
	}
	stumm = true
	if _, err := suchen(t.Context(), f, []Quelle{q("eins"), q("zwei")}, "wald & funk"); err != ErrStumm {
		t.Error(err)
	}
}

// A page shared to Homes: the one podcast behind it, with what a directory
// adds, and without a directory still that one.
func TestSuchenNachLink(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/seite":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><head><title>Waldfunk</title><link rel="alternate" type="application/rss+xml" href="/feed"></head></html>`))
		case "/feed":
			w.Header().Set("Content-Type", "application/rss+xml")
			w.Write([]byte(`<?xml version="1.0"?><rss xmlns:itunes="x"><channel><title>Waldfunk</title></channel></rss>`))
		case "/leer":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><title>Nur eine Seite</title></html>`))
		default:
			if r.URL.Query().Get("q") != "Waldfunk" {
				http.Error(w, "nein", http.StatusBadGateway)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`[{"n":"Waldfunk Extra","f":"https://b.example/x","w":"Ute"},{"n":"Waldfunk","f":"` + srv.URL + `/feed","w":"Ida Falk","b":"https://b.example/b.png"}]`))
		}
	}))
	defer srv.Close()
	s := Open(t.TempDir())
	s.Fetch = abruf.Fetcher{AllowPrivate: true}
	for _, adresse := range []string{srv.URL + "/suche?q={suche}", srv.URL + "/tot"} {
		s.Quellen = filepath.Join(t.TempDir(), "quellen.json")
		os.WriteFile(s.Quellen, []byte(`[{"name":"Apple","aus":true},{"name":"fyyd","aus":true},{"name":"Podverse","aus":true},{"name":"Eins","adresse":"`+adresse+`","feed":"f","titel":"n","von":"w","bild":"b"}]`), 0o600)
		g, err := s.Suchen(t.Context(), "anna", " "+srv.URL+"/seite ")
		if err != nil || len(g) != 1 || g[0].Feed != srv.URL+"/feed" || g[0].Titel != "Waldfunk" || g[0].Da {
			t.Fatalf("%s: %+v %v", adresse, g, err)
		}
		if mit := adresse != srv.URL+"/tot"; mit != (g[0].Von == "Ida Falk" && g[0].Bild != "") {
			t.Errorf("%s: %+v", adresse, g[0])
		}
	}
	if _, err := s.Suchen(t.Context(), "anna", srv.URL+"/leer"); err == nil || !Bekannt(err) {
		t.Errorf("a page without a podcast is said: %v", err)
	}
	if _, err := s.Abonnieren(t.Context(), "anna", srv.URL+"/feed"); err != nil {
		t.Fatal(err)
	}
	if g, _ := s.Suchen(t.Context(), "anna", srv.URL+"/seite"); len(g) != 1 || !g[0].Da {
		t.Errorf("subscribed already: %+v", g)
	}
}
