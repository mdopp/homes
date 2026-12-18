// Package erkennen is „Möbel erkennen (Probe)“ (owner 2026-12-18): a room's photos to each of the
// box's vision models in turn, through its own model proxy only; answers and the owner's ticks in erkennen.json.
package erkennen

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/judge"
)

// Modelle are the box's vision models, the household's first (no lease).
var Modelle = []string{"qwen3.6-35b-a3b", "gemma-4-12b", "gemma-4-e4b", "inkling-2-mini"}

// Frage is what each model is asked.
const Frage = "Du siehst Fotos eines Raums. Nenne die Möbel und festen Dinge, die zu sehen sind: name, groesse (ungefähr in Metern, Breite×Tiefe×Höhe, z. B. „1,2×0,6×0,8“) " +
	"und wo (wo im Raum, z. B. „links an der Wand“). Sag, ob eine Tür, ein Fenster oder eine Treppe zu sehen ist, und schätze die Raumhöhe in Metern; " +
	"eine Tür ist etwa 2,0 m hoch. Antworte nur mit JSON: {\"dinge\":[{\"name\",\"groesse\",\"wo\"}],\"tuer\":bool,\"fenster\":bool,\"treppe\":bool,\"raumhoehe_m\":Zahl,\"sicherheit\":\"hoch|mittel|niedrig\"}"

// Ding is one thing a model saw, or the owner added (Ergaenzt: the model missed it).
type Ding struct {
	Name     string `json:"name"`
	Groesse  string `json:"groesse,omitempty"`
	Wo       string `json:"wo,omitempty"`
	Urteil   string `json:"urteil,omitempty"` // ja, nein; "": not yet
	Ergaenzt bool   `json:"ergaenzt,omitempty"`
}

// Antwort is a model's answer for a room; Fehler fehlt, besetzt (Wer holds the GPU), zeit, kaputt; Roh: no JSON.
type Antwort struct {
	Modell, Name, Sicherheit string
	Sekunden, HoeheM         float64
	Fehler, Wer, Roh         string `json:",omitempty"`
	Dinge                    []Ding
	Tuer, Fenster, Treppe    bool
}

// Stand is a probe running: the model at I of N, loading or looking at Fotos.
type Stand struct {
	Raum, Name    string
	I, N, Fotos   int
	Laedt, Laeuft bool
}

// Probe runs one probe at a time (one GPU) and keeps the answers.
type Probe struct {
	KI                *judge.Client
	Laden, Zeit, Takt time.Duration // per model: to load, to answer; how often the lease is asked
	datei             string
	mu                sync.Mutex
	stand             Stand
}

// ErrLaeuft: a probe runs already.
var ErrLaeuft = errors.New("a probe runs")

// Open is the probe keeping its answers in dir; nil without a model proxy.
func Open(dir string, ki *judge.Client) *Probe {
	if ki == nil {
		return nil
	}
	return &Probe{KI: ki, Laden: 3 * time.Minute, Zeit: 4 * time.Minute, Takt: 2 * time.Second, datei: filepath.Join(dir, "erkennen.json")}
}

// Jetzt is the probe running now (Laeuft false: none).
func (p *Probe) Jetzt() (s Stand) {
	p.setze(func(jetzt *Stand) { s = *jetzt })
	return s
}

// Starten begins the probe of raum with its photos, in the background.
func (p *Probe) Starten(raum string, fotos [][]byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stand.Laeuft {
		return ErrLaeuft
	}
	p.stand = Stand{Raum: raum, Laeuft: true, N: len(Modelle), Fotos: len(fotos)}
	go p.lauf(raum, fotos)
	return nil
}

func (p *Probe) setze(f func(*Stand)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	f(&p.stand)
}

// lauf asks each model in turn and keeps the answers; a lease taken goes back on every way out.
func (p *Probe) lauf(raum string, fotos [][]byte) {
	genommen := false
	defer func() {
		if genommen {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			log.Printf("homes: erkennen: lease given back: %v", p.KI.Gib(ctx))
		}
		p.setze(func(s *Stand) { *s = Stand{} })
	}()
	namen := map[string]string{}
	ms, _ := (&judge.Katalog{URL: p.KI.URL}).Modelle(context.Background())
	for _, m := range ms {
		namen[m.ID] = m.Name()
	}
	var out []Antwort
	for i, id := range Modelle {
		a := Antwort{Modell: id, Name: cmp.Or(namen[id], id), Fehler: "fehlt"}
		p.setze(func(s *Stand) { s.I, s.Name, s.Laedt = i+1, a.Name, true })
		los := time.Now()
		if namen[id] != "" {
			a.Fehler = ""
			genommen = p.frage(&a, fotos) || genommen
		}
		a.Sekunden = time.Since(los).Seconds()
		log.Printf("homes: erkennen room %s model %s: %d things, error %q, raw %v, %.0f s", raum, id, len(a.Dinge), a.Fehler, a.Roh != "", a.Sekunden)
		out = append(out, a)
	}
	if err := p.aendern(func(all map[string][]Antwort) error { all[raum] = out; return nil }); err != nil {
		log.Printf("homes: erkennen room %s: %v", raum, err)
	}
}

// frage takes the lease for a's model (not the household's), waits for it, asks it; true: it took the lease.
func (p *Probe) frage(a *Antwort, fotos [][]byte) (genommen bool) {
	ctx, cancel := context.WithTimeout(context.Background(), p.Laden+p.Zeit)
	defer cancel()
	var nl *judge.NotLoaded
	err := error(nil)
	if a.Modell != p.KI.Model {
		err, genommen = p.KI.Nimm(ctx, a.Modell, 1200), true
	}
	bis := time.Now().Add(p.Laden)
	for err == nil {
		if err = p.KI.Bereit(ctx, a.Modell); err == nil || !errors.As(err, &nl) || nl.Holder != judge.Leaser && nl.Holder != "" || time.Now().After(bis) {
			break
		}
		time.Sleep(p.Takt)
	}
	if err == nil {
		p.setze(func(s *Stand) { s.Laedt = false })
		zctx, zcancel := context.WithTimeout(ctx, p.Zeit)
		defer zcancel()
		var roh string
		if roh, err = p.KI.Sehen(zctx, a.Modell, Frage, fotos); err == nil {
			lesen(a, roh)
			return genommen
		}
	}
	switch {
	case errors.As(err, &nl) && nl.Holder != judge.Leaser && nl.Holder != "":
		a.Fehler, a.Wer = "besetzt", nl.Holder
	case errors.As(err, &nl), errors.Is(err, context.DeadlineExceeded):
		a.Fehler = "zeit"
	default:
		a.Fehler = "kaputt"
	}
	return genommen
}

// lesen takes what it can of the model's words; no JSON keeps them raw.
func lesen(a *Antwort, roh string) {
	var j struct {
		Dinge []struct {
			Name    string
			Groesse json.RawMessage
			Wo      string
		}
		Tuer, Fenster, Treppe bool
		Raumhoehe             json.RawMessage `json:"raumhoehe_m"`
		Sicherheit            string
	}
	von, bis := strings.Index(roh, "{"), strings.LastIndex(roh, "}")
	if von < 0 || bis < von || json.Unmarshal([]byte(roh[von:bis+1]), &j) != nil {
		a.Roh = roh
		return
	}
	for _, d := range j.Dinge {
		if strings.TrimSpace(d.Name) != "" {
			a.Dinge = append(a.Dinge, Ding{Name: d.Name, Groesse: strings.Trim(string(d.Groesse), `"`), Wo: d.Wo})
		}
	}
	a.HoeheM, _ = strconv.ParseFloat(strings.ReplaceAll(strings.Trim(string(j.Raumhoehe), `"`), ",", "."), 64)
	a.Tuer, a.Fenster, a.Treppe, a.Sicherheit = j.Tuer, j.Fenster, j.Treppe, j.Sicherheit
}

// Alle are the answers per room.
func (p *Probe) Alle() (map[string][]Antwort, error) {
	all := map[string][]Antwort{}
	b, err := os.ReadFile(p.datei)
	if errors.Is(err, os.ErrNotExist) {
		return all, nil
	} else if err == nil {
		err = json.Unmarshal(b, &all)
	}
	return all, err
}

func (p *Probe) aendern(f func(map[string][]Antwort) error) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	all, err := p.Alle()
	if err == nil {
		err = f(all)
	}
	if err == nil {
		err = jsonfile.Save(p.datei, all)
	}
	return err
}

// Urteilen keeps the owner's word on thing i of modell's answer for raum, or adds the thing name it missed.
func (p *Probe) Urteilen(raum, modell string, i int, urteil, name string) error {
	return p.aendern(func(all map[string][]Antwort) error {
		for k, a := range all[raum] {
			switch {
			case a.Modell != modell:
			case i >= 0 && i < len(a.Dinge) && (urteil == "ja" || urteil == "nein"):
				all[raum][k].Dinge[i].Urteil = urteil
				return nil
			case strings.TrimSpace(name) != "":
				all[raum][k].Dinge = append(a.Dinge, Ding{Name: strings.TrimSpace(name), Ergaenzt: true})
				return nil
			}
		}
		return os.ErrNotExist
	})
}

// Bilanz is one model across the rooms: things named, „stimmt“, „stimmt nicht“, missed, rooms, time.
type Bilanz struct {
	Modell, Name                       string
	Genannt, Ja, Nein, Fehlten, Raeume int
	Sekunden                           float64 // on average, per answered room
}

// Bilanzen are the models in Modelle's order, each with an answer somewhere.
func Bilanzen(all map[string][]Antwort) []Bilanz {
	var out []Bilanz
	for _, id := range Modelle {
		b := Bilanz{Modell: id, Name: id}
		for _, as := range all {
			for _, a := range as {
				if a.Modell != id || a.Fehler != "" {
					continue
				}
				b.Name, b.Raeume, b.Sekunden = a.Name, b.Raeume+1, b.Sekunden+a.Sekunden
				for _, d := range a.Dinge {
					b.Genannt += map[bool]int{false: 1}[d.Ergaenzt]
					b.Fehlten += map[bool]int{true: 1}[d.Ergaenzt]
					b.Ja += map[bool]int{true: 1}[d.Urteil == "ja"]
					b.Nein += map[bool]int{true: 1}[d.Urteil == "nein"]
				}
			}
		}
		if b.Raeume > 0 {
			b.Sekunden /= float64(b.Raeume)
			out = append(out, b)
		}
	}
	return out
}
