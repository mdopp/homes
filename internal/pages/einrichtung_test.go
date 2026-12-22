package pages

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/warten"

	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/samba/sambafake"
)

// haus#188 (owner 2026-10-28): what a person sets up once is a task, gone
// once done; Start's row says only that nothing needs a decision (owner
// 2026-12-22), „Für dich“ lists what is open
func TestEinrichtungKommtUndGeht(t *testing.T) {
	fs := sambafake.New(t, map[string]int64{"anna": 0, "ben": 1777777777}, true)
	dc, _ := discogsFake(t) // anna has connected hers
	cfg := StartConfig{Samba: &samba.Dir{Path: fs.Dir}, Discogs: dc}

	_, start := startPage(t, cfg, "family")
	mustContain(t, start, `<span class=naechste>Nichts zu entscheiden</span>`)
	mustNotContain(t, start, "data-anzahl")
	_, body, _ := familyPage(t, FuerDich, cfg, "GET", warten.Pfad, "family")
	mustContain(t, body, "<b>Netzlaufwerk-Passwort festlegen</b>", `<a class=haupt href="/netzlaufwerk">Einrichten</a>`)
	mustNotContain(t, body, "Discogs verbinden", "Stimme") // connected already; nothing trains a wake word any more

	// the password set: nothing open, nothing on Start
	if err := cfg.Samba.Set("anna", "ein-gutes-passwort"); err != nil {
		t.Fatal(err)
	}
	_, start = startPage(t, cfg, "family")
	mustContain(t, start, "Gerade ist nichts für dich zu tun.")

	_, body, _ = familyPage(t, FuerDich, cfg, "GET", warten.Pfad, "family")
	mustContain(t, body, "<h1>Für dich</h1>", "Gerade ist nichts für dich zu tun.")
	mustNotContain(t, body, "<details", "Netzlaufwerk-Passwort")
}

// laib#878: Laib's tasks for the person and the household join „Für
// dich“ (the admins' for admins only, homes#362); one with a Homes page
// leads there, one done together with the Bote has „Gemeinsam mit Ada“, a
// done one is gone
func TestEinrichtungMitLaibsAufgaben(t *testing.T) {
	named(t, "Ada")
	var asked map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params struct {
				Name string         `json:"name"`
				Args map[string]any `json:"arguments"`
			} `json:"params"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		text := "[]"
		if req.Params.Name == "laib_aufgabe" {
			asked = req.Params.Args
			text = `{"offen":4,"faellig":0,"aufgaben":[
 {"id":7,"titel":"Strato-Eintrag für fotos setzen","warum":"Ohne ihn ist Immich von außen nicht erreichbar.","fuer":"person:anna","weg":{"gespraech":true},"fertig_wenn":"route photos"},
 {"id":8,"titel":"Homes-App koppeln","fuer":"alle","weg":{"seite":"/willkommen"}},
 {"id":9,"titel":"RAID prüfen","fuer":"admins"},
 {"id":10,"titel":"Bens Sache","fuer":"person:ben"},
 {"id":11,"titel":"Alte Aufgabe","fuer":"person:anna","erledigt":{"am":"2026-10-27","von":"laib","wie":"Befund weg"}}]}`
		}
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": text}}}})
	}))
	t.Cleanup(srv.Close)
	cfg := StartConfig{Laib: &laib.Client{URL: srv.URL, Token: "t"}, Bote: &bote.Client{}}
	_, body, _ := familyPage(t, Start, cfg, "GET", StartBoxPath, "family") // Start's line, after the page
	if asked["von"] != "anna" || asked["action"] != "list" {
		t.Errorf("laib asked %v", asked)
	}
	mustContain(t, body, `<span class=naechste>Nichts zu entscheiden</span>`)
	mustNotContain(t, body, "RAID prüfen", "Bens Sache", "Alte Aufgabe")
	_, body, _ = familyPage(t, FuerDich, cfg, "GET", warten.Pfad, "family")
	mustContain(t, body, ` id=aufgabe-7><b>Strato-Eintrag für fotos setzen</b>`,
		`<input type=hidden name=nachricht value="Aufgabe #7 mit dir erledigen"><button data-laeuft="Fragt Ada …">Gemeinsam mit Ada</button>`)
	mustNotContain(t, body, "RAID prüfen", "Bens Sache", "Alte Aufgabe")
	_, body, _ = familyPage(t, FuerDich, cfg, "GET", warten.Pfad, "family,admins")
	mustContain(t, body, " id=aufgabe-9><b>RAID prüfen</b>")
	mustNotContain(t, body, "Bens Sache", "Alte Aufgabe")
}

// laib#1168: file-share's check asks Laib for the person's password task
// with the way /netzlaufwerk; Homes has its own from the same status file,
// shown at once: one task per page, never two. Vaultwarden's second factor
// is Laib's alone and leads to the vault's setup page.
func TestEinrichtungOhneDoppeltesPasswort(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		text := `{"offen":2,"faellig":0,"aufgaben":[
 {"id":12,"titel":"Netzlaufwerk-Passwort festlegen","fuer":"person:anna","weg":{"seite":"/netzlaufwerk"},"fertig_wenn":"status netzlaufwerk.anna"},
 {"id":13,"titel":"Zweiten Faktor für deinen Passwort-Tresor einrichten","warum":"Dein Tresor ist bisher nur mit dem Master-Passwort geschützt.","fuer":"person:anna","weg":{"seite":"/einrichten/passwoerter"},"fertig_wenn":"status zweiter-faktor.anna"}]}`
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": text}}}})
	}))
	t.Cleanup(srv.Close)
	fs := sambafake.New(t, map[string]int64{"anna": 0}, true)
	cfg := StartConfig{Laib: &laib.Client{URL: srv.URL, Token: "t"}, Samba: &samba.Dir{Path: fs.Dir}}
	_, body, _ := familyPage(t, FuerDich, cfg, "GET", warten.Pfad, "family")
	if n := strings.Count(body, "<b>Netzlaufwerk-Passwort festlegen</b>"); n != 1 {
		t.Fatalf("the password task %d times:\n%s", n, body)
	}
	mustContain(t, body, "<b>Zweiten Faktor für deinen Passwort-Tresor einrichten</b>", `<a class=haupt href="/einrichten/passwoerter">`)
	cfg.Samba = nil // no network drive in Homes: Laib's task is the one
	_, body, _ = familyPage(t, FuerDich, cfg, "GET", warten.Pfad, "family")
	if n := strings.Count(body, "<b>Netzlaufwerk-Passwort festlegen</b>"); n != 1 {
		t.Fatalf("without Homes' own, Laib's: %d times", n)
	}
}
