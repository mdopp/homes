package erkennen

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/judge/proxyfake"
)

const haushalt = "qwen3.6-35b-a3b"

const sofa = `{"dinge":[{"name":"Sofa","groesse":"2,0×0,9×0,8","wo":"links an der Wand"},{"name":"Tisch","groesse":[1.2,0.6,0.7],"wo":"Mitte"},{"name":" "}],` +
	`"tuer":true,"fenster":true,"treppe":false,"raumhoehe_m":2.5,"sicherheit":"mittel"}`

// probe is a probe against a fake proxy whose lease is free (the household
// model answers without one) and that takes and gives back a lease.
func probe(t *testing.T) (*Probe, *proxyfake.Server) {
	t.Helper()
	f := proxyfake.New(haushalt)
	t.Cleanup(f.Close)
	f.Lease, f.Leihen = proxyfake.Lease{State: "none", Alias: haushalt}, true
	p := Open(t.TempDir(), &judge.Client{URL: f.Base(), Model: haushalt, Key: "model-key"})
	p.Laden, p.Zeit, p.Takt = 2*time.Second, 2*time.Second, 10*time.Millisecond
	return p, f
}

// fertig starts the probe of raum with one photo and waits until it is done.
func fertig(t *testing.T, p *Probe, raum string) []Antwort {
	t.Helper()
	if err := p.Starten(raum, [][]byte{[]byte("\xff\xd8foto")}); err != nil {
		t.Fatal(err)
	}
	for bis := time.Now().Add(20 * time.Second); p.Jetzt().Laeuft; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(bis) {
			t.Fatal("the probe never ended")
		}
	}
	all, err := p.Alle()
	if err != nil {
		t.Fatal(err)
	}
	return all[raum]
}

// leases are the lease's POSTs (their model) and DELETEs, in order.
func leases(f *proxyfake.Server) []string {
	var out []string
	for _, r := range f.Seen() {
		if r.Path != "/api/model-lease" || r.Method == http.MethodGet {
			continue
		}
		var b struct{ Model, Holder string }
		_ = json.Unmarshal(r.Body, &b)
		out = append(out, r.Method+" "+b.Model+" "+b.Holder)
	}
	return out
}

// Each model in turn, the household's without a lease, the others with
// the lease as „homes“ and given back once at the end: one answers a list,
// one words that are no JSON (kept raw), one an error; the model the proxy
// does not offer is skipped. The photo goes as a data: URI to the proxy.
func TestProbeAsksEachModel(t *testing.T) {
	p, f := probe(t)
	f.ProModell = map[string]proxyfake.Antwort{haushalt: {Content: "```json\n" + sofa + "\n```"}, "gemma-4-12b": {Content: "Ich sehe ein Sofa."},
		"gemma-4-e4b": {Status: http.StatusInternalServerError}}
	as := fertig(t, p, "kueche")
	if len(as) != 4 {
		t.Fatalf("answers: %+v", as)
	}
	q := as[0]
	if q.Modell != haushalt || q.Name != "Qwen 3.6" || q.Fehler != "" || len(q.Dinge) != 2 || q.Dinge[0] != (Ding{Name: "Sofa", Groesse: "2,0×0,9×0,8", Wo: "links an der Wand"}) ||
		q.Dinge[1].Groesse != "[1.2,0.6,0.7]" || !q.Tuer || !q.Fenster || q.Treppe || q.HoeheM != 2.5 || q.Sicherheit != "mittel" {
		t.Errorf("Qwen: %+v", q)
	}
	if g := as[1]; g.Name != "Gemma 4 12B" || g.Fehler != "" || g.Roh != "Ich sehe ein Sofa." || len(g.Dinge) != 0 {
		t.Errorf("Gemma 12B: %+v", g)
	}
	if as[2].Fehler != "kaputt" || as[3].Modell != "inkling-2-mini" || as[3].Fehler != "fehlt" || as[3].Name != "inkling-2-mini" {
		t.Errorf("E4B, Inkling: %+v %+v", as[2], as[3])
	}
	want := []string{"POST gemma-4-12b homes", "POST gemma-4-e4b homes", "DELETE  homes"}
	if got := leases(f); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("lease: %q, want %q", got, want)
	}
	if f.Lease.Holder != "" {
		t.Errorf("lease left with %q", f.Lease.Holder)
	}
	chats := f.Chats()
	if len(chats) != 3 || !bytes.Contains(chats[0].Body, []byte(`"url":"data:image/jpeg;base64,/9hmb3Rv"`)) || !bytes.Contains(chats[0].Body, []byte(`"model":"`+haushalt+`"`)) ||
		chats[0].Auth != "Bearer model-key" {
		t.Errorf("chats: %d %s", len(chats), chats[0].Body)
	}
}

// A model that does not answer in Zeit is „zeit“, and the lease still goes back.
func TestProbeTimeoutGivesLeaseBack(t *testing.T) {
	p, f := probe(t)
	p.Zeit = 200 * time.Millisecond
	f.ProModell = map[string]proxyfake.Antwort{haushalt: {Content: sofa}, "gemma-4-12b": {Hang: 5 * time.Second}, "gemma-4-e4b": {Hang: 5 * time.Second}}
	as := fertig(t, p, "flur")
	if as[0].Fehler != "" || as[1].Fehler != "zeit" || as[2].Fehler != "zeit" {
		t.Errorf("answers: %+v", as)
	}
	if got := leases(f); len(got) != 3 || got[2] != "DELETE  homes" || f.Lease.Holder != "" {
		t.Errorf("lease: %q, left with %q", got, f.Lease.Holder)
	}
}

// While someone else holds the GPU, nothing is taken from them: each
// model says who holds it, and the lease stays theirs.
func TestProbeBesetzt(t *testing.T) {
	p, f := probe(t)
	f.Lease = proxyfake.Lease{State: "ready", Model: "full", Alias: "qwen3.8-27b", Holder: "werkstatt"}
	as := fertig(t, p, "bad")
	for _, a := range as[:3] {
		if a.Fehler != "besetzt" || a.Wer != "werkstatt" {
			t.Errorf("%s: %+v", a.Modell, a)
		}
	}
	if len(f.Chats()) != 0 || f.Lease.Holder != "werkstatt" {
		t.Errorf("asked %d, lease %+v", len(f.Chats()), f.Lease)
	}
}

// A model that never gets loaded (the lease preparing all along) stops
// after Laden, as „zeit“, nothing asked; the lease goes back.
func TestProbeLadenZuLang(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path)
		mu.Unlock()
		switch {
		case r.URL.Path == "/v1/models":
			w.Write(proxyfake.Katalog)
		case r.URL.Path == "/api/model-lease" && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusAccepted)
		case r.URL.Path == "/api/model-lease":
			w.Write([]byte(`{"state":"preparing","model":"shared","alias":"gemma-4-12b","holder":"homes","loading":true}`))
		default:
			w.WriteHeader(http.StatusTeapot)
		}
	}))
	defer srv.Close()
	p := Open(t.TempDir(), &judge.Client{URL: srv.URL + "/v1", Model: haushalt, Key: "model-key"})
	p.Laden, p.Takt = 50*time.Millisecond, 10*time.Millisecond
	for _, a := range fertig(t, p, "bad")[:3] {
		if a.Fehler != "zeit" {
			t.Errorf("%s: %+v", a.Modell, a)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if got := strings.Join(seen, "|"); strings.Contains(got, "/v1/chat/completions") || !strings.HasSuffix(got, "DELETE /api/model-lease") {
		t.Errorf("requests: %s", got)
	}
}

// One probe at a time; the owner's ticks and added things, the counts across rooms.
func TestUrteileUndBilanz(t *testing.T) {
	p, f := probe(t)
	f.ProModell = map[string]proxyfake.Antwort{haushalt: {Content: sofa}, "gemma-4-12b": {Content: sofa, Hang: 300 * time.Millisecond}, "gemma-4-e4b": {Status: 500}}
	if err := p.Starten("kueche", nil); err != nil {
		t.Fatal(err)
	}
	if err := p.Starten("flur", nil); err != ErrLaeuft {
		t.Errorf("second probe: %v", err)
	}
	for p.Jetzt().Laeuft {
		time.Sleep(5 * time.Millisecond)
	}
	for _, u := range []struct {
		modell       string
		i            int
		urteil, name string
	}{{haushalt, 0, "ja", ""}, {haushalt, 1, "nein", ""}, {haushalt, 0, "ja", ""}, {"gemma-4-12b", 1, "ja", ""}, {"gemma-4-12b", -1, "", " Lampe "}} {
		if err := p.Urteilen("kueche", u.modell, u.i, u.urteil, u.name); err != nil {
			t.Fatal(u, err)
		}
	}
	for _, schlecht := range [][2]string{{"flur", haushalt}, {"kueche", "inkling-2-mini"}, {"kueche", haushalt}} {
		if err := p.Urteilen(schlecht[0], schlecht[1], 7, "vielleicht", ""); err == nil {
			t.Errorf("%v: no error", schlecht)
		}
	}
	all, _ := p.Alle()
	if d := all["kueche"][1].Dinge; len(d) != 3 || d[2] != (Ding{Name: "Lampe", Ergaenzt: true}) {
		t.Errorf("Gemma's things: %+v", d)
	}
	bs := Bilanzen(all)
	if len(bs) != 2 || bs[0].Name != "Qwen 3.6" || bs[0].Genannt != 2 || bs[0].Ja != 1 || bs[0].Nein != 1 || bs[0].Raeume != 1 ||
		bs[1].Genannt != 2 || bs[1].Ja != 1 || bs[1].Fehlten != 1 || bs[1].Sekunden < 0.3 {
		t.Errorf("Bilanz: %+v", bs)
	}
}
