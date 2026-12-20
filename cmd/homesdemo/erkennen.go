package main

import (
	"log"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/rundgang/rundgangfake"
)

// erkennenDemo is „Möbel erkennen“ against a fake Rundgang (ADR 0008 step 3: the Rundgang runs it; owner
// 2026-12-19: Inkling 2 Mini, then Qwen 3.6): a run says its steps for a few seconds — Inkling loading and
// looking, Qwen once more, Qwen merging — then one list: the sofa, the bench and the fireplace both saw, the shelf
// only Inkling, the floor lamp, the TV and the soundbar only Qwen; the TV and the soundbar are asked which device
// they are, the floor lamp is not switchable. /demo/erkennen?qwen=zeit, kaputt or laden makes Qwen's line say why
// it gave nothing (and everything is Inkling's, vermutet); without it, as above again.
func erkennenDemo(mux *http.ServeMux) *rundgang.Client {
	f := rundgangfake.New("demo")
	f.Setze(rundgang.Sicht{ZeitMin: 1, Kann: true, Raeume: map[string]rundgang.Raum{}}) // the demo's runs are cut after a minute
	lauf := []rundgangfake.Schritt{{Stand: rundgang.Stand{Name: "Inkling 2 Mini", I: 1, N: 2, Fotos: 1, Laedt: true}, Dauer: time.Second},
		{Stand: rundgang.Stand{Name: "Inkling 2 Mini", I: 1, N: 2, Fotos: 1}, Dauer: 1500 * time.Millisecond},
		{Stand: rundgang.Stand{Name: "Qwen 3.6", I: 2, N: 2, Fotos: 1, Nochmal: true}, Dauer: 4 * time.Second},
		{Stand: rundgang.Stand{Name: "Qwen 3.6", I: 2, N: 2, Fotos: 1, Ordnet: true}, Dauer: 4 * time.Second}}
	inkling := rundgang.Modell{Modell: "inkling-2-mini", Name: "Inkling 2 Mini", Sekunden: 3, HoeheM: 2.5, Sicherheit: "mittel", Dinge: 4, Tuer: true, Fenster: true}
	nurInkling := []string{"Inkling 2 Mini"}
	beide := []string{"Inkling 2 Mini", "Qwen 3.6"}
	setze := func(qwen string) {
		qw := map[string]rundgang.Modell{"zeit": {Fehler: "zeit"}, "kaputt": {Fehler: "kaputt", Grund: "liste", Roh: "Ich sehe ein Sofa und einen Tisch."},
			"laden": {Fehler: "kaputt", Grund: "laden"}}[qwen]
		qw.Modell, qw.Name = "qwen3.6-35b-a3b", "Qwen 3.6"
		if qwen == "" {
			qw.Sekunden, qw.HoeheM, qw.Sicherheit, qw.Dinge, qw.Tuer, qw.Fenster = 6, 2.6, "hoch", 6, true, true
		}
		von, nurQwen := beide, []string{"Qwen 3.6"}
		r := rundgang.Raum{Modelle: []rundgang.Modell{inkling, qw}, Dinge: []rundgang.Ding{
			{Name: "Sofa", Groesse: "2,2×0,9×0,8", Wo: "links an der Wand", Von: von, Sicher: true},
			{Name: "Holzbank", Auch: []string{"Sitzbank"}, Groesse: "1,4×0,4×0,45", Wo: "am Fenster", Von: von, Sicher: true},
			{Name: "Regal", Groesse: "0,8×0,3×1,9", Wo: "rechts neben dem Fenster", Von: nurInkling},
			{Name: "Kaminofen", Auch: []string{"Kamin"}, Wo: "in der Ecke", Von: von, Sicher: true},
			{Name: "Stehlampe", Groesse: "0,4×0,4×1,6", Wo: "hinter dem Sofa", Von: nurQwen},
			{Name: "Fernseher", Wo: "an der Wand", Von: nurQwen}, {Name: "Soundbar", Wo: "unter dem Fernseher", Von: nurQwen}},
			Verbindungen: []rundgang.Verbindung{{Ding: "Stehlampe", Art: "licht", Artikel: "die", Nicht: true},
				{Ding: "Fernseher", Art: "medien", Artikel: "der", Frage: true, Wahl: []rundgang.Kandidat{{ID: "media_player.wz", Name: "Wohnzimmer"}}},
				{Ding: "Soundbar", Art: "medien", Artikel: "die", Frage: true, Wahl: []rundgang.Kandidat{{ID: "media_player.wz", Name: "Wohnzimmer"}}}}}
		if qwen != "" { // Inkling's alone, vermutet
			r.Dinge, r.Verbindungen = []rundgang.Ding{{Name: "Sofa", Von: nurInkling}, {Name: "Holzbank", Von: nurInkling}, {Name: "Regal", Von: nurInkling}, {Name: "Kaminofen", Von: nurInkling}}, nil
		}
		f.Spiele(lauf, r)
	}
	setze("")
	mux.HandleFunc("/demo/erkennen", func(w http.ResponseWriter, r *http.Request) {
		setze(r.URL.Query().Get("qwen"))
		log.Printf("homesdemo: erkennen, Qwen 3.6: %q", r.URL.Query().Get("qwen"))
	})
	return f.Client()
}
