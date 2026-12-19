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
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/texte"
)

// „Möbel erkennen“ (owner 2026-12-18; 2026-12-19: Inkling 2 Mini + Qwen 3.6), an admin's, in a room's
// sheet with photos: its newest, at most 1024 pixels, to the two models in turn (package erkennen); the
// step while it runs; then one list, what both saw sure, what one saw vermutet, each thing „stimmt“ /
// „stimmt nicht“, a missing one added; a model with no usable answer said by name.

const (
	erkennenPfad  = HauskartePath + "/erkennen"
	erkennenFotos = 6
)

// hauskarteErkennen is an admin's POST: tun=start, a thing judged (name, urteil) or added (name), linked (tun=verbinden,
// name, geraet; still: its line hidden); then the room.
func hauskarteErkennen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	sp, raum := texte.Von(r), r.FormValue("raum")
	if r.Method != http.MethodPost || !fromHomes(r) || cfg.Erkennen == nil {
		http.Error(w, "Möbel erkennen startet ein Admin, auf Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	var err error
	switch g := r.FormValue("geraet"); r.FormValue("tun") {
	case "start":
		err = erkennenStarten(cfg, raum)
	case "verbinden": // which device a thing is, or its „nicht schaltbar“ hidden (hauskarte_verbinden.go)
		err = os.ErrNotExist
		if g == "" || g == erkennen.Keine || ha.EntityRE.MatchString(g) {
			err = cfg.Erkennen.Verbinden(raum, r.FormValue("name"), g, r.FormValue("still") != "")
		}
	default:
		err = cfg.Erkennen.Urteilen(raum, r.FormValue("name"), r.FormValue("urteil"))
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
	http.Redirect(w, r, HauskartePath+"?"+url.Values{"etage": {r.FormValue("etage")}, "raum": {raum}}.Encode(), http.StatusSeeOther) // the room's sheet open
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

// erkennenTeil is the room's part: the button, the step while it runs here, then each model's line and the one list.
func erkennenTeil(cfg StartConfig, sp texte.Sprache, etage, raum string, fotos int) string {
	if cfg.Erkennen == nil || fotos == 0 {
		return ""
	}
	esc, felder := html.EscapeString, verborgen("etage", etage)+verborgen("raum", raum)
	var b strings.Builder
	s := cfg.Erkennen.Jetzt()
	hier := s.Laeuft && s.Raum == raum
	b.WriteString(`<div class=erkennen data-teil="erkennen-` + esc(raum) + `"><form method=post action=` + erkennenPfad + `>` + felder + verborgen("tun", "start") + `<button class=zweit` + map[bool]string{true: " disabled"}[hier] + ` data-laeuft="` +
		esc(sp.T(texte.ErkennenStartet)) + `">` + esc(sp.T(texte.ErkennenKnopf)) + `</button></form>`)
	all, err := cfg.Erkennen.Alle()
	if err != nil {
		log.Printf("homes: hauskarte erkennen: %v", err)
	}
	switch {
	case hier:
		satz := fmt.Sprintf(sp.T(texte.ErkennenSchaut), s.Name, cmp.Or(map[int]string{1: sp.T(texte.HauskarteFotosEins)}[s.Fotos], fmt.Sprintf(sp.T(texte.HauskarteFotosN), s.Fotos)), s.I, s.N)
		if s.Ordnet {
			satz = fmt.Sprintf(sp.T(texte.ErkennenOrdnet), s.Name)
		} else if s.Nochmal {
			satz = fmt.Sprintf(sp.T(texte.ErkennenNochmal), s.Name, s.I, s.N)
		} else if s.Startet {
			satz = fmt.Sprintf(sp.T(texte.ErkennenStartetNoch), s.Name, s.I, s.N)
		} else if s.Laedt {
			satz = fmt.Sprintf(sp.T(texte.ErkennenLaedt), s.Name, s.I, s.N)
		}
		return b.String() + `<p class="k erkennen-stand" role=status>` + esc(satz+" "+sp.T(texte.ErkennenSprache)) + `</p></div>`
	case len(all[raum]) == 0:
		return b.String() + `<p class=k>` + esc(fmt.Sprintf(sp.T(texte.ErkennenHinweis), erkennenFotos)) + `</p></div>`
	}
	b.WriteString(`<ul class="k erkennen-modelle">`)
	brauchbar := 0
	for _, a := range all[raum] {
		if a.VomModell() {
			brauchbar += map[bool]int{true: 1}[a.Brauchbar()]
			b.WriteString(erkennenModell(cfg, sp, a))
		}
	}
	b.WriteString(`</ul>`)
	liste := erkennen.Liste(all[raum])
	switch {
	case brauchbar == 0 && len(liste) == 0:
		b.WriteString(`<p class=bad role=status>` + esc(sp.T(texte.ErkennenKeines)) + `</p>`)
	case brauchbar == 1:
		b.WriteString(`<p class=k>` + esc(sp.T(texte.ErkennenNurEines)) + `</p>`)
	}
	b.WriteString(`<ul class=erkennen-dinge>`)
	for _, e := range liste {
		b.WriteString(erkennenDing(sp, felder, e))
	}
	return b.String() + `</ul><form class=erkennen-dazu method=post action=` + erkennenPfad + `>` + felder + `<input name=name required maxlength=80 aria-label="` +
		esc(sp.T(texte.ErkennenDazu)) + `" placeholder="` + esc(sp.T(texte.ErkennenDazu)) + `"><button class=zweit data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` +
		esc(sp.T(texte.ErkennenDazuKnopf)) + `</button></form></div>`
}

// erkennenModell is one model's line: what it saw and how long it took, or in plain words why nothing.
func erkennenModell(cfg StartConfig, sp texte.Sprache, a erkennen.Antwort) string {
	esc := html.EscapeString
	satz := fmt.Sprintf(sp.T(texte.ErkennenGesehen), len(a.Dinge), int(a.Sekunden+0.5))
	if a.HoeheM > 0 {
		satz += " · " + fmt.Sprintf(sp.T(texte.ErkennenHoehe), strings.ReplaceAll(strconv.FormatFloat(a.HoeheM, 'f', 1, 64), ".", ","), a.Sicherheit)
	}
	for i, ja := range []bool{a.Tuer, a.Fenster, a.Treppe} {
		if ja {
			satz += " · " + sp.T([]texte.ID{texte.ErkennenTuer, texte.ErkennenFenster, texte.ErkennenTreppe}[i])
		}
	}
	klasse, roh := "", ""
	if !a.Brauchbar() {
		klasse = ` class=bad`
		satz = map[string]string{"fehlt": sp.T(texte.ErkennenFehlt), "besetzt": fmt.Sprintf(sp.T(texte.ErkennenBesetzt), a.Wer),
			"zeit": fmt.Sprintf(sp.T(texte.ErkennenZeit), int(math.Ceil(cfg.Erkennen.Zeit.Minutes())))}[a.Fehler]
		if grund := map[string]texte.ID{"liste": texte.ErkennenGrundListe, "schleife": texte.ErkennenGrundSchleife, "abgeschnitten": texte.ErkennenGrundLang}[a.Grund]; grund != "" {
			satz = fmt.Sprintf(sp.T(texte.ErkennenUnbrauchbar), sp.T(grund))
		}
		if a.Grund == "laden" {
			satz = sp.T(texte.ErkennenStartNicht)
		}
		satz = cmp.Or(satz, sp.T(texte.ErkennenKaputt))
	}
	if a.Roh != "" {
		roh = `<details><summary>` + esc(sp.T(texte.ErkennenRoh)) + `</summary><pre>` + esc(a.Roh) + `</pre></details>`
	}
	return `<li` + klasse + `><b>` + esc(a.Name) + `</b>: ` + esc(satz) + roh + `</li>`
}

// erkennenDing is one thing of the list: its name and the others it was given, size and place,
// sure or vermutet (by whom), the owner's „stimmt“ / „stimmt nicht“ pressed where he said it.
func erkennenDing(sp texte.Sprache, felder string, e erkennen.Eintrag) string {
	esc := html.EscapeString
	marke := `<span class="schild sicher">` + esc(sp.T(texte.ErkennenSicher)) + `</span>`
	switch {
	case e.Urteil == "nein":
		marke = ""
	case e.Ergaenzt:
		marke = `<span class="schild sicher">` + esc(sp.T(texte.ErkennenErgaenzt)) + `</span>`
	case !e.Sicher():
		marke = `<span class=schild>` + esc(fmt.Sprintf(sp.T(texte.ErkennenVermutet), strings.Join(e.Von, ", "))) + `</span>`
	}
	zeile := strings.Trim(e.Groesse+" · "+e.Wo, " ·")
	if len(e.Auch) > 0 {
		zeile = strings.Trim(fmt.Sprintf(sp.T(texte.ErkennenAuch), strings.Join(e.Auch, ", "))+" · "+zeile, " ·")
	}
	b := `<li` + map[bool]string{true: ` class=nein`}[e.Urteil == "nein"] + `><b>` + esc(e.Name) + `</b> ` + marke + ` <span class=k>` + esc(zeile) + `</span><span class=knoepfe>`
	for _, u := range []string{"ja", "nein"} {
		b += `<form method=post action=` + erkennenPfad + `>` + felder + verborgen("name", e.Name) + verborgen("urteil", u) + `<button class=zweit aria-pressed=` +
			strconv.FormatBool(e.Urteil == u) + `>` + esc(sp.T(map[string]texte.ID{"ja": texte.ErkennenJa, "nein": texte.ErkennenNein}[u])) + `</button></form>`
	}
	return b + `</span></li>`
}

// erkennenTakt is how often the Hauskarte fetches itself again: every 3 s while a run goes, else n.
func erkennenTakt(cfg StartConfig, n int) int {
	if cfg.Erkennen != nil && cfg.Erkennen.Jetzt().Laeuft {
		return 3
	}
	return n
}

const erkennenStyle = `<style>.erkennen{margin:10px 0}.erkennen-modelle{padding:0;list-style:none;margin:8px 0}.erkennen-modelle li{margin:2px 0}
.erkennen-dinge{padding:0;list-style:none}.erkennen-dinge li{padding:6px 0;border-top:1px solid var(--edge)}.erkennen-dinge .knoepfe{display:flex;gap:6px;margin-top:4px}
.erkennen-dinge li.nein>b{text-decoration:line-through;opacity:.6}.erkennen .schild{font-size:.8em;padding:1px 6px;border-radius:8px;border:1px solid var(--edge)}
.erkennen .schild.sicher{background:var(--accent);color:var(--accent-ink);border-color:var(--accent)}
.erkennen-dinge form{margin:0}.erkennen [aria-pressed=true]{background:var(--accent);color:var(--accent-ink)}.erkennen pre{white-space:pre-wrap;font-size:.8em;max-height:12em;overflow:auto}
.erkennen-dazu{display:flex;gap:6px}.erkennen-dazu input{flex:1;min-width:0}.erkennen .bad{color:var(--bad)}</style>`
