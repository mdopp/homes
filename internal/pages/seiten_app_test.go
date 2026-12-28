package pages

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/papierkorb"
)

type appSeite func(w http.ResponseWriter, r *http.Request, person string)

// appRuf asks an app page as anna, from the house unless von says another address.
func appRuf(t *testing.T, h appSeite, target, body, von string, out any) (int, string) {
	t.Helper()
	r := httptest.NewRequest("GET", target, nil)
	if body != "" {
		r = httptest.NewRequest("POST", target, strings.NewReader(body))
	}
	if von != "" {
		r.Header.Set("X-Forwarded-For", von)
	}
	rec := httptest.NewRecorder()
	h(rec, r, "anna")
	if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
		t.Fatalf("%s: %v: %s", target, err, rec.Body.String())
	}
	return rec.Code, rec.Body.String()
}

func appJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

// A note in the app: listed, found, written, changed, refused when somebody
// else changed it, deleted and back.
func TestNotizenApp(t *testing.T) {
	_, dir := shelf(t)
	h := NotizenApp(StartConfig{Notes: dir, Loc: berlin(t), Papierkorb: &papierkorb.Korb{Dir: t.TempDir()}})
	var l noListe
	if code, roh := appRuf(t, h, "/napi/notizen", "", "", &l); code != 200 || len(l.Notizen) == 0 || strings.Contains(roh, "Geheim") {
		t.Fatalf("the list: %d %s", code, roh)
	}
	l = noListe{}
	if _, roh := appRuf(t, h, "/napi/notizen?q=%C3%84pfel", "", "", &l); len(l.Notizen) != 1 || l.Notizen[0].Titel != "Apfelkuchen" {
		t.Errorf("the search: %s", roh)
	}
	l = noListe{}
	if _, roh := appRuf(t, h, "/napi/notizen?q=gibtesnicht", "", "", &l); len(l.Notizen) != 0 || !strings.Contains(l.Hinweis, "gibtesnicht") {
		t.Errorf("nothing found: %s", roh)
	}
	var n noNotiz
	if code, roh := appRuf(t, h, "/napi/notizen", `{"tun":"neu","titel":"Urlaub","text":"Zelt & Karte\n"}`, "", &n); code != 200 || n.Titel != "Urlaub" || n.Satz == "" || !strings.Contains(n.HTML, "Zelt &amp; Karte") {
		t.Fatalf("a new one: %d %s", code, roh)
	}
	alt := n.Stand
	appRuf(t, h, "/napi/notizen", appJSON(noFrageJSON{"speichern", n.Name, "Zelt, Karte, Lampe\n", n.Stand}), "", &n)
	if !strings.Contains(n.Text, "Lampe") || n.Stand == alt {
		t.Errorf("changed: %+v", n)
	}
	var f map[string]string
	if code, roh := appRuf(t, h, "/napi/notizen", appJSON(noFrageJSON{"speichern", n.Name, "meins", alt}), "", &f); code != 409 || f["fehler"] != saysNoteAppChanged {
		t.Errorf("an older one saved over: %d %s", code, roh)
	}
	l = noListe{}
	if code, roh := appRuf(t, h, "/napi/notizen", appJSON(noFrageJSON{Tun: "loeschen", Name: n.Name, Stand: n.Stand}), "", &l); code != 200 || l.Korb == "" || strings.Contains(roh, "Urlaub") {
		t.Fatalf("deleted: %d %s", code, roh)
	}
	if code, roh := appRuf(t, h, "/napi/notizen?name="+n.Name, "", "", &f); code != 410 {
		t.Errorf("a note that is gone: %d %s", code, roh)
	}
	n = noNotiz{}
	if code, roh := appRuf(t, h, "/napi/notizen", `{"tun":"zurueckholen","id":"`+l.Korb+`"}`, "", &n); code != 200 || !strings.Contains(n.Text, "Lampe") {
		t.Errorf("back: %d %s", code, roh)
	}
	for body, want := range map[string]int{`{"tun":"neu","text":"x"}`: 400, `{"tun":"alles"}`: 400, `x`: 400, `{"tun":"speichern","name":"../draussen.md","text":"x","stand":"1"}`: 409} {
		if code, roh := appRuf(t, h, "/napi/notizen", body, "", &f); code != want || f["fehler"] == "" {
			t.Errorf("%s: %d %s", body, code, roh)
		}
	}
	if code, roh := appRuf(t, h, "/napi/notizen?name=../draussen.md", "", "", &f); code != 410 || strings.Contains(roh, "Apfel") {
		t.Errorf("outside the folder: %d %s", code, roh)
	}
}

// Tags in the app: typed, kept when none are sent, found by „#tag“; what was
// deleted stands in the list until it is brought back.
func TestNotizenAppTags(t *testing.T) {
	_, dir := shelf(t)
	h := NotizenApp(StartConfig{Notes: dir, Loc: berlin(t), Papierkorb: &papierkorb.Korb{Dir: t.TempDir()}})
	var n noNotiz
	appRuf(t, h, "/napi/notizen", `{"tun":"neu","titel":"Zelten","text":"Lampe","tags":"Reisen, #sommer 2027"}`, "", &n)
	if got := strings.Join(n.Tags, "|"); got != "reisen|sommer-2027" {
		t.Fatalf("typed: %q", got)
	}
	appRuf(t, h, "/napi/notizen", appJSON(noFrageJSON{"speichern", n.Name, "Lampe, Zelt", n.Stand}), "", &n)
	if len(n.Tags) != 2 || !strings.Contains(n.Text, "Zelt") {
		t.Errorf("lost by a phone that does not send them: %+v", n)
	}
	for q, want := range map[string]int{"%23reisen": 1, "%23reisen+%23sommer-2027": 1, "%23reisen+%23kochen": 0} {
		var l noListe
		if _, roh := appRuf(t, h, "/napi/notizen?q="+q, "", "", &l); len(l.Notizen) != want || want == 0 && l.Hinweis == "" {
			t.Errorf("%s: %s", q, roh)
		}
	}
	var l noListe
	appRuf(t, h, "/napi/notizen", "", "", &l)
	if !strings.Contains(strings.Join(l.Tags, " "), "reisen") || len(l.Weg) != 0 {
		t.Errorf("the tags in use: %+v", l)
	}
	n2 := noNotiz{}
	appRuf(t, h, "/napi/notizen", `{"tun":"speichern","name":"`+n.Name+`","text":"x","stand":"`+n.Stand+`","tags":""}`, "", &n2)
	if len(n2.Tags) != 0 {
		t.Errorf("taken off: %v", n2.Tags)
	}
	l = noListe{}
	appRuf(t, h, "/napi/notizen", appJSON(noFrageJSON{Tun: "loeschen", Name: n2.Name, Stand: n2.Stand}), "", &l)
	if len(l.Weg) != 1 || l.Weg[0].ID != l.Korb || !strings.HasPrefix(l.Weg[0].Text, "bis ") {
		t.Errorf("deleted: %+v", l.Weg)
	}
}

type noFrageJSON struct {
	Tun   string `json:"tun"`
	Name  string `json:"name"`
	Text  string `json:"text"`
	Stand string `json:"stand"`
}

// A recipe says its ingredients apart, and a change keeps the note's head.
func TestNotizenAppRezept(t *testing.T) {
	_, dir := shelf(t)
	dir.PutNew("suppe.md", []byte("---\nart: rezept\ntags: [herbst]\nquelle: https://kochen.example/suppe\n---\n# Suppe\n\n*Für 4 Portionen*\n\n## Zutaten\n\n- 1 Kürbis\n- Salz\n\n## So geht es\n\n1. Kochen\n"))
	h := NotizenApp(StartConfig{Notes: dir, Loc: berlin(t)})
	var l noListe
	if _, roh := appRuf(t, h, "/napi/notizen?art=rezept", "", "", &l); len(l.Notizen) != 1 || l.Notizen[0].Name != "suppe.md" {
		t.Fatalf("the recipes: %s", roh)
	}
	var n noNotiz
	_, roh := appRuf(t, h, "/napi/notizen?name=suppe.md", "", "", &n)
	if n.Rezept == nil || n.Rezept.Portionen != 4 || len(n.Rezept.Zutaten) != 2 || n.Quelle != "https://kochen.example/suppe" || strings.Contains(n.Text, "herbst") {
		t.Fatalf("the recipe: %s", roh)
	}
	appRuf(t, h, "/napi/notizen", appJSON(noFrageJSON{"speichern", n.Name, n.Text + "2. Essen\n", n.Stand}), "", &n)
	if got, _ := dir.Read(t.Context(), "suppe.md"); got.Kopf.Art != "rezept" || len(got.Kopf.Tags) != 1 || !strings.Contains(got.Text, "2. Essen") {
		t.Errorf("after the change: %+v", got)
	}
}

// Documents: the last ones with what narrows them; found ones; a link only
// where Paperless opens; its silence said.
func TestDokumenteApp(t *testing.T) {
	f, cfg := dokSucheCfg(t)
	cfg.Docs.PublicURL = cfg.PaperlessPublicURL
	h := DokumenteApp(cfg)
	var a doAntwort
	_, roh := appRuf(t, h, "/napi/dokumente", "", "192.168.178.20", &a)
	if len(a.Dokumente) != 4 || len(a.Teile) < 3 || !strings.HasPrefix(a.Dokumente[0].Link, "https://paperless.box.test/") || a.Scan != nil {
		t.Fatalf("the last ones: %s", roh)
	}
	a = doAntwort{}
	if _, roh := appRuf(t, h, "/napi/dokumente?nur=versicherungen", "", "203.0.113.7", &a); len(a.Dokumente) != 1 || a.Dokumente[0].Link != "" || a.Hinweis != saysPaperlessLAN || a.Teile != nil {
		t.Errorf("away, the insurances: %s", roh)
	}
	a = doAntwort{}
	if _, roh := appRuf(t, h, "/napi/dokumente?q=gibtesnicht", "", "", &a); len(a.Dokumente) != 0 || !strings.Contains(a.Hinweis, "gibtesnicht") {
		t.Errorf("nothing found: %s", roh)
	}
	var e map[string]string
	if code, _ := appRuf(t, h, "/napi/dokumente", `{"tun":"start"}`, "", &e); code != 400 {
		t.Errorf("an order without a scanner: %d", code)
	}
	f.Close()
	a = doAntwort{}
	if code, roh := appRuf(t, DokumenteApp(cfg), "/napi/dokumente?q=neu", "", "", &a); code != 200 || a.Hinweis == "" {
		t.Errorf("Paperless away: %d %s", code, roh)
	}
}

// Energy: now as the page says it, the ways as shares of the strongest.
func TestEnergieApp(t *testing.T) {
	fake, hc := house(t)
	energyHouse(t, fake)
	cfg := StartConfig{HA: hc, Loc: berlin(t)}
	var a enAntwort
	code, roh := appRuf(t, EnergieApp(cfg), "/napi/energie?zeitraum=woche", "", "", &a)
	if code != 200 || a.Jetzt == nil || a.Zeitraum != "woche" {
		t.Fatalf("%d %s", code, roh)
	}
	mustContain(t, roh, `"zahl":"3,4 kW","text":"Solar erzeugt"`, `"zahl":"1,8 kW","text":"ins Netz"`, `"zahl":"400 W","text":"Akku lädt"`)
	big := 0.0
	for _, w := range a.Jetzt.Wege {
		big = max(big, w.Teil)
	}
	if len(a.Jetzt.Wege) != 3 || big != 1 {
		t.Errorf("the ways: %+v", a.Jetzt.Wege)
	}
	a = enAntwort{}
	_, leer := house(t)
	if _, roh := appRuf(t, EnergieApp(StartConfig{HA: leer, Loc: berlin(t)}), "/napi/energie", "", "", &a); a.Hinweis != saysNoMeters || a.Jetzt != nil {
		t.Errorf("no meters: %s", roh)
	}
}

// The drawn house: each node's power, the grid and the battery into the
// house above 0; the night is HA's sun's.
func TestEnergieAppJetztAlsBild(t *testing.T) {
	fake, hc := house(t)
	energyHouse(t, fake)
	fake.Set("sun.sun", "below_horizon", nil)
	var a enAntwort
	appRuf(t, EnergieApp(StartConfig{HA: hc, Loc: berlin(t)}), "/napi/energie", "", "", &a)
	if a.Jetzt == nil || !a.Jetzt.Nacht || a.Jetzt.Satz != "Die Sonne schafft alles" {
		t.Fatalf("now: %+v", a.Jetzt)
	}
	want := map[string]float64{"solar": 3420, "haus": 1180, "netz": -1840, "akku": -400}
	for _, k := range a.Jetzt.Knoten {
		if k.Watt == nil || *k.Watt != want[k.ID] {
			t.Errorf("%s: %+v", k.ID, k)
		}
	}
}
