package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/notes"
	"github.com/mdopp/homes/internal/paperless"
	"github.com/mdopp/homes/internal/paperless/paperlessfake"
	"github.com/mdopp/homes/internal/plugin"
	"github.com/mdopp/homes/internal/tagaktion"
)

// owner 2026-11-27: the app's „Öffnen“ lists the Rezepte after Notizen,
// with how many there are; the page is Homes' /rezepte.
func TestTheAppOpensTheRecipes(t *testing.T) {
	s := kannSite(t)
	s.publicURL = "https://homes.example"
	s.hh.Notes.CreateWith("Kürbissuppe", "1 Hokkaido", notes.Kopf{Art: "rezept"})
	s.hh.Notes.CreateWith("Einkauf", "Milch", notes.Kopf{})
	s.napi.Einrichtung = einrichtung(s, nil, nil)
	s.napi.Whoami = func(b string) (string, bool) { return "anna", b == "dev1" }
	req := httptest.NewRequest("GET", "/napi/einrichtung", nil)
	req.Header.Set("Authorization", "Bearer dev1")
	rec := httptest.NewRecorder()
	routes(s).ServeHTTP(rec, req)
	var a einrichten.Antwort
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	for i, m := range a.Module {
		if m.Name == "rezepte" {
			if i == 0 || a.Module[i-1].Name != "notizen" || !m.Oeffnen || m.Anzahl != 1 || m.Stand != "1 Rezept" || m.Web != "https://homes.example/rezepte" || !m.NurWeb {
				t.Fatalf("%+v (after %s)", m, a.Module[i-1].Name)
			}
			return
		}
	}
	t.Fatalf("no rezepte: %s", rec.Body)
}

// homes-android#290: the start screen's areas say where they stand — the
// tags and their last run, what Paperless filed this week — and what is new.
func TestTheStartScreensAreas(t *testing.T) {
	s, fake, _ := fullSite(t)
	docs := paperlessfake.New("pl")
	t.Cleanup(docs.Close)
	docs.Add(paperlessfake.Doc{ID: 1, Title: "Neu", Added: time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)})
	docs.Add(paperlessfake.Doc{ID: 2, Title: "Alt", Added: time.Now().AddDate(0, -1, 0).UTC().Format(time.RFC3339)})
	s.hh.Documents = &paperless.Client{URL: docs.URL, Token: "pl"}
	fake.AddTag("homes-b0e70e000001", "Bürotür")
	s.napi.Tags = &tagaktion.Dienst{HA: s.napi.HA}
	got := bereiche(s, keinAdmin)(t.Context(), "anna")
	if got["dokumente"] != "1 diese Woche" || got["ausloeser"] != "1 Tag" || got["archiv"] != "" {
		t.Fatalf("%v", got)
	}
	// the person's archive says its own line; another person has none
	arch := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"vertrag":1,"name":"Dein Archiv","link":"https://archiv.example","zeile":"2 Fragen offen"}`))
	}))
	t.Cleanup(arch.Close)
	s.plugins = plugin.Open([]plugin.Instance{{Plugin: "archiv", Person: "anna", URL: arch.URL, Key: "k"}}, "")
	if got := bereiche(s, keinAdmin)(t.Context(), "anna"); got["archiv"] != "2 Fragen offen" {
		t.Fatalf("archiv: %v", got)
	}
	if got := bereiche(s, keinAdmin)(t.Context(), "ben"); got["archiv"] != "" {
		t.Fatalf("ben: %v", got)
	}
	docs.Status = 500
	if got := bereiche(s, keinAdmin)(t.Context(), "anna"); got["dokumente"] != "" {
		t.Fatalf("Paperless silent: %v", got)
	}
}

// owner 2026-12-06: „Die Energie Kachel gerne zurück.“ The app's Energie
// tile says the web's line, from the same sensors; none with energie off,
// none without a flow.
func TestTheEnergyTileSaysTheWebsLine(t *testing.T) {
	s, fake, _ := fullSite(t)
	if got := bereiche(s, keinAdmin)(t.Context(), "anna"); got["energie"] != "" {
		t.Fatalf("no power sensors, still a line: %v", got)
	}
	power := func(name string) map[string]any {
		return map[string]any{"friendly_name": name, "device_class": "power", "unit_of_measurement": "W"}
	}
	fake.Set("sensor.pv", "3420", power("Aktuell erzeugter PV-Strom"))
	fake.Set("sensor.haus", "1180", power("Aktueller Hausverbrauch"))
	if got := bereiche(s, keinAdmin)(t.Context(), "anna"); got["energie"] != "Haus 1,2 kW" { // the app's words, the web tile's too (pages.EnergieKurz)
		t.Fatalf("energie %q", got["energie"])
	}
	fake.Set("sensor.pv_total", "5012.4", map[string]any{"friendly_name": "PV Erzeugung", "device_class": "energy", "unit_of_measurement": "kWh"})
	fake.SetHistory("sensor.pv_total", []map[string]any{{"state": "5000", "last_changed": time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)}})
	if got := bereiche(s, keinAdmin)(t.Context(), "anna"); got["energie"] != "Haus 1,2 kW · heute 12,4 kWh erzeugt" {
		t.Fatalf("energie %q", got["energie"])
	}
	s.napi.OhneEnergie = true
	if got := bereiche(s, keinAdmin)(t.Context(), "anna"); got["energie"] != "" {
		t.Fatalf("energie off, still a line: %v", got)
	}
}

// keinAdmin: nobody is an admin of the box.
func keinAdmin(string) bool { return false }

// Owner 2026-12-28 („Gäste sollten eine eigene Kachel sein“): an admin's tile says who waits for a yes, else who is in,
// and nothing while nobody is; nobody else gets a line.
func TestTheGaesteTileSaysWhoWaitsOrIsIn(t *testing.T) {
	s, _, _ := fullSite(t)
	s.gaeste = gast.Oeffnen(t.TempDir())
	admin := func(p string) bool { return p == "anna" }
	zeile := func(person string) string { return bereiche(s, admin)(t.Context(), person)["gaeste"] }
	_, e, err := s.gaeste.Neu("anna", "Oma", nil, []string{"light.flur"}, gast.Musik{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if got := zeile("anna"); got != "" {
		t.Fatalf("invited, nobody there: %q", got)
	}
	_, p, err := s.gaeste.Anmelden(e.ID, "Lena")
	if err != nil {
		t.Fatal(err)
	}
	if got := zeile("anna"); got != "1 möchte herein" {
		t.Fatalf("one waits: %q", got)
	}
	if got := zeile("ben"); got != "" {
		t.Fatalf("not an admin, still a line: %q", got)
	}
	if _, err := s.gaeste.Herein(e.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	if got := zeile("anna"); got != "1 dabei" {
		t.Fatalf("let in: %q", got)
	}
	if _, err := s.gaeste.Hinaus(e.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	if got := zeile("anna"); got != "" {
		t.Fatalf("sent out: %q", got)
	}
}

// Owner field feedback 2026-12-07: the app's tile „Werkstatt“ says what
// runs, never what needs him (2026-12-22: „Für dich“'s); only an admin's (the Werkstatt is theirs), none while the
// board is silent or the Aufträge are off: the app then says its own hint.
func TestTheAuftraegeTileSaysTheBoard(t *testing.T) {
	s, _, _ := fullSite(t)
	bf := brettfake.New()
	srv := bf.Server()
	t.Cleanup(srv.Close)
	s.napi.Brett = &brett.Client{URL: srv.URL, Key: brettfake.Key}
	s.napi.Wartet = wartenOf(s)
	admin := func(p string) bool { return p == "anna" }
	// a question and a failed card are „Für dich“'s; the card in Besprechung is his draft
	if got := bereiche(s, admin)(t.Context(), "anna"); got["auftraege"] != "Gerade nichts in Arbeit" {
		t.Fatalf("the admin's line: %v", got)
	}
	bf.Arbeitet(brettfake.Frage, 1, nil)
	if got := bereiche(s, admin)(t.Context(), "anna"); got["auftraege"] != "1 läuft" {
		t.Fatalf("one at work: %v", got)
	}
	if got := bereiche(s, admin)(t.Context(), "ben"); got["auftraege"] != "" {
		t.Fatalf("not an admin, still a line: %v", got)
	}
	bf.Status = 502
	if _, ok := bereiche(s, admin)(t.Context(), "anna")["auftraege"]; ok {
		t.Fatal("the board silent, still a line")
	}
	bf.Status = 0
	s.napi.OhneAuftraege = true
	if _, ok := bereiche(s, admin)(t.Context(), "anna")["auftraege"]; ok {
		t.Fatal("the Aufträge off, still a line")
	}
}
