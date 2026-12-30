package pages

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/protokoll"
)

// A Kobo keeps its program itself up to date (owner 2026-12-30: „kann das nicht
// als over the air update in die software selbst?“). It says with every
// question which it is, by its sum; the answer names the one that came with
// this Homes, and the Kobo fetches it when nobody touches it (kobo/neu.go).
const (
	programmPfad = AnzeigePfad + "/programm"
	programmKopf = "X-Homes-Programm"
	wachKopf     = "X-Homes-Wach" // a reader joined the network: radio, network, address in ms, and the tries
	// the day of its last change (owner 2026-12-30: „die version sollte aber bitte auch das datum des builds darstellen“)
	programmVomKopf = "X-Homes-Programm-Vom"
)

// wachZeiten are what a reader said: four numbers, an older program's, or five and nothing else.
func wachZeiten(s string) (z [5]int, ok bool) {
	teile := strings.Split(s, " ")
	for i, t := range teile {
		n, err := strconv.Atoi(t)
		if len(teile) < 4 || len(teile) > len(z) || err != nil || n < 0 || n > 999999 {
			return z, false
		}
		z[i] = n
	}
	return z, true
}

// wachSagen keeps in the log how long a reader took to wake up (owner
// 2026-12-30: up to 60 s); as numbers, for the log blackens text.
func wachSagen(r *http.Request, id string) {
	if z, ok := wachZeiten(r.Header.Get(wachKopf)); ok {
		protokoll.Printf("homes: anzeige %s: awake, radio %d ms, network %d ms, address %d ms, tries %d, address kept %d", protokoll.Wort(id), z[0], z[1], z[2], z[3], z[4])
	}
}

// Programm is the Kobo's program as it lies in Homes' image.
type Programm struct {
	Gz    []byte
	Summe string // SHA-256 of the program itself

	Wurzel map[string][]byte // what else a new Kobo needs, by path (geraet_dazu.go)
	Vom    time.Time
}

// KoboProgramm reads it, and from wurzel what lies beside it on a Kobo; nil
// without one: then none is offered.
func KoboProgramm(datei, wurzel string) *Programm {
	gz, err := os.ReadFile(datei)
	if err != nil {
		return nil
	}
	z, err := gzip.NewReader(bytes.NewReader(gz))
	h := sha256.New()
	if err == nil {
		_, err = io.Copy(h, z)
	}
	if err != nil {
		protokoll.Printf("homes: anzeige: the Kobo's program: %v", err)
		return nil
	}
	p := &Programm{Gz: gz, Summe: hex.EncodeToString(h.Sum(nil)), Vom: time.Now()}
	if f, err := os.Open(wurzel); err == nil {
		defer f.Close()
		if p.Wurzel, err = Wurzel(f); err != nil {
			protokoll.Printf("homes: anzeige: what a new Kobo needs: %v", err)
		}
	}
	return p
}

// nennen tells a Kobo which program Homes has.
func (p *Programm) nennen(w http.ResponseWriter, r *http.Request) {
	if p != nil && r.Header.Get(programmKopf) != "" {
		w.Header().Set(programmKopf, p.Summe)
	}
}

// stand is the menu's line; "" for a display that does not say what it runs.
func (p *Programm) stand(r *http.Request) string {
	hat := r.Header.Get(programmKopf)
	if len(hat) < 6 {
		return ""
	}
	wort := "Software " + hat[:6]
	if t, err := time.Parse(time.DateOnly, r.Header.Get(programmVomKopf)); err == nil {
		wort += " vom " + t.Format("02.01.2006")
	}
	switch {
	case p == nil:
		return wort
	case hat == p.Summe:
		return wort + ", aktuell"
	}
	return wort + ", eine neue kommt von selbst"
}

func programmSagen(w http.ResponseWriter, _ *http.Request, cfg StartConfig, _ anzeige.Anzeige) {
	if cfg.Programm == nil {
		azFehler(w, http.StatusNotFound, saysAnzeigeNein)
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Write(cfg.Programm.Gz)
}
