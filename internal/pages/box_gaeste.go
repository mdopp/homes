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
	"strconv"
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

// gaesteTaten are the buttons of the list's rows (gaesteTat).
var gaesteTaten = []string{"beenden", "neuer", "herein", "hinaus"}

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
			if tun := r.PostForm.Get("tun"); slices.Contains(gaesteTaten, tun) {
				fertig, link, nein := gaesteTat(r, cfg, tun, r.PostForm.Get("geraet"))
				st := gaesteStand{fertig: fertig, link: link}
				if nein != "" {
					st.problem = texte.Von(r).T(nein)
				}
				gaesteSeite(w, r, cfg, st)
				return
			}
			gaesteAnlegen(w, r, cfg)
		}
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

// gaesteTat does a row's button, the page's or the app's: what to say, a new
// link's address, or why not.
func gaesteTat(r *http.Request, cfg StartConfig, tun, wer string) (fertig, link string, nein texte.ID) {
	sp, admin := texte.Von(r), r.Header.Get("Remote-User")
	switch tun {
	case "beenden":
		e, err := cfg.Gaeste.Beenden(wer)
		if err != nil {
			return "", "", gaesteFehler(err, "ending an invitation")
		}
		protokoll.Printf("homes: gaeste: %s ended invitation %s (%q)", admin, protokoll.Wort(e.ID), e.Name)
		return fmt.Sprintf(sp.T("gaeste.beendet"), cmp.Or(e.Name, sp.T("gaeste.ohne-name"))), "", ""
	case "neuer": // who is in stays in
		token, e, err := cfg.Gaeste.Neuer(wer)
		if err != nil {
			return "", "", gaesteFehler(err, "a new link")
		}
		protokoll.Printf("homes: gaeste: %s renewed the link of %s", admin, protokoll.Wort(e.ID))
		return sp.T("gaeste.neuer.fertig"), gastLink(r, cfg, e, token), ""
	}
	p, err := gastTuer(r, cfg, tun, wer)
	if err != nil {
		return "", "", gaesteFehler(err, "letting a guest in or out")
	}
	was := texte.ID("gaeste.raus")
	if tun == "herein" && p.Raus.IsZero() {
		was = "gaeste.drin"
	}
	return fmt.Sprintf(sp.T(was), p.Name), "", ""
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
	link, fertig, nein := gastAnlegen(r, cfg, r.PostForm)
	if nein != "" {
		gaesteSeite(w, r, cfg, gaesteStand{problem: texte.Von(r).T(nein), form: r.PostForm})
		return
	}
	gaesteSeite(w, r, cfg, gaesteStand{fertig: fertig, link: link})
}

// gastAnlegen makes the invitation the form f asks for, the page's or the
// app's: its link and the sentence, or why not.
func gastAnlegen(r *http.Request, cfg StartConfig, f url.Values) (link, fertig string, nein texte.ID) {
	now, loc := cfg.clock()
	var bis time.Time
	tag, err := time.ParseInLocation(time.DateOnly, f.Get("bis"), loc)
	heute := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	switch {
	case f.Get("dauer") == "immer":
	case err != nil || tag.Before(heute):
		return "", "", "gaeste.fehler.datum"
	default:
		bis = tag.AddDate(0, 0, 1) // the chosen day is the last one
	}
	if len([]rune(strings.Join(strings.Fields(f.Get("name")), " "))) > gast.NameLaenge {
		return "", "", "gaeste.fehler.name"
	}
	musik, was := cfg.GastMusik.gewaehlt(r.Context(), r.Header.Get("Remote-User"), f)
	if was != "" {
		return "", "", was
	}
	neu := gast.Einladung{Von: r.Header.Get("Remote-User"), Name: f.Get("name"), Raeume: f["raum"], Geraete: f["geraet"], Musik: musik, Bis: bis, Fern: gastFern(cfg, f)}
	token, e, err := "", gast.Einladung{}, error(nil)
	if neu.Fern != nil {
		token, e, err = cfg.Gaeste.NeuerFreund(neu)
	} else {
		token, e, err = cfg.Gaeste.Neu(neu.Von, neu.Name, neu.Raeume, neu.Geraete, musik, bis)
	}
	switch {
	case errors.Is(err, gast.ErrLeer):
		return "", "", "gaeste.fehler.leer"
	case errors.Is(err, gast.ErrZuViele):
		return "", "", "gaeste.fehler.viele"
	case err != nil:
		return "", "", gaesteFehler(err, "a new invitation")
	}
	protokoll.Printf("homes: gaeste: %s invited %s (%q): %d rooms, %d things, until %v", e.Von, protokoll.Wort(e.ID), e.Name, len(e.Raeume), len(e.Geraete), e.Bis)
	sp := texte.Von(r)
	fertig = sp.T("gaeste.fertig.ohne")
	if e.Name != "" {
		fertig = fmt.Sprintf(sp.T("gaeste.fertig"), e.Name)
	}
	return gastLink(r, cfg, e, token), fertig, ""
}

// gastBasis is Homes' own address.
func gastBasis(cfg StartConfig, r *http.Request) string {
	return cmp.Or(cfg.PublicURL, "https://"+r.Host)
}

// gastLink is the address a guest opens.
func gastLink(r *http.Request, cfg StartConfig, e gast.Einladung, token string) string {
	return gastBasis(cfg, r) + map[bool]string{true: FreundPrefix, false: GastPrefix}[e.Fern != nil] + token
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

// gaesteListe is the invitations and who signed in with each.
func gaesteListe(sp texte.Sprache, alle []gast.Einladung, now time.Time, loc *time.Location) string {
	c := cards.Card{Title: sp.T("gaeste.liste")}
	for _, e := range alle {
		c.Rows = append(c.Rows, gaesteEinladung(sp, e, now, loc))
		for _, p := range e.Leute {
			row := gaestePerson(sp, e, p, e.Gilt(now), loc)
			row.Text = "→ " + row.Text
			c.Rows = append(c.Rows, row)
		}
	}
	if c.Empty() {
		c.Add(sp.T("gaeste.keine"), "")
	}
	return c.HTML()
}

// gaesteEinladung is one invitation with its state and, while it opens,
// „Beenden“, which asks first.
func gaesteEinladung(sp texte.Sprache, e gast.Einladung, now time.Time, loc *time.Location) cards.Row {
	tag := func(t time.Time) string { return t.In(loc).Format("02.01.2006") }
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
	teile = append(teile, strings.Join(gaesteDarf(sp, e), ", "))
	switch n := gaesteDrin(e); {
	case e.Mal > 0:
		teile = append(teile, fmt.Sprintf(sp.T("gaeste.mal"), e.Mal, e.Zuletzt.In(loc).Format("02.01. 15:04")))
	case n > 0: // signed in is no longer unused (field report 2026-12-26)
		teile = append(teile, gaesteDabei(sp, n))
	default:
		teile = append(teile, sp.T("gaeste.nie"))
	}
	row := cards.Row{Text: name, Detail: strings.Join(teile, " · ")}
	if e.Gilt(now) {
		row.Action = &cards.Action{Label: sp.T("gaeste.beenden"), Entity: e.ID, Do: "beenden", Path: GaestePath, Laeuft: sp.T("gaeste.beendet-gerade"),
			Frage: &cards.Frage{Text: fmt.Sprintf(sp.T("gaeste.beenden.frage"), name), Ja: sp.T("gaeste.beenden"), Nein: sp.T(texte.TorNein)}}
		row.Also = []*cards.Action{{Label: sp.T("gaeste.neuer"), Entity: e.ID, Do: "neuer", Path: GaestePath, Laeuft: "…",
			Frage: &cards.Frage{Text: sp.T("gaeste.neuer.frage"), Ja: sp.T("gaeste.neuer"), Nein: sp.T(texte.TorNein)}}}
	}
	return row
}

// gaesteDarf is what the invitation allows, in a few words each.
func gaesteDarf(sp texte.Sprache, e gast.Einladung) (was []string) {
	if n := len(e.Raeume); n > 0 {
		was = append(was, texte.Anzahl(n, sp.T("gaeste.raum.1"), sp.T("gaeste.raum.n")))
	}
	if n := len(e.Geraete); n > 0 {
		was = append(was, texte.Anzahl(n, sp.T("gaeste.geraet.1"), sp.T("gaeste.geraet.n")))
	}
	if e.Musik.Radio || e.Musik.Lieder() {
		was = append(was, sp.T(map[bool]texte.ID{true: "gaeste.musik.alles.kurz", false: "gaeste.musik.kurz"}[e.Musik.Alles]))
	}
	if e.Musik.Podcasts {
		was = append(was, sp.T("gast.podcasts"))
	}
	if f := e.Fern; f != nil {
		if f.Fotos {
			was = append(was, sp.T("gast.fotos"))
		}
		if f.Ordner {
			was = append(was, sp.T("gaeste.ordner.kurz"))
		}
		was = append(was, sp.T("gaeste.fern.kurz"))
	}
	return was
}

// gaesteDrin is how many are in with e.
func gaesteDrin(e gast.Einladung) (n int) {
	for _, p := range e.Leute {
		if p.Raus.IsZero() && !p.Wartet() {
			n++
		}
	}
	return n
}

// GaesteStand is the line of the tile „Gäste“ (owner 2026-12-28: „Gäste sollten eine eigene Kachel sein“): who waits
// for a yes, else who is in; "" when nobody is.
func GaesteStand(b *gast.Buch, now time.Time) string {
	alle, err := b.Alle()
	if err != nil {
		return ""
	}
	wartet, drin := 0, 0
	for _, e := range alle {
		if !e.Gilt(now) {
			continue
		}
		drin += gaesteDrin(e)
		for _, p := range e.Leute {
			if p.Wartet() {
				wartet++
			}
		}
	}
	switch {
	case wartet > 0:
		return texte.Anzahl(wartet, "möchte herein", "möchten herein")
	case drin > 0:
		return strconv.Itoa(drin) + " dabei"
	}
	return ""
}

func gaesteDabei(sp texte.Sprache, n int) string {
	if n == 1 {
		return sp.T("gaeste.dabei.1")
	}
	return fmt.Sprintf(sp.T("gaeste.dabei.n"), n)
}

// gaestePerson is one who signed in: since when, how often, and „Rauswerfen“.
func gaestePerson(sp texte.Sprache, e gast.Einladung, p gast.Person, gilt bool, loc *time.Location) cards.Row {
	zeit := func(t time.Time) string { return t.In(loc).Format("02.01. 15:04") }
	row := cards.Row{Text: p.Name, Detail: fmt.Sprintf(sp.T("gaeste.seit"), zeit(p.Seit))}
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
	raeume := gaesteRaeume(states, reg)
	if len(raeume) == 0 {
		return `<p class=k>` + html.EscapeString(sp.T("gaeste.nichts")) + `</p>`
	}
	an := func(key, v string) string { return map[bool]string{true: " checked"}[slices.Contains(form[key], v)] }
	var b strings.Builder
	b.WriteString(`<form method=post action=` + GaestePath + ` class=gastform data-ganz><label>` + html.EscapeString(sp.T("gaeste.name")) + `<input type=text name=name maxlength=` +
		fmt.Sprint(gast.NameLaenge) + ` autocomplete=off placeholder="` + html.EscapeString(sp.T("gaeste.name.bsp")) + `" value="` + html.EscapeString(form.Get("name")) + `"></label>`)
	b.WriteString(`<fieldset><legend>` + html.EscapeString(sp.T("gaeste.was")) + `</legend>`)
	for _, x := range raeume {
		n := x.name
		b.WriteString(`<h3>` + html.EscapeString(roomTitle(n)) + `</h3>`)
		if n != "" { // what HA puts in no room has no „Alles in …“
			b.WriteString(`<label class="gwahl raum"><input type=checkbox name=raum value="` + html.EscapeString(n) + `"` + an("raum", n) + `>` +
				html.EscapeString(fmt.Sprintf(sp.T("gaeste.raum"), n)) + `</label>`)
		}
		for _, s := range x.dinge {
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

// gaesteRaum is a room with what a guest may have in it (gast.Geeignet).
type gaesteRaum struct {
	name  string // "": what is in no room, the last
	dinge []ha.State
}

func gaesteRaeume(states []ha.State, reg ha.Registry) (out []gaesteRaum) {
	byRoom := map[string][]ha.State{}
	for _, s := range states {
		if !reg.Hidden[s.EntityID] && gast.Geeignet(s) {
			room := oneLine(reg.Rooms[s.EntityID])
			byRoom[room] = append(byRoom[room], s)
		}
	}
	for n, things := range byRoom {
		slices.SortFunc(things, func(a, b ha.State) int {
			return strings.Compare(strings.ToLower(friendly(a)), strings.ToLower(friendly(b)))
		})
		out = append(out, gaesteRaum{n, things})
	}
	slices.SortFunc(out, func(a, b gaesteRaum) int {
		if (a.name == "") != (b.name == "") {
			return map[bool]int{true: 1, false: -1}[a.name == ""]
		}
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	return out
}
