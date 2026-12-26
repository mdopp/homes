package pages

import (
	"cmp"
	"html"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/texte"
)

// The contact's numbers, e-mail addresses and addresses as lists (owner
// 2026-11-30, „Liste + Bearbeiten pro Zeile“, „Man sollte immer die ganze
// E-Mail-Adresse sehen können“, „Da ist das Sternchen besser“): with the
// script, each value is one row that shows it whole and wraps where it must,
// its kind a small word beside it, a ★ at its left for the main one (the
// radio of before, hidden), and a tap on the row opens its fields below it,
// with Löschen (asked once more) and Fertig; „+ Neu“ at the list's head opens
// an empty row. Without the script the fields stay as they were: the same
// names, so the answer is read as before.

// formular writes the form: its fields, each with its error beside it, and
// the rows a list has.
type formular struct {
	b  strings.Builder
	st frageStand
	ro string // a row ticked to go: its fields stay as they were, not checked
}

func (w *formular) in(name, key, label, value, extra string) {
	w.b.WriteString(`<label>` + html.EscapeString(label) + `<input name=` + name + ` value="` + html.EscapeString(value) + `" ` + w.ro + eigenesMuster(extra, value))
	if msg := w.st.fehler[key]; msg != "" {
		w.b.WriteString(` aria-invalid=true aria-describedby=f-` + key + `><span class=fehler id=f-` + key + `>` + html.EscapeString(msg) + `</span></label>`)
		return
	}
	w.b.WriteString(`></label>`)
}

func (w *formular) wahl(name, value, label string, an bool) {
	w.b.WriteString(`<label class=wahl><input type=radio name=` + name + ` value=` + value + map[bool]string{true: " checked"}[an] + `>` + html.EscapeString(label) + `</label>`)
}

// weg is a card's row's trash can (owner 2026-11-08): the script greys the row and offers
// Rückgängig; without it the button sends the form back with the row marked.
func (w *formular) weg(key string, label texte.ID) {
	aus := w.st.weg[key]
	if aus {
		w.b.WriteString(`<input type=hidden name=weg value=` + key + `>`)
	}
	w.b.WriteString(`<div class=wahlen><button type=submit name=loeschen value=` + key + ` class=papierkorb formnovalidate aria-label="` + wort(label) + `" title="` + wort(label) + `"` +
		map[bool]string{true: " hidden"}[aus] + `>` + papierkorbIcon + `</button><button type=submit name=zurueck value=` + key + ` class=zurueck formnovalidate` +
		map[bool]string{false: " hidden"}[aus] + `>` + wort(texte.FrageRueckgaengig) + `</button></div>`)
}

func (w *formular) auswahl(name, cur string, arten []string) {
	w.b.WriteString(`<label>` + wort(texte.FrageNummerArt) + `<select name=` + name + `>`)
	for _, a := range arten {
		w.b.WriteString(`<option value=` + a + map[bool]string{true: " selected"}[a == cur] + `>` + wort(nummerArt[a]) + `</option>`)
	}
	w.b.WriteString(`</select></label>`)
}

// listeAuf opens a list's fieldset: its legend, „+ Neu“, and what the script
// says when a ★ cannot be set (sternLeer, sternWeg; "" a list without a ★).
func (w *formular) listeAuf(name, legend string, neu, sternLeer, sternWeg texte.ID) {
	w.b.WriteString(`<fieldset class=liste data-liste=` + name + ` data-grenze=` + strconv.Itoa(kontaktantwort.GrenzeJeArt) + ` data-leer="` + wort(texte.FrageLeer) + `"`)
	if sternLeer != "" {
		w.b.WriteString(` data-stern-leer="` + wort(sternLeer) + `" data-stern-weg="` + wort(sternWeg) + `"`)
	}
	w.b.WriteString(`><legend>` + html.EscapeString(legend) + `</legend><button type=button class="neu nurskript" aria-label="` + wort(neu) + `">` + wort(texte.FrageZeileNeu) + `</button>`)
}

// kopf is a row as its list shows it.
type kopf struct {
	key, wert, art string // „tel.0“, the whole value, its kind's word ("" none)
	haupt          *bool  // the ★: nil for a list without a main one (addresses)
	hauptWort      texte.ID
	karte          bool // one of the card's own: Löschen marks it to go
	offen          bool // a field of it is wrong: open, the error beside it
}

// zeileAuf opens a row: the line the script shows (★, the value, its kind, ›),
// then its fields.
func (w *formular) zeileAuf(k kopf) {
	weg := w.st.weg[k.key]
	w.ro = map[bool]string{true: "readonly "}[weg]
	w.b.WriteString(`<div class="eintrag` + map[bool]string{true: " geloescht"}[weg] + map[bool]string{true: " frei"}[!k.karte && k.wert == ""] +
		map[bool]string{true: " offen"}[k.offen] + `"><div class="lesen nurskript">`)
	if k.haupt != nil {
		w.b.WriteString(`<button type=button class=stern aria-pressed=` + strconv.FormatBool(*k.haupt) + ` aria-label="` + wort(k.hauptWort) + `">` +
			map[bool]string{true: "★", false: "☆"}[*k.haupt] + `</button>`)
	}
	text := `<span class=text>` + html.EscapeString(k.wert) + `</span>`
	if k.wert == "" {
		text = `<span class="text leer">` + wort(texte.FrageLeer) + `</span>`
	}
	w.b.WriteString(`<button type=button class=wert aria-expanded=` + strconv.FormatBool(k.offen) + `>` + text)
	if k.art != "" {
		w.b.WriteString(`<span class=art>` + k.art + `</span>`)
	}
	w.b.WriteString(`<span class=pfeil aria-hidden=true>›</span></button>`)
	if k.karte {
		w.b.WriteString(`<button type=button class=zurueckzeile>` + wort(texte.FrageRueckgaengig) + `</button>`)
	}
	w.b.WriteString(`</div><div class=feld>`)
}

// zeileZu closes a row: Löschen with its question, Fertig, and the line a ★
// that cannot be set says why on.
func (w *formular) zeileZu() {
	w.b.WriteString(`<div class="zeilenende nurskript"><button type=button class="zweit loesch">` + wort(texte.FrageLoeschen) + `</button><span class=sicher hidden>` +
		wort(texte.FrageWirklich) + ` <button type=button class="zweit ja">` + wort(texte.FrageJa) + `</button><button type=button class="zweit nein">` + wort(texte.FrageNein) +
		`</button></span><button type=button class=fertigknopf>` + wort(texte.FrageFertig) + `</button></div></div><p class="fehler sternfehler" role=alert hidden></p></div>`)
	w.ro = ""
}

// wertZeile is a number or an e-mail address as the form shows it.
type wertZeile struct {
	wert, art string
	haupt     bool
}

// werteListe is one of the two lists with a main one: numbers or e-mail addresses.
type werteListe struct {
	name, legend                                        string // the form's name („tel“, „mail“), the legend
	label, weitere, haupt, loeschen, neu, leer, wegWort texte.ID
	arten                                               []string // the kinds, the first the default
	extra                                               func(art string) string
	zeilen                                              []wertZeile // as liste gives them
	karte                                               int         // how many of them are the card's own
}

func telListe(f kontaktantwort.Felder, karte int, muster string) werteListe {
	l := werteListe{name: "tel", legend: texte.T(texte.FrageNummern), label: texte.ArtTelefon, weitere: texte.FrageWeitereNummer, haupt: texte.FrageHauptNummer,
		loeschen: texte.FrageNummerLoeschen, neu: texte.FrageNeueNummer, leer: texte.FrageSternLeerNummer, wegWort: texte.FrageSternWegNummer, arten: kontaktantwort.Arten, karte: karte,
		extra: func(art string) string {
			return `type=tel inputmode=tel maxlength=40 autocomplete="` + kindToken[art] + `tel" ` + muster
		}}
	for _, t := range liste(f.Telefone, karte, func(t kontaktantwort.Telefon) bool { return t.Nummer == "" }) {
		l.zeilen = append(l.zeilen, wertZeile{t.Nummer, t.Art, t.Haupt})
	}
	return l
}

func mailListe(f kontaktantwort.Felder, karte int) werteListe {
	l := werteListe{name: "mail", legend: texte.T(texte.ArtMail), label: texte.ArtMail, weitere: texte.FrageWeitereMail, haupt: texte.FrageHauptMail,
		loeschen: texte.FrageMailLoeschen, neu: texte.FrageNeueMail, leer: texte.FrageSternLeerMail, wegWort: texte.FrageSternWegMail, arten: kontaktantwort.MailArten, karte: karte,
		extra: func(art string) string {
			return `type=email inputmode=email maxlength=200 autocomplete="` + kindToken[art] + `email" data-fehler="` + wort(texte.FrageMailForm) + `"`
		}}
	for _, m := range liste(f.Mails, karte, func(m kontaktantwort.Mail) bool { return m.Adresse == "" }) {
		l.zeilen = append(l.zeilen, wertZeile{m.Adresse, m.Art, m.Haupt})
	}
	return l
}

// werte is a list of numbers or e-mail addresses, each with its kind and the
// main one; each of the card's may be ticked to go.
func (w *formular) werte(l werteListe) {
	w.listeAuf(l.name, l.legend, l.neu, l.leer, l.wegWort)
	for i, z := range l.zeilen {
		n, label, art := strconv.Itoa(i), texte.T(l.label), cmp.Or(z.art, l.arten[0])
		if i >= l.karte {
			label = texte.T(l.weitere)
		}
		key := l.name + "." + n
		w.zeileAuf(kopf{key: key, wert: z.wert, art: wort(nummerArt[art]), haupt: &z.haupt, hauptWort: l.haupt, karte: i < l.karte, offen: w.st.fehler[key] != ""})
		w.b.WriteString(`<div class=nummer>`)
		w.in(l.name, key, label, z.wert, l.extra(art))
		w.auswahl(l.name+"-art", art, l.arten)
		w.b.WriteString(`</div><div class=wahlen>`)
		w.wahl(l.name+"-haupt", n, texte.T(l.haupt), z.haupt)
		w.b.WriteString(`</div>`)
		if i < l.karte {
			w.weg(key, l.loeschen)
		}
		w.zeileZu()
	}
	w.b.WriteString(`</fieldset>`)
}

// adressenTeile are the form's names of an address's fields.
var adressenTeile = []string{"adr-strasse", "adr-nr", "adr-plz", "adr-ort", "adr-land"}

// adressen is the list of addresses: street and number apart, the postal
// code's pattern by the country; each of the card's may be ticked to go.
func (w *formular) adressen(as []kontaktantwort.Adresse, karte int, muster func(string, texte.ID) string) {
	w.listeAuf("adr", texte.T(texte.ArtAdresse), texte.FrageNeueAdresse, "", "")
	for i, a := range as {
		n, sec := strconv.Itoa(i), `autocomplete="section-adr`+strconv.Itoa(i)+` `
		offen := false
		for _, t := range adressenTeile {
			offen = offen || w.st.fehler[t+"."+n] != ""
		}
		w.zeileAuf(kopf{key: "adr." + n, wert: a.Zeile(), karte: i < karte, offen: offen})
		if i >= karte && i > 0 {
			w.b.WriteString(`<p class=k>` + wort(texte.FrageWeitereAdresse) + `</p>`)
		}
		w.b.WriteString(`<div class=strasse>`)
		w.in("adr-strasse", "adr-strasse."+n, texte.T(texte.FrageStrasse), a.Strasse, `maxlength=200 `+sec+`address-line1" `+muster(kontaktantwort.MusterStrasse, texte.FrageStrasseForm))
		w.in("adr-nr", "adr-nr."+n, texte.T(texte.FrageHausnummer), a.Hausnummer, `maxlength=10 `+muster(kontaktantwort.MusterHausnummer, texte.FrageHausnummerForm))
		w.b.WriteString(`</div><div class=zeile>`)
		plz, mode := kontaktantwort.PLZSonst, ""
		if l, ok := kontaktantwort.LandVon(a.Land); ok {
			plz = l.PLZ
		}
		if plz == `[0-9]{5}` || plz == `[0-9]{4}` {
			mode = "inputmode=numeric "
		}
		w.in("adr-plz", "adr-plz."+n, texte.T(texte.FragePLZ), a.PLZ, `maxlength=10 `+mode+sec+`postal-code" `+muster(plz, texte.FragePLZForm))
		w.in("adr-ort", "adr-ort."+n, texte.T(texte.FrageOrt), a.Ort, `maxlength=200 `+sec+`address-level2" `+muster(kontaktantwort.MusterOrt, texte.FrageOrtForm))
		w.b.WriteString(`</div>`)
		w.in("adr-land", "adr-land."+n, texte.T(texte.FrageLand), a.Land, `maxlength=60 placeholder=Deutschland `+sec+`country-name" `+muster(kontaktantwort.MusterOrt, texte.FrageLandForm))
		if i < karte {
			w.weg("adr."+n, texte.FrageAdresseLoeschen)
		}
		w.zeileZu()
	}
	w.b.WriteString(`</fieldset>`)
}

// zeilenScript makes the lists rows (see above): a ★ sets the main one at
// once, or says on its row why it cannot (no value yet, ticked to go); a
// row opens and Fertig checks its fields and closes it with the value as
// typed, or keeps it open with the error beside the field; Löschen asks
// once, then marks a card's row to go (Rückgängig on its line) or empties
// a new one; „+ Neu“ opens an empty row, a copy of the last when none is
// left, up to the list's limit. A number or an e-mail address is typed
// into a field that wraps (the input itself, which cannot, stays the one
// sent and checked).
const zeilenScript = `(function(){var f=document.querySelector('form');if(!f||!f.querySelector('fieldset.liste'))return;f.classList.add('zeilen');var vorlagen=new Map();
function felder(r){return r.querySelectorAll('.feld input:not([type=hidden]):not([type=radio]),.feld select')}
function karte(r){return !!r.querySelector('button[name=loeschen]')}
function radio(r){return r.querySelector('.feld input[type=radio]')}
function groesse(t){t.style.height='auto';t.style.height=(t.scrollHeight+2)+'px'}
function nach(i,t){['aria-invalid','aria-describedby'].forEach(function(a){var v=i.getAttribute(a);if(v==null)t.removeAttribute(a);else t.setAttribute(a,v)})}
function spiegel(r){r.querySelectorAll('.feld input[name=tel],.feld input[name=mail]').forEach(function(i){var t=document.createElement('textarea');t.className='spiegel';t.rows=1;t.value=i.value;t.readOnly=i.readOnly;t.spellcheck=false;
t.setAttribute('inputmode',i.getAttribute('inputmode'));t.setAttribute('autocomplete',i.getAttribute('autocomplete'));t.setAttribute('autocapitalize','off');t.setAttribute('aria-label',i.parentNode.firstChild.textContent);t.dataset.name=i.name;
t.addEventListener('input',function(){t.value=t.value.replace(/[\r\n]+/g,'');i.value=t.value;i.dispatchEvent(new Event('input',{bubbles:true}));nach(i,t);groesse(t)});
t.addEventListener('change',function(){i.dispatchEvent(new Event('change',{bubbles:true}));nach(i,t)});
t.addEventListener('keydown',function(e){if(e.key==='Enter'){e.preventDefault();fertig(r)}});i.classList.add('gespiegelt');i.after(t);nach(i,t)})}
function text(r){var l=r.closest('fieldset').dataset.liste,g=function(n){var x=r.querySelector('.feld [name='+n+']');return x?x.value.trim():''},v=g(l),t=r.querySelector('.lesen .text'),s=r.querySelector('.feld select');
if(l==='adr')v=[(g('adr-strasse')+' '+g('adr-nr')).trim(),(g('adr-plz')+' '+g('adr-ort')).trim(),g('adr-land')].filter(Boolean).join(', ');
t.textContent=v||r.closest('fieldset').dataset.leer;t.classList.toggle('leer',!v);if(s)r.querySelector('.lesen .art').textContent=s.options[s.selectedIndex].text;return v}
function auf(r,an,fokus){r.classList.toggle('offen',an);r.querySelector('.wert').setAttribute('aria-expanded',an);if(!an)return;r.querySelectorAll('.spiegel').forEach(groesse);
var x=r.querySelector('.spiegel,.feld input:not([type=hidden]):not([type=radio]):not(.gespiegelt)');if(fokus&&x)x.focus()}
f.zeileAuf=function(x){var r=x.closest('fieldset.liste .eintrag');if(r&&!r.classList.contains('offen'))auf(r,true,false)};
function sterne(fs){fs.querySelectorAll('.eintrag').forEach(function(r){var s=r.querySelector('.stern'),an=!!(radio(r)&&radio(r).checked);if(!s)return;s.setAttribute('aria-pressed',an);s.textContent=an?'★':'☆'})}
function stern(r){var fs=r.closest('fieldset'),s=r.querySelector('.stern'),m=r.querySelector('.sternfehler'),v=r.querySelector('.feld input[name='+fs.dataset.liste+']').value.trim(),
grund=r.classList.contains('geloescht')?fs.dataset.sternWeg:(v?'':fs.dataset.sternLeer);s.classList.add('gedrueckt');setTimeout(function(){s.classList.remove('gedrueckt')},250);
m.textContent=grund;m.hidden=!grund;if(grund)return;radio(r).checked=true;fs.querySelectorAll('.sternfehler').forEach(function(p){p.hidden=true});sterne(fs)}
function fertig(r){var ok=true,fs=r.closest('fieldset');felder(r).forEach(function(x){if(!x.checkValidity())ok=false});r.querySelectorAll('.spiegel').forEach(function(t){nach(t.previousElementSibling,t)});if(!ok)return;
var v=text(r);if(!v&&!karte(r)){r.classList.add('frei');if(radio(r))radio(r).checked=false}else r.classList.remove('frei');frag(r,false);auf(r,false);sterne(fs);knopf(fs);r.querySelector('.wert').focus()}
function frag(r,an){r.querySelector('.loesch').hidden=an;r.querySelector('.fertigknopf').hidden=an;r.querySelector('.sicher').hidden=!an;if(an)r.querySelector('.nein').focus()}
function weg(r){var fs=r.closest('fieldset');if(radio(r))radio(r).checked=false;frag(r,false);
if(karte(r)){r.querySelector('button[name=loeschen]').click();r.querySelectorAll('.spiegel').forEach(function(t){t.readOnly=true});auf(r,false);sterne(fs);r.querySelector('.zurueckzeile').focus();return}
felder(r).forEach(function(x){if(x.tagName==='SELECT')x.selectedIndex=0;else x.value='';x.removeAttribute('aria-invalid')});r.querySelectorAll('.feld .fehler').forEach(function(x){x.hidden=true});
r.querySelectorAll('.spiegel').forEach(function(t){t.value='';nach(t.previousElementSibling,t)});text(r);r.classList.add('frei');auf(r,false);sterne(fs);knopf(fs);fs.querySelector('.neu').focus()}
function zurueck(r){r.querySelector('button[name=zurueck]').click();r.querySelectorAll('.spiegel').forEach(function(t){t.readOnly=false});r.querySelector('.wert').focus()}
function knopf(fs){fs.querySelector('.neu').hidden=!fs.querySelector('.eintrag.frei:not(.offen)')&&fs.querySelectorAll('.eintrag').length>=+fs.dataset.grenze}
function neu(fs){var r=fs.querySelector('.eintrag.frei:not(.offen)'),alle=fs.querySelectorAll('.eintrag'),n=alle.length;
if(!r){if(n>=+fs.dataset.grenze||!vorlagen.has(fs))return;r=vorlagen.get(fs).cloneNode(true);r.classList.remove('offen');
r.querySelectorAll('input[type=radio]').forEach(function(x){x.value=n;x.checked=false});
r.querySelectorAll('[autocomplete^=section-adr]').forEach(function(x){x.setAttribute('autocomplete',x.getAttribute('autocomplete').replace(/section-adr\d+/,'section-adr'+n))});alle[n-1].after(r);spiegel(r)}
auf(r,true,true);knopf(fs)}
f.querySelectorAll('fieldset.liste').forEach(function(fs){var rs=fs.querySelectorAll('.eintrag'),frei=fs.querySelectorAll('.eintrag.frei');if(frei.length)vorlagen.set(fs,frei[frei.length-1].cloneNode(true));
rs.forEach(spiegel);fs.querySelectorAll('.eintrag.offen').forEach(function(r){auf(r,true,false)});if(frei.length&&frei.length===rs.length)auf(frei[0],true,false);knopf(fs)});
f.addEventListener('change',function(e){var i=e.target,r=i.closest&&i.closest('fieldset.liste .eintrag'),t=i.nextElementSibling;if(!r||!i.name)return;if(t&&t.classList.contains('spiegel')&&t.value!==i.value){t.value=i.value;groesse(t)}
if(!r.classList.contains('offen')&&text(r))r.classList.remove('frei')},true);
f.addEventListener('click',function(e){var b=e.target.closest('button[type=button]'),fs=b&&b.closest('fieldset.liste'),r=fs&&b.closest('.eintrag'),c=b&&b.classList;if(!fs)return;
if(c.contains('neu'))return neu(fs);if(!r)return;if(c.contains('stern'))return stern(r);if(c.contains('wert'))return r.classList.contains('offen')?fertig(r):auf(r,true,true);
if(c.contains('fertigknopf'))return fertig(r);if(c.contains('loesch'))return frag(r,true);if(c.contains('nein'))return frag(r,false);if(c.contains('ja'))return weg(r);if(c.contains('zurueckzeile'))return zurueck(r)})})()`

// zeilenStyle is the lists' look: hidden without the script (.nurskript),
// a row's line with its value whole (it wraps, never cut), its kind small
// under it (coordinator 2026-11-30: the value gets the row's whole width).
const zeilenStyle = `.nurskript{display:none}.zeilen .lesen,.zeilen .zeilenende{display:flex}.zeilen .neu{display:block}
.zeilen .wahlen,.zeilen .gespiegelt,.zeilen .eintrag:not(.offen) .feld,.zeilen .eintrag.frei:not(.offen){display:none}
fieldset.liste{position:relative}.zeilen fieldset.liste{padding-left:12px;padding-right:12px}.zeilen fieldset.liste legend{padding-right:5rem}
button.neu{position:absolute;top:12px;right:8px;min-height:0;padding:1px 6px;background:none;color:var(--accent);font-size:.95rem;line-height:1.5;border:0;border-radius:var(--radius-s)}
.zeilen .eintrag{border-top:1px solid var(--edge);padding:2px 0}.zeilen .eintrag:first-of-type{border-top:0}
.lesen{align-items:flex-start;gap:0}.lesen button{font-weight:400}
button.stern{flex:none;width:40px;min-height:44px;padding:0;background:none;color:var(--accent);font-size:1.5rem;line-height:44px;border:0;transition:transform .12s}
button.stern[aria-pressed=false]{color:var(--muted)}button.stern.gedrueckt,button.stern:active{transform:scale(.8)}
button.wert{flex:1;min-width:0;display:grid;grid-template-columns:minmax(0,1fr) auto;column-gap:6px;align-items:center;min-height:44px;padding:10px 0 10px 2px;text-align:left;background:none;color:var(--ink);border:0;border-radius:var(--radius-s)}
.wert .text{grid-column:1;min-width:0;font-size:16px;overflow-wrap:anywhere}.wert .text.leer{color:var(--muted);font-style:italic}.wert .art{grid-column:1;color:var(--muted);font-size:14px;line-height:1.3}
.wert .pfeil{grid-column:2;grid-row:1/span 2;color:var(--muted);transition:transform .12s}.offen .wert .pfeil{transform:rotate(90deg)}
.geloescht .lesen .text{text-decoration:line-through;color:var(--muted)}button.zurueckzeile{display:none;flex:none;min-height:44px;padding:0 12px;background:var(--card);color:var(--ink);border:1px solid var(--edge)}.geloescht button.zurueckzeile{display:block}
.zeilen .nummer{grid-template-columns:1fr}.zeilen .feld{padding:0 0 4px}
textarea.spiegel{resize:none;overflow:hidden;field-sizing:content;overflow-wrap:anywhere}.gespiegelt[aria-invalid=true]+.spiegel{border-color:var(--bad)}
.zeilenende{flex-wrap:wrap;gap:8px;align-items:center;margin:4px 0 10px}.zeilenende button{min-height:44px}.zeilenende .fertigknopf{margin-left:auto}
.sicher{display:flex;flex-wrap:wrap;gap:8px;align-items:center;color:var(--ink)}.sternfehler{margin:0 0 8px 46px}`
