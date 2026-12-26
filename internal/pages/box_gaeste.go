package pages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// GaestePath is Box → Haushalt → „Gäste“ (homes ADR 0007), admins only:
// „Gast einladen“ (a name, the rooms and things, until a day or until
// ended) and the invitations with „Beenden“. A new one's link and QR code
// are shown once, on the answer to its form: Homes keeps only its hash.
const GaestePath = "/box/gaeste"

// gaesteTage is how many days a new invitation's date lies ahead at first.
const gaesteTage = 3

// gaesteStand is what the page says after a form: the sentence, the new
// link (only right after it was made), and the form as sent, to keep it.
type gaesteStand struct {
	problem, fertig, link string
	form                  url.Values
}

// Gaeste serves the page: GET it, POST anlegen (the form) or tun=beenden.
func Gaeste(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case cfg.Gaeste == nil || cfg.HA == nil:
			missing{http.StatusNotFound, "Diese Seite gibt es nicht.", "Box", "/box", "Box"}.write(w, r, cfg)
		case r.Method == http.MethodGet || r.Method == http.MethodHead:
			gaesteSeite(w, r, cfg, gaesteStand{})
		case r.Method != http.MethodPost:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Das geht nur mit dem Formular auf der Seite.", http.StatusMethodNotAllowed)
		default:
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Das Formular ist nicht lesbar.", http.StatusBadRequest)
				return
			}
			switch r.PostForm.Get("tun") {
			case "beenden":
				gaesteBeenden(w, r, cfg)
				return
			case "herein", "hinaus":
				gaesteTuer(w, r, cfg)
				return
			case "neuer":
				gaesteNeuer(w, r, cfg)
				return
			}
			gaesteAnlegen(w, r, cfg)
		}
	}
}

func gaesteBeenden(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	sp := texte.Von(r)
	e, err := cfg.Gaeste.Beenden(r.PostForm.Get("geraet"))
	switch {
	case errors.Is(err, gast.ErrWeg):
		gaesteSeite(w, r, cfg, gaesteStand{problem: sp.T("gaeste.fehler.fremd")})
	case err != nil:
		protokoll.Printf("homes: gaeste: ending an invitation: %v", err)
		gaesteSeite(w, r, cfg, gaesteStand{problem: sp.T("gaeste.fehler.speichern")})
	default:
		protokoll.Printf("homes: gaeste: %s ended invitation %s (%q)", r.Header.Get("Remote-User"), protokoll.Wort(e.ID), e.Name)
		gaesteSeite(w, r, cfg, gaesteStand{fertig: fmt.Sprintf(sp.T("gaeste.beendet"), cmp.Or(e.Name, sp.T("gaeste.ohne-name")))})
	}
}

// gastTuer lets one guest in (herein) or refuses or sends them out (hinaus):
// wer is <invitation>.<person>.
func gastTuer(r *http.Request, cfg StartConfig, tun, wer string) (gast.Person, error) {
	id, person, _ := strings.Cut(wer, ".")
	f := cfg.Gaeste.Hinaus
	if tun == "herein" {
		f = cfg.Gaeste.Herein
	}
	p, err := f(id, person)
	if err == nil {
		protokoll.Printf("homes: gaeste: %s: %s %s on %s", r.Header.Get("Remote-User"), protokoll.Wort(tun), protokoll.Wort(p.ID), protokoll.Wort(id))
	}
	return p, err
}

// gaesteTuer is gastTuer from the list.
func gaesteTuer(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	sp := texte.Von(r)
	tun := r.PostForm.Get("tun")
	p, err := gastTuer(r, cfg, tun, r.PostForm.Get("geraet"))
	if err != nil {
		gaesteSeite(w, r, cfg, gaesteStand{problem: sp.T(gaesteFehler(err, "letting a guest in or out"))})
		return
	}
	was := texte.ID("gaeste.raus")
	if tun == "herein" && p.Raus.IsZero() {
		was = "gaeste.drin"
	}
	gaesteSeite(w, r, cfg, gaesteStand{fertig: fmt.Sprintf(sp.T(was), p.Name)})
}

// gaesteNeuer makes a new link for an invitation; who is in stays in.
func gaesteNeuer(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	sp := texte.Von(r)
	token, e, err := cfg.Gaeste.Neuer(r.PostForm.Get("geraet"))
	if err != nil {
		gaesteSeite(w, r, cfg, gaesteStand{problem: sp.T(gaesteFehler(err, "a new link"))})
		return
	}
	protokoll.Printf("homes: gaeste: %s renewed the link of %s", r.Header.Get("Remote-User"), protokoll.Wort(e.ID))
	gaesteSeite(w, r, cfg, gaesteStand{fertig: sp.T("gaeste.neuer.fertig"), link: cmp.Or(cfg.PublicURL, "https://"+r.Host) + GastPrefix + token})
}

// gaesteFehler is what the page says of err.
func gaesteFehler(err error, was string) texte.ID {
	if errors.Is(err, gast.ErrWeg) || errors.Is(err, gast.ErrVorbei) {
		return "gaeste.fehler.fremd"
	}
	protokoll.Printf("homes: gaeste: %s: %v", protokoll.Wort(was), err)
	return "gaeste.fehler.speichern"
}

func gaesteAnlegen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	sp := texte.Von(r)
	f := r.PostForm
	now, loc := cfg.clock()
	var bis time.Time
	tag, err := time.ParseInLocation(time.DateOnly, f.Get("bis"), loc)
	heute := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	switch {
	case f.Get("dauer") == "immer":
	case err != nil || tag.Before(heute):
		gaesteSeite(w, r, cfg, gaesteStand{problem: sp.T("gaeste.fehler.datum"), form: f})
		return
	default:
		bis = tag.AddDate(0, 0, 1) // the chosen day is the last one
	}
	if len([]rune(strings.Join(strings.Fields(f.Get("name")), " "))) > gast.NameLaenge {
		gaesteSeite(w, r, cfg, gaesteStand{problem: sp.T("gaeste.fehler.name"), form: f})
		return
	}
	musik, was := cfg.GastMusik.gewaehlt(r.Context(), r.Header.Get("Remote-User"), f)
	if was != "" {
		gaesteSeite(w, r, cfg, gaesteStand{problem: sp.T(was), form: f})
		return
	}
	token, e, err := cfg.Gaeste.Neu(r.Header.Get("Remote-User"), f.Get("name"), f["raum"], f["geraet"], musik, bis)
	switch {
	case errors.Is(err, gast.ErrLeer):
		gaesteSeite(w, r, cfg, gaesteStand{problem: sp.T("gaeste.fehler.leer"), form: f})
		return
	case errors.Is(err, gast.ErrZuViele):
		gaesteSeite(w, r, cfg, gaesteStand{problem: sp.T("gaeste.fehler.viele"), form: f})
		return
	case err != nil:
		protokoll.Printf("homes: gaeste: a new invitation: %v", err)
		gaesteSeite(w, r, cfg, gaesteStand{problem: sp.T("gaeste.fehler.speichern"), form: f})
		return
	}
	protokoll.Printf("homes: gaeste: %s invited %s (%q): %d rooms, %d things, until %v", e.Von, protokoll.Wort(e.ID), e.Name, len(e.Raeume), len(e.Geraete), e.Bis)
	fertig := sp.T("gaeste.fertig.ohne")
	if e.Name != "" {
		fertig = fmt.Sprintf(sp.T("gaeste.fertig"), e.Name)
	}
	gaesteSeite(w, r, cfg, gaesteStand{fertig: fertig, link: cmp.Or(cfg.PublicURL, "https://"+r.Host) + GastPrefix + token})
}

// gaesteStyle is the form's rooms and choices and the new link's block.
const gaesteStyle = `<style>.gastform fieldset{margin:14px 0 0;padding:12px 14px;border:0;border-radius:var(--radius-m);background:var(--card)}.gastform legend{float:left;width:100%;margin:0 0 6px;font-weight:700}
.gastform fieldset>:not(legend){clear:both}.gastform h3{margin:12px 0 4px;font-size:.9rem;color:var(--muted)}.gastform label{display:block}.gastform label.gwahl{display:flex;align-items:center;gap:10px;min-height:44px}
.gastform label.gwahl input[type=checkbox],.gastform label.gwahl input[type=radio]{width:20px;height:20px;flex:none;margin:0}.gastform label.raum{font-weight:600}.gastform input[type=text]{width:100%;margin-top:6px}
.gastform input[type=date]{font:inherit;color:var(--ink);background:var(--panel);border:1px solid var(--edge);border-radius:var(--radius-s);padding:0 10px;min-height:44px}.gastform>button{margin:16px 0 0;width:100%;background:var(--accent);color:var(--accent-ink)}
.einladung{margin:14px 0 0;padding:14px;border-radius:var(--radius-m);background:var(--card)}.einladung .zeile{display:flex;gap:8px}.einladung input{flex:1;min-width:0;font:inherit;color:var(--ink);background:var(--panel);border:1px solid var(--edge);border-radius:var(--radius-s);padding:0 12px;min-height:44px}
.einladung svg{display:block;width:min(100%,260px);margin:14px auto 0;border-radius:var(--radius-s)}.einladung .nfc{margin:12px 0 0;display:flex;flex-wrap:wrap;gap:8px}.einladung .nfc button{flex:1 1 auto}.einladung p{font-size:.9rem}</style>`

// gaesteNFC writes the link, and nothing else, on an NFC tag (owner
// 2026-12-18: „Statt QR Code nehmen wir einfach NFC“): Web NFC, which only
// Chrome on Android has; elsewhere a sentence says so, and „Teilen“ hands
// the link to the phone's share sheet where there is one. Each state is said
// on the button's line: holding, done, failed with why, timed out (30 s).
func gaesteNFC(sp texte.Sprache) string {
	t := func(id texte.ID) string { return html.EscapeString(sp.T(id)) }
	return `<div class=nfc data-nfc><button type=button data-schreiben hidden>` + t("gaeste.nfc") + `</button><button type=button data-teilen hidden>` + t("gaeste.teilen") + `</button></div>` +
		`<p class=k role=status data-nfc-stand data-halten="` + t("gaeste.nfc.halten") + `" data-fertig="` + t("gaeste.nfc.fertig") + `" data-fehler="` + t("gaeste.nfc.fehler") +
		`" data-verboten="` + t("gaeste.nfc.verboten") + `" data-zeit="` + t("gaeste.nfc.zeit") + `">` + t("gaeste.nfc.nur") + `</p>` + gaesteNFCScript
}

// gaesteNFCScript: NDEFReader.write with one url record, aborted after 30 s.
const gaesteNFCScript = `<script>(function(){var d=document.querySelector('[data-nfc]');if(!d)return;var l=d.parentNode.querySelector('input').value,s=document.querySelector('[data-nfc-stand]'),w=d.querySelector('[data-schreiben]'),t=d.querySelector('[data-teilen]');
if(navigator.share){t.hidden=false;t.onclick=function(){navigator.share({url:l}).catch(function(){})}}
if(!('NDEFReader' in window))return;w.hidden=false;s.textContent='';
w.onclick=function(){var c=new AbortController(),u=setTimeout(function(){c.abort('zeit')},30000);w.disabled=true;s.textContent=s.dataset.halten;
new NDEFReader().write({records:[{recordType:'url',data:l}]},{signal:c.signal}).then(function(){s.textContent=s.dataset.fertig},function(e){
s.textContent=c.signal.aborted?s.dataset.zeit:e&&e.name==='NotAllowedError'?s.dataset.verboten:s.dataset.fehler}).finally(function(){clearTimeout(u);w.disabled=false})}})()</script>`

// gaesteSeite is the page: what happened, the new link, the form, the list.
func gaesteSeite(w http.ResponseWriter, r *http.Request, cfg StartConfig, st gaesteStand) {
	sp := texte.Von(r)
	var (
		states []ha.State
		reg    ha.Registry
		ok     bool
		haErr  error
		alle   []gast.Einladung
		gErr   error
	)
	fetch(r, func(ctx context.Context) { states, haErr = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) },
		func(context.Context) { alle, gErr = cfg.Gaeste.Alle() })
	logErrs("gaeste", map[string]error{"home assistant": haErr, "invitations": gErr})
	b := adminHead(r, cfg, sp.T("gaeste.titel"))
	b.WriteString(gaesteStyle + unterNav("Haushalt") + "<h1>" + html.EscapeString(sp.T("gaeste.titel")) + "</h1><p class=k>" + html.EscapeString(sp.T("gaeste.wozu")) + "</p>")
	if st.problem != "" {
		b.WriteString(`<div class=achtung role=alert><p>` + html.EscapeString(st.problem) + `</p></div>`)
	}
	if st.fertig != "" {
		b.WriteString(`<div class=gut role=status><p>` + html.EscapeString(st.fertig) + `</p></div>`)
	}
	if st.link != "" {
		b.WriteString(`<div class=einladung><div class=zeile><input readonly value="` + html.EscapeString(st.link) + `" aria-label="Link"><button type=button data-kopieren>` +
			html.EscapeString(sp.T("gaeste.kopieren")) + `</button></div>`)
		b.WriteString(qrBild(st.link, sp.T("gaeste.qr")))
		b.WriteString(gaesteNFC(sp))
		b.WriteString(`<p class=k>` + html.EscapeString(sp.T("gaeste.einmal")) + `</p></div>`)
	}
	_, loc := cfg.clock()
	b.WriteString(gaesteListe(sp, alle, cfg.jetzt(), loc))
	b.WriteString("<h2>" + html.EscapeString(sp.T("gaeste.neu")) + "</h2>")
	switch {
	case haErr != nil || !ok:
		b.WriteString(`<div class=achtung><p>` + html.EscapeString(sp.T("gaeste.ha-weg")) + `</p></div>`)
	default:
		b.WriteString(gaesteFormular(sp, cfg.allAsSeen(states), reg, st.form, cfg.jetzt(), cfg.GastMusik.wahl(r.Context(), sp, r.Header.Get("Remote-User"), st.form)))
	}
	writePage(w, http.StatusOK, b)
}

// gaesteListe is the invitations, each with its state and, while it
// opens, „Beenden“, which asks first.
func gaesteListe(sp texte.Sprache, alle []gast.Einladung, now time.Time, loc *time.Location) string {
	c := cards.Card{Title: sp.T("gaeste.liste")}
	tag := func(t time.Time) string { return t.In(loc).Format("02.01.2006") }
	for _, e := range alle {
		name := cmp.Or(e.Name, sp.T("gaeste.ohne-name"))
		var teile []string
		switch {
		case !e.Beendet.IsZero():
			teile = append(teile, fmt.Sprintf(sp.T("gaeste.beendet-am"), tag(e.Beendet)))
		case !e.Gilt(now):
			teile = append(teile, fmt.Sprintf(sp.T("gaeste.abgelaufen-am"), tag(e.Bis.Add(-time.Second))))
		case e.Bis.IsZero():
			teile = append(teile, sp.T("gaeste.gilt-immer"))
		default:
			teile = append(teile, fmt.Sprintf(sp.T("gaeste.gilt-bis"), tag(e.Bis.Add(-time.Second))))
		}
		var was []string
		if n := len(e.Raeume); n > 0 {
			was = append(was, texte.Anzahl(n, sp.T("gaeste.raum.1"), sp.T("gaeste.raum.n")))
		}
		if n := len(e.Geraete); n > 0 {
			was = append(was, texte.Anzahl(n, sp.T("gaeste.geraet.1"), sp.T("gaeste.geraet.n")))
		}
		if !e.Musik.Leer() {
			was = append(was, sp.T("gaeste.musik.kurz"))
		}
		teile = append(teile, strings.Join(was, ", "))
		if e.Mal > 0 {
			teile = append(teile, fmt.Sprintf(sp.T("gaeste.mal"), e.Mal, e.Zuletzt.In(loc).Format("02.01. 15:04")))
		} else {
			teile = append(teile, sp.T("gaeste.nie"))
		}
		row := cards.Row{Text: name, Detail: strings.Join(teile, " · ")}
		if e.Gilt(now) {
			row.Action = &cards.Action{Label: sp.T("gaeste.beenden"), Entity: e.ID, Do: "beenden", Path: GaestePath, Laeuft: sp.T("gaeste.beendet-gerade"),
				Frage: &cards.Frage{Text: fmt.Sprintf(sp.T("gaeste.beenden.frage"), name), Ja: sp.T("gaeste.beenden"), Nein: sp.T(texte.TorNein)}}
			row.Also = []*cards.Action{{Label: sp.T("gaeste.neuer"), Entity: e.ID, Do: "neuer", Path: GaestePath, Laeuft: "…",
				Frage: &cards.Frage{Text: sp.T("gaeste.neuer.frage"), Ja: sp.T("gaeste.neuer"), Nein: sp.T(texte.TorNein)}}}
		}
		c.Rows = append(c.Rows, row)
		for _, p := range e.Leute {
			c.Rows = append(c.Rows, gaestePerson(sp, e, p, e.Gilt(now), loc))
		}
	}
	if c.Empty() {
		c.Add(sp.T("gaeste.keine"), "")
	}
	return c.HTML()
}

// gaestePerson is one who signed in: since when, how often, and „Rauswerfen“.
func gaestePerson(sp texte.Sprache, e gast.Einladung, p gast.Person, gilt bool, loc *time.Location) cards.Row {
	zeit := func(t time.Time) string { return t.In(loc).Format("02.01. 15:04") }
	row := cards.Row{Text: "→ " + p.Name, Detail: fmt.Sprintf(sp.T("gaeste.seit"), zeit(p.Seit))}
	if p.Mal > 0 {
		row.Detail += " · " + fmt.Sprintf(sp.T("gaeste.mal"), p.Mal, zeit(p.Zuletzt))
	}
	switch {
	case !p.Raus.IsZero():
		row.Detail += " · " + fmt.Sprintf(sp.T("gaeste.raus-am"), zeit(p.Raus))
	case gilt && p.Wartet():
		row.Detail = fmt.Sprintf(sp.T("gaeste.wartet"), zeit(p.Seit))
		row.Action = &cards.Action{Label: sp.T("gaeste.herein"), Entity: e.ID + "." + p.ID, Do: "herein", Path: GaestePath, Laeuft: "…"}
		row.Also = []*cards.Action{{Label: sp.T("gaeste.ablehnen"), Entity: e.ID + "." + p.ID, Do: "hinaus", Path: GaestePath, Laeuft: "…"}}
	case gilt:
		row.Action = &cards.Action{Label: sp.T("gaeste.hinaus"), Entity: e.ID + "." + p.ID, Do: "hinaus", Path: GaestePath, Laeuft: "…",
			Frage: &cards.Frage{Text: fmt.Sprintf(sp.T("gaeste.hinaus.frage"), p.Name), Ja: sp.T("gaeste.hinaus"), Nein: sp.T(texte.TorNein)}}
	}
	return row
}

// gaesteFormular is „Gast einladen“: a name, per room its „Alles in …“
// and each thing a guest may have (gast.Geeignet), the music (musik, GastMusik.wahl), how long; form, when
// set, is what was sent, kept.
func gaesteFormular(sp texte.Sprache, states []ha.State, reg ha.Registry, form url.Values, now time.Time, musik string) string {
	byRoom := map[string][]ha.State{}
	for _, s := range states {
		if !reg.Hidden[s.EntityID] && gast.Geeignet(s) {
			room := oneLine(reg.Rooms[s.EntityID])
			byRoom[room] = append(byRoom[room], s)
		}
	}
	if len(byRoom) == 0 {
		return `<p class=k>` + html.EscapeString(sp.T("gaeste.nichts")) + `</p>`
	}
	names := make([]string, 0, len(byRoom))
	for n := range byRoom {
		names = append(names, n)
	}
	slices.SortFunc(names, func(a, b string) int {
		if (a == "") != (b == "") {
			return map[bool]int{true: 1, false: -1}[a == ""]
		}
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	an := func(key, v string) string { return map[bool]string{true: " checked"}[slices.Contains(form[key], v)] }
	var b strings.Builder
	b.WriteString(`<form method=post action=` + GaestePath + ` class=gastform data-ganz><label>` + html.EscapeString(sp.T("gaeste.name")) + `<input type=text name=name maxlength=` +
		fmt.Sprint(gast.NameLaenge) + ` autocomplete=off placeholder="` + html.EscapeString(sp.T("gaeste.name.bsp")) + `" value="` + html.EscapeString(form.Get("name")) + `"></label>`)
	b.WriteString(`<fieldset><legend>` + html.EscapeString(sp.T("gaeste.was")) + `</legend>`)
	for _, n := range names {
		b.WriteString(`<h3>` + html.EscapeString(roomTitle(n)) + `</h3>`)
		if n != "" { // what HA puts in no room has no „Alles in …“
			b.WriteString(`<label class="gwahl raum"><input type=checkbox name=raum value="` + html.EscapeString(n) + `"` + an("raum", n) + `>` +
				html.EscapeString(fmt.Sprintf(sp.T("gaeste.raum"), n)) + `</label>`)
		}
		things := byRoom[n]
		slices.SortFunc(things, func(a, b ha.State) int {
			return strings.Compare(strings.ToLower(friendly(a)), strings.ToLower(friendly(b)))
		})
		for _, s := range things {
			b.WriteString(`<label class=gwahl><input type=checkbox name=geraet value="` + html.EscapeString(s.EntityID) + `"` + an("geraet", s.EntityID) + `>` + html.EscapeString(friendly(s)) + `</label>`)
		}
	}
	heute, bis := now.Format(time.DateOnly), cmp.Or(form.Get("bis"), now.AddDate(0, 0, gaesteTage).Format(time.DateOnly))
	immer := form.Get("dauer") == "immer"
	b.WriteString(`</fieldset>` + musik + `<fieldset><legend>` + html.EscapeString(sp.T("gaeste.wie-lange")) + `</legend><label class=gwahl><input type=radio name=dauer value=bis` +
		map[bool]string{false: " checked"}[immer] + `>` + html.EscapeString(sp.T("gaeste.bis")) + ` <input type=date name=bis min=` + heute + ` value="` + html.EscapeString(bis) + `"></label>`)
	b.WriteString(`<label class=gwahl><input type=radio name=dauer value=immer` + map[bool]string{true: " checked"}[immer] + `>` + html.EscapeString(sp.T("gaeste.immer")) + `</label></fieldset>`)
	b.WriteString(`<button data-laeuft="` + html.EscapeString(sp.T("gaeste.legt-an")) + `">` + html.EscapeString(sp.T("gaeste.anlegen")) + `</button></form>`)
	return b.String()
}
