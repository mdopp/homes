package main

import (
	"log"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/erkennen"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/judge/proxyfake"
)

// erkennenDemo is „Möbel erkennen (Probe)“ against a fake model proxy
// (owner 2026-12-18): Qwen 3.6 sees a sofa, a shelf and a lamp after a
// moment, Gemma 4 12B answers words that are no list, Gemma 4 E4B fails,
// Inkling is not offered. Each model has 3 s to answer;
// /demo/erkennen?zeit=1 makes Gemma 4 12B never answer, without it it
// answers again.
func erkennenDemo(mux *http.ServeMux, dir string) *erkennen.Probe {
	f := proxyfake.New("qwen3.6-35b-a3b")
	f.Lease, f.Leihen = proxyfake.Lease{State: "none", Alias: "qwen3.6-35b-a3b"}, true
	gemma := proxyfake.Antwort{Content: "Ich sehe ein Sofa und einen Tisch.", Hang: 800 * time.Millisecond}
	f.ProModell = map[string]proxyfake.Antwort{"gemma-4-12b": gemma, "gemma-4-e4b": {Status: http.StatusInternalServerError},
		"qwen3.6-35b-a3b": {Hang: 1500 * time.Millisecond, Content: `{"dinge":[{"name":"Sofa","groesse":"2,2×0,9×0,8","wo":"links an der Wand"},` +
			`{"name":"Regal","groesse":"0,8×0,3×1,9","wo":"rechts neben dem Fenster"},{"name":"Stehlampe","groesse":"0,4×0,4×1,6","wo":"hinter dem Sofa"}],` +
			`"tuer":true,"fenster":true,"treppe":false,"raumhoehe_m":2.5,"sicherheit":"mittel"}`}}
	p := erkennen.Open(dir, &judge.Client{URL: f.Base(), Model: "qwen3.6-35b-a3b", Key: "demo"})
	p.Laden, p.Zeit, p.Takt = 3*time.Second, 3*time.Second, 100*time.Millisecond
	mux.HandleFunc("/demo/erkennen", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("zeit") != "" {
			f.Setze("gemma-4-12b", proxyfake.Antwort{Hang: time.Minute})
		} else {
			f.Setze("gemma-4-12b", gemma)
		}
		log.Printf("homesdemo: erkennen, Gemma 4 12B never answers: %v", r.URL.Query().Get("zeit") != "")
	})
	return p
}
