package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
)

func neuerAuftragMux(cfg StartConfig) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc(NeuerAuftragPath, NeuerAuftrag(cfg))
	return mux
}

func neuerAuftragAnfrage(method, target, groups string, form url.Values) *http.Request {
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	req.Header.Set("Remote-User", "michael")
	req.Header.Set("Remote-Groups", groups)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	return req
}

func posts(b *brettfake.Brett) (n int) {
	for _, a := range b.Anfragen() {
		if strings.HasPrefix(a, "POST") {
			n++
		}
	}
	return n
}

// A link fills the field and files nothing; the admins only, with the
// Aufträge on.
func TestNeuerAuftragSeite(t *testing.T) {
	fake := brettfake.New()
	srv := fake.Server()
	defer srv.Close()
	cl := &brett.Client{URL: srv.URL, Key: brettfake.Key}
	on := neuerAuftragMux(StartConfig{Auftraege: true, Brett: cl})
	for _, c := range []struct {
		h      http.Handler
		groups string
		code   int
		want   string
	}{
		{on, "family,admins", 200, `<textarea id=text name=text maxlength=4000>Aufgabe schwer/termine &lt;besprechen&gt;</textarea>`},
		{on, "admins", 200, `data-laeuft="Legt an …">Auftrag anlegen</button>`},
		{on, "family", 403, "nur für die Admins"},
		{neuerAuftragMux(StartConfig{}), "admins", 404, "gibt es auf dieser Box nicht"},
		{neuerAuftragMux(StartConfig{Brett: cl}), "admins", 404, "gibt es auf dieser Box nicht"},
	} {
		rec := httptest.NewRecorder()
		c.h.ServeHTTP(rec, neuerAuftragAnfrage("GET", NeuerAuftragPath+"?text="+url.QueryEscape("Aufgabe schwer/termine <besprechen>"), c.groups, nil))
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("GET as %s: %d, lacks %q", c.groups, rec.Code, c.want)
		}
	}
	if n := posts(fake); n != 0 {
		t.Errorf("a GET filed %d cards", n)
	}
}

// POST files the text in Besprechung, his first line, and leads to the card.
func TestNeuerAuftragAnlegen(t *testing.T) {
	fake := brettfake.New()
	srv := fake.Server()
	defer srv.Close()
	mux := neuerAuftragMux(StartConfig{Auftraege: true, Brett: &brett.Client{URL: srv.URL, Key: brettfake.Key}, PublicURL: "https://www.example.org/"})
	text := "Modelltest: schwer/termine besprechen\nSuite werkstatt/modelltest/suiten/schwer.py"
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, neuerAuftragAnfrage("POST", NeuerAuftragPath, "admins", url.Values{"text": {text}}))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "Auftrag angelegt") || !strings.Contains(body, `href="https://www.example.org/auftraege/t_`) ||
		!strings.Contains(body, "In der Homes-App öffnen") {
		t.Fatalf("filed: %d %s", rec.Code, body)
	}
	id := body[strings.Index(body, "/auftraege/")+len("/auftraege/"):]
	id = id[:strings.Index(id, `"`)]
	show := fake.Show(id)
	task := show["task"].(map[string]any)
	if task["status"] != "triage" || task["title"] != "Modelltest: schwer/termine besprechen" || !strings.Contains(task["body"].(string), "schwer.py") {
		t.Errorf("the card: %v", task)
	}
	if cs, _ := show["comments"].([]any); len(cs) != 1 {
		t.Errorf("his first line: %v", show["comments"])
	}
}

// Empty, a foreign site, and the board away: nothing filed, said in a sentence, the text kept.
func TestNeuerAuftragProbleme(t *testing.T) {
	fake := brettfake.New()
	srv := fake.Server()
	defer srv.Close()
	mux := neuerAuftragMux(StartConfig{Auftraege: true, Brett: &brett.Client{URL: srv.URL, Key: brettfake.Key}})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, neuerAuftragAnfrage("POST", NeuerAuftragPath, "admins", url.Values{"text": {"  \n "}}))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), saysNeuLeer) {
		t.Errorf("empty: %d %s", rec.Code, rec.Body.String())
	}
	req := neuerAuftragAnfrage("POST", NeuerAuftragPath, "admins", url.Values{"text": {"x"}})
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec = httptest.NewRecorder()
	bewacht(mux).ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Errorf("from another site: %d", rec.Code)
	}
	if n := posts(fake); n != 0 {
		t.Errorf("filed %d cards", n)
	}
	weg := neuerAuftragMux(StartConfig{Auftraege: true, Brett: &brett.Client{URL: "http://127.0.0.1:1", Key: "k"}})
	rec = httptest.NewRecorder()
	weg.ServeHTTP(rec, neuerAuftragAnfrage("POST", NeuerAuftragPath, "admins", url.Values{"text": {"Bitte prüfen"}}))
	if rec.Code != 502 || !strings.Contains(rec.Body.String(), "role=alert>"+saysNeuBrettWeg) || !strings.Contains(rec.Body.String(), ">Bitte prüfen</textarea>") {
		t.Errorf("board away: %d %s", rec.Code, rec.Body.String())
	}
}
