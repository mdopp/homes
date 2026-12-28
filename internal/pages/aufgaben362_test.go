package pages

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/plugin"
	"github.com/mdopp/homes/internal/warten"
)

// laib362 is a Laib after laib#1195: the tasks with the keys the box waits
// for, two decisions waiting. old: a Laib before it, no schluessel.
func laib362(t *testing.T, old bool) *laib.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params struct {
				Name string         `json:"name"`
				Args map[string]any `json:"arguments"`
			} `json:"params"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		text := "[]"
		switch req.Params.Name {
		case "laib_aufgabe":
			text = `{"offen":6,"faellig":0,"aufgaben":[
 {"id":20,"titel":"Zweite Festplatte einbauen","warum":"Anleitung: https://laib.box.test/hilfe/platte.","fuer":"admins"},
 {"id":21,"titel":"Post-Passwort eintragen","fuer":"admins","weg":{"schluessel":"WHO_MAIL","link":"https://laib.box.test/schluessel?name=WHO_MAIL"}},
 {"id":22,"titel":"Später erst","fuer":"admins","erinnern":"2099-01-01"},
 {"id":23,"titel":"Für alle","fuer":"alle"},
 {"id":24,"titel":"Bens Sache","fuer":"person:ben","weg":{"seite":"/netzlaufwerk"}},
 {"id":25,"titel":"Discogs-Schlüssel","fuer":"person:ben","weg":{"schluessel":"DISCOGS","link":"https://laib.box.test/schluessel?name=DISCOGS"}}]`
			if !old {
				text += `,"schluessel":[{"name":"WHO_MAIL","dienst":"whoami","label":"Whoami: Post","warum":"Damit whoami Post liest.","link":"https://laib.box.test/schluessel?name=WHO_MAIL","aufgabe":21},
 {"name":"ARCHIV_IMAP","dienst":"archiv-anna","label":"Archiv: Postfach","link":"https://laib.box.test/schluessel?name=ARCHIV_IMAP"}]`
			}
			text += "}"
		case "laib_inbox":
			text = `[{"id":1,"status":"open"},{"id":2,"status":"open"}]`
		}
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": text}}}})
	}))
	t.Cleanup(srv.Close)
	return &laib.Client{URL: srv.URL, Token: "t"}
}

// archiv362 is anna's archive as a plugin (homes ADR 0003): its contract
// at /homes/v1 for her key and her name alone, answer its JSON; old: an
// archive before the contract (404). It counts who asked.
func archiv362(t *testing.T, old bool, answer *string) (plugin.Instance, *int) {
	t.Helper()
	asked := new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == plugin.Path2 { // a contract-1 archive: Homes falls back to v1
			http.NotFound(w, r)
			return
		}
		*asked++
		if old || r.URL.Path != plugin.Path || r.Header.Get(plugin.Header) != "anna-geheim" || r.URL.Query().Get("person") != "anna" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(*answer))
	}))
	t.Cleanup(srv.Close)
	return plugin.Instance{Plugin: "archiv", Person: "anna", URL: srv.URL, Key: "anna-geheim"}, asked
}

// fragen362 is the archive's answer with its vault open: three questions as one row.
const fragen362 = `{"vertrag":1,"name":"Archiv","icon":"archiv","link":"https://archiv.box.test/tresor","aufgaben":[` +
	`{"id":"fragen","titel":"Im Archiv: 3 Fragen offen","warum":"Wer zu wem gehört: dein Archiv fragt nach.","link":"https://archiv.box.test/tresor"}]}`

// cfg362 is a box where anna's and clara's archives are registered;
// clara's does not answer.
func cfg362(t *testing.T, old bool) StartConfig {
	answer := fragen362
	anna, _ := archiv362(t, old, &answer)
	l := laib362(t, old)
	return StartConfig{Laib: l, LaibURL: "https://laib.box.test", PublicURL: "https://www.box.test",
		Wartet:  &warten.Quellen{Laib: l, LaibURL: "https://laib.box.test", HomesURL: "https://www.box.test"},
		Plugins: plugin.Open([]plugin.Instance{anna, {Plugin: "archiv", Person: "clara", URL: "http://127.0.0.1:1", Key: "clara-geheim"}}, "")}
}

// /napi/einrichtung carries the same rows (homes#362): each with its whole
// address, what protects the data, keys and questions before the rest, none urgent; an admin's
// rows for whom Homes saw among the admins, another person's own only.
func TestAppListeIsThePageList(t *testing.T) {
	cfg := cfg362(t, false)
	cfg.Einrichtung = &einrichten.Quellen{Module: modulListe(t), Admins: einrichten.OpenAdmins(t.TempDir())}
	liste := AppListe(cfg)
	names := func(zs []einrichten.Zeile) (out []string) {
		for _, z := range zs {
			out = append(out, z.Name)
		}
		return out
	}
	if got := names(liste(context.Background(), "anna")); strings.Contains(strings.Join(got, " "), "schluessel-WHO_MAIL") {
		t.Fatalf("anna not seen as an admin yet: %v", got)
	}
	familyPageAs(t, Start, cfg, "GET", "/start", "anna", "family,admins") // a page seen with Authelia's admins
	zs := liste(context.Background(), "anna")
	if got := strings.Join(names(zs), " "); got != "aufgabe-20 schluessel-WHO_MAIL schluessel-ARCHIV_IMAP plugin-archiv-fragen aufgabe-23" {
		t.Fatalf("the owner's rows: %s", got)
	}
	if z := zs[1]; !strings.HasPrefix(z.Link, "https://laib.box.test/schluessel?name=WHO_MAIL") || !z.Vorn || z.Titel != "Whoami: Post" {
		t.Errorf("%+v", z)
	}
	if z := zs[4]; z.Link != "https://www.box.test/fuer-dich#aufgabe-23" || z.Vorn {
		t.Errorf("%+v", z)
	}
	for _, z := range zs { // orange is what waits for a decision, never one of these (owner 2026-12-22)
		if z.Dringend {
			t.Errorf("%s: dringend", z.Name)
		}
	}
	if got := strings.Join(names(liste(context.Background(), "ben")), " "); got != "aufgabe-25 aufgabe-23 aufgabe-24" {
		t.Errorf("ben's rows: %s", got)
	}
	familyPageAs(t, Start, cfg, "GET", "/start", "anna", "family") // no longer an admin
	if got := names(liste(context.Background(), "anna")); strings.Contains(strings.Join(got, " "), "schluessel-WHO_MAIL") {
		t.Errorf("anna's admin rows stayed: %v", got)
	}
}
