package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/bumper/bumperfake"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/rundgang/rundgangfake"
	"github.com/mdopp/homes/internal/sauger"
)

// saugerDemo is the box's robot vacuum and the house's automations (owner
// 2026-12-15): „Robert“ in the Flur, docked at 46 %, his filter to replace,
// his last run ended 40 minutes ago (the live line „Robert ist fertig“),
// pinned on Anna's Start (main); automations that use him, the kitchen lamp,
// the hall's light and none, one switched off, one HA does not reach.
// /demo/sauger?state=cleaning|error|… sets his state from elsewhere;
// &stumm=<minutes> makes him say nothing since then (owner 2026-12-17),
// without it he answers again.
func saugerDemo(mux *http.ServeMux, cfg pages.StartConfig, fake *hafake.HA) {
	fake.AddDeebot("flur", time.Now().Add(-40*time.Minute))
	robert := "vacuum." + hafake.Deebot
	fake.AddAutomation("robert_morgens", "Robert saugt werktags um 9", map[string]any{
		"triggers": []any{map[string]any{"trigger": "time", "at": "09:00:00"}},
		"actions":  []any{map[string]any{"action": "vacuum.start", "target": map[string]any{"entity_id": robert}}}})
	fake.AddAutomation("robert_akku", "Robert heim, wenn der Akku leer ist", map[string]any{
		"triggers": []any{map[string]any{"trigger": "numeric_state", "entity_id": "sensor." + hafake.Deebot + "_batterie", "below": 15}},
		"actions":  []any{map[string]any{"action": "vacuum.return_to_base", "target": map[string]any{"entity_id": robert}}}})
	fake.AddAutomation("kueche_nachts", "Küchenlicht nachts aus", map[string]any{
		"triggers": []any{map[string]any{"trigger": "time", "at": "23:30:00"}},
		"actions":  []any{map[string]any{"action": "light.turn_off", "target": map[string]any{"entity_id": "light.kueche"}}}})
	ran := func(ago time.Duration) string { return time.Now().Add(-ago).UTC().Format(time.RFC3339) }
	fake.Set("automation.robert_morgens", "on", map[string]any{"id": "robert_morgens", "friendly_name": "Robert saugt werktags um 9", "last_triggered": ran(26 * time.Hour)})
	fake.Set("automation.kueche_nachts", "off", map[string]any{"id": "kueche_nachts", "friendly_name": "Küchenlicht nachts aus", "last_triggered": ran(40 * time.Hour)})
	fake.Set("automation.1700000000001", "on", map[string]any{"id": "1700000000001", "friendly_name": "Gute Nacht", "last_triggered": ran(11 * time.Hour)})
	fake.Set("automation.urlaub", "unavailable", map[string]any{"friendly_name": "Urlaubsmodus"})
	fake.Set("binary_sensor.bad_fenster", "on", map[string]any{"friendly_name": "Badfenster", "device_class": "window"})
	// his two maps (owner 2026-12-18): the Erdgeschoss' and the Büro's
	// upstairs; /demo/karte?id=1059044456 loads the Büro's, ?id=422199614
	// the Erdgeschoss' again
	karten := map[string]hafake.Bild{"422199614": hafake.DeebotKarte, "1059044456": bueroKarte}
	aktiv := "select." + hafake.Deebot + "_aktive_karte"
	fake.Set(aktiv, "422199614", map[string]any{"friendly_name": hafake.DeebotGeraet + " Aktive Karte", "options": []any{"422199614", "1059044456"}})
	mux.HandleFunc("/demo/karte", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		bild, ok := karten[id]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fake.SetBild("image."+hafake.Deebot+"_karte", bild)
		fake.Change(aktiv, id, map[string]any{"friendly_name": hafake.DeebotGeraet + " Aktive Karte", "options": []any{"422199614", "1059044456"}})
		fake.Change("image."+hafake.Deebot+"_karte", time.Now().UTC().Format(time.RFC3339), map[string]any{"friendly_name": hafake.DeebotGeraet + " Karte"})
	})
	cfg.Rundgang = rundgangDemo(mux, robert, karten)
	mux.HandleFunc(pages.AutomationenPath, pages.Automationen(cfg))
	// the Wi-Fi Robert measured (Bumper's bumper-wlan, owner 2026-12-16),
	// one per map: the Erdgeschoss' and the Büro's upstairs;
	// /demo/wlan?zustand=leer|fehler|da sets what it answers
	wlan := bumperfake.New()
	wlan.SetzeAlle(bumperfake.Demo, bumperfake.DemoOben)
	cfg.WLAN = &bumper.Client{URL: wlan.Server.URL, Key: bumperfake.Key, HTTP: wlan.Server.Client()}
	mux.HandleFunc("/demo/wlan", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("zustand") {
		case "leer":
			wlan.Setze(nil)
			wlan.Status(0)
		case "fehler":
			wlan.Status(http.StatusBadGateway)
		default:
			wlan.SetzeAlle(bumperfake.Demo, bumperfake.DemoOben)
			wlan.Status(0)
		}
	})
	if cfg.AppsURL == "" { // „Im Haus ansehen“ under the map (owner 2026-12-19): the box's apps, here nowhere
		cfg.AppsURL = "https://apps.demo.invalid"
	}
	mux.HandleFunc(pages.HauskartePath, pages.Hauskarte(cfg))
	mux.HandleFunc(pages.HauskarteKartePfad, pages.HauskarteKarte(cfg))
	mux.HandleFunc("/demo/sauger", func(w http.ResponseWriter, r *http.Request) {
		attrs := map[string]any{"friendly_name": "Robert"}
		if now, err := cfg.HA.State(r.Context(), robert); err == nil { // his attributes stay (CLEAN_AREA, his rooms)
			attrs = now.Attributes
		}
		fake.Change(robert, r.URL.Query().Get("state"), attrs)
		seit := time.Time{}
		if n, err := strconv.Atoi(r.URL.Query().Get("stumm")); err == nil {
			seit = time.Now().Add(-time.Duration(n) * time.Minute)
		}
		if states, err := cfg.HA.States(r.Context()); err == nil {
			for _, s := range states {
				if strings.Contains(s.EntityID, hafake.Deebot) {
					fake.Gemeldet(s.EntityID, seit)
				}
			}
		}
	})
}

// bueroKarte is the map Robert drew of the Büro alone, cleaning only it.
var bueroKarte = hafake.Bild{Typ: "image/svg+xml", Daten: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 60 40">` +
	`<path d="M6 6h48v28H6z" fill="dimgray" fill-opacity=".25" stroke="gray" stroke-width="1.5"/><use href="#d" x="30" y="20"/></svg>`)}

// rundgangDemo is the Rundgang that keeps the house model (owner 2026-12-21,
// ADR 0008): Robert's Erdgeschoss map with the kitchen lamp, the living
// room's blind, the bathroom window (open) and Robert placed on it, the
// Büro's upstairs with the office lamp, the Keller without one;
// /demo/rundgang?zustand=weg|langsam|da makes it fail, answer too late
// (6 s, past the Hauskarte's wait) or answer again.
func rundgangDemo(mux *http.ServeMux, robert string, karten map[string]hafake.Bild) *rundgang.Client {
	rg := rundgangfake.New()
	stand := time.Date(2026, 12, 20, 9, 30, 0, 0, time.UTC)
	for k, b := range karten {
		rg.Legen(robert, k, rundgangfake.Bild{Typ: b.Typ, Daten: sauger.OhneRoboter(b.Daten, b.Typ)})
	}
	karte := func(k string, px [2]int) rundgang.Karte {
		return rundgang.Karte{Sauger: robert, Karte: k, Typ: "image/svg+xml", Stand: stand, Px: px, Bild: rundgangfake.Pfad(robert, k)}
	}
	rg.Setze(rundgang.Haus{Etagen: []rundgang.Etage{
		{ID: "keller", Karten: []rundgang.Karte{}, Plaetze: map[string]rundgang.Platz{}},
		{ID: "eg", Karten: []rundgang.Karte{karte("422199614", [2]int{120, 80})}, Plaetze: map[string]rundgang.Platz{
			"light.kueche": {X: 0.22, Y: 0.3, Karte: "422199614"}, "cover.wohnzimmer": {X: 0.7, Y: 0.25, Karte: "422199614"},
			"binary_sensor.bad_fenster": {X: 0.88, Y: 0.8, Karte: "422199614"}, robert: {X: 0.5, Y: 0.72, Karte: "422199614"}}},
		{ID: "og", Karten: []rundgang.Karte{karte("1059044456", [2]int{60, 40})}, Plaetze: map[string]rundgang.Platz{"light.buero": {X: 0.5, Y: 0.5, Karte: "1059044456"}}},
	}})
	mux.HandleFunc("/demo/rundgang", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("zustand") {
		case "weg":
			rg.Langsam(0)
			rg.Status(http.StatusServiceUnavailable)
		case "langsam":
			rg.Status(0)
			rg.Langsam(6 * time.Second)
		default:
			rg.Status(0)
			rg.Langsam(0)
		}
	})
	return rg.Client()
}
