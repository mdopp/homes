package pages

import (
	"cmp"
	"errors"
	"fmt"
	"html"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/erkennen"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/texte"
)

// „Möbel erkennen (Probe)“ (owner 2026-12-18), an admin's, in a room's fold with photos: its newest,
// at most 1024 pixels, to each vision model (package erkennen); the step while it runs; then one card
// per model, each thing „stimmt“ / „stimmt nicht“, a missing one added; each model's count below.

const (
	erkennenPfad  = HauskartePath + "/erkennen"
	erkennenFotos = 6
)

// hauskarteErkennen is an admin's POST: tun=start, a thing judged (i, urteil) or added (name); then the room.
func hauskarteErkennen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	sp, raum := texte.Von(r), r.FormValue("raum")
	if r.Method != http.MethodPost || !fromHomes(r) || cfg.Erkennen == nil {
		http.Error(w, "Möbel erkennen startet ein Admin, auf Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	var err error
	if r.FormValue("tun") == "start" {
		err = erkennenStarten(cfg, raum)
	} else {
		i, _ := strconv.Atoi(r.FormValue("i"))
		err = cfg.Erkennen.Urteilen(raum, r.FormValue("modell"), i, r.FormValue("urteil"), r.FormValue("name"))
	}
	if errors.Is(err, os.ErrNotExist) {
		err = errGeaendert
	}
	if code, satz := bildFehler(sp, err); errors.Is(err, erkennen.ErrLaeuft) {
		http.Error(w, sp.T(texte.ErkennenLaeuftSchon), http.StatusConflict)
		return
	} else if code != 0 {
		log.Printf("homes: hauskarte erkennen %q room %q: %v", r.FormValue("tun"), raum, err)
		http.Error(w, satz, code)
		return
	}
	http.Redirect(w, r, HauskartePath+"?"+url.Values{"einrichten": {"1"}, "etage": {r.FormValue("etage")}, "raum": {raum}}.Encode()+"#raum-"+raum, http.StatusSeeOther)
}

// erkennenStarten sends raum's newest photos, made smaller, to the probe.
func erkennenStarten(cfg StartConfig, raum string) error {
	ids, err := cfg.Plaetze.Fotos(raum)
	if len(ids) == 0 {
		return errors.Join(err, errGeaendert)
	}
	var fotos [][]byte
	for _, id := range ids[max(0, len(ids)-erkennenFotos):] {
		b, err := os.ReadFile(cfg.Plaetze.FotoPfad(raum, id, false))
		if err == nil {
			b, err = kontaktantwort.Bild(b, plaetze.BildBytes, 1024)
		}
		if err != nil {
			return err
		}
		fotos = append(fotos, b)
	}
	return cfg.Erkennen.Starten(raum, fotos)
}

// erkennenTeil is the room's probe: the button, the step while it runs here, each model's answer.
func erkennenTeil(cfg StartConfig, sp texte.Sprache, etage, raum string, fotos int) string {
	if cfg.Erkennen == nil || fotos == 0 {
		return ""
	}
	esc, felder := html.EscapeString, verborgen("etage", etage)+verborgen("raum", raum)
	var b strings.Builder
	s := cfg.Erkennen.Jetzt()
	b.WriteString(`<div class=erkennen><form method=post action=` + erkennenPfad + `>` + felder + verborgen("tun", "start") + `<button class=zweit` + map[bool]string{true: " disabled"}[s.Laeuft && s.Raum == raum] + ` data-laeuft="` +
		esc(sp.T(texte.ErkennenStartet)) + `">` + esc(sp.T(texte.ErkennenKnopf)) + `</button></form>`)
	if s.Laeuft && s.Raum == raum {
		satz := fmt.Sprintf(sp.T(texte.ErkennenSchaut), s.Name, cmp.Or(map[int]string{1: sp.T(texte.HauskarteFotosEins)}[s.Fotos], fmt.Sprintf(sp.T(texte.HauskarteFotosN), s.Fotos)), s.I, s.N)
		if s.Laedt {
			satz = fmt.Sprintf(sp.T(texte.ErkennenLaedt), s.Name, s.I, s.N)
		}
		b.WriteString(`<p class="k erkennen-stand" role=status>` + esc(satz+" "+sp.T(texte.ErkennenSprache)) + `</p>`)
	} else {
		b.WriteString(`<p class=k>` + esc(fmt.Sprintf(sp.T(texte.ErkennenHinweis), erkennenFotos)) + `</p>`)
	}
	all, err := cfg.Erkennen.Alle()
	if err != nil {
		log.Printf("homes: hauskarte erkennen: %v", err)
	}
	b.WriteString(`<div class=erkennen-modelle>`)
	for _, a := range all[raum] {
		b.WriteString(erkennenKarte(cfg, sp, felder+verborgen("modell", a.Modell), a))
	}
	return b.String() + `</div></div>`
}

// erkennenKarte is one model's answer: time, height, what it saw, or why none.
func erkennenKarte(cfg StartConfig, sp texte.Sprache, felder string, a erkennen.Antwort) string {
	esc := html.EscapeString
	kopf := []string{fmt.Sprintf(sp.T(texte.ErkennenDauer), int(a.Sekunden+0.5))}
	if a.HoeheM > 0 {
		kopf = append(kopf, fmt.Sprintf(sp.T(texte.ErkennenHoehe), strings.ReplaceAll(strconv.FormatFloat(a.HoeheM, 'f', 1, 64), ".", ","), a.Sicherheit))
	}
	for i, ja := range []bool{a.Tuer, a.Fenster, a.Treppe} {
		if ja {
			kopf = append(kopf, sp.T([]texte.ID{texte.ErkennenTuer, texte.ErkennenFenster, texte.ErkennenTreppe}[i]))
		}
	}
	b := `<article class="erkennen-modell karte"><h3>` + esc(a.Name) + `</h3><p class=k>` + esc(strings.Join(kopf, " · ")) + `</p>`
	if satz := map[string]string{"fehlt": sp.T(texte.ErkennenFehlt), "besetzt": fmt.Sprintf(sp.T(texte.ErkennenBesetzt), a.Wer), "kaputt": sp.T(texte.ErkennenKaputt),
		"zeit": fmt.Sprintf(sp.T(texte.ErkennenZeit), int(math.Ceil(cfg.Erkennen.Zeit.Minutes())))}[a.Fehler]; a.Fehler != "" {
		return b + `<p class=bad>` + esc(cmp.Or(satz, sp.T(texte.ErkennenKaputt))) + `</p></article>`
	}
	if a.Roh != "" {
		b += `<p class=k>` + esc(sp.T(texte.ErkennenRoh)) + `</p><pre>` + esc(a.Roh) + `</pre>`
	}
	b += `<ul class=erkennen-dinge>`
	for i, d := range a.Dinge {
		b += `<li><b>` + esc(d.Name) + `</b> ` + esc(strings.Trim(d.Groesse+" · "+d.Wo, " ·")) + `<span class=knoepfe>`
		if d.Ergaenzt {
			b += `<em>` + esc(sp.T(texte.ErkennenFehlte)) + `</em></span></li>`
			continue
		}
		for _, u := range []string{"ja", "nein"} {
			b += `<form method=post action=` + erkennenPfad + `>` + felder + verborgen("i", strconv.Itoa(i)) + verborgen("urteil", u) + `<button class=zweit aria-pressed=` +
				strconv.FormatBool(d.Urteil == u) + `>` + esc(sp.T(map[string]texte.ID{"ja": texte.ErkennenJa, "nein": texte.ErkennenNein}[u])) + `</button></form>`
		}
		b += `</span></li>`
	}
	return b + `</ul><form class=erkennen-dazu method=post action=` + erkennenPfad + `>` + felder + verborgen("i", "-1") + `<input name=name required maxlength=80 aria-label="` +
		esc(sp.T(texte.ErkennenDazu)) + `" placeholder="` + esc(sp.T(texte.ErkennenDazu)) + `"><button class=zweit data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` +
		esc(sp.T(texte.ErkennenDazuKnopf)) + `</button></form></article>`
}

// erkennenTakt is how often the Hauskarte fetches itself again: every 3 s while a probe runs, else n.
func erkennenTakt(cfg StartConfig, n int) int {
	if cfg.Erkennen != nil && cfg.Erkennen.Jetzt().Laeuft {
		return 3
	}
	return n
}

// erkennenBilanz is each model across the rooms, under them.
func erkennenBilanz(cfg StartConfig, sp texte.Sprache) string {
	if cfg.Erkennen == nil {
		return ""
	}
	out := erkennenStyle
	all, _ := cfg.Erkennen.Alle()
	bs := erkennen.Bilanzen(all)
	if len(bs) == 0 {
		return out
	}
	out += `<section class=karte id=erkennen><h2>` + html.EscapeString(sp.T(texte.ErkennenBilanz)) + `</h2><p class=k>` + html.EscapeString(sp.T(texte.ErkennenBilanzHinweis)) + `</p><ul>`
	for _, b := range bs {
		zeile := fmt.Sprintf(sp.T(texte.ErkennenBilanzOffen), b.Name, b.Genannt, b.Fehlten, int(b.Sekunden+0.5), b.Raeume)
		if b.Ja+b.Nein > 0 {
			zeile = fmt.Sprintf(sp.T(texte.ErkennenBilanzZeile), b.Name, b.Ja*100/(b.Ja+b.Nein), b.Ja, b.Ja+b.Nein, b.Fehlten, int(b.Sekunden+0.5), b.Raeume)
		}
		out += `<li>` + html.EscapeString(zeile) + `</li>`
	}
	return out + `</ul></section>`
}

const erkennenStyle = `<style>.erkennen{margin:10px 0}.erkennen-modelle{display:grid;gap:10px;grid-template-columns:repeat(auto-fill,minmax(260px,1fr))}.erkennen-modell h3{margin:0 0 4px}
.erkennen-dinge{padding:0;list-style:none}.erkennen-dinge li{padding:6px 0;border-top:1px solid var(--edge)}.erkennen-dinge .knoepfe{display:flex;gap:6px;margin-top:4px}
.erkennen-dinge form{margin:0}.erkennen [aria-pressed=true]{background:var(--accent);color:var(--accent-ink)}.erkennen pre{white-space:pre-wrap;font-size:.8em;max-height:12em;overflow:auto}
.erkennen-dazu{display:flex;gap:6px}.erkennen-dazu input{flex:1;min-width:0}.erkennen .bad{color:var(--bad)}</style>`
