package pages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/texte"
)

// „Möbel erkennen“ (owner 2026-12-18; 2026-12-19: Inkling 2 Mini + Qwen 3.6), an admin's, in a room's sheet with
// photos. The Rundgang runs it and keeps its results (ADR 0008 step 3): Homes sends the room's newest photos' ids
// (the Rundgang fetches them), shows the step while it runs, then one list, what both models saw sure, what one saw
// vermutet, each thing „stimmt“ / „stimmt nicht“ / „Umbenennen“, a missing one added; a model with no usable answer
// said by name. Homes keeps none of it and asks no model.

const (
	erkennenPfad  = HauskartePath + "/erkennen"
	erkennenFotos = 6
)

// erkennenDaten is what the Rundgang said for this page: its results, or why there are none (Fehler: it did not
// answer); An: the page shows the part at all (an admin, a Rundgang, photos kept).
type erkennenDaten struct {
	An     bool
	Fehler bool
	rundgang.Sicht
}

// erkennenHolen asks the Rundgang once per page, for an admin.
func erkennenHolen(r *http.Request, cfg StartConfig, admin bool) erkennenDaten {
	if !admin || cfg.Rundgang == nil || cfg.Plaetze == nil {
		return erkennenDaten{}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	s, err := cfg.Rundgang.Sicht(ctx)
	if err != nil {
		log.Printf("homes: hauskarte erkennen: the Rundgang: %v", err)
	}
	return erkennenDaten{An: true, Fehler: err != nil, Sicht: s}
}

// laeuftIn: the run going now is room raum's.
func (d erkennenDaten) laeuftIn(raum string) bool { return d.Stand != nil && d.Stand.Raum == raum }

// hauskarteErkennen is an admin's POST, sent on to the Rundgang: tun=start, a thing judged (name, urteil) or added
// (name), renamed (tun=umbenennen, neu), linked (tun=verbinden, geraet; still: its line hidden); then the room.
func hauskarteErkennen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	sp, raum, name := texte.Von(r), r.FormValue("raum"), r.FormValue("name")
	if r.Method != http.MethodPost || !fromHomes(r) || cfg.Rundgang == nil {
		http.Error(w, "Möbel erkennen startet ein Admin, auf Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second) // the Rundgang fetches the photos before it answers
	defer cancel()
	wort := rundgang.Wort{Raum: raum, Name: name, Tun: "urteil", Urteil: r.FormValue("urteil")}
	var err error
	switch g := r.FormValue("geraet"); r.FormValue("tun") {
	case "start":
		err = erkennenStarten(ctx, cfg, raum)
	case "verbinden": // which device a thing is, or its „nicht schaltbar“ hidden (hauskarte_verbinden.go)
		wort.Tun, wort.Geraet, err = "verbinden", g, rundgang.ErrWeg
		if r.FormValue("still") != "" {
			wort.Tun = "ausblenden"
		}
		if wort.Tun == "ausblenden" || g == "" || g == rundgang.Keine || ha.EntityRE.MatchString(g) {
			err = cfg.Rundgang.Sagen(ctx, wort)
		}
	case "umbenennen":
		wort.Tun, wort.Neu = "umbenennen", r.FormValue("neu")
		err = cfg.Rundgang.Sagen(ctx, wort)
	default:
		if wort.Urteil == "" {
			wort.Tun = "dazu"
		}
		err = cfg.Rundgang.Sagen(ctx, wort)
	}
	if code, satz := erkennenFehler(sp, err); code != 0 {
		log.Printf("homes: hauskarte erkennen %q room %q: %v", r.FormValue("tun"), raum, err)
		http.Error(w, satz, code)
		return
	}
	http.Redirect(w, r, HauskartePath+"?"+url.Values{"etage": {r.FormValue("etage")}, "raum": {raum}}.Encode(), http.StatusSeeOther) // the room's sheet open
}

// erkennenFehler is what the person reads when the Rundgang did not do it.
func erkennenFehler(sp texte.Sprache, err error) (int, string) {
	switch {
	case err == nil:
		return 0, ""
	case errors.Is(err, rundgang.ErrLaeuft):
		return http.StatusConflict, sp.T(texte.ErkennenLaeuftSchon)
	case errors.Is(err, rundgang.ErrWeg), errors.Is(err, errGeaendert):
		return http.StatusConflict, sp.T(texte.HauskarteBildGeaendert)
	case errors.Is(err, rundgang.ErrName):
		return http.StatusBadRequest, sp.T(texte.ErkennenNameFalsch)
	case errors.Is(err, rundgang.ErrKeinModell):
		return http.StatusServiceUnavailable, sp.T(texte.ErkennenKeinModell)
	}
	return http.StatusBadGateway, sp.T(texte.ErkennenRundgangWeg)
}

// erkennenStarten sends raum's newest photos' ids to the Rundgang, which fetches them from Homes.
func erkennenStarten(ctx context.Context, cfg StartConfig, raum string) error {
	ids, err := cfg.Plaetze.Fotos(raum)
	if len(ids) == 0 {
		return errors.Join(err, errGeaendert)
	}
	return cfg.Rundgang.Starten(ctx, raum, ids[max(0, len(ids)-erkennenFotos):])
}

// erkennenTeil is the room's part: the button, the step while it runs here, then each model's line and the one list.
func erkennenTeil(d erkennenDaten, sp texte.Sprache, etage, raum string, fotos int) string {
	if !d.An || fotos == 0 {
		return ""
	}
	esc, felder := html.EscapeString, verborgen("etage", etage)+verborgen("raum", raum)
	var b strings.Builder
	hier := d.laeuftIn(raum)
	b.WriteString(`<div class=erkennen data-teil="erkennen-` + esc(raum) + `"><form method=post action=` + erkennenPfad + `>` + felder + verborgen("tun", "start") + `<button class=zweit` + map[bool]string{true: " disabled"}[hier] + ` data-laeuft="` +
		esc(sp.T(texte.ErkennenStartet)) + `">` + esc(sp.T(texte.ErkennenKnopf)) + `</button></form>`)
	r, da := d.Raeume[raum]
	switch {
	case d.Fehler:
		return b.String() + `<p class=bad role=status>` + esc(sp.T(texte.ErkennenRundgangWeg)) + `</p></div>`
	case hier:
		return b.String() + `<p class="k erkennen-stand" role=status>` + esc(erkennenSchritt(sp, *d.Stand)+" "+sp.T(texte.ErkennenSprache)) + `</p></div>`
	case !da:
		return b.String() + `<p class=k>` + esc(fmt.Sprintf(sp.T(texte.ErkennenHinweis), erkennenFotos)) + `</p></div>`
	}
	b.WriteString(`<ul class="k erkennen-modelle">`)
	brauchbar := 0
	for _, a := range r.Modelle {
		brauchbar += map[bool]int{true: 1}[a.Brauchbar()]
		b.WriteString(erkennenModell(sp, d.ZeitMin, a))
	}
	b.WriteString(`</ul>`)
	switch {
	case brauchbar == 0 && len(r.Dinge) == 0:
		b.WriteString(`<p class=bad role=status>` + esc(sp.T(texte.ErkennenKeines)) + `</p>`)
	case brauchbar == 1:
		b.WriteString(`<p class=k>` + esc(sp.T(texte.ErkennenNurEines)) + `</p>`)
	}
	b.WriteString(`<ul class=erkennen-dinge>`)
	for _, e := range r.Dinge {
		b.WriteString(erkennenDing(sp, felder, e))
	}
	return b.String() + `</ul><form class=erkennen-dazu method=post action=` + erkennenPfad + `>` + felder + `<input name=name required maxlength=80 aria-label="` +
		esc(sp.T(texte.ErkennenDazu)) + `" placeholder="` + esc(sp.T(texte.ErkennenDazu)) + `"><button class=zweit data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` +
		esc(sp.T(texte.ErkennenDazuKnopf)) + `</button></form></div>`
}

// erkennenSchritt is the run's step in words.
func erkennenSchritt(sp texte.Sprache, s rundgang.Stand) string {
	switch {
	case s.Ordnet:
		return fmt.Sprintf(sp.T(texte.ErkennenOrdnet), s.Name)
	case s.Nochmal:
		return fmt.Sprintf(sp.T(texte.ErkennenNochmal), s.Name, s.I, s.N)
	case s.Startet:
		return fmt.Sprintf(sp.T(texte.ErkennenStartetNoch), s.Name, s.I, s.N)
	case s.Laedt:
		return fmt.Sprintf(sp.T(texte.ErkennenLaedt), s.Name, s.I, s.N)
	}
	return fmt.Sprintf(sp.T(texte.ErkennenSchaut), s.Name, cmp.Or(map[int]string{1: sp.T(texte.HauskarteFotosEins)}[s.Fotos], fmt.Sprintf(sp.T(texte.HauskarteFotosN), s.Fotos)), s.I, s.N)
}

// erkennenModell is one model's line: what it saw and how long it took, or in plain words why nothing.
func erkennenModell(sp texte.Sprache, zeitMin int, a rundgang.Modell) string {
	esc := html.EscapeString
	satz := fmt.Sprintf(sp.T(texte.ErkennenGesehen), a.Dinge, int(a.Sekunden+0.5))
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
			"zeit": fmt.Sprintf(sp.T(texte.ErkennenZeit), zeitMin)}[a.Fehler]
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

// erkennenDing is one thing of the list: its name and the others it was given, size and place, sure or vermutet
// (by whom), the owner's „stimmt“ / „stimmt nicht“ pressed where he said it, and „Umbenennen“ with its name to change.
func erkennenDing(sp texte.Sprache, felder string, e rundgang.Ding) string {
	esc := html.EscapeString
	marke := `<span class="schild sicher">` + esc(sp.T(texte.ErkennenSicher)) + `</span>`
	switch {
	case e.Urteil == "nein":
		marke = ""
	case e.Ergaenzt:
		marke = `<span class="schild sicher">` + esc(sp.T(texte.ErkennenErgaenzt)) + `</span>`
	case !e.Sicher:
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
	return b + `</span><details class=umbenennen><summary>` + esc(sp.T(texte.ErkennenUmbenennen)) + `</summary><form method=post action=` + erkennenPfad + `>` + felder +
		verborgen("tun", "umbenennen") + verborgen("name", e.Name) + `<input name=neu maxlength=80 value="` + esc(e.Name) + `" aria-label="` + esc(sp.T(texte.ErkennenNeuerName)) +
		`"><button class=zweit data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` + esc(sp.T(texte.WerSpeichern)) + `</button></form></details></li>`
}

// erkennenTakt is how often the Hauskarte fetches itself again: every 3 s while a run goes, else n.
func erkennenTakt(d erkennenDaten, n int) int {
	if d.Stand != nil {
		return 3
	}
	return n
}

const erkennenStyle = `<style>.erkennen{margin:10px 0}.erkennen-modelle{padding:0;list-style:none;margin:8px 0}.erkennen-modelle li{margin:2px 0}
.erkennen-dinge{padding:0;list-style:none}.erkennen-dinge li{padding:6px 0;border-top:1px solid var(--edge)}.erkennen-dinge .knoepfe{display:flex;gap:6px;margin-top:4px}
.erkennen-dinge li.nein>b{text-decoration:line-through;opacity:.6}.erkennen .schild{font-size:.8em;padding:1px 6px;border-radius:8px;border:1px solid var(--edge)}
.erkennen .schild.sicher{background:var(--accent);color:var(--accent-ink);border-color:var(--accent)}
.erkennen-dinge form{margin:0}.erkennen [aria-pressed=true]{background:var(--accent);color:var(--accent-ink)}.erkennen pre{white-space:pre-wrap;font-size:.8em;max-height:12em;overflow:auto}
.erkennen .umbenennen summary{font-size:.85em;color:var(--muted);margin-top:4px}.erkennen .umbenennen form{display:flex;gap:6px;margin-top:4px}.erkennen .umbenennen input{flex:1;min-width:0}
.erkennen-dazu{display:flex;gap:6px}.erkennen-dazu input{flex:1;min-width:0}.erkennen .bad{color:var(--bad)}</style>`
