package main

import (
	"bytes"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/erkennen"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/judge/proxyfake"
)

// erkennenDemo is „Möbel erkennen“ against a fake model proxy (owner 2026-12-19: Inkling 2 Mini,
// then Qwen 3.6): Inkling sees a sofa, a wooden bench, a shelf and a stove; Qwen first repeats one
// cabinet until it is cut off, asked once more it sees the sofa, a bench, the fireplace and a lamp.
// Each try has 8 s to answer (the retry takes 4, long enough to see its step). /demo/erkennen?qwen=zeit makes Qwen never answer, ?qwen=kaputt
// answer words that are no list both times; without it Qwen answers as above again. Merging what is
// left (stage 2, 4 s: the page fetches itself every 3), the household model keeps the shelf and the lamp apart.
func erkennenDemo(mux *http.ServeMux, dir string) *erkennen.Probe {
	f := proxyfake.New("qwen3.6-35b-a3b")
	f.Modelle = proxyfake.KatalogMit("inkling-2-mini", "Inkling 2 Mini")
	f.Lease, f.Leihen = proxyfake.Lease{State: "none", Alias: "qwen3.6-35b-a3b"}, true
	schleife := proxyfake.Antwort{Hang: 800 * time.Millisecond, Abgeschnitten: true, Content: `{"dinge":[` + strings.Repeat(`{"name":"Schrank","groesse":"1×0,6×2","wo":"links"},`, 40)}
	f.ProModell = map[string]proxyfake.Antwort{"qwen3.6-35b-a3b": schleife,
		"inkling-2-mini": {Hang: 1500 * time.Millisecond, Content: "```json\n" + `{"dinge":[{"name":"Sofa","groesse":"2,2×0,9×0,8","wo":"links an der Wand"},` +
			`{"name":"Holzbank","groesse":"1,4×0,4×0,45","wo":"am Fenster"},{"name":"Regal","groesse":"0,8×0,3×1,9","wo":"rechts neben dem Fenster"},` +
			`{"name":"Kaminofen","wo":"in der Ecke"}],"tuer":true,"fenster":true,"treppe":false,"raumhoehe_m":2.5,"sicherheit":"mittel"}` + "\n```"}}
	nochmal := proxyfake.Antwort{Hang: 4 * time.Second, Content: `Hier ist die Liste: {"dinge":[{"name":"Sofas","wo":"links"},{"name":"Sitzbank"},` +
		`{"name":"Kamin"},{"name":"Stehlampe","groesse":"0,4×0,4×1,6","wo":"hinter dem Sofa"}],"tuer":true,"fenster":true,"raumhoehe_m":"2,6","sicherheit":"hoch"}`}
	ordnen := proxyfake.Antwort{Hang: 4 * time.Second, Content: `{"gruppen":[{"name":"Regal","aus":[1],"von":[]},{"name":"Stehlampe","aus":[],"von":[1]}]}`}
	f.Antwortet = func(model string, body []byte) (proxyfake.Antwort, bool) { // the retry, stricter; stage 2: the shelf and the lamp stay two
		if bytes.Contains(body, []byte("Liste A:")) {
			return ordnen, true
		}
		a := f.ProModell[model]
		return nochmal, model == "qwen3.6-35b-a3b" && a.Abgeschnitten && bytes.Contains(body, []byte("höchstens 30 Dinge"))
	}
	p := erkennen.Open(dir, &judge.Client{URL: f.Base(), Model: "qwen3.6-35b-a3b", Key: "demo"})
	p.Laden, p.Zeit, p.Takt, p.Ruhe, p.Pausen = 3*time.Second, 8*time.Second, 100*time.Millisecond, time.Second, []time.Duration{time.Second, time.Second}
	mux.HandleFunc("/demo/erkennen", func(w http.ResponseWriter, r *http.Request) {
		qwen := r.URL.Query().Get("qwen")
		f.Setze("qwen3.6-35b-a3b", map[string]proxyfake.Antwort{"zeit": {Hang: time.Minute}, "kaputt": {Content: "Ich sehe ein Sofa und einen Tisch."},
			"laden": {Status: http.StatusInternalServerError, Text: "model name=qwen3.6-35b-a3b failed to load"}}[qwen])
		if qwen == "" {
			f.Setze("qwen3.6-35b-a3b", schleife)
		}
		log.Printf("homesdemo: erkennen, Qwen 3.6: %q", qwen)
	})
	return p
}
