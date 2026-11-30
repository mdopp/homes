package pages

import (
	"cmp"
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/texte"
)

// Gruppen (owner 2026-11-30: „Gruppen sollte man auch später anpassen und mergen/splitten
// können“): the groups of the viewer's own Handy-Kontakte, the largest first, the phone's own
// never among them. A group's page lists who is in it: rename it, take someone out, add someone,
// move or copy the ticked into a new or another group (split), delete it (the contacts stay).
// Ticked groups merge into one, after a preview. Each change goes to the phone as one correction
// per card that changes (kontaktantwort.Store.Auftrag); the page says how many, how far the phone
// is, and which cards it could not change, with „Noch einmal senden“. The groups are shown as they
// will be: what waits for the phone already applied.

// KontakteGruppenPath is Gruppen (owner 2026-11-30).
const KontakteGruppenPath = KontaktePath + "/gruppen"

// KontakteGruppen is the list, a group's page (?gruppe=), the merge (?zusammen=1&g=…) and their changes.
func KontakteGruppen(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wer := r.Header.Get("Remote-User")
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodPost {
			showOnly(w, r, "Gruppen")
			return
		}
		if !cfg.pruefenAn() || wer == "" {
			http.Redirect(w, r, KontaktePath, http.StatusSeeOther)
			return
		}
		q, problem := r.URL.Query(), ""
		if r.Method == http.MethodPost {
			if !fromHomes(r) {
				http.Error(w, "Nur von Homes' eigener Seite.", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
			r.ParseForm()
		}
		var all []caldav.Contact
		var err error
		fetch(r, func(ctx context.Context) { all, err = meineKontakte(ctx, cfg, wer) })
		if err == nil {
			all = kontaktantwort.MitWartenden(all, cfg.Antworten.FuersHandy(wer))
		}
		if r.Method == http.MethodPost && err == nil {
			ziel, problemID, problemText := gruppenAendern(r, cfg, all)
			if ziel != "" {
				http.Redirect(w, r, ziel, http.StatusSeeOther)
				return
			}
			problem = cmp.Or(problemText, texte.Von(r).T(problemID))
			q = gruppenZurueck(r.PostForm)
		}
		gruppenSeite(w, r, cfg, all, err, q, problem)
	}
}

// gruppenZurueck is the view a refused change came from, by its form.
func gruppenZurueck(pf url.Values) url.Values {
	q := url.Values{}
	if g := pf.Get("gruppe"); g != "" {
		q.Set("gruppe", g)
	}
	if pf.Get("tun") == "zusammenlegen" {
		q["g"], q["zusammen"] = pf["g"], []string{"1"}
	}
	return q
}

// gruppenURL is the page of group g ("" the list) showing the Auftrag id.
func gruppenURL(g, id string) string {
	q := url.Values{}
	if g != "" {
		q.Set("gruppe", g)
	}
	if id != "" {
		q.Set("auftrag", id)
	}
	if len(q) == 0 {
		return KontakteGruppenPath
	}
	return KontakteGruppenPath + "?" + q.Encode()
}

// gruppenSeite writes the view q asks for.
func gruppenSeite(w http.ResponseWriter, r *http.Request, cfg StartConfig, all []caldav.Contact, err error, q url.Values, problem string) {
	sp, esc := texte.Von(r), html.EscapeString
	titel := sp.T(texte.GruppenTitel)
	weg := []string{sp.T(texte.KontakteMeine), MeineKontaktePath, titel}
	gruppe := oneLine(q.Get("gruppe"))
	gs := kontaktantwort.Gruppenliste(all)
	i := slices.IndexFunc(gs, func(o kontaktantwort.Gruppe) bool { return gruppe != "" && strings.EqualFold(o.Name, gruppe) })
	zusammen := q.Has("zusammen")
	switch {
	case i >= 0:
		weg = []string{sp.T(texte.KontakteMeine), MeineKontaktePath, titel, KontakteGruppenPath, gs[i].Name}
	case zusammen:
		weg = []string{sp.T(texte.KontakteMeine), MeineKontaktePath, titel, KontakteGruppenPath, sp.T(texte.GruppenZusammenTitel)}
	}
	b := kontakteHead(r, cfg, titel, MeineKontaktePath, weg...)
	b.WriteString(gruppenVStyle + gruppenVScript)
	stand := gruppenStand(r, cfg, all, q.Get("auftrag"), gruppe)
	switch {
	case err != nil:
		log.Printf("homes: gruppen: %v", err)
		b.WriteString("<h1>" + esc(titel) + "</h1><p class=k>" + saysNoContacts + "</p>")
	case i >= 0:
		b.WriteString("<h1>" + esc(gs[i].Name) + "</h1>" + gesagt("", problem) + stand + gruppeEine(r, all, gs, gs[i]))
	case zusammen:
		b.WriteString("<h1>" + esc(sp.T(texte.GruppenZusammenTitel)) + "</h1>" + gesagt("", problem) + stand + gruppenZusammen(r, all, gs, q["g"]))
	default:
		if gruppe != "" && problem == "" {
			problem = sp.T(texte.GruppenGibtsNicht)
		}
		b.WriteString("<h1>" + esc(titel) + "</h1>" + gesagt("", problem) + stand + gruppenListe(r, gs))
	}
	writePage(w, http.StatusOK, b)
}

// personen is „1 Person“, „19 Personen“.
func personen(sp texte.Sprache, n int) string {
	return texte.Anzahl(n, sp.T(texte.GruppenPerson), sp.T(texte.GruppenPersonen))
}

// karten is „1 Karte wird geändert …“, „19 Karten werden geändert …“.
func karten(sp texte.Sprache, n int) string {
	if n == 1 {
		return sp.T(texte.GruppenWirdEine)
	}
	return fmt.Sprintf(sp.T(texte.GruppenWirdGeaendert), texte.Anzahl(n, sp.T(texte.GruppenKarte), sp.T(texte.GruppenKarten)))
}

// gruppenListe is every group with how many are in it, each to tick for Zusammenlegen.
func gruppenListe(r *http.Request, gs []kontaktantwort.Gruppe) string {
	sp, esc := texte.Von(r), html.EscapeString
	if len(gs) == 0 {
		return "<p>" + esc(sp.T(texte.GruppenVKeine)) + "</p>"
	}
	var b strings.Builder
	b.WriteString("<p class=k>" + esc(sp.T(texte.GruppenWozu)) + `</p><form method=get action="` + KontakteGruppenPath + `" class=gruppen-wahl><ul class="karte gruppen-liste">`)
	for _, g := range gs {
		b.WriteString(`<li><label class=haken><input type=checkbox name=g value="` + esc(g.Name) + `" aria-label="` + esc(fmt.Sprintf(sp.T(texte.GruppenAnhaken), g.Name)) + `"></label><a href="` +
			esc(gruppenURL(g.Name, "")) + `"><b>` + esc(g.Name) + `</b><span class=k>` + esc(personen(sp, len(g.Mitglieder))) + `</span></a></li>`)
	}
	b.WriteString(`</ul><div class=knoepfe><button name=zusammen value=1 data-laeuft="` + esc(sp.T(texte.GruppenLaedt)) + `">` + esc(sp.T(texte.GruppenZusammenlegen)) + `</button></div>` +
		`<p class=k>` + esc(sp.T(texte.GruppenZusammenWie)) + `</p></form>`)
	return b.String()
}

// gruppenZusammen is the merge of the ticked groups gew: the name it gets (one of theirs, the largest
// ticked first, or another), the preview „3 Gruppen → „Renegades“, 19 Personen (2 doppelt)“ and
// „Zusammenlegen“. Fewer than two says so, with the way back.
func gruppenZusammen(r *http.Request, all []caldav.Contact, gs []kontaktantwort.Gruppe, gew []string) string {
	sp, esc := texte.Von(r), html.EscapeString
	var gewaehlt []string
	for _, g := range gs {
		if slices.ContainsFunc(gew, func(n string) bool { return strings.EqualFold(oneLine(n), g.Name) }) {
			gewaehlt = append(gewaehlt, g.Name)
		}
	}
	zurueck := `<p><a href="` + KontakteGruppenPath + `">` + esc(sp.T(texte.GruppenZurueck)) + `</a></p>`
	if len(gewaehlt) < 2 {
		return `<div class=achtung role=alert><p>` + esc(sp.T(texte.GruppenZweiWaehlen)) + `</p></div>` + zurueck
	}
	p, d := kontaktantwort.Zusammen(all, gewaehlt)
	var b strings.Builder
	b.WriteString(`<form method=post action="` + KontakteGruppenPath + `" class=zusammen><fieldset><legend>` + esc(sp.T(texte.GruppenNameWaehlen)) + `</legend>`)
	for i, n := range gewaehlt {
		b.WriteString(`<input type=hidden name=g value="` + esc(n) + `"><label class=wahl><input type=radio name=name value="` + esc(n) + `"` + map[bool]string{true: " checked"}[i == 0] + `> ` + esc(n) + `</label>`)
	}
	b.WriteString(`<label class=wahl><input type=radio name=name value=""> ` + esc(sp.T(texte.GruppenAndererName)) + `</label><label class=anders>` + esc(sp.T(texte.GruppenNeuerName)) +
		`<input name=name-neu maxlength=` + fmt.Sprint(haushalt.GruppeMax) + ` autocomplete=off></label></fieldset>`)
	vorschau := fmt.Sprintf(sp.T(texte.GruppenVorschau), len(gewaehlt), `<span class=ziel>`+esc(gewaehlt[0])+`</span>`, esc(personen(sp, p)))
	if d > 0 {
		vorschau += esc(fmt.Sprintf(sp.T(texte.GruppenDoppelt), d))
	}
	b.WriteString(`<p class=vorschau-zeile aria-live=polite>` + vorschau + `</p><p class=k>` + esc(sp.T(texte.GruppenEinmal)) + `</p><div class=knoepfe><button name=tun value=zusammenlegen data-laeuft="` +
		esc(sp.T(texte.KennenLaeuft)) + `">` + esc(sp.T(texte.GruppenZusammenlegen)) + `</button><a class="knopf zweit" href="` + KontakteGruppenPath + `">` + esc(sp.T(texte.AufraeumenAbbrechen)) + `</a></div></form>`)
	return b.String()
}

// gruppeEine is a group's page: Umbenennen, who is in it (ticked: out of it, or into a new or
// another group), someone to add, Gruppe löschen.
func gruppeEine(r *http.Request, all []caldav.Contact, gs []kontaktantwort.Gruppe, g kontaktantwort.Gruppe) string {
	sp, esc := texte.Von(r), html.EscapeString
	lauf := ` data-laeuft="` + esc(sp.T(texte.KennenLaeuft)) + `"`
	hidden := `<input type=hidden name=gruppe value="` + esc(g.Name) + `">`
	form := `<form method=post action="` + KontakteGruppenPath + `"`
	var b strings.Builder
	b.WriteString(`<p class=k>` + esc(personen(sp, len(g.Mitglieder))) + `</p><div class=knoepfe><button type=button class="klappt zweit" aria-expanded=false aria-controls=umbenennen>` +
		esc(sp.T(texte.GruppenUmbenennen)) + `</button></div><div id=umbenennen class=klappe hidden>` + form + ` class=zeile>` + hidden + `<label>` + esc(sp.T(texte.GruppenNeuerName)) +
		`<input name=name value="` + esc(g.Name) + `" maxlength=` + fmt.Sprint(haushalt.GruppeMax) + ` autocomplete=off></label><button name=tun value=umbenennen` + lauf + `>` +
		esc(sp.T(texte.GruppenUmbenennen)) + `</button></form></div>`)
	b.WriteString(`<h2>` + esc(sp.T(texte.GruppenWerDrin)) + `</h2>`)
	if len(g.Mitglieder) > 0 {
		b.WriteString(form + ` class=mitglieder>` + hidden + `<ul class="karte gruppen-leute">`)
		for _, ct := range g.Mitglieder {
			b.WriteString(gruppenPerson(ct))
		}
		b.WriteString(`</ul><div class=knoepfe><button name=tun value=entfernen class=zweit` + lauf + `>` + esc(sp.T(texte.GruppenEntfernen)) + `</button></div><fieldset class=teilen><legend>` +
			esc(sp.T(texte.GruppenTeilen)) + `</legend><div class=zeile><label>` + esc(sp.T(texte.GruppenNeueName)) + `<input name=neu maxlength=` + fmt.Sprint(haushalt.GruppeMax) +
			` autocomplete=off></label><button name=tun value=neu` + lauf + `>` + esc(sp.T(texte.GruppenInNeue)) + `</button></div>`)
		if len(gs) > 1 {
			b.WriteString(`<div class=zeile><label>` + esc(sp.T(texte.GruppenAndereWaehlen)) + `<select name=andere>`)
			for _, o := range gs {
				if o.Name != g.Name {
					b.WriteString(`<option>` + esc(o.Name) + `</option>`)
				}
			}
			b.WriteString(`</select></label><button name=tun value=andere` + lauf + `>` + esc(sp.T(texte.GruppenInAndere)) + `</button></div>`)
		}
		b.WriteString(`<label class=wahl><input type=checkbox name=raus value=1 checked> ` + esc(sp.T(texte.GruppenAusDieser)) + `</label></fieldset></form>`)
	} else {
		b.WriteString(`<p>` + esc(sp.T(texte.GruppenVLeer)) + `</p>`)
	}
	b.WriteString(`<h2>` + esc(sp.T(texte.GruppenDazuTitel)) + `</h2>` + form + ` class=dazu>` + hidden + `<label>` + esc(sp.T(texte.GruppenSuche)) +
		`<input type=search class=suche autocomplete=off></label><p class="k treffer-keine" hidden>` + esc(sp.T(texte.GruppenKeinTreffer)) + `</p><ul class="karte gruppen-leute andere">`)
	andere := slices.Clone(all)
	slices.SortFunc(andere, func(a, b caldav.Contact) int { return cmp.Compare(namen.Plain(a.Name), namen.Plain(b.Name)) })
	for _, ct := range andere {
		if ct.UID != "" && !ct.IsFirm() && !haushalt.InGruppe(ct, g.Name) {
			b.WriteString(strings.Replace(gruppenPerson(ct), "<li>", "<li hidden>", 1))
		}
	}
	b.WriteString(`</ul><div class=knoepfe><button name=tun value=dazu` + lauf + `>` + esc(sp.T(texte.GruppeDazuKnopf)) + `</button></div></form>`)
	frage := fmt.Sprintf(sp.T(texte.GruppenLoeschenFrage), g.Name, personen(sp, len(g.Mitglieder)))
	b.WriteString(`<div class=knoepfe><button type=button class="klappt zweit gefahr" aria-expanded=false aria-controls=loeschen>` + esc(sp.T(texte.GruppenLoeschen)) +
		`</button></div><div id=loeschen class=klappe hidden>` + form + `>` + hidden + `<p>` + esc(frage) + `</p><div class=knoepfe><button name=tun value=loeschen class=gefahr` + lauf + `>` +
		esc(sp.T(texte.GruppenLoeschenJa)) + `</button></div></form></div>`)
	return b.String()
}

// gruppenPerson is one contact to tick: its name and its Zusatz.
func gruppenPerson(ct caldav.Contact) string {
	esc := html.EscapeString
	return `<li><label><input type=checkbox name=uid value="` + esc(ct.UID) + `"><span><b>` + esc(cmp.Or(oneLine(ct.Name), oneLine(ct.Org), "(ohne Namen)")) + `</b>` +
		map[bool]string{true: ` <span class=k>` + esc(oneLine(ct.Suffix)) + `</span>`}[oneLine(ct.Suffix) != ""] + `</span></label></li>`
}

// gruppenName is the name n as a group's, "" with why it cannot be one.
func gruppenName(sp texte.Sprache, n string) (string, string) {
	n = oneLine(n)
	if _, nein := haushalt.GruppeKorrektur(n, ""); nein != "" {
		return "", sp.T(nein)
	}
	if haushalt.Systemgruppe(n) {
		return "", fmt.Sprintf(sp.T(texte.GruppenSystem), n)
	}
	return n, ""
}

// gruppenAendern takes a change posted (tun); the page to go to with its Auftrag, or why not.
func gruppenAendern(r *http.Request, cfg StartConfig, all []caldav.Contact) (ziel string, nein texte.ID, neinText string) {
	sp, pf, wer := texte.Von(r), r.PostForm, r.Header.Get("Remote-User")
	gs := kontaktantwort.Gruppenliste(all)
	von := ""
	if i := slices.IndexFunc(gs, func(g kontaktantwort.Gruppe) bool { return strings.EqualFold(g.Name, oneLine(pf.Get("gruppe"))) }); i >= 0 {
		von = gs[i].Name
	}
	ticked := func(ct caldav.Contact) bool { return slices.Contains(pf["uid"], ct.UID) }
	var ks []kontaktantwort.Umgruppiert
	tun, nach := pf.Get("tun"), von
	switch {
	case tun == "nochmal":
		ks = kontaktantwort.Nochmal(all, cfg.Antworten.ImAuftrag(wer, pf.Get("auftrag")))
	case tun == "zusammenlegen":
		var gewaehlt []string
		for _, g := range gs {
			if slices.ContainsFunc(pf["g"], func(n string) bool { return strings.EqualFold(oneLine(n), g.Name) }) {
				gewaehlt = append(gewaehlt, g.Name)
			}
		}
		if len(gewaehlt) < 2 {
			return "", texte.GruppenZweiWaehlen, ""
		}
		n, warum := gruppenName(sp, cmp.Or(pf.Get("name"), pf.Get("name-neu"))) // a group ticked, or „Anderer Name“ and the one typed
		if warum != "" {
			return "", "", warum
		}
		ks, nach = kontaktantwort.Umgruppieren(all, kontaktantwort.InEiner(gewaehlt), gewaehlt, n), n
	case von == "":
		return "", texte.GruppenGibtsNicht, ""
	case tun == "umbenennen":
		n, warum := gruppenName(sp, pf.Get("name"))
		if warum != "" {
			return "", "", warum
		}
		ks, nach = kontaktantwort.Umgruppieren(all, kontaktantwort.InEiner([]string{von}), []string{von}, n), n
	case tun == "loeschen":
		ks, nach = kontaktantwort.Umgruppieren(all, kontaktantwort.InEiner([]string{von}), []string{von}, ""), ""
	case len(pf["uid"]) == 0:
		return "", texte.GruppenKeineAuswahl, ""
	case tun == "entfernen":
		ks = kontaktantwort.Umgruppieren(all, ticked, []string{von}, "")
	case tun == "dazu":
		ks = kontaktantwort.Umgruppieren(all, ticked, nil, von)
	case tun == "neu" || tun == "andere":
		n, warum := gruppenName(sp, pf.Get(tun))
		if warum != "" {
			return "", "", warum
		}
		weg := []string{von}
		if pf.Get("raus") == "" {
			weg = nil
		}
		ks = kontaktantwort.Umgruppieren(all, func(ct caldav.Contact) bool { return ticked(ct) && haushalt.InGruppe(ct, von) }, weg, n)
	default:
		return "", texte.GruppenFehler, ""
	}
	if len(ks) == 0 {
		return "", texte.GruppenSchonSo, ""
	}
	id, err := cfg.Antworten.Auftrag(wer, ks)
	if err != nil {
		log.Printf("homes: gruppen: not kept: %v", err)
		return "", texte.GruppenFehler, ""
	}
	if tun == "nochmal" {
		nach = von
	}
	return gruppenURL(nach, id), "", ""
}

// gruppenStand is where the phone stands with the Auftrag id: how many cards change, how many it
// wrote, and those it could not, by name, with „Noch einmal senden“; "" when there is none.
func gruppenStand(r *http.Request, cfg StartConfig, all []caldav.Contact, id, gruppe string) string {
	fs := cfg.Antworten.ImAuftrag(r.Header.Get("Remote-User"), id)
	if len(fs) == 0 {
		return ""
	}
	sp, esc := texte.Von(r), html.EscapeString
	var live, fehl []string
	fertig := 0
	for _, f := range fs {
		switch {
		case f.WartetAufsHandy():
			live = append(live, KorrekturLive(f.ID))
		case slices.ContainsFunc(f.Aenderungen, func(a kontaktantwort.Aenderung) bool { return a.Stand == kontaktantwort.Uebersprungen }):
			name := f.Name()
			if i := slices.IndexFunc(all, func(ct caldav.Contact) bool { return ct.UID == f.UID }); i >= 0 {
				name = kontaktName(all[i])
			}
			fehl = append(fehl, name)
		default:
			fertig++
		}
	}
	n := len(fs)
	var b strings.Builder
	switch {
	case len(live) > 0:
		b.WriteString(`<div class="gut auftrag" role=status data-korrektur="` + esc(strings.Join(live, " ")) + `"><p>` + esc(karten(sp, n)) +
			`</p><progress max=` + fmt.Sprint(n) + ` value=` + fmt.Sprint(n-len(live)) + `></progress><p class=k>` + esc(fmt.Sprintf(sp.T(texte.GruppenFortschritt), n-len(live), n)) + ` ` +
			esc(sp.T(texte.GruppenApp)) + `</p></div>` + liveRefresh("seite", 20))
	case len(fehl) == 0:
		b.WriteString(`<div class="gut auftrag" role=status><span class=punkt></span><p>` + esc(fmt.Sprintf(sp.T(texte.GruppenFertig), texte.Anzahl(fertig, sp.T(texte.GruppenKarte), sp.T(texte.GruppenKarten)))) + `</p></div>`)
	}
	if len(fehl) > 0 {
		b.WriteString(`<div class="achtung auftrag" role=alert><p>` + esc(fmt.Sprintf(sp.T(texte.GruppenNicht), len(fehl), n)) + `</p><ul>`)
		for _, name := range fehl {
			b.WriteString(`<li>` + esc(name) + `</li>`)
		}
		b.WriteString(`</ul><form method=post action="` + KontakteGruppenPath + `"><input type=hidden name=auftrag value="` + esc(id) + `"><input type=hidden name=gruppe value="` + esc(gruppe) +
			`"><button name=tun value=nochmal data-laeuft="` + esc(sp.T(texte.KennenLaeuft)) + `">` + esc(sp.T(texte.GruppenNochmal)) + `</button></form></div>`)
	}
	return b.String()
}

// gruppenLink is the way to Gruppen from Meine Kontakte and Namen aufräumen; "" where it is not.
func gruppenLink(r *http.Request, cfg StartConfig) string {
	if !cfg.pruefenAn() || r.Header.Get("Remote-User") == "" {
		return ""
	}
	return `<p class=weiter-in><a href="` + KontakteGruppenPath + `">` + html.EscapeString(texte.Von(r).T(texte.GruppenTitel)) + `</a></p>`
}

// gruppenVStyle is the lists to tick and the forms, phone first.
const gruppenVStyle = `<style>.gruppen-liste li,.gruppen-leute li{display:flex;align-items:center;gap:10px;padding:0}.gruppen-liste a::after{content:none}.gruppen-liste .haken{position:relative;z-index:1;display:flex;align-items:center;justify-content:center;min-width:44px;min-height:44px}
.gruppen-liste a{flex:1;display:flex;flex-wrap:wrap;justify-content:space-between;gap:4px 10px;min-height:44px;align-items:center;color:var(--ink);text-decoration:none}
.gruppen-leute label{flex:1;display:flex;align-items:center;gap:12px;min-height:44px;padding:4px 0}.gruppen-leute li[hidden]{display:none}.gruppen-leute input,.gruppen-liste input,.wahl input{width:22px;height:22px;accent-color:var(--accent)}
.knoepfe{display:flex;flex-wrap:wrap;gap:8px;margin:10px 0}.knoepfe button{min-height:44px}.knoepfe a.knopf{display:inline-flex;align-items:center;min-height:44px;padding:0 18px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:600;text-decoration:none}.klappe[hidden]{display:none}.zeile{display:flex;flex-wrap:wrap;gap:8px;align-items:flex-end;margin:8px 0}
.zeile label,.dazu>label,.zusammen .anders{flex:1 1 12em;display:flex;flex-direction:column;gap:4px}.zeile input,.zeile select,.dazu input[type=search],.zusammen .anders input{min-height:44px;font-size:1rem}.zeile button{min-height:44px}
fieldset{border:0;margin:12px 0;padding:0}legend{font-weight:600;padding:0;margin-bottom:6px}.wahl{display:flex;align-items:center;gap:10px;min-height:44px}
.vorschau-zeile{font-weight:600;font-size:1.05rem;margin:14px 0 4px}.auftrag progress{width:100%;height:10px;accent-color:var(--accent)}.auftrag ul{margin:6px 0;padding-left:20px}
button.gefahr{color:var(--bad)}.knoepfe button.gefahr:not(.zweit){background:var(--bad);color:var(--bg)}</style>`

// gruppenVScript is the pages' own (owner 2026-10-24: scripts are welcome): the merge's preview
// follows the name picked or typed, and the search for someone to add shows those whose name
// holds every typed word, twelve at most (a ticked one stays shown).
const gruppenVScript = `<script>(function(){if(window.homesGruppen)return;window.homesGruppen=1;
function name(f){var t=f.elements['name-neu'].value.trim(),c=f.querySelector('input[name=name]:checked');if(t){var a=f.querySelector('input[name=name][value=""]');if(a)a.checked=true;return t}return c?c.value:''}
function klar(s){return s.toLowerCase().normalize('NFD').replace(/[̀-ͯ]/g,'')}
document.addEventListener('input',function(e){var f=e.target.form;if(!f)return;
if(f.classList.contains('zusammen')){if(e.target.type==='radio'&&e.target.value)f.elements['name-neu'].value='';var z=f.querySelector('.ziel');if(z)z.textContent=name(f)||'…'}
if(e.target.classList.contains('suche')){var ws=klar(e.target.value).split(/\s+/).filter(Boolean),n=0;f.querySelectorAll('.andere li').forEach(function(l){var ja=l.querySelector('input').checked||ws.length>0&&n<12&&ws.every(function(w){return klar(l.textContent).indexOf(w)>=0});l.hidden=!ja;if(ja)n++});
f.querySelector('.treffer-keine').hidden=!(ws.length&&!n)}})})()</script>`
