package pages

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/notes"
)

const imWLAN, vonFern = "192.168.178.50", "203.0.113.9"

// Ein Display: ein Admin zeigt den Code, es kommt einmal damit hinein, sieht
// nur, was jeder in der Küche lesen darf, und sein Schlüssel öffnet sonst nichts.
func TestAnzeige(t *testing.T) {
	fake, cfg, _ := gastHaus(t)
	fake.Set("binary_sensor.kueche", "on", map[string]any{"friendly_name": "Bewegung", "device_class": "motion"})
	now := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	cfg.Now, cfg.Loc, cfg.PublicURL = func() time.Time { return now }, time.UTC, "https://www.box.test"
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	dav.AddCalendar("/homes/haushalt/", "Haushalt", "VEVENT")
	dav.AddCalendar("/homes/privat-anna/", "Annas", "VEVENT")
	dav.Put("/homes/haushalt/1.ics", event("1", "20261228T130000Z", "20261228T140000Z", "Zahnarzt"))
	dav.Put("/homes/haushalt/2.ics", event("2", "20261228T060000Z", "20261228T070000Z", "Schon vorbei"))
	dav.Put("/homes/haushalt/3.ics", event("3", "20261229T080000Z", "20261229T090000Z", "Restmüll"))
	dav.Put("/homes/privat-anna/4.ics", event("4", "20261228T150000Z", "20261228T160000Z", "Geheimes Treffen"))
	cfg.Calendar = &caldav.Client{URL: dav.URL, User: "homes", Password: "pw", Loc: time.UTC}
	cfg.Einkauf = einkauf.Open(cfg.Calendar)
	if err := cfg.Einkauf.Ensure(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.Einkauf.Dazu(t.Context(), []einkauf.Zeile{{Posten: einkauf.Parse("Milch")}}); err != nil {
		t.Fatal(err)
	}
	var err error
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	cfg.Anzeigen.Now = cfg.Now
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "waffeln.md"), []byte("---\nart: rezept\n---\n# Waffeln\n\n*Für 4 Portionen*\n\n## Zutaten\n\n- 500 g Mehl\n- 10 Eier\n\n## Zubereitung\n\n1. Alles rühren.\n2. Backen.\n\nQuelle: https://rezepte.test/1\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "tagebuch.md"), []byte("# Tagebuch\n\nNur für mich.\n"), 0o644)
	if cfg.Notes, err = notes.Open(dir); err != nil {
		t.Fatal(err)
	}
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"anna"}, true }}}

	admin := func(person, body string) (out azListe, code int) {
		r, rec := httptest.NewRequest("POST", "/napi/anzeigen", strings.NewReader(body)), httptest.NewRecorder()
		AnzeigenApp(cfg)(rec, r, person)
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out, rec.Code
	}
	tuer := Anzeige(cfg)
	ruf := func(ip, key, pfad, body string) (out azAntwort, code int, roh string) {
		r := httptest.NewRequest("GET", pfad, nil)
		if body != "" {
			r = httptest.NewRequest("POST", pfad, strings.NewReader(body))
		}
		r.Header.Set("X-Forwarded-For", ip)
		r.Header.Set("Authorization", "Bearer "+key)
		rec := httptest.NewRecorder()
		tuer(rec, r)
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out, rec.Code, rec.Body.String()
	}

	if _, code := admin("ben", `{"tun":"neu"}`); code != 403 {
		t.Errorf("no admin: %d", code)
	}
	l, code := admin("anna", `{"tun":"neu"}`)
	if len(l.Zahl) != 6 {
		t.Errorf("the number for a display without a camera: %q", l.Zahl)
	}
	_, wort, ok := strings.Cut(l.Link, "://display?server=https%3A%2F%2Fwww.box.test&code=")
	if code != 200 || !ok || len(l.Raeume) != 5 {
		t.Fatalf("%d %+v", code, l)
	}
	if l.Seite != "https://www.box.test/gast/display#"+wort {
		t.Errorf("the code's page: %q", l.Seite)
	}
	if _, code, _ := ruf(vonFern, "", AnzeigePfad+"/koppeln", `{"code":"`+wort+`"}`); code != 403 {
		t.Errorf("paired from outside: %d", code)
	}
	_, code, roh := ruf(imWLAN, "", AnzeigePfad+"/koppeln", `{"code":"`+wort+`"}`)
	var neu struct{ Token, ID string }
	json.Unmarshal([]byte(roh), &neu)
	if code != 200 || neu.Token == "" {
		t.Fatalf("%d %s", code, roh)
	}
	if _, code, _ := ruf(imWLAN, "", AnzeigePfad+"/koppeln", `{"code":"`+wort+`"}`); code != 410 {
		t.Errorf("a used code: %d", code)
	}
	phones, err := devices.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := phones.Lookup(neu.Token); ok {
		t.Error("a display's key passes for a phone's")
	}

	for name, ruft := range map[string]struct {
		ip, key, pfad string
		code          int
	}{"outside": {vonFern, neu.Token, AnzeigePfad, 403}, "no key": {imWLAN, "", AnzeigePfad, 401},
		"a phone's": {imWLAN, "homes_device_x", AnzeigePfad, 401}, "another path": {imWLAN, neu.Token, AnzeigePfad + "/notizen", 404}} {
		if _, code, roh := ruf(ruft.ip, ruft.key, ruft.pfad, ""); code != ruft.code || strings.Contains(roh, "Zahnarzt") {
			t.Errorf("%s: %d %s", name, code, roh)
		}
	}
	tu := func(body string) azAntwort {
		t.Helper()
		out, code, roh := ruf(imWLAN, neu.Token, AnzeigePfad, body)
		if code != 200 {
			t.Fatalf("%s: %d %s", body, code, roh)
		}
		return out
	}
	if a := tu(""); a.Raum != "" || a.Jemand != nil || a.Licht {
		t.Errorf("before it has a room: %+v", a)
	}
	if _, code, _ := ruf(imWLAN, neu.Token, AnzeigePfad, `{"tun":"raum","name":"Keller"}`); code != 410 {
		t.Errorf("a room there is not: %d", code)
	}
	a := tu(`{"tun":"raum","name":"Küche"}`)
	_, _, roh = ruf(imWLAN, neu.Token, AnzeigePfad, "")
	if a.Raum != "Küche" || len(a.Heute) != 1 || a.Heute[0] != (azZeile{Text: "Zahnarzt", Wann: "13:00–14:00"}) || len(a.Morgen) != 1 || a.Morgen[0].Text != "Restmüll" ||
		len(a.Einkauf) != 1 || a.Einkauf[0].Text != "Milch" || len(a.An) != 1 || a.An[0] != "Küchenlicht" || !a.Licht || len(a.Stumm) != 0 {
		t.Errorf("%s", roh)
	}
	mustNotContain(t, roh, "Geheimes Treffen", "Schon vorbei", "anna", "Haustür")

	_, code, roh = ruf(imWLAN, neu.Token, AnzeigePfad+"/rezepte", "")
	if code != 200 || strings.TrimSpace(roh) != `{"rezepte":[{"titel":"Waffeln","portionen":4,"zutaten":["500 g Mehl","10 Eier"],"schritte":["Alles rühren.","Backen."]}]}` {
		t.Errorf("the recipes, and no other note: %d %s", code, roh)
	}
	if _, code, _ = ruf(vonFern, neu.Token, AnzeigePfad+"/rezepte", ""); code != 403 {
		t.Errorf("the recipes from outside: %d", code)
	}
	if _, code, _ = ruf(imWLAN, "", AnzeigePfad+"/rezepte", ""); code != 401 {
		t.Errorf("the recipes without a key: %d", code)
	}

	if a = tu(`{"tun":"timer","name":"Nudeln","sekunden":540}`); len(a.Timer) != 1 || a.Timer[0].Rest != 540000 {
		t.Fatalf("%+v", a.Timer)
	}
	if a = tu(`{"tun":"mehr","id":"` + a.Timer[0].ID + `","sekunden":60}`); a.Timer[0].Rest != 600000 {
		t.Errorf("a minute more: %+v", a.Timer)
	}
	if a = tu(`{"tun":"pause","id":"` + a.Timer[0].ID + `"}`); !a.Timer[0].Steht {
		t.Errorf("paused: %+v", a.Timer)
	}
	if a = tu(`{"tun":"haken","id":"` + a.Einkauf[0].ID + `"}`); len(a.Einkauf) != 0 {
		t.Errorf("ticked off: %+v", a.Einkauf)
	}
	if _, code, roh = ruf(imWLAN, neu.Token, AnzeigePfad+"/vorrat", ""); code != 200 || strings.TrimSpace(roh) != `{"vorrat":["Milch"]}` {
		t.Errorf("what was bought before: %d %s", code, roh)
	}
	if _, code, _ = ruf(imWLAN, neu.Token, AnzeigePfad, `{"tun":"drauf","name":"Unfug"}`); code != 410 {
		t.Errorf("a word of its own on the list: %d", code)
	}
	if a = tu(`{"tun":"drauf","name":"Milch"}`); len(a.Einkauf) != 1 {
		t.Errorf("on the list again: %+v", a.Einkauf)
	}
	dav.Close()
	if _, code, _ = ruf(imWLAN, neu.Token, AnzeigePfad+"/vorrat", ""); code == 200 {
		t.Error("a list nobody could read passes for nothing bought before")
	}
	if a = tu(""); strings.Join(a.Stumm, " ") != "kalender einkauf" || len(a.Timer) != 1 {
		t.Errorf("Radicale is gone, the timer stays: %+v", a)
	}
	if l, code = admin("anna", `{"tun":"weg","id":"`+neu.ID+`"}`); code != 200 || len(l.Anzeigen) != 0 {
		t.Errorf("%d %+v", code, l)
	}
	if _, code, _ := ruf(imWLAN, neu.Token, AnzeigePfad, ""); code != 401 {
		t.Errorf("sent away: %d", code)
	}
}
