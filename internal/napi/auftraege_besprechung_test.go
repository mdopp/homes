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
	px, mit := mitHausmodell(t, `{"antwort":"Gern. Für wen ist die Seite – nur für euch oder öffentlich?","was":"Eine Seite mit dem Druckerstatus.","fertig_wenn":"sie unter apps.example.org/drucker lädt.","grenzen":""}`)
	for _, admin := range []string{"devM", "devP"} {
		bf, _, _, h := brettHaus(t, mit)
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
		code, body = raw(t, h, "GET", "/napi/auftraege/"+id, admin, "")
		var karte map[string]any
		json.Unmarshal([]byte(body), &karte)
		brief, _ := karte["brief"].(map[string]any)
		v, _ := karte["verlauf"].([]any)
		if code != 200 || karte["stand"] != "besprechung" || brief["was"] != "Eine Seite mit dem Druckerstatus." || len(v) != 2 ||
			v[1].(map[string]any)["von"] != "hausmodell" || v[1].(map[string]any)["name"] != "Homes" || karte["antwortet"] != false {
			t.Errorf("%s: the card in the app's words: %d %s", admin, code, body)
		}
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
	bf, _, _, h := brettHaus(t, mit)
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
	bf, _, _, h := brettHaus(t, nil)
	raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"Und?"}`)
	if k := bis(t, bf, brettfake.Besprechung, 4); k[3] != "hausmodell: "+saysHausmodellWeg {
		t.Errorf("no model: %v", k)
	}
	px, mit := mitHausmodell(t, `{}`)
	px.Lease = proxyfake.Lease{State: "ready", Model: "full", Alias: "qwen4-35b-a3b", Holder: "werkstatt"}
	bf, _, _, h = brettHaus(t, mit)
	raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"Und?"}`)
	if k := bis(t, bf, brettfake.Besprechung, 4); !strings.Contains(k[3], "die Grafikkarte hat jemand anderes (werkstatt)") || !strings.Contains(k[3], "„Los“") {
		t.Errorf("the GPU held: %v", k)
	}
	if len(px.Chats()) != 0 {
		t.Errorf("asked the model while the GPU had no room for it")
	}
	_, mit = mitHausmodell(t, `kein json`)
	bf, _, _, h = brettHaus(t, mit)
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
		bf, _, _, h := brettHaus(t, nil)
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
