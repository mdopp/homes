package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/bumper/bumperfake"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/plaetze"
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
	// the Hauskarte's devices (owner 2026-12-16): the kitchen lamp, the
	// living room's blind, the bathroom window (open) and Robert placed;
	// the hall lamp, the office lamp and the coffee machine wait in the tray
	fake.Set("binary_sensor.bad_fenster", "on", map[string]any{"friendly_name": "Badfenster", "device_class": "window"})
	// his two maps (owner 2026-12-18): the Erdgeschoss', which Homes puts
	// there itself by its rooms (owner 2026-12-19), and the Büro's upstairs,
	// new, on none yet; /demo/karte?id=1059044456 loads the Büro's,
	// ?id=422199614 the Erdgeschoss' again and puts the Büro's back on no floor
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
		if id == "422199614" && cfg.Plaetze != nil {
			_ = cfg.Plaetze.SetzeEtage(robert, "1059044456", "")
		}
		fake.SetBild("image."+hafake.Deebot+"_karte", bild)
		fake.Change(aktiv, id, map[string]any{"friendly_name": hafake.DeebotGeraet + " Aktive Karte", "options": []any{"422199614", "1059044456"}})
		fake.Change("image."+hafake.Deebot+"_karte", time.Now().UTC().Format(time.RFC3339), map[string]any{"friendly_name": hafake.DeebotGeraet + " Karte"})
	})
	if cfg.Plaetze != nil {
		// and one he no longer reports, still on the Keller: it leaves by itself after two weeks (owner 2026-12-19)
		if err := cfg.Plaetze.SetzeEtage(robert, "1614473801", "keller"); err != nil {
			log.Printf("homesdemo: floors of Robert's maps: %v", err)
		}
		karte := "image." + hafake.Deebot + "_karte"
		for id, p := range map[string][2]float64{"light.kueche": {0.22, 0.3}, "cover.wohnzimmer": {0.7, 0.25}, "binary_sensor.bad_fenster": {0.88, 0.8}, robert: {0.5, 0.72}} {
			if err := cfg.Plaetze.Setze(id, plaetze.Platz{X: p[0], Y: p[1], Karte: karte}); err != nil {
				log.Printf("homesdemo: place %s: %v", id, err)
			}
		}
	}
	mux.HandleFunc(pages.AutomationenPath, pages.Automationen(cfg))
	// the Wi-Fi Robert measured (Bumper's bumper-wlan, owner 2026-12-16);
	// /demo/wlan?zustand=leer|fehler|da sets what it answers
	wlan := bumperfake.New()
	wlan.Setze(&bumperfake.Demo)
	cfg.WLAN = &bumper.Client{URL: wlan.Server.URL, Key: bumperfake.Key, HTTP: wlan.Server.Client()}
	mux.HandleFunc("/demo/wlan", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("zustand") {
		case "leer":
			wlan.Setze(nil)
			wlan.Status(0)
		case "fehler":
			wlan.Status(http.StatusBadGateway)
		default:
			wlan.Setze(&bumperfake.Demo)
			wlan.Status(0)
		}
	})
	if cfg.AppsURL == "" { // „Durchs Haus gehen“ under the map (owner 2026-12-19): the box's apps, here nowhere
		cfg.AppsURL = "https://apps.demo.invalid"
	}
	mux.HandleFunc(pages.HauskartePath, pages.Hauskarte(cfg))
	mux.HandleFunc(pages.HauskartePath+"/", pages.HauskarteBilder(cfg)) // the floors' plans and the rooms' photos, kept in the demo's temp folder (owner 2026-12-18)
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
