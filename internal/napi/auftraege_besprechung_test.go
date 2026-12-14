package napi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/judge/proxyfake"
)

// Besprechung (laib ADR 0038, amendment „Besprechung als Normalfall“, owner
// 2026-12-05) against the door's fake and the model proxy's: the household
// model's line and brief on the card, „Los“, „Anhalten“, the brief by hand.

const hausmodellID = "qwen3.6-35b-a3b"

func mitHausmodell(t *testing.T, antwort string) (*proxyfake.Server, func(*Config)) {
	t.Helper()
	px := proxyfake.New(hausmodellID)
	t.Cleanup(px.Close)
	px.Content = antwort
	return px, func(c *Config) { c.Hausmodell = &judge.Client{URL: px.Base(), Model: hausmodellID, Key: "k"} }
}

// kommentare are the card's lines as the fake board holds them, "author: body".
func kommentare(bf *brettfake.Brett, id string) []string {
	var out []string
	for _, c := range bf.Show(id)["comments"].([]any) {
		m := c.(map[string]any)
		out = append(out, m["author"].(string)+": "+m["body"].(string))
	}
	return out
}

// bis waits until the household model's line is on the card (it answers after the request).
func bis(t *testing.T, bf *brettfake.Brett, id string, n int) []string {
	t.Helper()
	for range 200 {
		if k := kommentare(bf, id); len(k) >= n {
			return k
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no answer on %s: %v", id, kommentare(bf, id))
	return nil
}

// A new card is talked through: the household model answers at once with
// a question and the brief, the card stays in Besprechung (no worker), a
// line of the admin's gets the next answer, and the model saw the talk.
func TestBesprechungAntwortetUndHaeltDenBrief(t *testing.T) {
	px, mit := mitHausmodell(t, "")
	for _, admin := range []string{"devM", "devP"} {
		px.Chats()
		px.Content = `{"antwort":"Gern. Für wen ist die Seite – nur für euch oder öffentlich?","was":"Eine Seite mit dem Druckerstatus.","fertig_wenn":"sie unter apps.example.org/drucker lädt.","grenzen":""}`
		bf, _, h := brettHaus(t, mit)
		code, body := raw(t, h, "POST", "/napi/auftraege", admin, `{"titel":"Druckerseite","text":"Eine Seite für den Drucker"}`)
		id, _ := reply(t, body)["id"].(string)
		if code != 200 || id == "" {
			t.Fatalf("%s neu: %d %s", admin, code, body)
		}
		k := bis(t, bf, id, 2)
		if k[1] != "hausmodell: Gern. Für wen ist die Seite – nur für euch oder öffentlich?" {
			t.Errorf("%s: the household model's line: %v", admin, k)
		}
		tk := bf.Show(id)["task"].(map[string]any)
		if tk["status"] != "triage" || tk["body"] != "Was: Eine Seite mit dem Druckerstatus.\nFertig, wenn: sie unter apps.example.org/drucker lädt." {
			t.Errorf("%s: the card after the answer: %v", admin, tk)
		}
		for range 100 { // the answer's goroutine ends a moment after its line landed
			if _, body = raw(t, h, "GET", "/napi/auftraege/"+id, admin, ""); reply(t, body)["antwortet"] == false {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		code, body = raw(t, h, "GET", "/napi/auftraege/"+id, admin, "")
		var karte map[string]any
		json.Unmarshal([]byte(body), &karte)
		brief, _ := karte["brief"].(map[string]any)
		v, _ := karte["verlauf"].([]any)
		if code != 200 || karte["stand"] != "besprechung" || brief["was"] != "Eine Seite mit dem Druckerstatus." || len(v) != 2 ||
			v[1].(map[string]any)["von"] != "hausmodell" || v[1].(map[string]any)["name"] != "Homes" || karte["antwortet"] != false {
			t.Errorf("%s: the card in the app's words: %d %s", admin, code, body)
		}
		px.Chats() // under its lock: the first answer was read
		px.Content = `{"antwort":"Gut, nur für euch. Soll sie auch die Tonerstände zeigen?","was":"Eine Seite mit dem Druckerstatus, nur für den Haushalt.","fertig_wenn":"sie unter apps.example.org/drucker lädt.","grenzen":""}`
		code, body = raw(t, h, "POST", "/napi/auftraege/"+id+"/nachricht", admin, `{"text":"Nur für uns."}`)
		if r := reply(t, body); code != 200 || r["geweckt"] != false || r["antwortet"] != true {
			t.Errorf("%s: a line in Besprechung: %d %s", admin, code, body)
		}
		bis(t, bf, id, 4)
		if st := bf.Show(id)["task"].(map[string]any)["status"]; st != "triage" {
			t.Errorf("%s: a line in Besprechung moved the card: %v", admin, st)
		}
	}
	chats := px.Chats()
	if len(chats) < 2 || !strings.Contains(string(chats[len(chats)-1].Body), "Nur für uns.") || !strings.Contains(string(chats[len(chats)-1].Body), "Brief bisher") {
		t.Errorf("the household model did not read the talk and the brief: %d chats", len(chats))
	}
	for _, s := range px.Seen() {
		if s.Method == http.MethodPost && s.Path != "/v1/chat/completions" {
			t.Errorf("the Besprechung took or loaded something: %s %s", s.Method, s.Path)
		}
	}
}

// A card filed on Signal (its last line the admin's) is answered when the
// app opens it, once, and the card says it is being written.
func TestBesprechungAntwortetBeimOeffnen(t *testing.T) {
	_, mit := mitHausmodell(t, `{"antwort":"Was soll auf der Seite stehen?","was":"Eine Seite.","fertig_wenn":"","grenzen":""}`)
	bf, _, h := brettHaus(t, mit)
	code, body := raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"Mit Sternen bitte"}`)
	if code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	bis(t, bf, brettfake.Besprechung, 4)
	_, body = raw(t, h, "GET", "/napi/auftraege/"+brettfake.Besprechung, "devM", "")
	if reply(t, body)["antwortet"] != false {
		t.Errorf("answered, yet it says it writes: %s", body)
	}
	if k := kommentare(bf, brettfake.Besprechung); len(k) != 4 {
		t.Errorf("opening the card asked again: %v", k)
	}
}

// When the household model cannot answer, its line says why, in words,
// with the next step: no model on the box, the GPU held without room for
// it (who and until when), the model silent. The card never waits.
func TestBesprechungSagtWarumNicht(t *testing.T) {
	bf, _, h := brettHaus(t, nil)
	raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"Und?"}`)
	if k := bis(t, bf, brettfake.Besprechung, 4); k[3] != "hausmodell: "+saysHausmodellWeg {
		t.Errorf("no model: %v", k)
	}
	px, mit := mitHausmodell(t, `{}`)
	px.Lease = proxyfake.Lease{State: "ready", Model: "full", Alias: "qwen4-35b-a3b", Holder: "werkstatt"}
	bf, _, h = brettHaus(t, mit)
	raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"Und?"}`)
	if k := bis(t, bf, brettfake.Besprechung, 4); !strings.Contains(k[3], "die Grafikkarte hat jemand anderes (werkstatt)") || !strings.Contains(k[3], "„Los“") {
		t.Errorf("the GPU held: %v", k)
	}
	if len(px.Chats()) != 0 {
		t.Errorf("asked the model while the GPU had no room for it")
	}
	_, mit = mitHausmodell(t, `kein json`)
	bf, _, h = brettHaus(t, mit)
	raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"Und?"}`)
	if k := bis(t, bf, brettfake.Besprechung, 4); k[3] != "hausmodell: "+saysHausmodellStumm {
		t.Errorf("a model that said nothing usable: %v", k)
	}
	if tk := bf.Show(brettfake.Besprechung)["task"].(map[string]any); !strings.HasPrefix(tk["body"].(string), "Was: Ein Weltraumspiel") {
		t.Errorf("a failed answer changed the brief: %v", tk["body"])
	}
}

// „Los“ only from Besprechung, „Anhalten“ only from a card at work or
// asking; the brief only in Besprechung. Each refusal a German sentence.
func TestBesprechungLosAnhaltenBrief(t *testing.T) {
	for _, admin := range []string{"devM", "devP"} {
		bf, _, h := brettHaus(t, nil)
		code, body := raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/brief", admin, `{"was":"Ein Weltraumspiel","fertig_wenn":"es läuft","grenzen":"keine Werbung"}`)
		if b, _ := reply(t, body)["brief"].(map[string]any); code != 200 || b["grenzen"] != "keine Werbung" ||
			bf.Show(brettfake.Besprechung)["task"].(map[string]any)["body"] != "Was: Ein Weltraumspiel\nFertig, wenn: es läuft\nGrenzen: keine Werbung" {
			t.Errorf("%s brief: %d %s", admin, code, body)
		}
		code, body = raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/los", admin, "")
		if r := reply(t, body); code != 200 || r["stand"] != "bereit" || bf.Show(brettfake.Besprechung)["task"].(map[string]any)["status"] != "ready" {
			t.Errorf("%s los: %d %s", admin, code, body)
		}
		for _, p := range []struct{ path, body, satz string }{
			{brettfake.Besprechung + "/los", "", saysNichtInBesprechung},
			{brettfake.Frage + "/los", "", saysNichtInBesprechung},
			{brettfake.Besprechung + "/brief", `{"was":"anders"}`, saysBriefFest},
			{brettfake.Fertig + "/anhalten", "", saysNichtAnzuhalten},
		} {
			if code, body := raw(t, h, "POST", "/napi/auftraege/"+p.path, admin, p.body); code != http.StatusConflict || reply(t, body)["fehler"] != p.satz {
				t.Errorf("%s %s: %d %s", admin, p.path, code, body)
			}
		}
		if st := bf.Show(brettfake.Frage)["task"].(map[string]any)["status"]; st != "blocked" {
			t.Errorf("%s: „Los“ woke a question: %v", admin, st)
		}
		for _, id := range []string{brettfake.Besprechung, brettfake.Frage} { // ready and asking: back into Besprechung
			code, body = raw(t, h, "POST", "/napi/auftraege/"+id+"/anhalten", admin, "")
			if r := reply(t, body); code != 200 || r["stand"] != "besprechung" || bf.Show(id)["task"].(map[string]any)["status"] != "triage" {
				t.Errorf("%s anhalten %s: %d %s", admin, id, code, body)
			}
		}
	}
}

// chatText is the household model's request n: the system line and the talk as it read them.
func chatText(t *testing.T, px *proxyfake.Server, n int) (system, talk string) {
	t.Helper()
	var req struct {
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if c := px.Chats(); len(c) <= n || json.Unmarshal(c[n].Body, &req) != nil || len(req.Messages) != 2 {
		t.Fatalf("no request %d: %d chats", n, len(c))
	}
	json.Unmarshal(req.Messages[0].Content, &system)
	var parts []map[string]any
	json.Unmarshal(req.Messages[1].Content, &parts)
	talk, _ = parts[0]["text"].(string)
	return system, talk
}

// A wish about the house's devices (the field report 2026-12-07: the
// household model asked him for „die genauen Namen der Entitäten“): Homes
// looks them up in HA by the words of his lines and hands the model the
// matching ones, the best first, hidden ones never; the model is told to
// name them and ask „richtig?“, never for their names, to know „wie
// vorher“ as scene.create/scene.turn_on, and to speak plainly; a real
// choice comes back as the app's chips.
func TestBesprechungFindetGeraete(t *testing.T) {
	px, mit := mitHausmodell(t, `{"antwort":"Ich nehme ‚Leselampe‘ (light.leselampe) – und welches Licht im Gästezimmer?","was":"Eine Automation.","fertig_wenn":"","grenzen":"","wahl":["Deckenlicht Gästezimmer","Nachtlicht Gästezimmer"," "]}`)
	bf, fake, h := brettHaus(t, mit)
	fake.SetRegistries([]map[string]any{{"area_id": "gaeste", "name": "Gästezimmer"}, {"area_id": "wohnen", "name": "Wohnzimmer"}}, nil,
		[]map[string]any{{"entity_id": "light.decke_gaeste", "area_id": "gaeste"}, {"entity_id": "light.nacht_gaeste", "area_id": "gaeste"},
			{"entity_id": "light.leselampe", "area_id": "wohnen"}, {"entity_id": "light.versteckt", "area_id": "gaeste", "hidden_by": "user"}})
	fake.Set("light.decke_gaeste", "off", map[string]any{"friendly_name": "Deckenlicht Gästezimmer"})
	fake.Set("light.nacht_gaeste", "off", map[string]any{"friendly_name": "Nachtlicht Gästezimmer"})
	fake.Set("light.leselampe", "on", map[string]any{"friendly_name": "Leselampe"})
	fake.Set("light.versteckt", "off", map[string]any{"friendly_name": "Gästezimmer Diagnose"})
	_, body := raw(t, h, "POST", "/napi/auftraege", "devM", `{"titel":"Automation","text":"Wenn im Gästezimmer das Licht angeht, soll die Leselampe im Wohnzimmer rot werden und danach wieder wie vorher."}`)
	id, _ := reply(t, body)["id"].(string)
	k := bis(t, bf, id, 2)
	system, talk := chatText(t, px, 0)
	for _, want := range []string{"„Deckenlicht Gästezimmer“ (light.decke_gaeste), Gästezimmer", "„Leselampe“ (light.leselampe), Wohnzimmer"} {
		if !strings.Contains(talk, want) {
			t.Errorf("the model was not handed %q:\n%s", want, talk)
		}
	}
	if strings.Contains(talk, "light.versteckt") || strings.Contains(talk, "light.kueche") {
		t.Errorf("a hidden device or one the talk does not name:\n%s", talk)
	}
	if i, j := strings.Index(talk, "light.decke_gaeste"), strings.Index(talk, "light.leselampe"); i < 0 || j < 0 || i > j {
		t.Errorf("the device named by its own name and room first:\n%s", talk)
	}
	for _, want := range []string{"frag ihn nie nach ihren Namen", "scene.create", "scene.turn_on", "nicht Entität", "mit du"} {
		if !strings.Contains(system, want) {
			t.Errorf("the system line lacks %q", want)
		}
	}
	if k[1] != `hausmodell: Ich nehme ‚Leselampe‘ (light.leselampe) – und welches Licht im Gästezimmer?`+"\n"+`wahl: ["Deckenlicht Gästezimmer","Nachtlicht Gästezimmer"]` {
		t.Errorf("the line with its chips: %q", k[1])
	}
	_, body = raw(t, h, "GET", "/napi/auftraege/"+id, "devM", "")
	_, v := verlauf(t, body)
	if w, _ := v[1]["wahl"].([]any); len(w) != 2 || v[1]["text"] != "Ich nehme ‚Leselampe‘ (light.leselampe) – und welches Licht im Gästezimmer?" {
		t.Errorf("the chips in the app's words: %v", v[1])
	}
}

// A wish that names no device hands the model no list, and one chip alone is no choice.
func TestBesprechungOhneGeraete(t *testing.T) {
	px, mit := mitHausmodell(t, `{"antwort":"Für wen ist die Seite?","was":"Eine Seite.","fertig_wenn":"","grenzen":"","wahl":["Nur für uns"]}`)
	bf, _, h := brettHaus(t, mit)
	_, body := raw(t, h, "POST", "/napi/auftraege", "devM", `{"titel":"Seite","text":"Eine Seite mit den Abfuhrterminen"}`)
	id, _ := reply(t, body)["id"].(string)
	if k := bis(t, bf, id, 2); k[1] != "hausmodell: Für wen ist die Seite?" {
		t.Errorf("one chip is no choice: %q", k[1])
	}
	if _, talk := chatText(t, px, 0); strings.Contains(talk, "Geräte im Haus") {
		t.Errorf("a list without a device named:\n%s", talk)
	}
}

// A line he writes while the answer is being written (the field report
// 2026-12-07) is not left unanswered: that answer is dropped and the talk
// asked again with his new line, and only that answer lands on the card.
func TestBesprechungZeileWaehrendDerAntwort(t *testing.T) {
	px, mit := mitHausmodell(t, `{"antwort":"Mit welchem Kalender?","was":"Eine Seite.","fertig_wenn":"","grenzen":""}`)
	px.Hang = 300 * time.Millisecond
	bf, _, h := brettHaus(t, mit)
	_, body := raw(t, h, "POST", "/napi/auftraege", "devM", `{"titel":"Seite","text":"Eine Seite"}`)
	id, _ := reply(t, body)["id"].(string)
	for range 100 { // the first question is with the model
		if len(px.Chats()) == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	code, body := raw(t, h, "POST", "/napi/auftraege/"+id+"/nachricht", "devM", `{"text":"Und mit Kalender"}`)
	if code != 200 || reply(t, body)["antwortet"] != true {
		t.Fatalf("his second line: %d %s", code, body)
	}
	bis(t, bf, id, 3)
	time.Sleep(400 * time.Millisecond) // no second answer follows
	if k := kommentare(bf, id); len(k) != 3 || k[1] != "du: Und mit Kalender" || k[2] != "hausmodell: Mit welchem Kalender?" {
		t.Errorf("the card: %v", k)
	}
	if _, talk := chatText(t, px, len(px.Chats())-1); !strings.Contains(talk, "Und mit Kalender") {
		t.Errorf("the answer that landed did not read his second line:\n%s", talk)
	}
}

// Teilen → Homes (owner 2026-12-08): a new card filed still has its brief
// and no line, so nothing answers before the page is on it; the page goes
// on as a file, then the app's line, which the household model answers
// with the page's words at hand. A share onto a blocked card resumes it.
func TestBesprechungTeilenStill(t *testing.T) {
	px, mit := mitHausmodell(t, `{"antwort":"Ich habe das Inserat gelesen. Soll ich es mit ähnlichen vergleichen?","was":"Den Wagen bewerten.","fertig_wenn":"","grenzen":""}`)
	bf, _, h := brettHaus(t, mit)
	code, body := raw(t, h, "POST", "/napi/auftraege", "devM", `{"titel":"BMW 320d Touring","text":"Inserat von mobile.de geteilt: BMW 320d Touring","still":true}`)
	id, _ := reply(t, body)["id"].(string)
	if code != 200 || id == "" {
		t.Fatalf("still: %d %s", code, body)
	}
	time.Sleep(50 * time.Millisecond) // an answer would have started by now
	tk := bf.Show(id)["task"].(map[string]any)
	if c := kommentare(bf, id); len(c) != 0 || tk["status"] != "triage" || tk["body"] != "Was: Inserat von mobile.de geteilt: BMW 320d Touring" || len(px.Chats()) != 0 {
		t.Fatalf("a still card spoke or was answered: %v %v, %d chats", c, tk, len(px.Chats()))
	}
	seite := "# BMW 320d Touring\n\nKilometerstand: 87.000 km\n"
	if code, body := anhangHoch(t, h, "/napi/auftraege/"+id+"/anhang", "seite.md", "text/markdown", []byte(seite)); code != 200 {
		t.Fatalf("the page: %d %s", code, body)
	}
	code, body = raw(t, h, "POST", "/napi/auftraege/"+id+"/nachricht", "devM", `{"text":"Inserat von mobile.de geteilt: BMW 320d Touring"}`)
	if r := reply(t, body); code != 200 || r["antwortet"] != true {
		t.Fatalf("the line: %d %s", code, body)
	}
	if k := bis(t, bf, id, 2); k[1] != "hausmodell: Ich habe das Inserat gelesen. Soll ich es mit ähnlichen vergleichen?" {
		t.Errorf("the answer: %v", k)
	}
	if chats := px.Chats(); len(chats) != 1 || !strings.Contains(string(chats[0].Body), "87.000 km") {
		t.Errorf("the household model did not read the page once: %d chats", len(chats))
	}
	// the comparison: the next page onto a card that is blocked resumes it
	if code, _ := anhangHoch(t, h, "/napi/auftraege/"+brettfake.Gescheitert+"/anhang", "seite.md", "text/markdown", []byte(seite)); code != 200 {
		t.Fatalf("the page onto the blocked card: %d", code)
	}
	code, body = raw(t, h, "POST", "/napi/auftraege/"+brettfake.Gescheitert+"/nachricht", "devM", `{"text":"Inserat von mobile.de geteilt: Audi A4 Avant"}`)
	if r := reply(t, body); code != 200 || r["geweckt"] != true || bf.Show(brettfake.Gescheitert)["task"].(map[string]any)["status"] != "ready" {
		t.Errorf("a share did not resume the blocked card: %d %s", code, body)
	}
}
