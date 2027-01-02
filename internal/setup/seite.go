package setup

import (
	"crypto/rand"
	"html"
	"io"
	"net/http"

	"github.com/mdopp/gestaltung"
)

// seite is the one page; everything on it comes from /stand.
func (s *Setup) seite(w http.ResponseWriter) {
	n := rand.Text()
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; style-src 'unsafe-inline'; script-src 'nonce-"+n+"'; base-uri 'none'; form-action 'none'")
	io.WriteString(w, `<!doctype html><html lang=de><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>Homes Setup</title><style>`+gestaltung.CSS+stil+`</style>
<main><h1>Homes Setup</h1><p id=sag role=status></p><div id=seite data-ha="`+html.EscapeString(s.dort(haGeraete))+`"><p class=leise>Einen Moment …</p></div>`+links(s.Wege)+`</main><script nonce=`+n+`>`+skript+`</script>`)
}

// links are the pages for an admin, one row each.
func links(wege [][3]string) string {
	if len(wege) == 0 {
		return ""
	}
	b := `<h2>Homes</h2><nav>`
	for _, l := range wege {
		b += `<a class=zeile href="` + html.EscapeString(l[0]) + `"><b>` + html.EscapeString(l[1]) + `</b><small class=leise>` + html.EscapeString(l[2]) + `</small></a>`
	}
	return b + `</nav>`
}

const stil = `body{margin:0;background:var(--bg);color:var(--ink);font-family:var(--font);line-height:1.4}main{max-width:720px;margin:0 auto;padding:16px 24px 48px}h1{font-size:var(--text-page);margin:8px 0 16px}h2{font-size:var(--text-section);margin:32px 0 4px}
.leise{color:var(--muted);margin:4px 0 12px}.karte{background:var(--card);border-radius:var(--radius-m);padding:16px;margin:12px 0}details.karte{padding:4px 16px}.karte summary{display:flex;align-items:center;gap:12px;min-height:52px;cursor:pointer;list-style:none}.karte summary::-webkit-details-marker{display:none}.karte summary span{flex:1;overflow-wrap:anywhere}.karte summary::after{content:'▸';color:var(--muted)}.karte[open] summary::after{content:'▾'}details.karte[open]{padding-bottom:16px}.karte b{display:block}.reihe{display:flex;gap:12px;flex-wrap:wrap;margin-top:12px}
button,.knopf{min-height:48px;padding:0 20px;border:0;border-radius:var(--radius-s);background:color-mix(in srgb,var(--ink) 12%,transparent);color:var(--ink);font:inherit;font-weight:600;cursor:pointer;display:inline-flex;align-items:center;text-decoration:none}
.haupt{background:var(--accent);color:var(--accent-ink)}button:disabled{opacity:.5}input,select{display:block;width:100%;box-sizing:border-box;min-height:48px;margin:8px 0;font:inherit;border-radius:var(--radius-s);padding:0 12px;border:1px solid var(--muted);background:var(--bg);color:var(--ink)}
.doppelt{border-top:1px solid var(--line);padding:16px 0}.doppelt:last-child{padding-bottom:0}dl{margin:8px 0 0}dt{font-size:var(--text-s);color:var(--muted)}dd{margin:0 0 8px}
.hilfe{margin-top:16px}.hilfe summary{min-height:44px;display:flex;align-items:center;cursor:pointer;color:var(--muted)}
#sag:empty{display:none}#sag{background:var(--card);border-radius:var(--radius-s);padding:12px 16px}.zeile{display:block;padding:12px 0;color:var(--ink);text-decoration:none}.zeile b{display:block}.zeile{display:grid;grid-template-columns:1fr auto;align-items:center;min-height:52px}.zeile::after{content:'›';grid-row:1/3;grid-column:2;color:var(--muted);font-size:var(--text-l)}.zeile small{margin:0;grid-column:1}ol{list-style:none;padding:0;margin:12px 0 0}li{padding:6px 0;color:var(--muted)}li[data-da]{color:var(--ink)}li[aria-current]{color:var(--ink);font-weight:600}`

const skript = `(()=>{
const S=document.getElementById('seite'),G=document.getElementById('sag');let zuletzt='',tippt=false,alle=false,auf=false,beruehrt=false;S.addEventListener('input',()=>{beruehrt=true});
const el=(n,t,c)=>{const e=document.createElement(n);if(t!=null)e.textContent=t;if(c)e.className=c;return e};
const sagt=(t,link)=>{G.textContent=t||'';if(link){const a=el('a','Home Assistant öffnen','knopf');a.href=link;a.target='_top';const d=el('div',null,'reihe');d.append(a);G.append(d)}if(t)G.scrollIntoView({block:'nearest'})};
const frag=async(p,was)=>{let a,j;try{a=await fetch(p,was?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(was)}:{cache:'no-store'});j=await a.json()}catch(e){throw new Error('Homes Setup antwortet gerade nicht. Versuch es gleich noch einmal.')}if(!a.ok)throw new Error(j.fehler);return j};
const knopf=(wort,was,haupt)=>{const b=el('button',wort,haupt?'haupt':'');b.addEventListener('click',async()=>{const w=typeof was==='function'?was():was;if(!w)return;b.disabled=true;b.textContent='Läuft …';tippt=true;
 try{const j=await frag('tun',w);tippt=false;zuletzt='';malen(j);sagt(j.satz,j.link)}catch(e){tippt=false;b.disabled=false;b.textContent=wort;sagt(e.message)}});return b};
const feld=(name,wert)=>{const i=el('input');i.value=wert||'';i.setAttribute('aria-label',name);i.placeholder=name;i.maxLength=60;return i};
const malen=j=>{beruehrt=false;const o=el('div');
 const am=j.anmelden;if(am){const k=el('section',null,'karte'),r=el('div',null,'reihe');k.append(el('b',am.titel),el('span',am.satz,'leise'));
  const ab=knopf('Abbrechen',{tun:'abbrechen'});
  if(am.link){const a=el('a','Anmelden','knopf haupt');a.href=am.link;a.target='_blank';a.rel='noreferrer';r.append(a,ab);k.append(r);
   const d=el('details',null,'hilfe'),i=el('input');i.setAttribute('aria-label','Adresse nach der Anmeldung');i.placeholder='hcauth://…';i.autocomplete='off';
   const z=el('div',null,'reihe');z.append(knopf('Weiter',()=>({tun:'anmelden',wert:i.value})));
   d.append(el('summary','Am Computer, oder ohne die Homes-App?'),el('p','Am Handy bringt dich die Homes-App nach der Anmeldung zurück; fragt Android, womit, wähle „Homes“. Am Computer bleibt die Seite stehen: Die Adresse, die mit „hcauth://“ beginnt, steht dann in der Adresszeile, in Chrome unter F12 im Netzwerk. Füge sie hier ein.','leise'),i,z);k.append(d)}
  else if(am.wahl){for(const x of am.wahl)r.append(knopf(x.name,{tun:'anmelden',wert:x.id},true));r.append(ab);k.append(r)}
  else{const i=el('input');i.setAttribute('aria-label','Adresse des Geräts');i.value=am.wert||'';r.append(knopf('Noch einmal versuchen',()=>({tun:'anmelden',wert:i.value}),true),ab);k.append(i,r)}
  o.append(k)}
 if(j.gefunden.some(f=>!f.da)||j.geraete.length)o.append(el('h2','Neu im Haus'));
 const tasten=(f,haupt)=>{const r=el('div',null,'reihe');if(!/^Nichts\./.test(f.neu||''))r.append(knopf('Verbinden',{tun:'verbinden',id:f.id},haupt));r.append(knopf('Ausblenden',{tun:'ablehnen',id:f.id,name:f.name}));return r};
 const da=j.gefunden.filter(f=>f.da),frisch=j.gefunden.filter(f=>!f.da);
 for(const f of frisch){const k=el('section',null,'karte');k.append(el('b',f.name),el('span',f.was,'leise'),tasten(f,true));o.append(k)}
 const viele=j.geraete.length>3&&!alle;
 for(const g of viele?j.geraete.slice(0,3):j.geraete){const k=el('details',null,'karte'),u=el('summary'),t=el('span'),r=el('div',null,'reihe'),n=feld('Name',g.name),s=el('select'),neu=feld('Name des neuen Raums');s.setAttribute('aria-label','Raum');
  s.append(new Option('In welchem Raum steht es?',''));for(const x of j.raeume)s.append(new Option(x.name,x.id));s.append(new Option('Ein neuer Raum …','+'));neu.hidden=true;neu.style.display='none';
  s.addEventListener('change',()=>{const a=s.value==='+';neu.hidden=!a;neu.style.display=a?'':'none';if(a)neu.focus()});
  k.open=j.geraete.length===1;t.append(el('b',g.name),el('small',g.modell&&g.modell!==g.name?g.modell+' · noch ohne Raum':'Noch ohne Raum','leise'));u.append(t);k.append(u);
  r.append(knopf('Speichern',()=>{if(!n.value.trim()||!s.value||s.value==='+'&&!neu.value.trim()){sagt('Es fehlt noch der Name oder der Raum.');return null}return{tun:'raum',id:g.id,name:n.value,raum:s.value==='+'?'':s.value,neu:s.value==='+'?neu.value:''}},true),knopf('Braucht keinen Raum',{tun:'keinraum',id:g.id}));
  k.append(n,s,neu,r);o.append(k)}
 if(viele){const b=el('button','Noch '+(j.geraete.length-3)+' ohne Raum zeigen');b.addEventListener('click',()=>{alle=true;malen(j)});o.append(el('div',null,'reihe'));o.lastChild.append(b)}
 if(!frisch.length&&!j.geraete.length)o.append(el('h2','Neu im Haus'),el('p','Gerade wartet nichts. Was Home Assistant im Haus findet, erscheint hier von selbst.','leise'));
 if(da.length){const k=el('details',null,'karte'),u=el('summary'),t=el('span');k.open=auf;k.addEventListener('toggle',()=>{auf=k.open});t.append(el('b','Schon da, noch einmal gefunden'),el('small',da.map(f=>f.name).join(', '),'leise'));u.append(t);k.append(u);
  for(const f of da){const s=el('section',null,'doppelt');s.append(el('b',f.name));const l=el('dl');
   for(const d of f.da)l.append(el('dt','Du hast es schon als „'+d.name+'“'+(d.raum?' ('+d.raum+')':'')),el('dd',d.was));
   l.append(el('dt','Neu dazu käme'),el('dd',f.neu));s.append(l,tasten(f,false));k.append(s)}o.append(k)}
 const a=el('a','Gerät von Hand hinzufügen','knopf'),ah=el('div',null,'reihe');a.href=S.dataset.ha;a.target='_top';ah.append(a);o.append(ah);
 const m=j.musik;if(m.stand==='weg'){S.replaceChildren(o);return}const k=el('section',null,'karte');o.append(el('h2','Musik auf den Lautsprechern'));k.append(el('span',m.satz));
 if(m.teil){const l=el('ol');['Laden','Starten','Einmal öffnen'].forEach((t,i)=>{const z=el('li',(i+1<m.teil?'✓ ':'')+t);if(i+1<m.teil)z.dataset.da=1;if(i+1===m.teil)z.setAttribute('aria-current','step');l.append(z)});k.append(l)}
 const r=el('div',null,'reihe');if(m.link){const b=el('a',m.stand==='du'?'Music Assistant öffnen':'Home Assistant öffnen','knopf haupt');b.href=m.link;b.target='_top';r.append(b)}
 if(!m.stand)r.append(knopf('Einrichten',{tun:'musik'},true));if(m.stand==='fehler'&&!m.link)r.append(knopf('Noch einmal versuchen',{tun:'musik'},true));
 if(r.children.length)k.append(r);o.append(k);S.replaceChildren(o)};
const holen=async()=>{let warte=15000;try{const j=await frag('stand');if(j.musik.teil)warte=3000;const t=JSON.stringify(j),f=document.activeElement;if(t!==zuletzt&&!tippt&&!(f&&/INPUT|SELECT/.test(f.tagName))&&!beruehrt){zuletzt=t;malen(j)}}catch(e){if(!zuletzt)S.replaceChildren(el('p',e.message))}setTimeout(holen,warte)};
const zurueck=()=>{const da=location.hash.slice(1);if(!da)return;history.replaceState(null,'',location.pathname);let w='';try{w=decodeURIComponent(da)}catch(e){}
 if(w.startsWith('hcauth://')){tippt=true;sagt('Einen Moment, dein Gerät wird verbunden …');frag('tun',{tun:'anmelden',wert:w}).then(j=>{tippt=false;zuletzt='';malen(j);sagt(j.satz,j.link)}).catch(e=>{tippt=false;sagt(e.message)})}};
window.addEventListener('hashchange',zurueck);zurueck();holen()})()`
