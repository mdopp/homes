package pages

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Namen aufräumen (owner 2026-11-29): one row per name that carries where one knows the person
// from, what lands in which field (vorschau), „Passt“, „So lassen“ and „Anpassen“ (field bug
// 2026-11-30: „wenn etwas nicht passt … kann ich nichts machen“): the row's fields inline, prefilled
// with the suggestion, the list's name following her typing; „Übernehmen“ sends exactly what she
// set, the same way as Passt. Rows said „So lassen“ to stay reachable under „Erledigte anzeigen“.

// MeineAufraeumenPath is „Namen aufräumen“ (owner 2026-11-29).
const MeineAufraeumenPath = MeineKontaktePath + "/aufraeumen"

// aufraeumenVorschlaege are the viewer's suggestions, each with where its „Passt“ stands (field bug
// 2026-11-30, kontaktantwort.Gesandt of its Zusatz): "" open, Angenommen waiting for the phone,
// Uebersprungen the phone could not write it. None for a contact said „So lassen“ to, one the phone
// wrote it into (Uebernommen: the mirror may lag, Spiegeln), or one with other changes waiting.
func aufraeumenVorschlaege(r *http.Request, cfg StartConfig, all []caldav.Contact) ([]kontaktantwort.Vorschlag, map[string]string) {
	wer := r.Header.Get("Remote-User")
	lassen, stand := cfg.Antworten.Gelassen(wer), map[string]string{}
	for _, f := range cfg.Antworten.FuersHandy(wer) {
		lassen[f.UID] = lassen[f.UID] || !slices.ContainsFunc(f.Aenderungen, aufraeumenZusatz)
	}
	vs := kontaktantwort.Aufraeumen(all, lassen)
	vs = slices.DeleteFunc(vs, func(v kontaktantwort.Vorschlag) bool {
		stand[v.UID] = cfg.Antworten.Gesandt(wer, v.UID, aufraeumenZusatz)
		return stand[v.UID] == kontaktantwort.Uebernommen || aufraeumenNamen(v)
	})
	return vs, stand
}

// aufraeumenNamen says whether v changes a name while names do not go to the phone (Schutz
// 2026-11-30): its row is hidden behind aufraeumenPause.
func aufraeumenNamen(v kontaktantwort.Vorschlag) bool {
	_, ok := kontaktantwort.Ziel(kontaktantwort.TeileVon(v.Contact), v.Aenderungen())
	return ok && !kontaktantwort.NamenAnsTelefon
}

// aufraeumenGehalten are the viewer's open suggestions hidden while names wait (aufraeumenNamen).
func aufraeumenGehalten(r *http.Request, cfg StartConfig, all []caldav.Contact) []kontaktantwort.Vorschlag {
	vs := kontaktantwort.Aufraeumen(all, cfg.Antworten.Gelassen(r.Header.Get("Remote-User")))
	return slices.DeleteFunc(vs, func(v kontaktantwort.Vorschlag) bool { return !aufraeumenNamen(v) })
}

// aufraeumenPause is the one line over the rows hidden while names wait, folded open: each
// contact and the name to set on the phone by hand; "" none.
func aufraeumenPause(r *http.Request, cfg StartConfig, all []caldav.Contact) string {
	sp, esc := texte.Von(r), html.EscapeString
	vs := aufraeumenGehalten(r, cfg, all)
	if len(vs) == 0 {
		return ""
	}
	var b strings.Builder
	for _, v := range vs {
		ziel, _ := kontaktantwort.Ziel(kontaktantwort.TeileVon(v.Contact), v.Aenderungen())
		b.WriteString(`<li>` + esc(kontaktName(v.Contact)) + `: ` + esc(kontaktantwort.HandFelder(ziel)) + `</li>`)
	}
	return `<details class=namen-pause><summary>` + esc(fmt.Sprintf(sp.T(texte.NamenPauseAufraeumen), len(vs))) + `</summary><ul>` + b.String() + `</ul></details>`
}

// aufraeumenZusatz marks a change as Namen aufräumen's: each carries the name 1:1, its Zusatz in it.
func aufraeumenZusatz(a kontaktantwort.Aenderung) bool {
	return a.Art == kontaktantwort.ArtName && a.NachherTeile != nil
}

// aufraeumenErledigt are the suggestions of the contacts the viewer said „So lassen“ to, to be
// reopened (field bug 2026-11-30); none once its name changed.
func aufraeumenErledigt(r *http.Request, cfg StartConfig, all []caldav.Contact) []kontaktantwort.Vorschlag {
	gelassen := cfg.Antworten.Gelassen(r.Header.Get("Remote-User"))
	if len(gelassen) == 0 {
		return nil
	}
	return slices.DeleteFunc(kontaktantwort.Aufraeumen(all, nil), func(v kontaktantwort.Vorschlag) bool { return !gelassen[v.UID] || aufraeumenNamen(v) })
}

// aufraeumenLink is Meine Kontakte's way to „Namen aufräumen (n)“, the open ones; "" while nothing is to tidy.
func aufraeumenLink(r *http.Request, cfg StartConfig, all []caldav.Contact) string {
	if !cfg.pruefenAn() {
		return ""
	}
	vs, stand := aufraeumenVorschlaege(r, cfg, all)
	n := len(aufraeumenGehalten(r, cfg, all)) // held: the page says why (Schutz 2026-11-30)
	for _, v := range vs {
		if stand[v.UID] != kontaktantwort.Angenommen {
			n++
		}
	}
	if n == 0 {
		return ""
	}
	return `<p class=weiter-in><a href="` + MeineAufraeumenPath + `">` + html.EscapeString(fmt.Sprintf(texte.Von(r).T(texte.AufraeumenLink), n)) + `</a></p>`
}

// aufraeumenSeite is the review: one row each, what lands in which field (vorschau), „Passt“,
// „So lassen“ and „Anpassen“, „Alle passenden übernehmen“ on top, „Erledigte anzeigen“ at the
// bottom. A row taken says so in place of its buttons until the phone wrote it; one the phone
// could not write is open again, with why. An Anpassen refused comes back open, with what she set
// and why, in its row.
func aufraeumenSeite(w http.ResponseWriter, r *http.Request, cfg StartConfig, all []caldav.Contact, e entschieden) {
	sp, esc := texte.Von(r), html.EscapeString
	b := kontakteHead(r, cfg, sp.T(texte.Aufraeumen), MeineKontaktePath, sp.T(texte.KontakteMeine), MeineKontaktePath, sp.T(texte.Aufraeumen))
	vs, stand := aufraeumenVorschlaege(r, cfg, all)
	er := aufraeumenErledigt(r, cfg, all)
	offen, oben := "", e.problem
	if uid := r.PostForm.Get("uid"); r.Method == http.MethodPost && r.PostForm.Get("aufraeumen") == "anpassen" && e.problem != "" && uid != "" && stand[uid] != kontaktantwort.Angenommen &&
		slices.ContainsFunc(append(slices.Clone(vs), er...), func(v kontaktantwort.Vorschlag) bool { return v.UID == uid }) { // said in its row, open
		offen, oben = uid, ""
	}
	b.WriteString(kontakteStyle + kennenStyle + vorschauStyle + gruppenStyle + aufraeumenStyle + aufraeumenScript + "<h1>" + esc(sp.T(texte.Aufraeumen)) + "</h1>" + gesagt(e.said, oben) + "<p class=k>" + esc(sp.T(texte.AufraeumenWozu)) + "</p>" + gruppenLink(r, cfg))
	z, pause := aufraeumenZeile{r: r, offen: offen, problem: e.problem}, aufraeumenPause(r, cfg, all)
	b.WriteString(pause)
	if len(vs) == 0 && pause == "" {
		b.WriteString("<p>" + esc(sp.T(texte.AufraeumenNichts)) + "</p>")
	} else if len(vs) > 0 {
		b.WriteString(`<form method=post action="` + MeineAufraeumenPath + `"><button name=alle-passt value=1` + z.lauf() + esc(sp.T(texte.AufraeumenAlle)) + `</button></form><ul class="karte aufraeumen">`)
		for _, v := range vs {
			b.WriteString(z.html(v, stand[v.UID], false))
		}
		b.WriteString("</ul>")
	}
	if len(er) > 0 {
		auf := map[bool]string{true: " open"}[slices.ContainsFunc(er, func(v kontaktantwort.Vorschlag) bool { return v.UID == offen })]
		b.WriteString(`<details class=erledigt` + auf + `><summary>` + esc(fmt.Sprintf(sp.T(texte.AufraeumenErledigt), len(er))) + `</summary><ul class="karte aufraeumen">`)
		for _, v := range er {
			b.WriteString(z.html(v, "", true))
		}
		b.WriteString("</ul></details>")
	}
	var gs strings.Builder
	for _, g := range haushalt.AlleGruppen(all) {
		gs.WriteString(`<option value="` + esc(g) + `">`)
	}
	b.WriteString(`<datalist id=aufraeumen-gruppen>` + gs.String() + `</datalist>`)
	writePage(w, http.StatusOK, b)
}

// aufraeumenZeile writes the rows of one page: offen the uid whose Anpassen was refused, with problem.
type aufraeumenZeile struct {
	r              *http.Request
	offen, problem string
}

// lauf ends a button's opening tag with what it says while it runs.
func (z aufraeumenZeile) lauf() string {
	return ` data-laeuft="` + html.EscapeString(texte.Von(z.r).T(texte.KennenLaeuft)) + `">`
}

// html is v's row: stand its Passt's (aufraeumenVorschlaege), erledigt one said „So lassen“ to.
func (z aufraeumenZeile) html(v kontaktantwort.Vorschlag, stand string, erledigt bool) string {
	sp, esc := texte.Von(z.r), html.EscapeString
	var b strings.Builder
	b.WriteString(`<li><p><b>` + esc(kontaktName(v.Contact)) + `</b></p>`)
	switch stand {
	case kontaktantwort.Angenommen: // taken: the row folds to one line until the phone wrote it
		return b.String() + `<p class=wartet-tel role=status>` + esc(sp.T(texte.AufraeumenWartet)) + `</p></li>`
	case kontaktantwort.Uebersprungen:
		b.WriteString(`<p class=fehler role=status>` + esc(sp.T(texte.AufraeumenNicht)) + `</p>`)
	}
	b.WriteString(vorschau(z.r, aufraeumenFelder(v), listenName(v.Vorname, v.Nachname, v.Zusatz)))
	id, offen := "anpassen-"+hex.EncodeToString([]byte(v.UID)), v.UID == z.offen
	wort := map[bool]texte.ID{false: texte.AufraeumenAnpassen, true: texte.AufraeumenDoch}[erledigt]
	klappt := `<button type=button class="klappt zweit" aria-expanded=` + map[bool]string{true: "true", false: "false"}[offen] + ` aria-controls=` + id + `>` + esc(sp.T(wort)) + `</button>`
	b.WriteString(`<div class=knoepfe>`)
	if !erledigt {
		b.WriteString(`<form method=post action="` + MeineAufraeumenPath + `"><input type=hidden name=uid value="` + esc(v.UID) +
			`"><button name=aufraeumen value=passt` + z.lauf() + esc(sp.T(texte.AufraeumenPasst)) + `</button><button name=aufraeumen value=lassen class=zweit` + z.lauf() + esc(sp.T(texte.AufraeumenLassen)) + `</button></form>`)
	}
	b.WriteString(klappt + `</div>` + z.anpassen(v, id, offen) + `</li>`)
	return b.String()
}

// anpassen is v's fields as inputs, prefilled with the suggestion, or with what she sent when it
// was refused (offen), its reason under them.
func (z aufraeumenZeile) anpassen(v kontaktantwort.Vorschlag, id string, offen bool) string {
	sp, esc := texte.Von(z.r), html.EscapeString
	gruppen, fehler := v.GruppenNachher(), ""
	if offen {
		pf := z.r.PostForm
		v.Vorname, v.Nachname, v.Zusatz, v.Notiz, gruppen = pf.Get("vorname"), pf.Get("nachname"), pf.Get("zusatz"), pf.Get("notiz"), pf["gruppe"]
		fehler = `<p class=fehler role=alert>` + esc(z.problem) + `</p>`
	}
	feld := func(name string, wort texte.ID, wert string, max int) string {
		return `<label>` + esc(sp.T(wort)) + `<input name=` + name + ` value="` + esc(wert) + `" maxlength=` + fmt.Sprint(max) + ` autocomplete=off></label>`
	}
	var chips strings.Builder
	for _, g := range gruppen {
		chips.WriteString(anpassenChip(sp, g))
	}
	return `<div id=` + id + ` class=anpassen` + map[bool]string{false: " hidden"}[offen] + `><form method=post action="` + MeineAufraeumenPath + `" data-muster="` + esc(sp.T(texte.VorschauListe)) +
		`" data-weg="` + esc(sp.T(texte.GruppeWeg)) + `"><input type=hidden name=uid value="` + esc(v.UID) + `">` +
		feld("vorname", texte.ArtVorname, v.Vorname, 100) + feld("nachname", texte.ArtNachname, v.Nachname, 100) + feld("zusatz", texte.KennenZusatz, v.Zusatz, kontaktantwort.GrenzeZusatz) +
		`<fieldset><legend>` + esc(sp.T(texte.AufraeumenGruppen)) + `</legend><ul class=chips>` + chips.String() + `</ul><div class=zeile><label>` + esc(sp.T(texte.AufraeumenGruppeNeu)) +
		`<input name=gruppe-neu list=aufraeumen-gruppen maxlength=60 autocomplete=off></label><button type=button class="zweit dazu">` + esc(sp.T(texte.GruppeDazuKnopf)) + `</button></div></fieldset>` +
		feld("notiz", texte.ArtNotiz, v.Notiz, kontaktantwort.GrenzeNotiz) +
		`<p class="liste-neu k" aria-live=polite>` + esc(fmt.Sprintf(sp.T(texte.VorschauListe), listenName(v.Vorname, v.Nachname, v.Zusatz))) + `</p>` + fehler +
		`<div class=knoepfe><button name=aufraeumen value=anpassen` + z.lauf() + esc(sp.T(texte.AufraeumenUebernehmen)) + `</button><button type=button class="zweit abbrechen">` + esc(sp.T(texte.AufraeumenAbbrechen)) + `</button></div></form></div>`
}

// anpassenChip is one group in Anpassen: its name, sent along, and ✕ to take it away.
func anpassenChip(sp texte.Sprache, g string) string {
	esc := html.EscapeString
	return `<li><span>` + esc(g) + `</span><input type=hidden name=gruppe value="` + esc(g) + `"><button type=button class=weg aria-label="` + esc(fmt.Sprintf(sp.T(texte.GruppeWeg), g)) + `">✕</button></li>`
}

// aufraeumenStyle is the row's buttons and Anpassen, phone first.
const aufraeumenStyle = `<style>.aufraeumen .knoepfe{display:flex;flex-wrap:wrap;gap:8px;margin:6px 0}.aufraeumen .knoepfe form{display:flex;flex-wrap:wrap;gap:8px;margin:0}.aufraeumen button{min-height:44px}
.anpassen[hidden]{display:none}.anpassen form{display:flex;flex-direction:column;gap:10px;margin:8px 0;padding:12px;border:1px solid var(--edge);border-radius:var(--radius-s)}.anpassen label{display:flex;flex-direction:column;gap:4px}
.anpassen input{min-height:44px;font-size:1rem}.anpassen fieldset{border:0;margin:0;padding:0}.anpassen legend{padding:0;margin-bottom:4px}.anpassen .chips{margin:4px 0;background:none;padding:0}.anpassen .chips span{padding:0 4px 0 14px;font-weight:600;font-size:.9rem}
.anpassen .chips li{display:inline-flex;width:auto;padding:0;border:0;min-height:0;background:var(--accent-soft)}.anpassen .chips button{margin:0 2px 0 0}.anpassen .zeile{display:flex;flex-wrap:wrap;gap:8px;align-items:flex-end}.anpassen .zeile label{flex:1 1 12em}.erledigt{margin-top:18px}.erledigt summary{min-height:44px;color:var(--muted)}</style>`

// aufraeumenScript makes Anpassen live (owner 2026-10-24: scripts are welcome): the list's name
// follows the name fields as she types, a group is added (its button or Enter) and taken away
// (✕) at once, and Abbrechen puts every field back and folds the row.
const aufraeumenScript = `<script>(function(){if(window.homesAufraeumen)return;window.homesAufraeumen=1;
function f(e){return e.target.closest?e.target.closest('.anpassen form'):null}
function liste(fo){var v=function(n){return fo.elements[n].value.trim()},n=[v('vorname'),v('nachname')].filter(Boolean).join(' '),z=v('zusatz');if(n&&z)n+=' ('+z+')';fo.querySelector('.liste-neu').textContent=fo.getAttribute('data-muster').replace('%s',n)}
function merk(fo){var u=fo.querySelector('.chips');if(!u.hasAttribute('data-war'))u.setAttribute('data-war',u.innerHTML);return u}
function dazu(fo){var i=fo.elements['gruppe-neu'],g=i.value.trim(),u=merk(fo);if(!g)return;var da=[].some.call(u.querySelectorAll('input'),function(x){return x.value.toLowerCase()===g.toLowerCase()});
if(!da){var l=document.createElement('li'),s=document.createElement('span'),h=document.createElement('input'),b=document.createElement('button');s.textContent=g;h.type='hidden';h.name='gruppe';h.value=g;b.type='button';b.className='weg';b.textContent='✕';
b.setAttribute('aria-label',fo.getAttribute('data-weg').replace('%s',g));l.appendChild(s);l.appendChild(h);l.appendChild(b);u.appendChild(l)}i.value='';i.focus()}
document.addEventListener('input',function(e){var fo=f(e);if(fo&&/^(vorname|nachname|zusatz)$/.test(e.target.name))liste(fo)});
document.addEventListener('keydown',function(e){var fo=f(e);if(fo&&e.key==='Enter'&&e.target.name==='gruppe-neu'){e.preventDefault();dazu(fo)}});
document.addEventListener('click',function(e){var fo=f(e);if(!fo)return;var b=e.target.closest('button');if(!b)return;
if(b.classList.contains('dazu'))dazu(fo);else if(b.classList.contains('weg')){merk(fo);var l=b.closest('li'),n=l.nextElementSibling||l.previousElementSibling;l.remove();(n?n.querySelector('button'):fo.elements['gruppe-neu']).focus()}
else if(b.classList.contains('abbrechen')){var u=merk(fo),d=fo.parentNode,k=document.querySelector('button.klappt[aria-controls="'+d.id+'"]');fo.reset();u.innerHTML=u.getAttribute('data-war');liste(fo);var p=fo.querySelector('.fehler');if(p)p.remove();if(k){k.click();k.focus()}}});
document.addEventListener('click',function(e){var k=e.target.closest?e.target.closest('button.klappt[aria-controls^="anpassen-"]'):null;if(!k||k.getAttribute('aria-expanded')!=='true')return;var i=document.querySelector('#'+k.getAttribute('aria-controls')+' input[name=vorname]');if(i)setTimeout(function(){i.focus()},0)})})()</script>`

// aufraeumenPost takes a row's Passt, So lassen or Anpassen (uid), or „Alle passenden übernehmen“; how it ended.
func aufraeumenPost(r *http.Request, cfg StartConfig) (said, problem string) {
	sp, wer := texte.Von(r), r.Header.Get("Remote-User")
	if !cfg.pruefenAn() || wer == "" || cfg.Contacts == nil {
		return "", sp.T(texte.KennenNicht)
	}
	var all []caldav.Contact
	var err error
	fetch(r, func(ctx context.Context) { all, err = meineKontakte(ctx, cfg, wer) })
	if err != nil {
		return "", saysNoContacts
	}
	uid, alle := r.PostForm.Get("uid"), r.PostForm.Has("alle-passt")
	switch r.PostForm.Get("aufraeumen") {
	case "lassen":
		if err := cfg.Antworten.Lassen(wer, uid); err != nil {
			return "", sp.T(texte.KennenFehler)
		}
		return sp.T(texte.AufraeumenGelassen), ""
	case "anpassen":
		return aufraeumenAnpassen(r, cfg, all)
	}
	n := 0
	vs, stand := aufraeumenVorschlaege(r, cfg, all)
	for _, v := range vs {
		if (!alle && v.UID != uid) || stand[v.UID] == kontaktantwort.Angenommen { // taken already: never twice
			continue
		}
		if _, err := cfg.Antworten.FuersTelefon(wer, v.Contact, v.Aenderungen()); err != nil {
			protokoll.Printf("homes: aufraeumen: not kept: %v", err)
			return "", sp.T(texte.KennenFehler)
		}
		n++
	}
	if n == 0 {
		return "", sp.T(texte.MeineKontakteWeg)
	}
	return fmt.Sprintf(sp.T(texte.AufraeumenGesagt), n), ""
}

// aufraeumenAnpassen takes what she set in a row's Anpassen as the correction for the phone, the
// same way as Passt; a contact said „So lassen“ to is open again. Setting it back to the card as
// it is is „So lassen“.
func aufraeumenAnpassen(r *http.Request, cfg StartConfig, all []caldav.Contact) (said, problem string) {
	sp, pf, wer := texte.Von(r), r.PostForm, r.Header.Get("Remote-User")
	i := slices.IndexFunc(all, func(c caldav.Contact) bool { return c.UID != "" && c.UID == pf.Get("uid") && !c.IsFirm() })
	if i < 0 {
		return "", sp.T(texte.MeineKontakteWeg)
	}
	if cfg.Antworten.Gesandt(wer, all[i].UID, aufraeumenZusatz) == kontaktantwort.Angenommen { // taken already: never twice
		return sp.T(texte.AufraeumenWartet), ""
	}
	v, nein := angepasst(all[i], pf)
	if nein != "" {
		return "", sp.T(nein)
	}
	if !v.Aendert() {
		if err := cfg.Antworten.Lassen(wer, v.UID); err != nil {
			return "", sp.T(texte.KennenFehler)
		}
		return sp.T(texte.AufraeumenGelassen), ""
	}
	if err := cfg.Antworten.Oeffnen(wer, v.UID); err != nil {
		return "", sp.T(texte.KennenFehler)
	}
	pause := "" // Schutz 2026-11-30: a name she set goes nowhere; the rest goes
	if n, ok := kontaktantwort.Ziel(kontaktantwort.TeileVon(v.Contact), v.Aenderungen()); ok && !kontaktantwort.NamenAnsTelefon {
		pause = kontaktantwort.NamenPause(sp, n)
	}
	if _, err := cfg.Antworten.FuersTelefon(wer, v.Contact, v.Aenderungen()); errors.Is(err, kontaktantwort.ErrNamen) {
		return pause, ""
	} else if err != nil {
		protokoll.Printf("homes: aufraeumen: not kept: %v", err)
		return "", sp.T(texte.KennenFehler)
	}
	return strings.TrimSpace(fmt.Sprintf(sp.T(texte.AufraeumenGesagt), 1) + " " + pause), ""
}

// angepasst is the suggestion as she set it for ct; the text that says why it cannot be when it cannot.
func angepasst(ct caldav.Contact, pf url.Values) (kontaktantwort.Vorschlag, texte.ID) {
	v := kontaktantwort.Vorschlag{Contact: ct, Vorname: oneLine(pf.Get("vorname")), Nachname: oneLine(pf.Get("nachname")), Zusatz: strings.TrimSpace(pf.Get("zusatz")),
		Notiz: oneLine(pf.Get("notiz")), Gruppen: []string{}}
	switch {
	case v.Vorname+v.Nachname == "":
		return v, texte.AufraeumenNameFehlt
	case !kontaktantwort.Zusatzform(v.Zusatz):
		return v, texte.KennenZusatzForm
	case utf8.RuneCountInString(v.Notiz) > kontaktantwort.GrenzeNotiz:
		return v, texte.AufraeumenNotizForm
	}
	for _, g := range append(pf["gruppe"], pf.Get("gruppe-neu")) { // a group typed but not added goes along
		if g = oneLine(g); g == "" || slices.ContainsFunc(v.Gruppen, func(o string) bool { return strings.EqualFold(o, g) }) {
			continue
		}
		if _, nein := haushalt.GruppeKorrektur(g, ""); nein != "" {
			return v, nein
		}
		v.Gruppen = append(v.Gruppen, g)
	}
	return v, ""
}
