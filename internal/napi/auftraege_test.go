package napi

import (
	"bytes"
	"encoding/binary"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
	"github.com/mdopp/homes/internal/modul"
)

// laib ADR 0038 §4, the app's Aufträge: dev1 anna (another person), devM
// michael (the owner, an admin), devP petra (an admin who is not the owner).
func brett(t *testing.T, tune func(*Config)) (*laibfake.Laib, *hafake.HA, http.Handler) {
	t.Helper()
	lf := laibfake.New()
	srv := lf.Server()
	t.Cleanup(srv.Close)
	lf.Karte(map[string]any{"id": "t_1", "titel": "Weltraumspiel", "stand": "rueckfrage", "art": "auftrag", "arbeiter": "qwen",
		"aktualisiert": "2026-12-04T10:00:00Z", "kontext": map[string]any{"benutzt": 12000, "fenster": 32000, "verdichtet_um": nil}, "link": nil},
		map[string]any{"von": "arbeiter", "name": "Qwen 4", "zeit": "2026-12-04T10:00:00Z", "text": "Welche Farbe?", "anhaenge": []any{}, "wahl": []string{"Blau", "Rot"}})
	q := &einrichten.Quellen{Admins: einrichten.OpenAdmins(t.TempDir())}
	q.SahAdmin("michael", true)
	q.SahAdmin("petra", true)
	q.SahAdmin("anna", false)
	fake, h := houseWith(t, func(c *Config) {
		c.Laib = &laib.Client{URL: srv.URL, Token: "homes"}
		c.Einrichtung = q
		c.STT = ha.STT{Provider: "stt.faster_whisper"}
		c.Whoami = func(b string) (string, bool) {
			p, ok := map[string]string{"dev1": "anna", "devM": "michael", "devP": "petra"}[b]
			return p, ok
		}
		c.Validate = StaticValidator([]string{"dev1", "devM", "devP"})
		if tune != nil {
			tune(c)
		}
	})
	return lf, fake, h
}

var auftragWege = []struct{ method, path, body string }{
	{"GET", "/napi/auftraege", ""},
	{"POST", "/napi/auftraege", `{"titel":"Neu","text":"x"}`},
	{"GET", "/napi/auftraege/t_1", ""},
	{"POST", "/napi/auftraege/t_1/nachricht", `{"text":"Blau bitte"}`},
	{"POST", "/napi/auftraege/t_1/anhang", ""},
	{"GET", "/napi/auftraege/t_1/anhang/a1", ""},
	{"POST", "/napi/auftraege/t_1/arbeiter", `{"auf":"claude"}`},
	{"POST", "/napi/auftraege/diktat", ""},
}

// Per viewer: another person gets 403 in words on every path and Laib is
// never asked; a stranger's device 401.
func TestAuftraegeOnlyForAdmins(t *testing.T) {
	lf, _, h := brett(t, nil)
	for _, p := range auftragWege {
		if code, body := raw(t, h, p.method, p.path, "dev1", p.body); code != http.StatusForbidden || reply(t, body)["fehler"] != saysNurAdmins {
			t.Errorf("anna %s %s: %d %s", p.method, p.path, code, body)
		}
		if code, _ := raw(t, h, p.method, p.path, "", p.body); code != http.StatusUnauthorized {
			t.Errorf("no device %s %s: %d", p.method, p.path, code)
		}
	}
	if n := len(lf.Auftraege()); n != 0 {
		t.Errorf("laib_auftrag was called %d times for a non-admin", n)
	}
}

// The owner and another admin see the board as the door gives it: the
// list, a card with its thread and choices; a message, a choice, a new card.
func TestAuftraegePassTheBoardThrough(t *testing.T) {
	for _, admin := range []string{"devM", "devP"} {
		lf, _, h := brett(t, nil)
		code, body := raw(t, h, "GET", "/napi/auftraege", admin, "")
		if code != 200 || !strings.Contains(body, `"titel":"Weltraumspiel"`) || !strings.Contains(body, `"kontext":{"benutzt":12000,"fenster":32000,"verdichtet_um":null}`) {
			t.Fatalf("%s liste: %d %s", admin, code, body)
		}
		code, body = raw(t, h, "GET", "/napi/auftraege/t_1", admin, "")
		if code != 200 || !strings.Contains(body, `"wahl":["Blau","Rot"]`) || !strings.Contains(body, `"verlauf":[`) {
			t.Fatalf("%s zeige: %d %s", admin, code, body)
		}
		if code, body = raw(t, h, "POST", "/napi/auftraege/t_1/nachricht", admin, `{"wahl":"Blau"}`); code != 200 {
			t.Fatalf("%s wahl: %d %s", admin, code, body)
		}
		if code, body = raw(t, h, "POST", "/napi/auftraege/t_1/nachricht", admin, `{"text":"Und schnell"}`); code != 200 {
			t.Fatalf("%s text: %d %s", admin, code, body)
		}
		if code, body = raw(t, h, "POST", "/napi/auftraege", admin, `{"titel":"Druckerseite","text":"Eine Seite für den Drucker"}`); code != 200 || !strings.Contains(body, `"id":"t_101"`) {
			t.Fatalf("%s neu: %d %s", admin, code, body)
		}
		calls := lf.Auftraege()
		want := []string{"liste", "zeige", "antworte", "schreibe", "neu"}
		for i, c := range calls {
			if c["action"] != want[i] {
				t.Errorf("%s call %d: %v, want %s", admin, i, c, want[i])
			}
		}
		if calls[2]["wahl"] != "Blau" || calls[3]["text"] != "Und schnell" || calls[4]["titel"] != "Druckerseite" {
			t.Errorf("%s: the calls' fields: %v", admin, calls)
		}
	}
}

// Nothing empty goes to the board; a worker is qwen or claude, and the
// board's answer says the effect.
func TestAuftraegeRefuseInWords(t *testing.T) {
	lf, _, h := brett(t, nil)
	for _, p := range []struct{ method, path, body string }{
		{"POST", "/napi/auftraege", `{"titel":" ","text":"x"}`},
		{"POST", "/napi/auftraege", `kein json`},
		{"POST", "/napi/auftraege/t_1/nachricht", `{"text":"  "}`},
		{"POST", "/napi/auftraege/t_1/arbeiter", `{"auf":"gpt"}`},
	} {
		if code, body := raw(t, h, p.method, p.path, "devM", p.body); code != http.StatusBadRequest || reply(t, body)["fehler"] == "" {
			t.Errorf("%s %s %s: %d %s", p.method, p.path, p.body, code, body)
		}
	}
	if n := len(lf.Auftraege()); n != 0 {
		t.Errorf("an empty call reached the board: %v", lf.Auftraege())
	}
	code, body := raw(t, h, "POST", "/napi/auftraege/t_1/arbeiter", "devM", `{"auf":"claude"}`)
	if code != 200 || reply(t, body)["wirkung"] != "Claude: die Aufgabe verlässt das Haus." {
		t.Fatalf("arbeiter: %d %s", code, body)
	}
	code, body = raw(t, h, "GET", "/napi/auftraege/t_9", "devM", "")
	if code != http.StatusUnprocessableEntity || !strings.Contains(reply(t, body)["fehler"].(string), "gibt es nicht") {
		t.Fatalf("the board's refusal: %d %s", code, body)
	}
}

// A Laib without the board, one that refuses, one that does not answer,
// one too slow: each a sentence, never a raw error.
func TestAuftraegeFailInWords(t *testing.T) {
	lf, _, h := brett(t, nil)
	lf.OhneBrett = true
	if code, body := raw(t, h, "GET", "/napi/auftraege", "devM", ""); code != http.StatusServiceUnavailable || reply(t, body)["fehler"] != saysKeinBrett {
		t.Errorf("no board: %d %s", code, body)
	}
	lf.OhneBrett, lf.Kaputt = false, true
	if code, body := raw(t, h, "GET", "/napi/auftraege", "devM", ""); code != http.StatusUnprocessableEntity || !strings.Contains(body, "antwortet gerade nicht") {
		t.Errorf("board down: %d %s", code, body)
	}
	_, _, h = brett(t, func(c *Config) { c.Laib = &laib.Client{URL: "http://127.0.0.1:1", Token: "homes"} })
	if code, body := raw(t, h, "GET", "/napi/auftraege", "devM", ""); code != http.StatusBadGateway || reply(t, body)["fehler"] != saysBrettWeg {
		t.Errorf("laib away: %d %s", code, body)
	}
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(300 * time.Millisecond) }))
	t.Cleanup(slow.Close)
	old := auftragWait
	auftragWait = 50 * time.Millisecond
	t.Cleanup(func() { auftragWait = old })
	_, _, h = brett(t, func(c *Config) { c.Laib = &laib.Client{URL: slow.URL, Token: "homes"} })
	if code, body := raw(t, h, "GET", "/napi/auftraege", "devM", ""); code != http.StatusGatewayTimeout || reply(t, body)["fehler"] != saysBrettLangsam {
		t.Errorf("laib slow: %d %s", code, body)
	}
}

// An attachment goes onto the card as the file was, and comes back as the
// board holds it, its type kept (an SVG stays an SVG).
func TestAuftraegeAttachments(t *testing.T) {
	lf, _, h := brett(t, nil)
	svg := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="4" height="4"/></svg>`
	code, body := anhangHoch(t, h, "/napi/auftraege/t_1/anhang", "skizze.svg", "image/svg+xml", []byte(svg))
	if code != 200 || reply(t, body)["id"] != "a1" {
		t.Fatalf("haenge-an: %d %s", code, body)
	}
	if c := lf.Auftraege()[0]; c["name"] != "skizze.svg" || c["typ"] != "image/svg+xml" {
		t.Errorf("haenge-an's fields: %v", c)
	}
	req := httptest.NewRequest("GET", "/napi/auftraege/t_1/anhang/a1", nil)
	req.Header.Set("Authorization", "Bearer devM")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Body.String() != svg || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("anhang: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
	if code, body := anhangHoch(t, h, "/napi/auftraege/t_1/anhang", "", "", nil); code != http.StatusBadRequest || reply(t, body)["fehler"] != saysAnhangFehlt {
		t.Errorf("no file: %d %s", code, body)
	}
	if code, body := anhangHoch(t, h, "/napi/auftraege/t_1/anhang", "gross.bin", "application/octet-stream", make([]byte, maxAnhang+1)); code != http.StatusRequestEntityTooLarge || reply(t, body)["fehler"] != saysAnhangZuGross {
		t.Errorf("too big: %d %s", code, body)
	}
}

func anhangHoch(t *testing.T, h http.Handler, path, name, typ string, data []byte) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if name != "" {
		hdr := map[string][]string{"Content-Disposition": {`form-data; name="datei"; filename="` + name + `"`}, "Content-Type": {typ}}
		part, _ := mw.CreatePart(hdr)
		part.Write(data)
	}
	mw.Close()
	req := httptest.NewRequest("POST", path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer devM")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

// wavOf is a recording as the app makes it: 16 kHz, 16 bit, mono.
func wavOf(samples int) []byte {
	b := make([]byte, 44+samples*2)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+samples*2))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], 16000)
	binary.LittleEndian.PutUint32(b[28:], 32000)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(samples*2))
	return b
}

// The dictation: Whisper on the box through HA, the words back; nothing
// heard, an unreadable recording, no speech-to-text: each a sentence.
func TestAuftraegeDiktat(t *testing.T) {
	lf, fake, h := brett(t, nil)
	fake.SetSTT("stt.faster_whisper", "Mach den Hintergrund blau")
	code, body := raw(t, h, "POST", "/napi/auftraege/diktat", "devP", string(wavOf(1600)))
	if code != 200 || reply(t, body)["text"] != "Mach den Hintergrund blau" {
		t.Fatalf("diktat: %d %s", code, body)
	}
	if heard := fake.Heard(); len(heard) != 1 || !strings.Contains(heard[0].Content, "sample_rate=16000") || !strings.Contains(heard[0].Content, "language=de") {
		t.Errorf("what HA heard: %+v", heard)
	}
	if code, body = raw(t, h, "POST", "/napi/auftraege/diktat", "devM", "kein wav"); code != http.StatusBadRequest || reply(t, body)["fehler"] != saysDiktatUnlesbar {
		t.Errorf("not a WAV: %d %s", code, body)
	}
	fake.SetSTT("stt.faster_whisper", "")
	if code, body = raw(t, h, "POST", "/napi/auftraege/diktat", "devM", string(wavOf(1600))); code != http.StatusUnprocessableEntity || reply(t, body)["fehler"] != saysDiktatLeer {
		t.Errorf("nothing heard: %d %s", code, body)
	}
	if len(lf.Auftraege()) != 0 {
		t.Error("the dictation went to the board")
	}
	_, _, h = brett(t, func(c *Config) { c.STT = ha.STT{} })
	if code, body = raw(t, h, "POST", "/napi/auftraege/diktat", "devM", string(wavOf(1600))); code != http.StatusServiceUnavailable || reply(t, body)["fehler"] != saysKeinDiktat {
		t.Errorf("no speech-to-text: %d %s", code, body)
	}
}

// /napi/kann offers the Aufträge to an admin's device only; switched off,
// to nobody, and the paths are the surface's 404.
func TestAuftraegeInKannPerViewer(t *testing.T) {
	for _, aus := range []bool{false, true} {
		_, _, h := brett(t, func(c *Config) { c.Module = kannListe(t); c.OhneAuftraege = aus })
		for dev, want := range map[string]bool{"devM": !aus, "devP": !aus, "dev1": false} {
			_, body := raw(t, h, "GET", "/napi/kann", dev, "")
			if got := strings.Contains(body, `"mehr":["auftraege"]}}`); got != want {
				t.Errorf("aus %v, %s: auftraege offered %v: %s", aus, dev, got, body)
			}
		}
		if code, _ := raw(t, h, "GET", "/napi/auftraege", "devM", ""); aus && code != http.StatusNotFound {
			t.Errorf("off: %d", code)
		}
	}
}

func kannListe(t *testing.T) *modul.Liste {
	t.Helper()
	l, err := modul.Bauen([]modul.Modul{{Name: "auftraege", Titel: "Aufträge", Admins: true}})
	if err != nil {
		t.Fatal(err)
	}
	return l
}
