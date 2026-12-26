package pages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/warten"
)

// FuerDich is the one place for what is a person's to do (owner 2026-12-22:
// „nur noch eine Stelle, ‚Für dich‘“). „Entscheiden“ is what goes on only
// when she says so, exactly what every surface counts (internal/warten);
// „Wenn du mal Zeit hast“ is the rest, without a number and never folded
// (owner 2026-12-24: who opened it wants to see it), what matters most
// first, each put off or put away with a tap. Nothing moves from the second to the first by its age.
func FuerDich(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != warten.Pfad {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/start", "Zur Startseite"}.write(w, r, cfg)
			return
		}
		if r.Method == http.MethodPost {
			fuerDichTun(w, r, cfg)
			return
		}
		if showOnly(w, r, "Für dich") {
			fuerDichSeite(w, r, cfg, "")
		}
	}
}

// fd is a word of the page in the reader's language.
func fd(r *http.Request) func(string) string {
	return func(id string) string { return texte.Von(r).T(texte.ID("fuer-dich." + id)) }
}

// spaeterTage is „Später“: one tap, four weeks.
const spaeterTage = 28

func fuerDichSeite(w http.ResponseWriter, r *http.Request, cfg StartConfig, gesagt string) {
	st, zeit, weg, stumm := fuerDichLesen(r, cfg)
	t, esc := fd(r), html.EscapeString
	titel := texte.Von(r).T(texte.NavAufgaben)
	b := familyHead(r, cfg, titel)
	b.WriteString(fuerDichStyle + "<h1>" + esc(titel) + "</h1>")
	if gesagt != "" {
		b.WriteString("<p class=gesagt role=status>" + esc(gesagt) + "</p>")
	}
	for _, s := range stumm {
		b.WriteString("<p class=gelb role=status>" + esc(s) + "</p>")
	}
	switch {
	case len(st.Eintraege) > 0:
		b.WriteString(`<section aria-labelledby=entscheiden><h2 id=entscheiden>` + esc(t("entscheiden")) + ` <span class=orange data-anzahl>` + strconv.Itoa(st.Anzahl) + `</span></h2>`)
		for _, e := range st.Eintraege {
			b.WriteString(entscheidenKarte(t, e))
		}
		b.WriteString("</section>")
	case len(stumm) > 0: // what is missing is said above
	case len(zeit) > 0:
		b.WriteString("<p class=ruhe>" + esc(t("nichts-entscheiden")) + "</p>")
	default:
		b.WriteString("<p class=ruhe>" + esc(t("nichts")) + "</p>")
	}
	if len(zeit) > 0 {
		b.WriteString(`<section class=zeit aria-labelledby=zeit><h2 id=zeit>` + esc(t("zeit")) + `</h2><ul>` + zeitZeilen(t, zeit) + "</ul></section>")
	}
	if len(weg) > 0 {
		b.WriteString(`<details class=weggelegt><summary>` + esc(t("weggelegt")) + `</summary><ul>`)
		for _, a := range weg {
			b.WriteString("<li><span>" + esc(a.titel) + "</span>" + fuerDichForm(t, "zurueck", a, "leise") + "</li>")
		}
		b.WriteString("</ul></details>")
	}
	writePage(w, http.StatusOK, b)
}

// zeitTeilen parts the rows into what is there now, in the page's order,
// and what the viewer put away.
func zeitTeilen(r *http.Request, cfg StartConfig, as []aufgabe) (zeit, weg []aufgabe) {
	now, _ := cfg.clock()
	fort := cfg.Weg.Von(r.Header.Get("Remote-User"), now)
	for _, a := range as {
		switch {
		case a.erledigt:
		case a.bis != "" || fort[a.schluessel()] != "":
			weg = append(weg, a)
		default:
			zeit = append(zeit, a)
		}
	}
	slices.SortStableFunc(zeit, func(a, b aufgabe) int { return a.rang() - b.rang() })
	return zeit, weg
}

// schuetzt are the words of what keeps the household's data: a second disk,
// a copy outside the house, the second factor.
var schuetzt = regexp.MustCompile(`(?i)sicherung|backup|festplatte|spiegel|wiederherstell|zweite[rn]? faktor|verschlüssel`)

// rang is a row's place in „Wenn du mal Zeit hast“: what protects the
// household's data first, an app's setup last.
func (a aufgabe) rang() int {
	switch {
	case schuetzt.MatchString(a.titel + " " + a.warum + " " + a.fertigWenn):
		return 0
	case a.modul != "":
		return 9
	}
	return a.art
}

// fuerDichLesen is the page's two parts for the viewer, what she put away,
// and a sentence for each source that did not answer.
func fuerDichLesen(r *http.Request, cfg StartConfig) (st warten.Stand, zeit, weg []aufgabe, stumm []string) {
	user, sp := r.Header.Get("Remote-User"), texte.Von(r)
	var l laibTeil
	var lerr error
	var pflege []warten.Eintrag
	reads := []func(context.Context){func(ctx context.Context) { cfg.Einrichtung.Pruefen(ctx, user) }, // a module's own check (Jellyfin)
		func(ctx context.Context) { st = cfg.Wartet.Fuer(ctx, sp, user, isAdmin(r)) }, func(context.Context) { l, lerr = aufgabenLesen(r, cfg, false) }}
	if isAdmin(r) {
		reads = append(reads, func(ctx context.Context) { pflege = cfg.Wartet.Pflege(ctx, sp) })
	}
	fetch(r, reads...)
	stumm = st.Stumm
	if lerr != nil && !errors.Is(lerr, laib.ErrNoTool) {
		stumm = append(stumm, sp.T(saysAufgabenNicht))
	}
	for _, p := range l.plugins {
		if p.Still {
			stumm = append(stumm, fmt.Sprintf(sp.T("fuer-dich.stumm.dienst"), p.Name))
		}
	}
	alle := aufgabenListe(r, cfg, l)
	for _, e := range pflege {
		alle = append(alle, aufgabe{titel: e.Titel, warum: e.Warum, href: e.Link, extern: fd(r)("ansehen"), art: artEinrichten, name: e.ID})
	}
	zeit, weg = zeitTeilen(r, cfg, alle)
	return st, zeit, weg, stumm
}

// schluessel names a row for „Später“ and „Nicht nötig“.
func (a aufgabe) schluessel() string {
	if a.modul != "" {
		return "modul-" + a.modul
	}
	return cmp.Or(a.name, a.titel)
}

// entscheidenWort is an item's one button, by where it leads.
var entscheidenWort = map[string]string{warten.Entscheidung: "oeffnen", warten.Frage: "antworten", warten.Pruefung: "ansehen", warten.Anfrage: "beantworten"}

// entscheidenKarte is one item: what it is about, its sentence, the one
// button that leads there. A card that is stuck asks what it can: go on or
// end; the worker's report is behind „Mehr“.
func entscheidenKarte(t func(string) string, e warten.Eintrag) string {
	esc := html.EscapeString
	var b strings.Builder
	b.WriteString(`<article class=karte data-fuer-dich="` + esc(e.ID) + `"><h3>` + esc(e.Titel) + `</h3><p>` + mitLinks(e.Warum) + `</p><div class=wege>`)
	if e.Art == warten.Fehler {
		a := aufgabe{name: e.ID}
		b.WriteString(fuerDichForm(t, "weiter", a, "haupt") + fuerDichFrage(t, "beenden", a, "neben", fmt.Sprintf(t("beenden.frage"), e.Titel)))
	} else if wer, ok := strings.CutPrefix(e.ID, warten.GastVor); ok {
		b.WriteString(fuerDichForm(t, "herein", aufgabe{name: wer}, "haupt") + fuerDichForm(t, "hinaus", aufgabe{name: wer}, "neben"))
	} else if e.Link != "" {
		b.WriteString(`<a class=haupt href="` + esc(e.Link) + `">` + esc(t(entscheidenWort[e.Art])) + `</a>`)
	}
	b.WriteString("</div>")
	if e.Mehr != "" {
		b.WriteString(`<details class=mehr><summary>` + esc(t("mehr")) + `</summary><p>` + esc(e.Mehr) + `</p>`)
		if e.Link != "" {
			b.WriteString(`<p><a href="` + esc(e.Link) + `">` + esc(t("auftrag")) + `</a></p>`)
		}
		b.WriteString(`</details>`)
	}
	return b.String() + "</article>"
}

// zeitZeilen are things for another day, each with its sentence, the one
// button there, „Später“ and „Nicht nötig“. What waits for one, or what is
// unprotected without it, its sentence may say; it never urges. „Erledigt“
// is the button only where nothing else can tell: what Laib measures itself
// (fertigWenn) leads there.
func zeitZeilen(t func(string) string, as []aufgabe) string {
	var b strings.Builder
	for _, a := range as {
		b.WriteString(`<li data-zeit="` + html.EscapeString(a.schluessel()) + `"`)
		if a.laib > 0 {
			b.WriteString(` id=aufgabe-` + strconv.Itoa(a.laib))
		}
		b.WriteString("><b>" + html.EscapeString(a.titel) + "</b>")
		if s := a.sagt(); s != "" {
			b.WriteString("<p>" + mitLinks(s) + "</p>")
		}
		b.WriteString("<div class=wege>")
		switch {
		case a.gespraech > 0:
			b.WriteString(mitAssistent(a.gespraech))
		case a.href != "":
			wort := cmp.Or(a.extern, t(map[bool]string{true: "einrichten", false: "ansehen"}[a.art == artEinrichten && a.laib == 0]))
			b.WriteString(`<a class=haupt href="` + html.EscapeString(a.href) + `">` + html.EscapeString(wort) + `</a>`)
		case a.laib > 0 && a.fertigWenn == "":
			b.WriteString(fuerDichForm(t, "erledigt", a, "haupt"))
		}
		b.WriteString(fuerDichForm(t, "spaeter", a, "leise"))
		if a.laib > 0 { // Laib closes it for everyone it was for: asked once
			b.WriteString(fuerDichFrage(t, "nicht", a, "leise", fmt.Sprintf(t("nicht.frage"), a.titel)))
		} else {
			b.WriteString(fuerDichForm(t, "nicht", a, "leise"))
		}
		b.WriteString("</div></li>")
	}
	return b.String()
}

func fuerDichForm(t func(string) string, tun string, a aufgabe, klasse string) string {
	return fuerDichFrage(t, tun, a, klasse, "")
}

// fuerDichFrage is one button that posts tun for a, after frage when there is one.
func fuerDichFrage(t func(string) string, tun string, a aufgabe, klasse, frage string) string {
	esc := html.EscapeString
	if frage != "" {
		frage = ` data-frage="` + esc(frage) + `"`
	}
	return `<form method=post action=` + warten.Pfad + frage + `><input type=hidden name=tun value=` + tun + `><input type=hidden name=id value=` + strconv.Itoa(a.laib) +
		`><input type=hidden name=name value="` + esc(a.schluessel()) + `"><button class=` + klasse + ` data-laeuft="` + esc(t(tun+".laeuft")) + `">` + esc(t(tun)) + `</button></form>`
}

// fuerDichTun answers the page's buttons.
func fuerDichTun(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	r.ParseForm()
	id, _ := strconv.Atoi(r.PostForm.Get("id"))
	tun := r.PostForm.Get("tun")
	if nein, code := fuerDichTat(r, cfg, tun, r.PostForm.Get("name"), id); nein != "" {
		http.Error(w, nein, code)
		return
	}
	fuerDichSeite(w, r, cfg, fd(r)("sagt."+tun))
}

// fuerDichTat does what a button of the page or the app says: a stuck card
// goes on or ends, a thing for another day is done, put off, put away or
// taken back. nein: why it did not, "" when it did.
func fuerDichTat(r *http.Request, cfg StartConfig, tun, name string, id int) (nein string, code int) {
	user := r.Header.Get("Remote-User")
	ctx, cancel := context.WithTimeout(r.Context(), aufgabeWait)
	defer cancel()
	var err error
	switch {
	case tun == "weiter" || tun == "beenden":
		if !isAdmin(r) || cfg.Wartet == nil || cfg.Wartet.Brett == nil {
			return texte.Von(r).T("seite.admins"), http.StatusForbidden
		}
		err = auftragTun(ctx, cfg.Wartet.Brett, name, tun)
	case tun == "herein" || tun == "hinaus":
		if !isAdmin(r) || cfg.Gaeste == nil {
			return texte.Von(r).T("seite.admins"), http.StatusForbidden
		}
		if _, err = gastTuer(r, cfg, tun, name); errors.Is(err, gast.ErrWeg) || errors.Is(err, gast.ErrVorbei) {
			return texte.Von(r).T("gaeste.fehler.fremd"), http.StatusNotFound
		}
	case !slices.Contains([]string{"spaeter", "nicht", "zurueck", "erledigt"}, tun), len(name) > 200, id <= 0 && (name == "" || tun == "erledigt" || cfg.Weg == nil), id > 0 && cfg.Laib == nil:
		return "Das geht hier nicht.", http.StatusBadRequest
	case id > 0:
		if nein, code := aufgabeDarf(ctx, cfg.Laib, id, user, isAdmin(r)); nein != "" {
			return nein, code
		}
		if err = laibTun(ctx, cfg, id, user, tun); err != nil {
			return aufgabeProblem(err)
		}
	default:
		now, _ := cfg.clock()
		err = cfg.Weg.Leg(user, name, map[string]string{"spaeter": now.AddDate(0, 0, spaeterTage).Format(time.DateOnly), "nicht": warten.Nie}[tun])
	}
	if err != nil {
		protokoll.Printf("homes: für dich: %s: %v", protokoll.Wort(tun), err)
		return fd(r)("fehler"), http.StatusBadGateway
	}
	return "", 0
}

// auftragTun sends a stuck card back to its worker, or takes it off the board.
func auftragTun(ctx context.Context, b *brett.Client, id, tun string) error {
	if tun == "beenden" {
		return b.Wegraeumen(ctx, id)
	}
	if err := b.Schreibe(ctx, id, "Versuch es weiter."); err != nil {
		return err
	}
	_, err := b.Stand(ctx, id, "ready")
	return err
}

// laibTun is a Laib task's tap, in Laib's own words: put off four weeks (or
// until today: back), rejected for good, done.
func laibTun(ctx context.Context, cfg StartConfig, id int, user, tun string) (err error) {
	now, _ := cfg.clock()
	switch tun {
	case "nicht":
		_, err = cfg.Laib.AufgabeAblehnen(ctx, id, user)
	case "erledigt":
		_, err = cfg.Laib.AufgabeErledigt(ctx, id, user)
	default:
		_, err = cfg.Laib.AufgabeSpaeter(ctx, id, now.AddDate(0, 0, map[string]int{"spaeter": spaeterTage}[tun]).Format(time.DateOnly), user)
	}
	return err
}

// fuerDichZeile is Start's one row: the number every surface says; ""
// while nothing waits (owner 2026-12-23: „sollte … ausgeblendet werden“).
// „Wenn du mal Zeit hast“ is behind the gear.
func fuerDichZeile(sp texte.Sprache, st warten.Stand) string {
	sagt, zahl := "", ""
	if len(st.Stumm) > 0 { // never „nichts“ over what was not read
		sagt = st.Stumm[0]
	}
	if st.Anzahl > 0 {
		sagt, zahl = st.Satz, `<span class="zahl dringend" data-anzahl>`+strconv.Itoa(st.Anzahl)+`</span>`
	}
	if sagt == "" {
		return ""
	}
	return aufgabenZeileStyle + `<a class="karte aufgaben-zeile" href=` + warten.Pfad + `><span class=was><b>` + html.EscapeString(sp.T(texte.NavAufgaben)) + `</b><span class=naechste>` + html.EscapeString(sagt) + `</span></span>` + zahl + `</a>`
}

const fuerDichStyle = `<style>.ruhe{margin:20px 0;color:var(--muted)}.gesagt{color:var(--muted)}h2 .orange{display:inline-block;min-width:1.6em;padding:1px 8px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-size:.8rem;text-align:center}
article.karte{margin:12px 0 0;padding:16px;border-radius:var(--radius-m);background:var(--card)}article.karte h3{margin:0;font-size:1rem;font-weight:600}article.karte p,.zeit p{margin:4px 0 0;color:var(--muted);overflow-wrap:anywhere}
.wege{display:flex;flex-wrap:wrap;gap:4px 12px;align-items:center;margin:10px 0 0}.wege form{margin:0}.wege .haupt,.wege .neben{display:inline-flex;align-items:center;min-height:44px;padding:0 18px;border:0;border-radius:var(--radius-s);font:inherit;font-weight:600;text-decoration:none;cursor:pointer}
.wege .haupt{background:var(--accent-soft);color:var(--accent)}.wege .neben{background:var(--line);color:var(--ink)}.wege .leise,.weggelegt .leise{min-height:44px;padding:0 6px;border:0;background:none;color:var(--muted);font:inherit;font-size:.9rem;text-decoration:none;cursor:pointer}
.mehr p{font-size:.85rem}.mehr summary,.weggelegt summary{min-height:44px;display:flex;align-items:center;cursor:pointer}.mehr summary{color:var(--muted);font-size:.9rem}.mehr summary::after,.weggelegt summary::after{content:"▸";margin-left:8px;color:var(--muted)}details[open]>summary::after{content:"▾"}
.zeit{margin:24px 0 0}.zeit ul{padding:0 16px;border-radius:var(--radius-m);background:var(--card)}.weggelegt ul{list-style:none;margin:0;padding:0;background:none;border-radius:0}.zeit ul{list-style:none;margin:8px 0 0}.zeit li{padding:14px 0}.zeit li+li{border-top:1px solid var(--line)}.zeit li b{display:block}.zeit p{font-size:.9rem}
.weggelegt{margin:16px 0 0;color:var(--muted);font-size:.9rem}.weggelegt li{display:flex;align-items:center;justify-content:space-between;gap:12px;border-top:1px solid var(--line)}.weggelegt form{margin:0}.mehr{margin:0 0 -8px}</style>`
