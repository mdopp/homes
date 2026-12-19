package erkennen

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/judge/proxyfake"
)

const (
	haushalt = "qwen3.6-35b-a3b"
	inkling  = "inkling-2-mini"
)

const sofa = `{"dinge":[{"name":"Sofa","groesse":"2,0×0,9×0,8","wo":"links an der Wand"},{"name":"Tisch","groesse":[1.2,0.6,0.7],"wo":"Mitte"},{"name":" "}],` +
	`"tuer":true,"fenster":true,"treppe":false,"raumhoehe_m":2.5,"sicherheit":"mittel"}`

// probe is a probe against a fake proxy that offers Inkling, whose lease is free (the household
// model answers without one) and that takes and gives back a lease.
func probe(t *testing.T) (*Probe, *proxyfake.Server) {
	t.Helper()
	f := proxyfake.New(haushalt)
	t.Cleanup(f.Close)
	f.Modelle = proxyfake.KatalogMit(inkling, "Inkling 2 Mini")
	f.Lease, f.Leihen = proxyfake.Lease{State: "none", Alias: haushalt}, true
	p := Open(t.TempDir(), &judge.Client{URL: f.Base(), Model: haushalt, Key: "model-key"})
	p.Laden, p.Zeit, p.Takt, p.Ruhe, p.Pausen = 2*time.Second, 2*time.Second, 10*time.Millisecond, 50*time.Millisecond, []time.Duration{20 * time.Millisecond, 40 * time.Millisecond}
	return p, f
}

// fertig starts the run of raum with one photo and waits until it is done.
func fertig(t *testing.T, p *Probe, raum string) []Antwort {
	t.Helper()
	if err := p.Starten(raum, [][]byte{[]byte("\xff\xd8foto")}); err != nil {
		t.Fatal(err)
	}
	for bis := time.Now().Add(20 * time.Second); p.Jetzt().Laeuft; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(bis) {
			t.Fatal("the run never ended")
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

// streng answers model's retry (the stricter question) with a, its first question as ProModell says.
func streng(f *proxyfake.Server, model string, a proxyfake.Antwort) {
	f.Antwortet = func(m string, body []byte) (proxyfake.Antwort, bool) {
		return a, m == model && bytes.Contains(body, []byte("höchstens 30 Dinge"))
	}
}

// Inkling first, with the lease as „homes“, given back before Qwen (the household's) is asked;
// Inkling answers in a code fence, Qwen repeats one cabinet until it is cut off and is asked once
// more with the stricter question at temperature 0, then answers amid prose. The photo goes as a
// data: URI; every answer is kept with its tries.
func TestLaufInklingDannQwenNochmal(t *testing.T) {
	p, f := probe(t)
	f.ProModell = map[string]proxyfake.Antwort{inkling: {Content: "```json\n" + sofa + "\n```"},
		haushalt: {Abgeschnitten: true, Content: `{"dinge":[` + strings.Repeat(`{"name":"Schrank"},`, 44)}}
	streng(f, haushalt, proxyfake.Antwort{Content: `Gern! {"dinge":[{"name":"Couch"},{"name":"Esstisch"}],"raumhoehe_m":"2,6"} Mehr sehe ich nicht.`})
	as := fertig(t, p, "kueche")
	if len(as) != 2 {
		t.Fatalf("answers: %+v", as)
	}
	i, q := as[0], as[1]
	if i.Modell != inkling || i.Name != "Inkling 2 Mini" || i.Fehler != "" || i.Versuche != 1 || len(i.Dinge) != 2 ||
		i.Dinge[0] != (Ding{Name: "Sofa", Groesse: "2,0×0,9×0,8", Wo: "links an der Wand"}) || i.Dinge[1].Groesse != "[1.2,0.6,0.7]" ||
		!i.Tuer || !i.Fenster || i.Treppe || i.HoeheM != 2.5 || i.Sicherheit != "mittel" {
		t.Errorf("Inkling: %+v", i)
	}
	if q.Modell != haushalt || q.Name != "Qwen 3.6" || q.Fehler != "" || q.Grund != "" || q.Roh != "" || q.Versuche != 2 || len(q.Dinge) != 2 || q.HoeheM != 2.6 {
		t.Errorf("Qwen: %+v", q)
	}
	want := []string{"POST " + inkling + " homes", "DELETE  homes"}
	if got := leases(f); strings.Join(got, "|") != strings.Join(want, "|") || f.Lease.Holder != "" {
		t.Errorf("lease: %q, want %q, left with %q", got, want, f.Lease.Holder)
	}
	chats := f.Chats()
	if len(chats) != 4 || !bytes.Contains(chats[3].Body, []byte(`Liste A:\n[1] Sofa\n\nListe B:\n[1] Couch`)) || // stage 2, its answer the loop: stage 1 stands
		len(Liste(as)) != 3 || !bytes.Contains(chats[0].Body, []byte(`"url":"data:image/jpeg;base64,/9hmb3Rv"`)) || !bytes.Contains(chats[0].Body, []byte(`"model":"`+inkling+`"`)) ||
		chats[0].Auth != "Bearer model-key" || bytes.Contains(chats[1].Body, []byte("höchstens 30")) {
		t.Fatalf("chats: %d %s", len(chats), chats[0].Body)
	}
	var nochmal struct {
		Model       string
		Temperature *float64
		Messages    []struct{ Content []struct{ Text string } }
	}
	if json.Unmarshal(chats[2].Body, &nochmal); nochmal.Model != haushalt || nochmal.Temperature == nil || *nochmal.Temperature != 0 ||
		nochmal.Messages[0].Content[0].Text != Frage+Streng {
		t.Errorf("the retry: %s", chats[2].Body)
	}
}

// A retry that is broken again leaves that model out for the room: kaputt with the reason and its
// words; an answer with an error is not asked again; neither answer has things.
func TestNochmalKaputt(t *testing.T) {
	p, f := probe(t)
	f.ProModell = map[string]proxyfake.Antwort{inkling: {Status: http.StatusInternalServerError}, haushalt: {Content: "Ich sehe ein Sofa."}}
	as := fertig(t, p, "flur")
	if i := as[0]; i.Fehler != "kaputt" || i.Grund != "fehler" || i.Versuche != 1 || i.Roh != "" {
		t.Errorf("Inkling: %+v", i)
	}
	if q := as[1]; q.Fehler != "kaputt" || q.Grund != "liste" || q.Versuche != 2 || q.Roh != "Ich sehe ein Sofa." || len(q.Dinge) != 0 || q.Brauchbar() {
		t.Errorf("Qwen: %+v", q)
	}
	if n := len(f.Chats()); n != 3 {
		t.Errorf("chats: %d, want 1 for Inkling and 2 for Qwen", n)
	}
}

// While Qwen is asked again the step says so.
func TestNochmalStand(t *testing.T) {
	p, f := probe(t)
	f.ProModell = map[string]proxyfake.Antwort{inkling: {Content: sofa}, haushalt: {Content: "nichts"}}
	streng(f, haushalt, proxyfake.Antwort{Content: sofa, Hang: 300 * time.Millisecond})
	if err := p.Starten("bad", nil); err != nil {
		t.Fatal(err)
	}
	var s Stand
	for bis := time.Now().Add(5 * time.Second); !s.Nochmal && time.Now().Before(bis); time.Sleep(2 * time.Millisecond) {
		s = p.Jetzt()
	}
	if !s.Nochmal || s.Name != "Qwen 3.6" || s.I != 2 || s.N != 2 {
		t.Errorf("step: %+v", s)
	}
	for p.Jetzt().Laeuft {
		time.Sleep(5 * time.Millisecond)
	}
}

// The model's words: JSON alone, in a fence or amid prose (braces before it too) is read, each name
// once; no JSON with „dinge“, a cut answer or a name more than five times is kaputt and kept raw.
func TestLesen(t *testing.T) {
	liste := func(n int, name string) string {
		return `{"dinge":[` + strings.TrimSuffix(strings.Repeat(`{"name":"`+name+`"},`, n), ",") + `]}`
	}
	for _, c := range []struct {
		roh         string
		cut         bool
		dinge       int
		grund, name string
	}{
		{sofa, false, 2, "", "Sofa"},
		{"```json\n" + sofa + "\n```", false, 2, "", "Sofa"},
		{"Ich sehe {viele} Dinge:\n" + sofa + "\nSonst nichts.", false, 2, "", "Sofa"},
		{`{"antwort":"ja"} ` + liste(1, "Bett"), false, 1, "", "Bett"},
		{liste(5, "Schrank"), false, 1, "", "Schrank"},
		{`{"dinge":[{"name":"Stuhl"},{"name":"stühle"},{"name":"Stuhl "}]}`, false, 1, "", "Stuhl"},
		{`{"dinge":[]}`, false, 0, "", ""},
		{liste(6, "Schrank"), false, 0, "schleife", ""},
		{sofa, true, 0, "abgeschnitten", ""},
		{`{"dinge":[{"name":"Sofa"},{"name":"Tis`, false, 0, "liste", ""},
		{"Ich sehe ein Sofa.", false, 0, "liste", ""},
		{`{"moebel":["Sofa"]}`, false, 0, "liste", ""},
	} {
		a := Antwort{Modell: "m", Name: "M", Versuche: 1, Fehler: "kaputt", Grund: "liste", Roh: "alt"}
		lesen(&a, c.roh, c.cut)
		if len(a.Dinge) != c.dinge || a.Grund != c.grund || (c.grund == "") != a.Brauchbar() || (c.grund != "") != (a.Roh == c.roh) || a.Modell != "m" || a.Versuche != 1 ||
			c.name != "" && a.Dinge[0].Name != c.name {
			t.Errorf("%.60q cut %v: %+v", c.roh, c.cut, a)
		}
	}
	a := Antwort{}
	lesen(&a, strings.Repeat("ä", 3000), false)
	if len(a.Roh) > 4000 || !strings.HasPrefix(a.Roh, "ää") || strings.ToValidUTF8(a.Roh, "?") != a.Roh {
		t.Errorf("long words kept: %d bytes", len(a.Roh))
	}
}

// A model that does not answer in Zeit is „zeit“ and not asked again, and the lease still goes back.
func TestProbeTimeoutGivesLeaseBack(t *testing.T) {
	p, f := probe(t)
	p.Zeit = 200 * time.Millisecond
	f.ProModell = map[string]proxyfake.Antwort{inkling: {Hang: 5 * time.Second}, haushalt: {Content: sofa}}
	as := fertig(t, p, "flur")
	if as[0].Fehler != "zeit" || as[0].Versuche != 1 || as[1].Fehler != "" {
		t.Errorf("answers: %+v", as)
	}
	if got := leases(f); len(got) != 2 || got[1] != "DELETE  homes" || f.Lease.Holder != "" {
		t.Errorf("lease: %q, left with %q", got, f.Lease.Holder)
	}
}

// While someone else holds the GPU, nothing is taken from them: each model says who holds it.
func TestProbeBesetzt(t *testing.T) {
	p, f := probe(t)
	f.Lease = proxyfake.Lease{State: "ready", Model: "full", Alias: "qwen3.8-27b", Holder: "werkstatt"}
	for _, a := range fertig(t, p, "bad") {
		if a.Fehler != "besetzt" || a.Wer != "werkstatt" {
			t.Errorf("%s: %+v", a.Modell, a)
		}
	}
	if len(f.Chats()) != 0 || f.Lease.Holder != "werkstatt" {
		t.Errorf("asked %d, lease %+v", len(f.Chats()), f.Lease)
	}
}

// A model the box does not offer is skipped as „fehlt“, under its own name.
func TestProbeFehlt(t *testing.T) {
	p, f := probe(t)
	f.Modelle = proxyfake.Katalog
	f.ProModell = map[string]proxyfake.Antwort{haushalt: {Content: sofa}}
	as := fertig(t, p, "bad")
	if as[0].Fehler != "fehlt" || as[0].Name != "Inkling 2 Mini" || as[1].Fehler != "" || len(f.Chats()) != 1 {
		t.Errorf("answers: %+v", as)
	}
}

// A model that never gets loaded (the lease preparing all along) stops after Laden, as „zeit“,
// nothing asked; the lease goes back.
func TestProbeLadenZuLang(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path)
		mu.Unlock()
		switch {
		case r.URL.Path == "/v1/models":
			w.Write(proxyfake.KatalogMit(inkling, "Inkling 2 Mini"))
		case r.URL.Path == "/api/model-lease" && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusAccepted)
		case r.URL.Path == "/api/model-lease" && r.Method == http.MethodDelete:
		case r.URL.Path == "/api/model-lease":
			w.Write([]byte(`{"state":"preparing","model":"shared","alias":"gemma-4-12b","holder":"homes","loading":true}`))
		default:
			w.WriteHeader(http.StatusTeapot)
		}
	}))
	defer srv.Close()
	p := Open(t.TempDir(), &judge.Client{URL: srv.URL + "/v1", Model: haushalt, Key: "model-key"})
	p.Laden, p.Takt, p.Ruhe = 50*time.Millisecond, 10*time.Millisecond, 10*time.Millisecond
	for _, a := range fertig(t, p, "bad") {
		if a.Fehler != "zeit" {
			t.Errorf("%s: %+v", a.Modell, a)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if got := strings.Join(seen, "|"); strings.Contains(got, "/v1/chat/completions") || strings.Count(got, "DELETE /api/model-lease") != 1 {
		t.Errorf("requests: %s", got)
	}
}

// One run at a time; the owner's word on a thing by its name, a thing added, a word changed, a
// thing added and then said wrong; all kept over the next run; a room never asked is refused.
func TestUrteileBleiben(t *testing.T) {
	p, f := probe(t)
	f.ProModell = map[string]proxyfake.Antwort{inkling: {Content: sofa, Hang: 300 * time.Millisecond}, haushalt: {Content: sofa}}
	if err := p.Starten("kueche", nil); err != nil {
		t.Fatal(err)
	}
	if err := p.Starten("flur", nil); err != ErrLaeuft {
		t.Errorf("second run: %v", err)
	}
	for p.Jetzt().Laeuft {
		time.Sleep(5 * time.Millisecond)
	}
	for _, u := range [][2]string{{"Sofa", "ja"}, {"Tisch", "ja"}, {" Lampe ", ""}, {"tisch", "nein"}, {"Teppich", ""}, {"Teppich", "nein"}} {
		if err := p.Urteilen("kueche", u[0], u[1]); err != nil {
			t.Fatal(u, err)
		}
	}
	for _, schlecht := range [][3]string{{"flur", "Sofa", "ja"}, {"kueche", "Sofa", "vielleicht"}, {"kueche", " ", ""}} {
		if err := p.Urteilen(schlecht[0], schlecht[1], schlecht[2]); err != os.ErrNotExist {
			t.Errorf("%v: %v", schlecht, err)
		}
	}
	want := []Ding{{Name: "Sofa", Urteil: "ja"}, {Name: "Lampe", Ergaenzt: true}, {Name: "tisch", Urteil: "nein"}, {Name: "Teppich", Urteil: "nein"}}
	for range 2 {
		all, _ := p.Alle()
		as := all["kueche"]
		if len(as) != 3 || as[2].Modell != Hand || len(as[2].Dinge) != len(want) {
			t.Fatalf("answers: %+v", as)
		}
		for i, d := range as[2].Dinge {
			if d != want[i] {
				t.Errorf("the owner's word %d: %+v, want %+v", i, d, want[i])
			}
		}
		fertig(t, p, "kueche") // the next run keeps it
	}
}

// A model that takes a while to load is waited for (the lease asked every Takt) and then asked.
func TestProbeWartetAufsLaden(t *testing.T) {
	var mu sync.Mutex
	gefragt := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/v1/models":
			w.Write(proxyfake.KatalogMit(inkling, "Inkling 2 Mini"))
		case r.URL.Path == "/api/model-lease" && r.Method == http.MethodGet:
			gefragt++
			state := map[bool]string{true: "ready", false: "preparing"}[gefragt > 3]
			w.Write([]byte(`{"state":"` + state + `","model":"shared","alias":"` + inkling + `","holder":"homes"}`))
		case r.URL.Path == "/api/model-lease":
			w.WriteHeader(http.StatusAccepted)
		case r.URL.Path == "/v1/chat/completions":
			w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":` + strconv.Quote(sofa) + `}}]}`))
		}
	}))
	defer srv.Close()
	p := Open(t.TempDir(), &judge.Client{URL: srv.URL + "/v1", Model: "anderes", Key: "model-key"})
	p.Laden, p.Takt, p.Ruhe = time.Second, 10*time.Millisecond, 10*time.Millisecond
	if a := fertig(t, p, "bad")[0]; a.Fehler != "" || len(a.Dinge) != 2 {
		t.Errorf("Inkling: %+v", a)
	}
	mu.Lock()
	defer mu.Unlock()
	if gefragt < 4 {
		t.Errorf("the lease asked %d times", gefragt)
	}
}

// nichtGeladen is llama's answer when Qwen's instance ran out of GPU memory while loading (2026-12-19).
var nichtGeladen = proxyfake.Antwort{Status: http.StatusInternalServerError, Text: "model name=" + haushalt + " failed to load"}

// erst answers model's first n chats with a, the rest as ProModell says.
func erst(f *proxyfake.Server, model string, n int, a proxyfake.Antwort) {
	var mu sync.Mutex
	f.Antwortet = func(m string, _ []byte) (proxyfake.Antwort, bool) {
		mu.Lock()
		defer mu.Unlock()
		if m != model || n == 0 {
			return proxyfake.Antwort{}, false
		}
		n--
		return a, true
	}
}

// Qwen's load fails once (the GPU still held by Inkling): the step says it starts still, it is asked
// again after the pause and answers; both models are in the room's list, the sofa sure.
func TestLadenFehltEinmal(t *testing.T) {
	p, f := probe(t)
	p.Pausen = []time.Duration{300 * time.Millisecond, 300 * time.Millisecond}
	f.ProModell = map[string]proxyfake.Antwort{inkling: {Content: sofa}, haushalt: {Content: sofa}}
	erst(f, haushalt, 1, nichtGeladen)
	if err := p.Starten("kueche", nil); err != nil {
		t.Fatal(err)
	}
	var s Stand
	for bis := time.Now().Add(5 * time.Second); !s.Startet && time.Now().Before(bis); time.Sleep(2 * time.Millisecond) {
		s = p.Jetzt()
	}
	if !s.Startet || !s.Laedt || s.Name != "Qwen 3.6" || s.I != 2 || s.Nochmal {
		t.Errorf("step: %+v", s)
	}
	for p.Jetzt().Laeuft {
		time.Sleep(5 * time.Millisecond)
	}
	all, _ := p.Alle()
	as := all["kueche"]
	if q := as[1]; q.Fehler != "" || q.Grund != "" || q.Versuche != 2 || len(q.Dinge) != 2 {
		t.Errorf("Qwen: %+v", q)
	}
	l := Liste(as)
	if len(l) != 2 || l[0].Name != "Sofa" || len(l[0].Von) != 2 || !l[0].Sicher() {
		t.Errorf("list: %+v", l)
	}
	if n := len(f.Chats()); n != 3 {
		t.Errorf("chats: %d, want 1 for Inkling and 2 for Qwen", n)
	}
}

// Qwen's load fails on every try: asked once and after each pause, never with the stricter
// question; it is kaputt for „laden“, and only Inkling's things are in the list, vermutet.
func TestLadenFehltImmer(t *testing.T) {
	p, f := probe(t)
	f.ProModell = map[string]proxyfake.Antwort{inkling: {Content: sofa}, haushalt: nichtGeladen}
	as := fertig(t, p, "kueche")
	if q := as[1]; q.Fehler != "kaputt" || q.Grund != "laden" || q.Versuche != 3 || q.Roh != "" || q.Brauchbar() {
		t.Errorf("Qwen: %+v", q)
	}
	chats := f.Chats()
	if len(chats) != 4 || bytes.Contains(chats[3].Body, []byte("höchstens 30")) {
		t.Errorf("chats: %d, want 1 for Inkling and 3 for Qwen, none stricter", len(chats))
	}
	if l := Liste(as); len(l) != 2 || l[0].Sicher() || len(l[0].Von) != 1 {
		t.Errorf("list: %+v", l)
	}
}

// Still loading (503) is a load failure too; a pause that would end past Laden is not waited for.
func TestLadenNurImBudget(t *testing.T) {
	p, f := probe(t)
	p.Laden, p.Pausen = 100*time.Millisecond, []time.Duration{30 * time.Millisecond, time.Second}
	f.ProModell = map[string]proxyfake.Antwort{inkling: {Content: sofa}, haushalt: {Status: http.StatusServiceUnavailable, Text: "Loading model"}}
	los := time.Now()
	as := fertig(t, p, "flur")
	if q := as[1]; q.Grund != "laden" || q.Versuche != 2 || time.Since(los) > 900*time.Millisecond {
		t.Errorf("Qwen: %+v after %s", q, time.Since(los))
	}
}

// Between two models the run waits until llama says the one before is unloaded, at most Ruhe:
// with no word on it the whole Ruhe, with „unloaded“ not at all; the lease goes back before.
func TestRuheZwischenModellen(t *testing.T) {
	for _, c := range []struct {
		status string
		warten bool
	}{{"", true}, {"loaded", true}, {"unloaded", false}} {
		p, f := probe(t)
		p.Ruhe = 600 * time.Millisecond
		var k struct{ Data []map[string]any }
		_ = json.Unmarshal(proxyfake.KatalogMit(inkling, "Inkling 2 Mini"), &k)
		for _, m := range k.Data {
			if m["id"] == inkling && c.status != "" {
				m["status"] = map[string]string{"value": c.status}
			}
		}
		f.Modelle, _ = json.Marshal(k)
		f.ProModell = map[string]proxyfake.Antwort{inkling: {Content: sofa}, haushalt: {Content: sofa}}
		los := time.Now()
		as := fertig(t, p, "bad")
		if d := time.Since(los); d >= 600*time.Millisecond != c.warten || d > 1500*time.Millisecond || as[1].Fehler != "" {
			t.Errorf("status %q: the run took %s, Qwen %+v", c.status, d, as[1])
		}
		var nach []string // after Inkling's chat: the lease back before llama is asked about it
		for _, r := range f.Seen() {
			if len(nach) > 0 || r.Path == "/v1/chat/completions" {
				nach = append(nach, r.Method+" "+r.Path)
			}
		}
		if len(nach) < 3 || nach[1] != "DELETE /api/model-lease" || nach[2] != "GET /v1/models" {
			t.Errorf("status %q: after Inkling %q", c.status, nach)
		}
	}
}
