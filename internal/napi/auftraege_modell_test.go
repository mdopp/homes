package napi

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/judge/proxyfake"
)

// laib ADR 0038, amendment 2026-12-05: a card works on any model the box's
// llama lists, or on Claude. The list is llama's own (proxyfake serves what
// laib-lease answers with laib's presets.json); Homes says each one's
// effect and passes the switch to the door, which checks it again.
func modellHaus(t *testing.T) (*brettfake.Brett, *proxyfake.Server, http.Handler) {
	t.Helper()
	px := proxyfake.New("qwen3.6-35b-a3b")
	t.Cleanup(px.Close)
	bf, _, h := brettHaus(t, func(c *Config) { c.Katalog = &judge.Katalog{URL: px.Base()} })
	return bf, px, h
}

func modellWahlen(t *testing.T, body string) ([]modellWahl, *string) {
	t.Helper()
	var out struct {
		Modelle []modellWahl
		Hinweis *string
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("not the models: %s", body)
	}
	return out.Modelle, out.Hinweis
}

// Per viewer: both admins (the owner, and petra, an admin who is not the
// owner) get every model llama lists that can work a card, in its order,
// then Claude, each with its line; Gemma 4 E4B (32k, below a worker's 64k)
// is not offered (laib Ablauf L-158); anna's 403 is TestAuftraegeOnlyForAdmins'.
func TestAuftraegeModelle(t *testing.T) {
	for _, admin := range []string{"devM", "devP"} {
		_, _, h := modellHaus(t)
		code, body := raw(t, h, "GET", "/napi/auftraege/modelle", admin, "")
		if code != 200 {
			t.Fatalf("%s: %d %s", admin, code, body)
		}
		ms, hinweis := modellWahlen(t, body)
		var ids []string
		for _, m := range ms {
			ids = append(ids, m.ID)
		}
		if strings.Join(ids, ",") != "qwen3.6-35b-a3b,gemma-4-12b,qwen3.8-27b,qwen4-35b-a3b,claude" || hinweis != nil {
			t.Fatalf("%s: %v %v", admin, ids, hinweis)
		}
		want := map[string]modellWahl{
			"qwen3.6-35b-a3b": {Name: "Qwen 3.6", Zeile: "131k Kontext · das Hausmodell, teilt die Grafikkarte mit der Sprache", Box: true},
			"gemma-4-12b":     {Name: "Gemma 4 12B", Zeile: "131k Kontext · teilt die Grafikkarte mit der Sprache", Box: true},
			"qwen3.8-27b":     {Name: "Qwen 3.8 27B", Zeile: "82k Kontext · belegt die Grafikkarte allein — Sprache solange langsamer", Box: true},
			"qwen4-35b-a3b":   {Name: "Qwen 4", Zeile: "98k Kontext · belegt die Grafikkarte allein — Sprache solange langsamer", Box: true},
			"claude":          {Name: "Claude", Zeile: "Verlässt das Haus · über das Abo bei Anthropic"},
		}
		for _, m := range ms {
			w, ok := want[m.ID]
			if ok && (m.Name != w.Name || m.Zeile != w.Zeile || m.Box != w.Box) {
				t.Errorf("%s %s: %+v", admin, m.ID, m)
			}
		}
		if q4 := ms[3]; q4.Fenster == nil || *q4.Fenster != 98304 || q4.Label != "Qwen 4 35B-A3B (Test)" {
			t.Errorf("qwen4's window or label: %+v", q4)
		}
	}
}

// llama silent, or no model role: Claude only, and the sheet says why.
func TestAuftraegeModelleOhneLlama(t *testing.T) {
	_, px, h := modellHaus(t)
	px.Modelle = nil
	_, body := raw(t, h, "GET", "/napi/auftraege/modelle", "devM", "")
	ms, hinweis := modellWahlen(t, body)
	if len(ms) != 1 || ms[0].ID != "claude" || hinweis == nil || *hinweis != saysModelleWeg {
		t.Errorf("%s", body)
	}
	_, _, ohne := brettHaus(t, nil)
	_, body = raw(t, ohne, "GET", "/napi/auftraege/modelle", "devM", "")
	if ms, hinweis := modellWahlen(t, body); len(ms) != 1 || hinweis == nil {
		t.Errorf("without HOMES_LLM_URL: %s", body)
	}
	code, body := raw(t, h, "POST", "/napi/auftraege/"+brettfake.Frage+"/modell", "devM", `{"modell":"qwen4-35b-a3b"}`)
	if code != http.StatusServiceUnavailable || reply(t, body)["fehler"] != saysModelleWeg {
		t.Errorf("a box model while llama is silent: %d %s", code, body)
	}
	if code, _ := raw(t, h, "POST", "/napi/auftraege/"+brettfake.Frage+"/modell", "devM", `{"modell":"claude"}`); code != 200 {
		t.Errorf("Claude needs no llama: %d", code)
	}
}

// The switch: done in place with what it means; the card then names it.
func TestAuftraegeModellWechseln(t *testing.T) {
	for _, admin := range []string{"devM", "devP"} {
		bf, _, h := modellHaus(t)
		code, body := raw(t, h, "POST", "/napi/auftraege/"+brettfake.Frage+"/modell", admin, `{"modell":"qwen3.8-27b"}`)
		r := reply(t, body)
		if code != 200 || r["modell"] != "qwen3.8-27b" || r["modell_name"] != "Qwen 3.8 27B" || r["arbeiter"] != "qwen" ||
			r["message"] != "Qwen 3.8 27B arbeitet jetzt daran, auf der Box: belegt die Grafikkarte allein — Sprache solange langsamer." {
			t.Fatalf("%s: %d %s", admin, code, body)
		}
		if got := bf.Show(brettfake.Frage)["task"].(map[string]any)["model_override"]; got != "qwen3.8-27b" {
			t.Errorf("the board's card: %v", got)
		}
		_, body = raw(t, h, "GET", "/napi/auftraege/"+brettfake.Frage, admin, "")
		if k := reply(t, body); k["modell"] != "qwen3.8-27b" || k["modell_name"] != "Qwen 3.8 27B" {
			t.Errorf("the card: %v %v", k["modell"], k["modell_name"])
		}
		_, body = raw(t, h, "POST", "/napi/auftraege/"+brettfake.Frage+"/modell", admin, `{"modell":"claude"}`)
		if r := reply(t, body); r["arbeiter"] != "claude" || r["modell_name"] != "Claude" || !strings.Contains(r["message"].(string), "verlässt das Haus") {
			t.Errorf("to Claude: %s", body)
		}
		_, body = raw(t, h, "GET", "/napi/auftraege", admin, "")
		if k := karten(t, body)[brettfake.Frage]; k["modell"] != "claude" || k["modell_name"] != "Claude" {
			t.Errorf("the list: %v", k)
		}
		if !slices.ContainsFunc(bf.Anfragen(), func(a string) bool { return strings.HasPrefix(a, "PATCH ") }) {
			t.Errorf("the door was not asked: %v", bf.Anfragen())
		}
	}
}

// A model llama does not list is refused in words before the door; one the
// door refuses (llama's list changed between) in the same words; nothing changes.
func TestAuftraegeModellUnbekannt(t *testing.T) {
	bf, _, h := modellHaus(t)
	for _, body := range []string{`{"modell":"gpt-5"}`, `{"modell":"qwen"}`, `{"modell":""}`, `{}`} {
		code, out := raw(t, h, "POST", "/napi/auftraege/"+brettfake.Frage+"/modell", "devM", body)
		if code != http.StatusBadRequest || reply(t, out)["fehler"] == nil {
			t.Errorf("%s: %d %s", body, code, out)
		}
	}
	if slices.ContainsFunc(bf.Anfragen(), func(a string) bool { return strings.HasPrefix(a, "PATCH ") }) {
		t.Errorf("the door was asked for a model llama does not list: %v", bf.Anfragen())
	}
	bf.Modelle = []string{"qwen3.6-35b-a3b"} // the door's look at llama is newer
	code, out := raw(t, h, "POST", "/napi/auftraege/"+brettfake.Frage+"/modell", "devM", `{"modell":"qwen4-35b-a3b"}`)
	if code != http.StatusBadRequest || reply(t, out)["fehler"] != saysModellUnbek {
		t.Errorf("the door's refusal: %d %s", code, out)
	}
	if got := bf.Show(brettfake.Frage)["task"].(map[string]any)["model_override"]; got != nil {
		t.Errorf("a refused model is on the card: %v", got)
	}
}

// A model whose window a worker refuses (Gemma 4 E4B, 32k; field bug
// 2026-12-08) is refused in words before the door, saying why; the card
// keeps its model. Ablauf L-158
func TestAuftraegeModellZuKlein(t *testing.T) {
	bf, _, h := modellHaus(t)
	code, out := raw(t, h, "POST", "/napi/auftraege/"+brettfake.Frage+"/modell", "devM", `{"modell":"gemma-4-e4b"}`)
	want := "Gemma 4 E4B kann keine Aufträge bearbeiten – sein Gedächtnis ist zu klein (33k, ein Auftrag braucht 64k). Wähl ein anderes Modell oder Claude."
	if code != http.StatusBadRequest || reply(t, out)["fehler"] != want {
		t.Errorf("%d %s", code, out)
	}
	if slices.ContainsFunc(bf.Anfragen(), func(a string) bool { return strings.HasPrefix(a, "PATCH ") }) {
		t.Errorf("the door was asked for a model a worker cannot run: %v", bf.Anfragen())
	}
}
