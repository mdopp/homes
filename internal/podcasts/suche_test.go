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
