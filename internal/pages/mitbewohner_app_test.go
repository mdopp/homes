package pages

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/kinder"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/samba"
)

// wegLaib is a Laib whose Inbox gets a card for every access that is to end.
type wegLaib struct {
	asked      []string
	karten     []map[string]any
	alt, stumm bool
}

func (f *wegLaib) client(t *testing.T) *laib.Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.stumm {
			http.Error(w, "weg", http.StatusBadGateway)
			return
		}
		var req struct {
			Method string `json:"method"`
			Params struct {
				Name string         `json:"name"`
				Args map[string]any `json:"arguments"`
			} `json:"params"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Method == "tools/list" {
			tools := []map[string]any{}
			if !f.alt {
				tools = append(tools, map[string]any{"name": "laib_person_remove", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"user": map[string]any{}}}})
			}
			json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"tools": tools}})
			return
		}
		text := `{"proposal":7,"message":"wartet"}`
		if req.Params.Name == "laib_inbox" {
			b, _ := json.Marshal(append([]map[string]any{}, f.karten...))
			text = string(b)
		} else {
			user := req.Params.Args["user"].(string)
			f.asked = append(f.asked, req.Params.Name+" "+user)
			f.karten = append(f.karten, map[string]any{"id": 7, "status": "open", "reason": "Der Zugang von " + user + " wird beendet; Dateien, Fotos und Kalender bleiben auf der Box"})
		}
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]any{{"type": "text", "text": text}}}})
	}))
	t.Cleanup(srv.Close)
	return &laib.Client{URL: srv.URL, Token: "t"}
}

// Wer hier wohnt, sieht nur ein Admin. Er beendet einen Zugang mit einer
// Karte in Laibs Inbox, nie den eigenen und nie den des letzten Admins; bis
// zur Freigabe steht da, dass es wartet.
func TestMitbewohnerApp(t *testing.T) {
	dir := t.TempDir()
	listen := func(members, admins string) {
		os.WriteFile(filepath.Join(dir, "members"), []byte(members), 0o644)
		os.WriteFile(filepath.Join(dir, "admins"), []byte(admins), 0o644)
	}
	listen("anna ben carla admin pruefer", "admin anna carla")
	store, err := devices.Open(filepath.Join(t.TempDir(), "devices.json"))
	if err != nil {
		t.Fatal(err)
	}
	store.Mint("Bens Handy", "ben")
	store.Mint("Annas Handy", "anna")
	haus := samba.Dir{Path: dir}
	f := &wegLaib{}
	cfg := StartConfig{Laib: f.client(t), LaibURL: "https://laib.box.test", Samba: &haus, Loc: time.UTC,
		Einrichtung: &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: haus.Admins}}}
	ruf := func(person, body string) (out mbAntwort, code int, roh string) {
		r := httptest.NewRequest("GET", "/napi/mitbewohner", nil)
		if body != "" {
			r = httptest.NewRequest("POST", "/napi/mitbewohner", strings.NewReader(body))
		}
		r.Header.Set("Remote-Groups", "admins") // what a phone claims of itself counts nothing
		rec := httptest.NewRecorder()
		MitbewohnerApp(cfg, store)(rec, r, person)
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out, rec.Code, rec.Body.String()
	}
	for _, body := range []string{"", `{"login":"anna"}`} {
		if _, code, roh := ruf("ben", body); code != 403 || strings.Contains(roh, "Handy") {
			t.Errorf("no admin: %d %s", code, roh)
		}
	}
	a, code, roh := ruf("anna", "")
	if code != 200 || len(a.Leute) != 3 {
		t.Fatalf("%d %s", code, roh)
	}
	ben := a.Leute[1]
	if ben.Name != "Ben" || ben.Text != "Familie" || len(ben.Zeilen) != 1 || ben.Zeilen[0].Titel != "Bens Handy" || ben.Beenden == nil || ben.Beenden.Frage != "Zugang von Ben beenden?" {
		t.Errorf("ben: %+v", ben)
	}
	if a.Leute[0].Beenden != nil || !strings.HasPrefix(a.Leute[0].Warum, "Das bist du") || a.Leute[2].Beenden == nil || a.Leute[2].Text != "Admin" {
		t.Errorf("oneself and the other admin: %s", roh)
	}
	for _, wer := range []string{"anna", "admin", "pruefer", "dora", ""} {
		if _, code, _ := ruf("anna", `{"login":"`+wer+`"}`); code != 409 {
			t.Errorf("%q: %d", wer, code)
		}
	}
	if len(f.asked) != 0 {
		t.Fatalf("asked %q", f.asked)
	}
	for range 2 { // the second tap finds the card waiting
		if a, code, roh = ruf("anna", `{"login":"ben"}`); code != 200 || a.Leute[1].Beenden != nil || !strings.HasPrefix(a.Leute[1].Wartet, "Wartet auf deine Freigabe") {
			t.Errorf("%d %s", code, roh)
		}
	}
	if len(f.asked) != 1 || f.asked[0] != "laib_person_remove ben" {
		t.Errorf("asked %q", f.asked)
	}
	f.karten[0]["status"] = "rejected"
	if a, _, roh = ruf("anna", ""); a.Leute[1].Beenden == nil {
		t.Errorf("after a no the button is back: %s", roh)
	}

	// Familie oder Kind (ADR 0015): nur ein Admin sagt es, nie von einem Admin, und nur mit Räumen, die es gibt
	cfg.KinderListe = kinder.In(t.TempDir())
	if a, _, _ = ruf("anna", ""); a.Leute[0].Kind != nil || a.Leute[1].Kind == nil || a.Leute[1].Kind.Kind {
		t.Errorf("before anybody said so: %+v", a.Leute)
	}
	if a, code, roh = ruf("anna", `{"login":"ben","kind":{"kind":true,"raeume":[]}}`); code != 200 || a.Leute[1].Text != "Kind" || !a.Leute[1].Kind.Kind {
		t.Errorf("%d %s", code, roh)
	}
	for body, will := range map[string]int{`{"login":"ben","kind":{"kind":true,"raeume":["Keller"]}}`: 400, `{"login":"carla","kind":{"kind":true}}`: 409, `{"login":"dora","kind":{"kind":true}}`: 409, `{"login":"ben","kind":7}`: 400} {
		if _, code, roh = ruf("anna", body); code != will {
			t.Errorf("%s: %d %s", body, code, roh)
		}
	}
	if _, code, _ = ruf("ben", `{"login":"ben","kind":{"kind":false}}`); code != 403 {
		t.Errorf("the child lets itself out: %d", code)
	}
	if a, _, _ = ruf("anna", `{"login":"ben","kind":{"kind":false}}`); a.Leute[1].Text != "Familie" || len(f.asked) != 1 {
		t.Errorf("the family's again: %+v %q", a.Leute[1], f.asked)
	}

	listen("anna ben", "anna")
	if a, _, _ = ruf("anna", ""); a.Leute[0].Beenden != nil {
		t.Error("the last admin could go")
	}
	f.stumm = true
	cfg.Laib = f.client(t)
	if a, code, _ = ruf("anna", ""); code != 200 || !strings.Contains(a.Leute[1].Warum, "antwortet gerade nicht") {
		t.Errorf("Laib away: %d %+v", code, a.Leute[1])
	}
	f.stumm, f.alt = false, true
	cfg.Laib = f.client(t)
	if a, _, _ = ruf("anna", ""); !strings.Contains(a.Leute[1].Warum, "nächsten Update") {
		t.Errorf("an older Laib: %+v", a.Leute[1])
	}
	os.Remove(filepath.Join(dir, "members"))
	if a, code, _ = ruf("anna", ""); code == 200 && a.Stumm == "" {
		t.Error("nobody knows who lives here, and the page says nobody does")
	}
}
