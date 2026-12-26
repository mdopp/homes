package pages

import (
	"fmt"
	"html"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/texte"
)

// Spitznamen and Gamer-Tags & Profile on the public form (owner 2026-11-29). The owner, the same
// day: „Nicht alles sollte zum Formular zum Ausfüllen übertragen werden. Das müssen wir so einfach
// und wenig verwirrend wie möglich halten.“ So the form stays as it was, and both sit in one closed
// part at its very end, „+ Spitzname oder Gamer-Tag (freiwillig)“, opened only by a tap (or when
// something in it is to fix): the nicknames as chips with ✕ and a field to add one, the tags as
// rows of a platform (the datalist's suggestions, any other typed) and a name. Without the script a
// ✕, „Hinzufügen“ and „Weiteres Profil“ send the form back with that done (spitzSchritt).

// spitzSchritt is a ✕ (entf=spitz.N or profil.N), „Hinzufügen“ or „Weiteres Profil“ (dazu) sent
// without the script: pf with it done; true when it was one.
func spitzSchritt(pf url.Values) bool {
	if pf.Has("dazu") {
		return true
	}
	was, nr, _ := strings.Cut(pf.Get("entf"), ".")
	i, err := strconv.Atoi(nr)
	if err != nil {
		return false
	}
	weg := func(key string) {
		if vs := pf[key]; i >= 0 && i < len(vs) {
			pf[key] = slices.Delete(slices.Clone(vs), i, i+1)
		}
	}
	switch was {
	case "spitz":
		weg("spitzname")
	case "profil":
		weg("profil-plattform")
		weg("profil-name")
	default:
		return false
	}
	return true
}

// spitzNachher are the form's nicknames (the chips, then the field to add one) and profiles.
func spitzNachher(pf url.Values) ([]string, []kontaktantwort.Profil) {
	ns := slices.Clone(pf["spitzname"])
	if n := strings.TrimSpace(pf.Get("spitzname-neu")); n != "" {
		ns = append(ns, n)
	}
	var ps []kontaktantwort.Profil
	pl, name := pf["profil-plattform"], pf["profil-name"]
	for i := range min(len(name), kontaktantwort.GrenzeJeArt) {
		ps = append(ps, kontaktantwort.Profil{Plattform: at(pl, i), Name: name[i]})
	}
	return ns, ps
}

// at is the place i of vs, "" past its end.
func at(vs []string, i int) string {
	if i < len(vs) {
		return vs[i]
	}
	return ""
}

// spitzOffen says whether the closed part is shown open: one of its own steps was sent, or
// something in it is to fix.
func spitzOffen(st frageStand) bool {
	if st.spitz {
		return true
	}
	for k := range st.fehler {
		if strings.HasPrefix(k, "spitz") || strings.HasPrefix(k, "profil") {
			return true
		}
	}
	return false
}

// spitzTeil is the closed part; in writes a field with its error (frageForm's).
func spitzTeil(b *strings.Builder, st frageStand, in func(name, key, label, value, extra string)) {
	f := st.f
	muster := func(p string, id texte.ID) string {
		return `pattern="` + html.EscapeString(p) + `" data-fehler="` + wort(id) + `"`
	}
	b.WriteString(`<details class=spitz` + map[bool]string{true: " open"}[spitzOffen(st)] + `><summary>` + wort(texte.FrageSpitzMehr) + `</summary><fieldset><p class=k>` + wort(texte.FrageSpitznamenWozu) + `</p>`)
	b.WriteString(`<p class=unter>` + wort(texte.FrageSpitznamen) + `</p><div class=chips>`)
	for i, s := range f.Spitznamen {
		b.WriteString(`<span class=chip><input type=hidden name=spitzname value="` + html.EscapeString(s) + `">` + html.EscapeString(s) +
			`<button type=submit name=entf value=spitz.` + strconv.Itoa(i) + ` formnovalidate aria-label="` + html.EscapeString(fmt.Sprintf(texte.T(texte.FrageSpitznameWeg), s)) + `">✕</button></span>`)
	}
	b.WriteString(`</div>`)
	for i := range f.Spitznamen {
		if msg := st.fehler["spitz."+strconv.Itoa(i)]; msg != "" {
			b.WriteString(`<span class=fehler role=alert>` + html.EscapeString(f.Spitznamen[i]+": "+msg) + `</span>`)
		}
	}
	b.WriteString(`<div class=dazu>`)
	in("spitzname-neu", "spitzname-neu", texte.T(texte.FrageSpitznameNeu), "", `maxlength=40 autocomplete=nickname `+muster(kontaktantwort.MusterSpitzname, texte.FrageSpitzForm))
	b.WriteString(`<button type=submit name=dazu value=spitz class=zweit formnovalidate>` + wort(texte.FrageHinzufuegen) + `</button></div>`)
	b.WriteString(`<p class=unter>` + wort(texte.FrageProfile) + `</p><div class=profile>`)
	for i, p := range append(slices.Clone(f.Profile), kontaktantwort.Profil{}) {
		n := strconv.Itoa(i)
		b.WriteString(`<div class=profil>`)
		in("profil-plattform", "profil-plattform."+n, texte.T(texte.FragePlattform), p.Plattform, `maxlength=40 list=plattformen `+muster(kontaktantwort.MusterPlattform, texte.FragePlattformForm))
		in("profil-name", "profil."+n, texte.T(texte.FrageProfilName), p.Name, `maxlength=40 `+muster(kontaktantwort.MusterSpitzname, texte.FrageSpitzForm))
		if i < len(f.Profile) {
			b.WriteString(`<button type=submit name=entf value=profil.` + n + ` class=papierkorb formnovalidate aria-label="` + wort(texte.FrageProfilWeg) + `" title="` + wort(texte.FrageProfilWeg) + `">` + papierkorbIcon + `</button>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div><button type=submit name=dazu value=profil class=zweit formnovalidate>` + wort(texte.FrageWeiteresProfil) + `</button><datalist id=plattformen>`)
	for _, p := range caldav.Plattformen {
		b.WriteString(`<option value="` + html.EscapeString(p) + `">`)
	}
	b.WriteString(`</datalist></fieldset></details>`)
}

// spitzStyle is the closed part's look.
const spitzStyle = `details.spitz{margin:0 0 14px}details.spitz>summary{display:inline-block;min-height:44px;padding:10px 0;color:var(--accent);font-weight:600;cursor:pointer;list-style:none}
details.spitz>summary::-webkit-details-marker{display:none}.unter{margin:8px 0 6px;font-weight:600}.chips{display:flex;flex-wrap:wrap;gap:6px;margin:0 0 8px}
.chip{display:inline-flex;align-items:center;gap:4px;padding:2px 4px 2px 12px;border-radius:var(--radius-s);background:var(--accent-soft);color:var(--accent);font-weight:600;font-size:.92rem}
.chip button{min-height:36px;min-width:36px;padding:0;background:none;color:inherit;font-weight:400}.dazu{display:grid;grid-template-columns:1fr auto;gap:10px;align-items:end;margin:0 0 10px}
.profil{display:grid;grid-template-columns:1fr 1fr auto;gap:10px;align-items:end;margin:0 0 10px}.profil>*{min-width:0}.profil .papierkorb{margin:0}`

// spitzScript does the closed part's steps in place: a ✕ takes its chip or row away, „Hinzufügen“
// (or Enter in its field) makes a chip of a valid nickname, „Weiteres Profil“ adds an empty row.
const spitzScript = `(function(){if(window.homesSpitz)return;window.homesSpitz=1;
function chip(d){var neu=d.querySelector('[name=spitzname-neu]'),v=neu.value.trim();if(!v)return;if(!neu.checkValidity()){neu.dispatchEvent(new Event('invalid'));return}
var c=document.createElement('span'),h=document.createElement('input'),x=document.createElement('button');c.className='chip';h.type='hidden';h.name='spitzname';h.value=v;
x.type='button';x.textContent='✕';x.setAttribute('aria-label',v);x.dataset.weg='1';c.append(h,document.createTextNode(v),x);d.querySelector('.chips').append(c);neu.value='';neu.focus()}
document.addEventListener('click',function(e){var b=e.target.closest('details.spitz button'),d=b&&b.closest('details.spitz');if(!b)return;
if(b.name==='entf'||b.dataset.weg){e.preventDefault();var r=b.closest('.chip,.profil');r.remove();var f=d.querySelector('[name=spitzname-neu]');if(f)f.focus();return}
if(b.name==='dazu'&&b.value==='spitz'){e.preventDefault();chip(d);return}
if(b.name==='dazu'&&b.value==='profil'){e.preventDefault();var rows=d.querySelector('.profile'),k=rows.lastElementChild.cloneNode(true);k.querySelectorAll('input').forEach(function(i){i.value='';i.removeAttribute('aria-invalid')});
k.querySelectorAll('.fehler,button').forEach(function(x){x.remove()});rows.append(k);k.querySelector('input').focus()}});
document.addEventListener('keydown',function(e){if(e.key==='Enter'&&e.target.name==='spitzname-neu'){e.preventDefault();chip(e.target.closest('details.spitz'))}})})()`
