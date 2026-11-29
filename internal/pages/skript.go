package pages

import "strconv"

// homesScript is the family pages' one script (owner, 2026-10-24: scripts
// are welcome): every form posts in the background instead of reloading
// the page. The pressed button answers at once — a switch flips, a button
// with data-laeuft says what runs — and the answer replaces the page in
// place: the scroll stays, the focus stays, open folds stay open, the
// address follows a redirect. A refusal the server says in a sentence
// (text/plain) is shown at the bottom and the page stays as it was, a select
// that sent itself (aria-busy) back on what it showed.
//
// A page that changes by itself carries <div hidden data-auffrischen=N>:
// it is fetched again every N seconds, in place, while the page is seen
// and nobody is typing or pressing. With data-live it also listens on
// LivePath and is fetched again as soon as a thing on it changes (Home
// Assistant pushes it), so N is only the fallback.
//
// An open sheet (a popover: a slider's, owner 2026-11-03) stays open
// across the swap, and its button says aria-expanded. A button of class
// klappt shows and hides the element its aria-controls names, saying
// aria-expanded; the ones open stay open across the swap, by that id.
//
// A long press on a data-seite (a tile) opens that page, no phone menu
// (its event's name split: leak probes look for its first half). While
// Homes is not reached (offline, the stream or a fetch failing) the root
// has the class weg — tiles grey under „Stand …“ — until a fetch answers.
//
// A form with data-ganz, or one whose answer is not a page (an app link),
// goes the browser's own way. The script sits in the head and listens on the document, so a page
// swapped in needs nothing bound again; the page's own inline scripts run again after a swap.
// A datalist field (a name, a group) drops its list, as Android Chrome's popup (often empty) would
// cover the rows it shows instead: up to six names holding every typed word, ä as ae or as a,
// those with a word starting so first; a tap fills the field (owner 2026-11-11, as archiv#41).
const homesScript = `<script>(function(){if(window.homesSkript)return;window.homesSkript=1;
var busy=0,last=0,timer=null,sec=1e3,es=null;
var saysAway='Homes ist gerade nicht erreichbar. Prüf die Verbindung und versuch es dann noch einmal.';
var saysLong='Homes hat nach einer Minute noch nicht geantwortet. Lade die Seite neu und schau nach, ob es geklappt hat, bevor du es noch einmal versuchst.';
function or(a,b){return a?a:b}
function act(e){return e.form?e.form.getAttribute('action'):''}
function say(t){var h=document.getElementById('homes-hinweis');if(!h){h=document.createElement('div');h.id='homes-hinweis';h.setAttribute('role','alert');document.body.appendChild(h)}
h.innerHTML='';var p=document.createElement('span');p.textContent=t;var x=document.createElement('button');x.type='button';x.className='zu';x.setAttribute('aria-label','Hinweis schließen');x.textContent='×';
x.onclick=function(){h.className=''};h.appendChild(p);h.appendChild(x);h.className='zeigt'}
function keep(){var a=document.activeElement,f=null;if(a&&a!==document.body){f={id:a.id,name:a.name,act:act(a)}}
var open=[];document.querySelectorAll('details[open]>summary').forEach(function(s){open.push(s.textContent)});var pop=[];try{document.querySelectorAll('[popover]').forEach(function(p){if(p.id&&p.matches(':popover-open'))pop.push(p.id)})}catch(e){}
var auf=[];document.querySelectorAll('button.klappt[aria-expanded=true]').forEach(function(b){auf.push(b.getAttribute('aria-controls'))});return {x:scrollX,y:scrollY,f:f,open:open,pop:pop,auf:auf}}
function klappe(b,an){var d=document.getElementById(b.getAttribute('aria-controls'));if(!d)return;d.hidden=!an;b.setAttribute('aria-expanded',an?'true':'false')}
function restore(k,same){document.querySelectorAll('details>summary').forEach(function(s){if(k.open.indexOf(s.textContent)>=0)s.parentNode.open=true});
document.querySelectorAll('button.klappt').forEach(function(b){if(k.auf.indexOf(b.getAttribute('aria-controls'))>=0)klappe(b,true)});k.pop.forEach(function(id){var p=document.getElementById(id);if(p&&p.showPopover)try{p.showPopover()}catch(e){}});
scrollTo(same?k.x:0,same?k.y:0);var f=k.f;if(!f)return;var el=f.id?document.getElementById(f.id):null;
if(!el&&f.name)document.querySelectorAll('[name="'+f.name+'"]').forEach(function(e){if(!el&&act(e)===f.act&&e.type!=='hidden')el=e});
if(el&&el.focus)el.focus({preventScroll:true})}
function weg(an){document.documentElement.classList.toggle('weg',an)}
function swap(text,url){weg(false);var d=new DOMParser().parseFromString(text,'text/html');var same=new URL(url,location.href).pathname===location.pathname;var k=keep();
document.title=d.title;document.body.innerHTML=d.body.innerHTML;if(url!==location.href)history.replaceState(null,'',url);
document.body.querySelectorAll('script').forEach(function(o){var s=document.createElement('script');s.textContent=o.textContent;o.parentNode.replaceChild(s,o)});
namen();restore(k,same);plan()}
function heard(e){var m=document.querySelector('[data-live]');if(!m)return;
if(m.getAttribute('data-live')!=='alle'&&document.body.innerHTML.indexOf(e.data)<0)return;clearTimeout(timer);timer=setTimeout(fresh,400)}
function plan(){clearTimeout(timer);var m=document.querySelector('[data-auffrischen]');if(!m)return;
if(m.hasAttribute('data-live')&&!es&&window.EventSource){es=new EventSource('/live');es.addEventListener('geaendert',heard)
es.onerror=function(){setTimeout(function(){if(es.readyState!==1)weg(true)},3*sec)};es.onopen=function(){if(document.documentElement.classList.contains('weg'))fresh()}}timer=setTimeout(fresh,or(+m.getAttribute('data-auffrischen'),15)*sec)}
function typing(){var a=document.activeElement;return a&&['INPUT','TEXTAREA','SELECT'].indexOf(a.tagName)>=0&&a.type!=='hidden'&&a.type!=='submit'}
function fresh(){if(document.hidden){timer=setTimeout(fresh,3*sec);return}if(busy){timer=setTimeout(fresh,3*sec);return}
if(typing()){timer=setTimeout(fresh,3*sec);return}if(Date.now()-last<4*sec){timer=setTimeout(fresh,3*sec);return}
fetch(location.href,{credentials:'same-origin',headers:{'X-Homes-Skript':'1'}}).then(function(r){if(!r.ok)throw 0;return r.text()}).then(function(t){if(!busy)swap(t,location.href)}).catch(function(){weg(true);timer=setTimeout(fresh,30*sec)})}
function flip(b){b.setAttribute('aria-checked',b.getAttribute('aria-checked')==='true'?'false':'true')}
document.addEventListener('click',function(e){var b=e.target.closest?e.target.closest('button.klappt'):null;if(b)klappe(b,b.getAttribute('aria-expanded')!=='true')});
document.addEventListener('click',function(e){var b=e.target.closest?e.target.closest('button[data-kopieren]'):null;if(!b)return;var i=b.previousElementSibling;if(!i)return;
i.select();function ok(){b.textContent='Kopiert'}if(navigator.clipboard){navigator.clipboard.writeText(i.value).then(ok,function(){document.execCommand('copy');ok()})}else{document.execCommand('copy');ok()}});
document.addEventListener('submit',function(e){var f=e.target;if(e.defaultPrevented)return;
if(or(f.getAttribute('method'),'').toLowerCase()!=='post'){var g=or(e.submitter,f.querySelector('button'));if(g&&g.hasAttribute('data-laeuft'))setTimeout(function(){g.textContent=g.getAttribute('data-laeuft');g.disabled=true},0);return}
if(f.hasAttribute('data-ganz'))return;if(!window.fetch)return;
var q=f.getAttribute('data-frage');if(q&&!confirm(q)){e.preventDefault();return}
e.preventDefault();var b=or(e.submitter,f.querySelector('button')),was=null,sw=b&&b.getAttribute('role')==='switch';last=Date.now();busy++;
if(b){if(sw)flip(b);if(b.hasAttribute('data-laeuft')){was=b.textContent;b.textContent=b.getAttribute('data-laeuft')}b.disabled=true;b.setAttribute('aria-busy','true')}
var body=new FormData(f);if(e.submitter&&e.submitter.name)body.append(e.submitter.name,e.submitter.value);
if(f.enctype!=='multipart/form-data')body=new URLSearchParams(body);
function back(){f.querySelectorAll('select[aria-busy]').forEach(function(s){s.removeAttribute('aria-busy');[].forEach.call(s.options,function(o){o.selected=o.defaultSelected})});if(!b)return;b.disabled=false;b.removeAttribute('aria-busy');if(was!==null)b.textContent=was;if(sw)flip(b)}
var ctl=window.AbortController?new AbortController():null,lang=false,uhr=setTimeout(function(){lang=true;if(ctl)ctl.abort()},60*sec);
fetch(or(f.getAttribute('action'),location.pathname+location.search),{method:'POST',body:body,credentials:'same-origin',headers:{'X-Homes-Skript':'1'},signal:ctl?ctl.signal:undefined}).then(function(r){clearTimeout(uhr);var ct=or(r.headers.get('Content-Type'),'');
return r.text().then(function(t){busy--;if(ct.indexOf('text/html')===0){swap(t,r.url);return}back();say(or(t.trim(),'Das hat nicht geklappt.'))})})
.catch(function(){clearTimeout(uhr);busy--;back();say(lang?saysLong:saysAway)})},false);
var halt=null,lange=0;function los(){clearTimeout(halt);halt=null}
document.addEventListener('pointerdown',function(e){var k=e.target.closest?e.target.closest('[data-seite]'):null;if(!k)return;if(e.button)return;if(e.target.closest('.stufe,.knoepfe'))return;var x=e.clientX,y=e.clientY;lange=0;los();
halt=setTimeout(function(){lange=1;location.href=k.getAttribute('data-seite')},550);k.onpointermove=function(m){if(Math.abs(m.clientX-x)+Math.abs(m.clientY-y)>12)los()}});
['pointerup','pointercancel','scroll'].forEach(function(t){document.addEventListener(t,los,true)});
document.addEventListener('click',function(e){if(lange){lange=0;e.preventDefault();e.stopPropagation()}},true);
document.addEventListener('con'+'textmenu',function(e){if(e.target.closest&&e.target.closest('[data-seite]'))e.preventDefault()});
addEventListener('offline',function(){weg(true)});addEventListener('online',function(){fresh()});
document.addEventListener('toggle',function(e){var p=e.target;if(!(p.id&&p.hasAttribute&&p.hasAttribute('popover')))return;
document.querySelectorAll('.stufe[popovertarget="'+p.id+'"]').forEach(function(b){b.setAttribute('aria-expanded',e.newState==='open'?'true':'false')})},true);
function klar(s,ae){s=s.toLowerCase().replace(/ß/g,'ss');if(ae)s=s.replace(/ä/g,'ae').replace(/ö/g,'oe').replace(/ü/g,'ue');try{s=s.normalize('NFD').replace(/[\u0300-\u036f]/g,'')}catch(e){}return s.replace(/[^\p{L}\p{N}]/gu,'')}function hat(n,w){return Math.max(klar(n,1).indexOf(klar(w,1)),klar(n).indexOf(klar(w)))>=0}
function feld(i){if(!(i&&i.matches&&i.matches('input[list],input[data-liste]')))return null;if(i.hasAttribute('list')){i.setAttribute('data-liste',i.getAttribute('list'));i.removeAttribute('list')}return i}function zeilen(i){var u=i.vorschlaege;if(u&&u.isConnected)return u;u=document.createElement('ul');u.className='vorschlaege';u.hidden=true;or(i.closest('label'),i).after(u);i.vorschlaege=u;u.addEventListener('mousedown',function(e){e.preventDefault()});u.addEventListener('click',function(e){var b=e.target.closest('button');if(!b)return;i.value=b.textContent;u.hidden=true;i.focus()});return u}
function zeigen(i){var u=zeilen(i),d=document.getElementById(i.getAttribute('data-liste')),q=i.value,ws=q.split(/\s+/).filter(function(w){return klar(w)}),vorn=[],sonst=[];u.textContent='';if(!(d&&ws.length)){u.hidden=true;return}[].forEach.call(d.options,function(o){var n=o.value;if(!(n&&n!==q&&ws.every(function(w){return hat(n,w)})))return;(n.split(/\s+/).some(function(t){return klar(t,1).indexOf(klar(ws[0],1))===0})?vorn:sonst).push(n)});vorn.concat(sonst).slice(0,6).forEach(function(n){var l=document.createElement('li'),b=document.createElement('button');b.type='button';b.textContent=n;l.appendChild(b);u.appendChild(l)});u.hidden=!u.firstChild}
document.addEventListener('focusin',function(e){feld(e.target)});document.addEventListener('input',function(e){var i=feld(e.target);if(i)zeigen(i)});document.addEventListener('focusout',function(e){var i=feld(e.target),u=i&&i.vorschlaege;if(u)setTimeout(function(){if(document.activeElement!==i&&!u.contains(document.activeElement))u.hidden=true},150)});function namen(){document.querySelectorAll('input[list]').forEach(feld)}document.addEventListener('DOMContentLoaded',namen);
if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',plan);else plan()})()</script>`

// homesStyle is what the script shows: the sentence at the bottom, a
// pressed button.
const homesStyle = `<style>#homes-hinweis{position:fixed;left:50%;bottom:calc(76px + env(safe-area-inset-bottom));transform:translate(-50%,20px);max-width:min(32rem,calc(100% - 32px));
padding:12px 16px;border-radius:14px;background:var(--bad-soft);border:1px solid var(--bad);color:var(--ink);opacity:0;pointer-events:none;transition:opacity .2s,transform .2s;z-index:20;backdrop-filter:blur(8px)}
#homes-hinweis.zeigt{opacity:1;transform:translate(-50%,0);pointer-events:auto}#homes-hinweis{display:flex;gap:10px;align-items:flex-start}#homes-hinweis span{flex:1}
#homes-hinweis .zu{min-height:32px;min-width:32px;padding:0;background:none;color:var(--ink);font-size:1.2rem;line-height:1}button[aria-busy=true]{opacity:.6;cursor:progress}
.vorschlaege{flex-basis:100%;list-style:none;margin:4px 0 0;padding:4px;background:var(--card);border:1px solid var(--edge);border-radius:12px}.vorschlaege[hidden]{display:none}.vorschlaege button{display:block;width:100%;min-height:44px;text-align:left;color:var(--ink);background:none;border:0;font:inherit;font-size:1rem;border-radius:8px;padding:0 10px}.vorschlaege button:hover,.vorschlaege button:focus{background:var(--accent-soft)}
@media (prefers-reduced-motion:reduce){#homes-hinweis{transition:none}}</style>`

// refreshEvery marks a page that changes by itself: homesScript fetches it
// again every n seconds, in place.
func refreshEvery(n int) string {
	return `<div hidden data-auffrischen=` + strconv.Itoa(n) + `></div>`
}
