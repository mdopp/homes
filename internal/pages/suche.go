package pages

import (
	"html"
	"net/http"

	"github.com/mdopp/homes/internal/texte"
)

// Searching is the same everywhere (owner 2026-12-26: „das suchen überall
// gleich funktionieren“; gestaltung ADR 0002, 2): one field with the
// magnifier, what it finds in its hint, no button. What is found takes the
// page's place while typing (trefferPlatz), an emptied field brings the page
// back, and nothing found is one sentence (nichtsGefunden).

const lupe = `<svg viewBox="0 0 24 24" aria-hidden=true><circle cx="10.5" cy="10.5" r="6.5"/><path d="M15.5 15.5L21 21"/></svg>`

// suchEingabe is the field itself; attr are the input's own attributes.
func suchEingabe(hinweis, attr string) string {
	h := html.EscapeString(hinweis)
	return `<span class=field>` + lupe + `<input type=search` + attr + ` placeholder="` + h + `" aria-label="` + h + `" autocomplete=off enterkeyhint=search></span>`
}

// suchfeld asks the page at ziel, which holds its answer in trefferPlatz; keep are fields that stay set.
func suchfeld(ziel, q, hinweis, keep string) string {
	return `<form class=suche method=get action=` + ziel + ` role=search>` + suchEingabe(hinweis, ` name=q value="`+html.EscapeString(q)+`"`) + keep + `</form>` + sucheScript
}

// trefferPlatz is the part of a page that what is found takes the place of; it ends with trefferEnde.
func trefferPlatz(r *http.Request) string {
	return `<div id=treffer data-fehler="` + html.EscapeString("<p class=k role=alert>"+texte.Von(r).T(texte.SucheFehler)+"</p>") + `">`
}

const trefferEnde = "</div>"

// tippt says the search came while typing: the quick answer; Enter asks for the thorough one.
func tippt(r *http.Request) bool { return r.Header.Get("X-Homes-Tippt") == "1" }

// sucheScript fetches the answer 300 ms after the last letter (from two on) and on Enter. A newer
// word stops the older request; none within 15 s is said in the place.
const sucheScript = `<script>(function(){if(window.homesSuche)return;window.homesSuche=1;var t=null,ctl=null,war=null;
function platz(){return document.getElementById('treffer')}
function hol(f,tippt){var z=platz();if(!z||!window.fetch||!window.DOMParser)return false;clearTimeout(t);if(ctl)ctl.abort();
var q=f.elements.q.value.trim(),ziel=f.getAttribute('action'),hier=location.pathname===ziel;if(war===null&&!f.elements.q.defaultValue)war=z.innerHTML;
if(!q&&war!==null){z.innerHTML=war;z.removeAttribute('aria-busy');if(hier)history.replaceState(null,'',ziel);return true}
var u=ziel+'?'+new URLSearchParams(new FormData(f)).toString(),c=ctl=new AbortController(),spaet=false,uhr=setTimeout(function(){spaet=true;c.abort()},15e3),kopf={'X-Homes-Skript':'1'};
if(tippt)kopf['X-Homes-Tippt']='1';z.setAttribute('aria-busy','true');
fetch(u,{credentials:'same-origin',headers:kopf,signal:c.signal}).then(function(r){if(!r.ok)throw 0;return r.text()}).then(function(h){if(c!==ctl)return;
var d=new DOMParser().parseFromString(h,'text/html'),n=d.getElementById('treffer');if(!n)throw 0;z.innerHTML=n.innerHTML;
if(hier){history.replaceState(null,'',u);var a=document.querySelector('.head h1'),b=d.querySelector('.head h1');if(a&&b)a.textContent=b.textContent}})
.catch(function(){if(c===ctl&&(spaet||!c.signal.aborted))z.innerHTML=z.dataset.fehler}).then(function(){clearTimeout(uhr);if(c===ctl)z.removeAttribute('aria-busy')});return true}
document.addEventListener('submit',function(e){var f=e.target;if(f.matches('form.suche')&&hol(f)){e.preventDefault();f.elements.q.blur()}},true);
document.addEventListener('input',function(e){var f=e.target.form;if(!f||!f.matches('form.suche')||e.target.name!=='q')return;clearTimeout(t);var n=e.target.value.trim().length;
if(n===1)return;t=setTimeout(function(){hol(f,true)},n?300:0)})})()</script>`
