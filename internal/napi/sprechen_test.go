package napi

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/bote/botefake"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// sprechenHaus is a box with the Bote and Whisper; dev1 is anna's phone.
func sprechenHaus(t *testing.T, tune func(*Config)) (*botefake.Server, *hafake.HA, http.Handler) {
	t.Helper()
	bf := botefake.New("k-bote")
	t.Cleanup(bf.Close)
	fake, h := houseWith(t, func(c *Config) {
		c.Bote = &bote.Client{URL: bf.Base(), Key: bf.Key}
		c.STT = ha.STT{Provider: "stt.faster_whisper"}
		c.Whoami = func(b string) (string, bool) { return map[string]string{"dev1": "anna"}[b], b == "dev1" }
		if tune != nil {
			tune(c)
		}
	})
	return bf, fake, h
}

// The tile's sentence goes to the Bote as the phone's person; the reply
// comes back as it was written (Markdown), its choices taken off its last
// line; counted, never what was said.
func TestSprechenAntwort(t *testing.T) {
	bf, _, h := sprechenHaus(t, nil)
	bf.Reply = "**Das Licht** ist an.\n- Flur\n- Küche\n\nSoll ich mehr einschalten?\nwahl: [\"Ja, alle\", \"Nein\"]"
	code, body := raw(t, h, "POST", "/napi/sprechen", "dev1", `{"text":"Mach das Licht an"}`)
	r := reply(t, body)
	if code != 200 || r["antwort"] != "**Das Licht** ist an.\n- Flur\n- Küche\n\nSoll ich mehr einschalten?" || r["hinweis"] != nil {
		t.Fatalf("the reply: %d %s", code, body)
	}
	if w, _ := r["wahl"].([]any); len(w) != 2 || w[0] != "Ja, alle" || w[1] != "Nein" {
		t.Errorf("the choices: %v", r["wahl"])
	}
	seen := bf.Seen()
	if len(seen) != 1 || !strings.Contains(string(seen[0].Body), "Mach das Licht an") || !strings.Contains(seen[0].SessionKey, "anna") {
		t.Errorf("what the Bote got: %+v", seen)
	}
	bf.Reply = "Erledigt."
	if _, body = raw(t, h, "POST", "/napi/sprechen", "dev1", `{"text":"Danke"}`); reply(t, body)["wahl"] != nil {
		t.Errorf("a reply without choices: %s", body)
	}
}

// Every way it ends without a reply is a sentence: nothing typed, too
// long, the Bote silent, its first word too late; a reply that broke off
// is shown with Homes' line.
func TestSprechenFehler(t *testing.T) {
	bf, _, h := sprechenHaus(t, nil)
	for _, c := range []struct{ body, want string }{
		{`{"text":"  "}`, saysSprechenLeer},
		{`kein json`, saysSprechenLeer},
		{`{"text":"` + strings.Repeat("a", 1001) + `"}`, saysSprechenLang},
	} {
		if code, body := raw(t, h, "POST", "/napi/sprechen", "dev1", c.body); code != http.StatusBadRequest || reply(t, body)["fehler"] != c.want {
			t.Errorf("%.20s: %d %s", c.body, code, body)
		}
	}
	if len(bf.Seen()) != 0 {
		t.Errorf("a refused sentence went to the Bote")
	}
	bf.Status = http.StatusBadGateway
	if code, body := raw(t, h, "POST", "/napi/sprechen", "dev1", `{"text":"Hallo"}`); code != http.StatusServiceUnavailable || reply(t, body)["fehler"] != assistent.Stumm(assistent.Name()) {
		t.Errorf("the Bote silent: %d %s", code, body)
	}
	bf.Status = 0
	wait := sprechenWait
	sprechenWait = 100 * time.Millisecond
	t.Cleanup(func() { sprechenWait = wait })
	bf.Hang = time.Second
	if code, body := raw(t, h, "POST", "/napi/sprechen", "dev1", `{"text":"Hallo"}`); code != http.StatusGatewayTimeout || reply(t, body)["fehler"] != assistent.Langsam(assistent.Name()) {
		t.Errorf("no first word in time: %d %s", code, body)
	}
	bf.Hang = 0
	turn := sprechenTurn
	sprechenWait, sprechenTurn = time.Second, 150*time.Millisecond
	t.Cleanup(func() { sprechenTurn = turn })
	bf.Reply, bf.Gap = "eins zwei drei vier fünf sechs", 60*time.Millisecond
	code, body := raw(t, h, "POST", "/napi/sprechen", "dev1", `{"text":"Zähl"}`)
	if r := reply(t, body); code != 200 || !strings.HasPrefix(r["antwort"].(string), "eins") || r["hinweis"] != assistent.Abgebrochen(assistent.Name()) {
		t.Errorf("a reply that broke off: %d %s", code, body)
	}
}

// Heard as the Aufträge' dictation hears: the words, or why not.
func TestSprechenHoeren(t *testing.T) {
	bf, fake, h := sprechenHaus(t, nil)
	fake.SetSTT("stt.faster_whisper", "Wie warm ist es")
	if code, body := raw(t, h, "POST", "/napi/sprechen/hoeren", "dev1", string(wavOf(1600))); code != 200 || reply(t, body)["text"] != "Wie warm ist es" {
		t.Fatalf("heard: %d %s", code, body)
	}
	if code, body := raw(t, h, "POST", "/napi/sprechen/hoeren", "dev1", "kein wav"); code != http.StatusBadRequest || reply(t, body)["fehler"] != saysDiktatUnlesbar {
		t.Errorf("not a WAV: %d %s", code, body)
	}
	fake.SetSTT("stt.faster_whisper", "")
	if code, body := raw(t, h, "POST", "/napi/sprechen/hoeren", "dev1", string(wavOf(1600))); code != http.StatusUnprocessableEntity || reply(t, body)["fehler"] != saysDiktatLeer {
		t.Errorf("nothing heard: %d %s", code, body)
	}
	if len(bf.Seen()) != 0 {
		t.Errorf("hearing spoke to the Bote")
	}
	_, _, h = sprechenHaus(t, func(c *Config) { c.STT = ha.STT{} })
	if code, body := raw(t, h, "POST", "/napi/sprechen/hoeren", "dev1", string(wavOf(1600))); code != http.StatusServiceUnavailable || reply(t, body)["fehler"] != saysKeinHoeren {
		t.Errorf("no speech-to-text: %d %s", code, body)
	}
}

// A phone not paired gets nothing; without the Bote (the module off) the
// paths are the surface's 404.
func TestSprechenNurMitBoteUndGekoppelt(t *testing.T) {
	_, _, h := sprechenHaus(t, nil)
	for _, p := range []string{"/napi/sprechen", "/napi/sprechen/hoeren"} {
		if code, _ := raw(t, h, "POST", p, "", `{"text":"x"}`); code != http.StatusUnauthorized {
			t.Errorf("%s unpaired: %d", p, code)
		}
		if code, _ := raw(t, h, "POST", p, "fremd", `{"text":"x"}`); code != http.StatusUnauthorized {
			t.Errorf("%s with a stranger's token: %d", p, code)
		}
	}
	_, _, h = sprechenHaus(t, func(c *Config) { c.Bote = nil })
	for _, p := range []string{"/napi/sprechen", "/napi/sprechen/hoeren"} {
		if code, body := raw(t, h, "POST", p, "dev1", `{"text":"x"}`); code != http.StatusNotFound || !strings.Contains(body, "not_found") {
			t.Errorf("%s without the Bote: %d %s", p, code, body)
		}
	}
	var muster []string
	for _, r := range Gruppen(Config{Bote: &bote.Client{}})["sprechen"] {
		muster = append(muster, r.Muster)
	}
	if !slices.Equal(muster, []string{"POST /napi/sprechen", "POST /napi/sprechen/hoeren"}) {
		t.Errorf("sprechen's group: %v", muster)
	}
}
