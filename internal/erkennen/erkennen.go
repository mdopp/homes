// Package erkennen is „Möbel erkennen“ (owner 2026-12-18; 2026-12-19: „Inkling 2 Mini + Qwen 3.6“):
// a room's photos to two vision models in turn, through the box's own model proxy only; a broken
// answer asked once more, stricter; their answers merged (moebel.go), the owner's word kept, in erkennen.json.
package erkennen

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/judge"
)

// Modell is a vision model asked, with its name where the box's catalogue has none.
type Modell struct{ ID, Name string }

// Modelle are asked in this order (owner 2026-12-19, measured on six rooms: Inkling answers every
// room and rarely invents; Qwen finds the most single things but broke 2 of 6 answers).
var Modelle = []Modell{{"inkling-2-mini", "Inkling 2 Mini"}, {"qwen3.6-35b-a3b", "Qwen 3.6"}}

// Hand is the Antwort holding the owner's word: „stimmt“, „stimmt nicht“, a thing added.
const Hand = "hand"

// Frage is what each model is asked.
const Frage = "Du siehst Fotos eines Raums. Nenne die Möbel und festen Dinge, die zu sehen sind: name, groesse (ungefähr in Metern, Breite×Tiefe×Höhe, z. B. „1,2×0,6×0,8“) " +
	"und wo (wo im Raum, z. B. „links an der Wand“). Sag, ob eine Tür, ein Fenster oder eine Treppe zu sehen ist, und schätze die Raumhöhe in Metern; " +
	"eine Tür ist etwa 2,0 m hoch. Antworte nur mit JSON: {\"dinge\":[{\"name\",\"groesse\",\"wo\"}],\"tuer\":bool,\"fenster\":bool,\"treppe\":bool,\"raumhoehe_m\":Zahl,\"sicherheit\":\"hoch|mittel|niedrig\"}"

// Streng is appended to Frage for the one retry of a broken answer.
const Streng = " Nur JSON, jedes Ding höchstens einmal, höchstens 30 Dinge."

// schleife: a name more often than this in one answer is a repetition loop (Qwen once named one cabinet 44 times).
const schleife = 5

// Ding is one thing a model saw, or the owner added (Ergaenzt: the models missed it).
type Ding struct {
	Name     string `json:"name"`
	Groesse  string `json:"groesse,omitempty"`
	Wo       string `json:"wo,omitempty"`
	Urteil   string `json:"urteil,omitempty"` // ja, nein; "": not yet
	Ergaenzt bool   `json:"ergaenzt,omitempty"`
	Geraet   string `json:"geraet,omitempty"` // the owner's: the HA device it is, or Keine
	Still    bool   `json:"still,omitempty"`  // the owner's: its „nicht schaltbar“ line hidden
}

// Antwort is a model's answer for a room: Fehler fehlt, besetzt (Wer holds the GPU), zeit, kaputt
// (Grund liste: no JSON, schleife, abgeschnitten: cut at max tokens, fehler: an error, laden: llama
// did not get it loaded; Roh: its words);
// Versuche: how often it was asked. The Zusammen answer holds the household model's Gruppen.
type Antwort struct {
	Modell, Name, Sicherheit string
	Sekunden, HoeheM         float64
	Fehler, Wer, Roh, Grund  string `json:",omitempty"`
	Versuche                 int    `json:",omitempty"`
	Dinge                    []Ding
	Tuer, Fenster, Treppe    bool
	Gruppen                  []Gruppe `json:",omitempty"`
}

// VomModell: a vision model's answer, not the owner's word or the household model's groups.
func (a Antwort) VomModell() bool { return a.Modell != Hand && a.Modell != Zusammen }

// Brauchbar: the answer is a list (none of the reasons it is not).
func (a Antwort) Brauchbar() bool { return a.Fehler == "" && a.Roh == "" }

// Stand is a run: the model at I of N, loading, looking at Fotos, Nochmal (the retry), or Startet:
// its load failed and it is asked again after a pause; Ordnet: the household model merges the two lists.
type Stand struct {
	Raum, Name                              string
	I, N, Fotos                             int
	Laedt, Laeuft, Nochmal, Startet, Ordnet bool
}

// Probe runs one at a time (one GPU) and keeps the answers.
type Probe struct {
	KI                *judge.Client
	Laden, Zeit, Takt time.Duration // per model: to load, to answer (each try); how often the lease is asked
	// Ruhe: at most this long after a model, until llama says it is unloaded; Pausen: before each
	// new try of a model whose load failed, within Laden since it was first asked
	Ruhe   time.Duration
	Pausen []time.Duration
	datei  string
	mu     sync.Mutex
	stand  Stand
}

// ErrLaeuft: a run is going already.
var ErrLaeuft = errors.New("a probe runs")

// Open keeps its answers in dir; nil without a model proxy.
func Open(dir string, ki *judge.Client) *Probe {
	if ki == nil {
		return nil
	}
	return &Probe{KI: ki, Laden: 3 * time.Minute, Zeit: 4 * time.Minute, Takt: 2 * time.Second, Ruhe: 10 * time.Second,
		Pausen: []time.Duration{20 * time.Second, 40 * time.Second}, datei: filepath.Join(dir, "erkennen.json")}
}

// Jetzt is the run going now (Laeuft false: none).
func (p *Probe) Jetzt() (s Stand) {
	p.setze(func(jetzt *Stand) { s = *jetzt })
	return s
}

// Starten begins raum's run with its photos, in the background.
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

// lauf asks each model in turn, a broken answer once more, stricter, and keeps the answers beside
// the owner's word from before; a lease taken goes back on every way out.
func (p *Probe) lauf(raum string, fotos [][]byte) {
	genommen := false
	defer func() {
		p.gib(&genommen)
		p.setze(func(s *Stand) { *s = Stand{} })
	}()
	namen := map[string]string{}
	ms, _ := (&judge.Katalog{URL: p.KI.URL}).Modelle(context.Background())
	for _, m := range ms {
		namen[m.ID] = m.Name()
	}
	var out []Antwort
	vorher := ""
	for i, m := range Modelle {
		a := Antwort{Modell: m.ID, Name: cmp.Or(namen[m.ID], m.Name), Fehler: "fehlt"}
		p.setze(func(s *Stand) { s.I, s.Name, s.Laedt, s.Nochmal, s.Startet = i+1, a.Name, true, false, false })
		los := time.Now()
		if namen[m.ID] != "" {
			if m.ID == p.KI.Model { // the household's: the lease back first, then the GPU given its time
				p.gib(&genommen)
			}
			p.ruhe(vorher)
			p.modell(raum, &a, fotos, &genommen)
		}
		if a.Versuche > 0 && a.Fehler != "besetzt" {
			vorher = m.ID
		}
		a.Sekunden = time.Since(los).Seconds()
		log.Printf("homes: erkennen room %s model %s: %d things, error %q (%s), tries %d, %.0f s", raum, m.ID, len(a.Dinge), a.Fehler, a.Grund, a.Versuche, a.Sekunden)
		out = append(out, a)
	}
	p.gib(&genommen) // stage 2 asks the household model only, as it is in place
	if z, ok := p.ordnen(raum, cmp.Or(namen[p.KI.Model], p.KI.Model), out); ok {
		out = append(out, z)
	}
	erzaehlen(raum, out)
	if err := p.aendern(func(all map[string][]Antwort) error {
		for _, a := range all[raum] {
			if a.Modell == Hand {
				out = append(out, a)
			}
		}
		all[raum] = out
		return nil
	}); err != nil {
		log.Printf("homes: erkennen room %s: %v", raum, err)
	}
}

// modell asks a's model: a load that failed again after each pause (within Laden), a broken answer
// once more, stricter; an answer with an error not again.
func (p *Probe) modell(raum string, a *Antwort, fotos [][]byte, genommen *bool) {
	los := time.Now()
	p.frage(a, fotos, Frage, genommen)
	for _, pause := range p.Pausen {
		if a.Grund != "laden" || time.Since(los)+pause > p.Laden {
			break
		}
		log.Printf("homes: erkennen room %s model %s: not loaded, asked again in %s", raum, a.Modell, pause)
		p.setze(func(s *Stand) { s.Laedt, s.Startet = true, true })
		time.Sleep(pause)
		p.frage(a, fotos, Frage, genommen)
	}
	if a.Fehler == "kaputt" && a.Grund != "fehler" && a.Grund != "laden" {
		log.Printf("homes: erkennen room %s model %s: broken (%s), asked once more", raum, a.Modell, a.Grund)
		p.setze(func(s *Stand) { s.Nochmal, s.Startet = true, false })
		p.frage(a, fotos, Frage+Streng, genommen)
	}
}

// ruhe waits after the model vorher until llama says it is unloaded, at most Ruhe: its memory on
// the GPU may not be free yet (2026-12-19: Qwen's load ran out of memory right after Inkling's answer).
func (p *Probe) ruhe(vorher string) {
	if vorher == "" {
		return
	}
	for bis := time.Now().Add(p.Ruhe); time.Now().Before(bis); time.Sleep(p.Takt) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		ms, err := (&judge.Katalog{URL: p.KI.URL}).Modelle(ctx)
		cancel()
		if err == nil && slices.ContainsFunc(ms, func(m judge.Modell) bool {
			return m.ID == vorher && m.Status.Value != "" && m.Status.Value != "loaded" && m.Status.Value != "loading"
		}) {
			return
		}
	}
}

// gib gives the lease back if this run took it.
func (p *Probe) gib(genommen *bool) {
	if *genommen {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		log.Printf("homes: erkennen: lease given back: %v", p.KI.Gib(ctx))
		*genommen = false
	}
}

// frage asks a's model with frage: the lease taken for a model not the household's (and given back
// before the household's is asked), waited for, the answer read; genommen: the run holds the lease.
func (p *Probe) frage(a *Antwort, fotos [][]byte, frage string, genommen *bool) {
	ctx, cancel := context.WithTimeout(context.Background(), p.Laden+p.Zeit)
	defer cancel()
	a.Versuche++
	var nl *judge.NotLoaded
	err := error(nil)
	if a.Modell != p.KI.Model {
		err, *genommen = p.KI.Nimm(ctx, a.Modell, 1200), true
	} else {
		p.gib(genommen)
	}
	for bis := time.Now().Add(p.Laden); err == nil; time.Sleep(p.Takt) { // until loaded, someone else holds it, or Laden is up
		if err = p.KI.Bereit(ctx, a.Modell); err == nil || !errors.As(err, &nl) || nl.Holder != judge.Leaser && nl.Holder != "" || time.Now().After(bis) {
			break
		}
		err = nil
	}
	if err == nil {
		p.setze(func(s *Stand) { s.Laedt, s.Startet = false, false })
		zctx, zcancel := context.WithTimeout(ctx, p.Zeit)
		defer zcancel()
		roh, cut, serr := p.KI.Sehen(zctx, a.Modell, frage, fotos)
		if err = serr; err == nil {
			lesen(a, roh, cut)
			return
		}
	}
	a.Dinge, a.Roh, a.Grund = nil, "", ""
	switch {
	case errors.As(err, &nl) && nl.Holder != judge.Leaser && nl.Holder != "":
		a.Fehler, a.Wer = "besetzt", nl.Holder
	case errors.As(err, &nl), errors.Is(err, context.DeadlineExceeded):
		a.Fehler = "zeit"
	case judge.LadeFehler(err):
		a.Fehler, a.Grund = "kaputt", "laden"
	default:
		a.Fehler, a.Grund = "kaputt", "fehler"
	}
	log.Printf("homes: erkennen model %s: %s (%s): %v", a.Modell, a.Fehler, a.Grund, err)
}

// rohDing is a thing as a model writes it: the size may be a string, a list or a number.
type rohDing struct {
	Name    string
	Groesse json.RawMessage
	Wo      string
}

// gelesen is a model's JSON answer.
type gelesen struct {
	Dinge                 *[]rohDing
	Tuer, Fenster, Treppe bool
	Raumhoehe             json.RawMessage `json:"raumhoehe_m"`
	Sicherheit            string
}

// finden is the first JSON object in roh that has „dinge“: alone, in a code fence or amid prose.
func finden(roh string) (gelesen, bool) {
	for i, n := 0, 0; n < 50; n++ {
		von := strings.IndexByte(roh[i:], '{')
		if von < 0 {
			break
		}
		i += von
		var j gelesen
		if json.NewDecoder(strings.NewReader(roh[i:])).Decode(&j) == nil && j.Dinge != nil {
			return j, true
		}
		i++
	}
	return gelesen{}, false
}

// lesen takes the model's words: a list, each thing once; cut at max tokens, no list or one name
// more than schleife times is kaputt with its reason, and the words kept (shortened) to look at.
func lesen(a *Antwort, roh string, abgeschnitten bool) {
	*a = Antwort{Modell: a.Modell, Name: a.Name, Versuche: a.Versuche}
	j, ok := finden(roh)
	zahl, gesehen := map[string]int{}, map[string]bool{}
	if ok {
		for _, d := range *j.Dinge {
			k := Schluessel(d.Name)
			if k == "" {
				continue
			}
			if zahl[k]++; !gesehen[k] { // duplicates collapse
				gesehen[k] = true
				a.Dinge = append(a.Dinge, Ding{Name: strings.TrimSpace(d.Name), Groesse: strings.Trim(string(d.Groesse), `"`), Wo: d.Wo})
			}
		}
	}
	switch {
	case abgeschnitten:
		a.Grund = "abgeschnitten"
	case !ok:
		a.Grund = "liste"
	default:
		for _, n := range zahl {
			if n > schleife {
				a.Grund = "schleife"
			}
		}
	}
	if a.Grund != "" {
		a.Fehler, a.Dinge, a.Roh = "kaputt", nil, kurz(roh, 4000)
		return
	}
	a.HoeheM, _ = strconv.ParseFloat(strings.ReplaceAll(strings.Trim(string(j.Raumhoehe), `"`), ",", "."), 64)
	a.Tuer, a.Fenster, a.Treppe, a.Sicherheit = j.Tuer, j.Fenster, j.Treppe, j.Sicherheit
}

// kurz is s up to n bytes, cut at a whole letter.
func kurz(s string, n int) string {
	for len(s) > n {
		s = strings.ToValidUTF8(s[:n], "")
	}
	return s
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

// Urteilen keeps the owner's word on the thing name in raum: urteil ja or nein, or "" to add it
// (the models missed it). It holds over every model and over the next run; a room never asked is ErrNotExist.
func (p *Probe) Urteilen(raum, name, urteil string) error {
	if urteil != "ja" && urteil != "nein" && urteil != "" {
		return os.ErrNotExist
	}
	return p.wort(raum, name, func(d *Ding) { d.Urteil, d.Ergaenzt = urteil, urteil == "" || d.Ergaenzt && urteil != "nein" })
}

// Verbinden keeps the owner's word on which HA device the thing name in raum is: an entity id,
// Keine (none of them), or "" (Homes matches it again); still hides its „nicht schaltbar“ line.
func (p *Probe) Verbinden(raum, name, geraet string, still bool) error {
	log.Printf("homes: erkennen room %s thing %q: device %q, line hidden %v (the owner's)", raum, name, geraet, still)
	return p.wort(raum, name, func(d *Ding) {
		if still {
			d.Still = true
		} else {
			d.Geraet = geraet
		}
	})
}

// wort changes the owner's word on the thing name in raum (the Hand answer's, made when missing), the rest of it kept.
func (p *Probe) wort(raum, name string, f func(*Ding)) error {
	name = strings.TrimSpace(name)
	if Schluessel(name) == "" {
		return os.ErrNotExist
	}
	return p.aendern(func(all map[string][]Antwort) error {
		as := all[raum]
		if len(as) == 0 {
			return os.ErrNotExist
		}
		h := len(as) - 1
		if as[h].Modell != Hand {
			as, h = append(as, Antwort{Modell: Hand}), len(as)
		}
		d := Ding{}
		for i, alt := range as[h].Dinge {
			if Schluessel(alt.Name) == Schluessel(name) {
				d, as[h].Dinge = alt, append(as[h].Dinge[:i], as[h].Dinge[i+1:]...)
				break
			}
		}
		d.Name = name
		f(&d)
		as[h].Dinge = append(as[h].Dinge, d)
		all[raum] = as
		return nil
	})
}
