package pages

const haAlltagStil = `<style>[data-schmal] #kopf{padding-left:48px}.worte{display:flex;gap:24px;margin:8px 0 12px}.worte[hidden]{display:none}.worte a{display:grid;place-items:center;min-height:var(--touch);color:var(--muted);text-decoration:none;border-bottom:3px solid transparent}.worte a[aria-current]{color:var(--text);font-weight:600;border-color:var(--accent)}.hz{display:grid;place-items:center;width:48px;height:48px;margin-left:-12px;color:var(--text)}.hz[hidden]{display:none}body{padding-bottom:24px}.hk{display:grid;grid-template-columns:repeat(auto-fill,minmax(148px,1fr));gap:12px;margin:16px 0}.hk a{display:flex;align-items:center;gap:12px;min-height:72px;padding:12px 16px;border-radius:var(--radius-m);background:var(--card);color:var(--text);text-decoration:none;font-weight:600}.hk svg{width:26px;height:26px;color:var(--accent);flex:none}` +
	`.zl{display:flex;align-items:center;gap:12px;min-height:52px;padding:8px 0;width:100%;text-align:left;background:none;border:0;color:var(--text);font:inherit;border-radius:0}.zl>span{flex:1;min-width:0;overflow-wrap:anywhere}.zl small{display:block;color:var(--muted)}.zl input{width:24px;height:24px;flex:none}.ab{text-decoration:line-through;color:var(--muted)}.dazu{display:flex;gap:8px;margin:12px 0}.dazu input{flex:1;min-width:0;min-height:48px}.weg{background:none;border:0;color:var(--muted);min-width:44px;min-height:44px;font-size:1.2rem}` +
	`.reihe{display:flex;gap:8px;flex-wrap:wrap}.karte{background:var(--card);border-radius:var(--radius-m);padding:16px;margin:12px 0}details.karte{padding:4px 16px}.karte>summary{cursor:pointer;list-style:none}.karte>summary::-webkit-details-marker{display:none}.karte>summary::after{content:'▸';color:var(--muted)}.karte[open]>summary::after{content:'▾'}.an:disabled,.zl button:disabled{opacity:.45}textarea{width:100%;min-height:40vh;font:inherit}#spieler{position:sticky;bottom:0;background:var(--card);border-radius:var(--radius-l,16px);padding:14px 16px;display:grid;gap:10px;margin-top:20px}#spieler[hidden]{display:none}#spieler audio{width:100%}.leise{color:var(--muted)}.ich{text-align:right;margin:16px 0 8px 48px;font-weight:600}.bu{width:52px;height:52px;border-radius:12px;object-fit:cover;flex:none;background:var(--card)}.text{overflow-wrap:anywhere}.text img{max-width:100%}.an{appearance:none;width:52px!important;height:30px!important;border-radius:15px;background:var(--muted);position:relative}.an::after{content:'';position:absolute;width:24px;height:24px;border-radius:50%;background:var(--bg);left:3px;top:3px;transition:left .15s}.an:checked{background:var(--accent)}.an:checked::after{left:25px}.hell{width:100%;min-height:44px;accent-color:var(--accent)}.karte>summary{cursor:pointer;list-style:none}.karte>summary::-webkit-details-marker{display:none}.karte>summary::after{content:'▸';color:var(--muted)}.karte[open]>summary::after{content:'▾'}.karte>div+button,.karte>div+.reihe{margin-top:16px}.qr{display:block;width:220px;max-width:100%;border-radius:var(--radius-s,12px);margin:12px 0}</style>`

const haAlltagSkript = `(()=>{
const g=i=>document.getElementById(i),T=g('teil'),STUMM='Homes antwortet gerade nicht. Versuch es gleich noch einmal.';
const sagt=t=>g('stand').textContent=t||'';
const el=(t,x,k)=>{const e=document.createElement(t);if(x!=null)e.textContent=x;if(k)e.className=k;return e};
const knopf=(t,f,k)=>{const b=el('button',t,k);b.type='button';b.addEventListener('click',async()=>{b.disabled=true;const w=b.textContent;if(!k)b.textContent='läuft …';try{await f()}catch(e){sagt(e.message)}finally{b.disabled=false;if(!k)b.textContent=w}});return b};
const frag=async(pfad,was,art)=>{
 const o={method:art||(was?'POST':'GET'),cache:'no-store'};if(was){o.headers={'Content-Type':'application/json'};o.body=JSON.stringify(was)}
 let a;try{a=await fetch(pfad,o)}catch(e){throw new Error(STUMM)}
 const j=await a.json().catch(()=>({}));
 if(!a.ok){const f=new Error(j.fehler||j.error||(a.status===404?'Das gibt es hier noch nicht.':STUMM));f.code=a.status;f.j=j;throw f}
 return j};
const id=()=>Array.from(crypto.getRandomValues(new Uint8Array(16)),b=>b.toString(16).padStart(2,'0')).join('');
const zeit=s=>{s=Math.round(s);const h=Math.floor(s/3600),m=Math.floor(s%3600/60);return h?h+' Std. '+m+' Min.':m<1?'unter 1 Min.':m+' Min.'};
const tag=t=>new Date(t).toLocaleDateString('de',{day:'numeric',month:'long',year:'numeric'});
const zeile=(titel,text,f)=>{const z=el(f?'button':'div',null,'zl'),s=el('span',titel);if(text)s.append(el('small',text));z.append(s);if(f){z.type='button';z.addEventListener('click',f)}return z};
const feld=(wort,knopfwort,f)=>{const d=el('form',null,'dazu'),i=el('input');i.placeholder=wort;i.setAttribute('aria-label',wort);const b=el('button',knopfwort);d.append(i,b);
 d.addEventListener('submit',async e=>{e.preventDefault();const t=i.value.trim();if(!t)return;b.disabled=true;sagt('läuft …');try{await f(t,i);sagt('')}catch(x){sagt(x.message)}finally{b.disabled=false;i.focus()}});return d};
const karten=(o,liste,pfad,neu)=>{for(const k of liste||[]){if(!(k.zeilen||[]).length)continue;const s=el('section',null,'karte');if(k.titel)s.append(el('b',k.titel));
 for(const z of k.zeilen){const d=el('div');if(z.titel)d.append(el('p',z.titel));if(z.text)d.append(el('p',z.text,'leise'));const r=el('div',null,'reihe');
  for(const b of z.knoepfe||[]){if(!b.tun)continue;let sicher=!b.frage;r.append(knopf(b.wort,async()=>{if(!sicher){sicher=true;sagt(b.frage+' Tippe noch einmal auf „'+b.wort+'“.');return}
   const j=await frag(pfad,{tun:b.tun,id:b.id,name:b.name,wert:b.wert});sagt(j.satz||'');neu(j)}))}
  if(r.children.length)d.append(r);s.append(d)}
 o.append(s)}};
let lauf=0;
const teile={
 async raeume(o){
  let offen=null;
  const malen=j=>{o.textContent='';
   if(!j.daheim)o.append(el('p','Du bist gerade nicht zu Hause. Schalten geht nur dort im WLAN.','leise'));
   if(!j.raeume.length)o.append(el('p','Hier gibt es noch nichts zu schalten. Was in Home Assistant einem Bereich zugeordnet ist, steht dann hier.','leise'));
   const tun=async(d,was,data)=>{try{malen(await frag('raeume',{id:d.id,tun:was,data}));sagt('')}catch(e){sagt(e.message);throw e}};
   if(!offen)offen=new Set(j.raeume.length===1?[j.raeume[0].name]:[]);
   for(const r of j.raeume){const s=el('details',null,'karte'),u=el('summary',null,'zl'),n=r.dinge.filter(d=>d.an).length,k=el('span',r.name);
    k.append(el('small',n?n+' an':r.dinge.some(d=>d.art!=='cover')?'alles aus':r.dinge.length===1?r.dinge[0].stand:r.dinge.length+' Rollos'));u.append(k);s.append(u);
    s.open=offen.has(r.name);s.addEventListener('toggle',()=>s.open?offen.add(r.name):offen.delete(r.name));
    for(const d of r.dinge){const z=el('div',null,'zl'),t=el('span',d.name);t.append(el('small',d.stand));z.append(t);
     if(d.art==='cover'){for(const[w,k]of[['Auf','open_cover'],['Stopp','stop_cover'],['Zu','close_cover']]){const b=knopf(w,()=>tun(d,'cover.'+k));b.disabled=!j.daheim;b.setAttribute('aria-label',d.name+': '+w);z.append(b)}s.append(z);continue}
     const i=el('input');i.type='checkbox';i.className='an';i.setAttribute('role','switch');i.checked=d.an;i.disabled=!j.daheim;i.setAttribute('aria-label',d.name);
     i.addEventListener('change',()=>{i.disabled=true;tun(d,d.art+(i.checked?'.turn_on':'.turn_off')).catch(()=>{i.checked=d.an;i.disabled=false})});z.append(i);s.append(z);
     if(d.an&&d.hell!=null&&j.daheim){const h=el('input',null,'hell');h.type='range';h.min=1;h.max=100;h.value=d.hell;h.setAttribute('aria-label',d.name+': Helligkeit');h.addEventListener('change',()=>tun(d,'light.turn_on',{brightness_pct:+h.value}).catch(()=>{h.value=d.hell}));s.append(h)}}
    o.append(s)}};
  malen(await frag('raeume'))},
 async personen(o){let j=await frag('personen');const A={admin:'Admin',familie:'Familie',kind:'Kind'};
  const waehlen=(s,art,da)=>{const w=el('select');w.setAttribute('aria-label','Was die Person ist');for(const k of['familie','kind'])w.append(new Option(A[k],k,false,k===art));
   const p=el('p',null,'leise'),r=el('div'),b=[];for(const x of j.alle){const l=el('label',null,'zl'),i=el('input');i.type='checkbox';i.value=x;i.checked=da.includes(x);l.append(i,el('span',x));b.push(i);r.append(l)}
   const zeig=()=>{const k=w.value==='kind';r.hidden=!k;p.textContent=k?'Schaltet nur in diesen Räumen und sieht nur eigene Sachen:':'Schaltet zu Hause alles. Einrichten dürfen nur Admins.'};w.addEventListener('change',zeig);zeig();s.append(w,p,r);
   return()=>({art:w.value,raeume:w.value==='kind'?b.filter(i=>i.checked).map(i=>i.value):[]})};
  const malen=()=>{o.textContent='';
   if(j.link){const s=el('section',null,'karte'),q=el('img');q.alt='QR-Code';q.src=j.qr;q.className='qr';s.append(el('b','Der Zugang für '+j.fuer),el('p','Scanne das mit dem Gerät der Person. Der Code steht nur jetzt hier; wer ihn hat, kommt damit hinein.','leise'),q,el('p',j.link,'text leise'));o.append(s)}
   const tun=async(was,gut,fuer)=>{j=await frag('personen',Object.assign({wo:location.hostname},was));j.fuer=fuer;malen();sagt(gut);if(j.link)scrollTo(0,0)};
   for(const m of j.leute){const s=el('details',null,'karte'),u=el('summary',null,'zl'),t=el('span',m.name);
    t.append(el('small',A[m.art]+(m.art==='kind'?' · '+(m.raeume.join(', ')||'noch kein Raum'):'')+(m.konto?'':' · mit eigenem Link')));u.append(t);s.append(u);
    if(m.art==='admin'){s.append(el('p','Darf alles, auch einrichten. Das stellst du in Home Assistant unter Personen ein.','leise'));o.append(s);continue}
    const was=waehlen(s,m.art,m.raeume),r=el('div',null,'reihe');r.append(knopf('Speichern',()=>tun(Object.assign({tun:'setzen',id:m.id||'',konto:m.konto||'',name:m.name},was()),'Gespeichert.')));
    if(!m.konto){let a=false,b=false;r.append(knopf('Neuer Link',async()=>{if(!a){a=true;sagt('Der alte Link und alle Geräte damit gelten dann nicht mehr. Tippe noch einmal.');return}await tun({tun:'link',id:m.id},'',m.name)}),
     knopf('Entfernen',async()=>{if(!b){b=true;sagt('Wirklich entfernen? Tippe noch einmal.');return}await tun({tun:'weg',id:m.id},'Entfernt.')}))}
    s.append(r);o.append(s)}
   const s=el('section',null,'karte'),n=el('input');n.placeholder='Name';n.setAttribute('aria-label','Name der neuen Person');n.style.cssText='display:block;width:100%;min-height:48px;margin:12px 0';
   s.append(el('b','Jemand ohne Konto in Home Assistant'),el('p','Kommt mit einem eigenen Link hinein, nur zu Hause im WLAN.','leise'),n);const was=waehlen(s,'kind',[]);
   s.append(knopf('Zugang anlegen',()=>tun(Object.assign({tun:'neu',name:n.value},was()),'',n.value)));o.append(s)};
  malen()},
 async einkauf(o,frisch){
  let l=(await frag('napi/einkauf')).listen||[],wahl=0;
  const tun=async a=>{a.id=id();const j=await frag('napi/einkauf',{aenderungen:[a]});if((j.abgelehnt||[]).length)throw new Error(j.abgelehnt[0].fehler);l=j.listen||[];malen()};
  const malen=()=>{o.textContent='';
   if(!l.length){o.append(el('p','In Home Assistant gibt es noch keine Liste. Leg dort eine To-do-Liste an, dann steht sie hier.','leise'));return}
   const li=l[Math.min(wahl,l.length-1)];
   if(l.length>1){const s=el('select');s.setAttribute('aria-label','Liste');l.forEach((x,i)=>s.append(new Option(x.name,i,false,i===wahl)));s.addEventListener('change',()=>{wahl=+s.value;malen()});o.append(s)}
   o.append(feld('Was fehlt?','Dazu',async(t,i)=>{await tun({liste:li.id,was:'dazu',zeile:id(),text:t});const n=o.querySelector('.dazu input');if(n)n.focus()}));
   const offen=li.zeilen.filter(z=>!z.erledigt),ab=li.zeilen.filter(z=>z.erledigt);
   if(!offen.length)o.append(el('p','Nichts zu besorgen.','leise'));
   for(const z of offen.concat(ab)){const r=el('div',null,'zl'),i=el('input'),s=el('span',z.text,z.erledigt?'ab':'');i.type='checkbox';i.checked=z.erledigt;i.setAttribute('aria-label',z.text);if(z.herkunft)s.append(el('small',z.herkunft));
    i.addEventListener('change',()=>{sagt('');tun({liste:li.id,was:i.checked?'haken':'offen',zeile:z.id}).catch(e=>{i.checked=!i.checked;sagt(e.message)})});
    const w=knopf('×',()=>tun({liste:li.id,was:'weg',zeile:z.id}),'weg');w.setAttribute('aria-label',z.text+' löschen');r.append(i,s,w);o.append(r)}};
  malen()},
 async rezepte(o,_,arg){
  const l=(await frag('napi/rezepte')).rezepte||[];
  if(arg===undefined){
   o.append(feld('Link zu einem Rezept','Merken',async t=>{const j=await frag('napi/merken',{text:t});await los();sagt((j.schon?'Schon da: ':'Gemerkt: ')+j.titel)}));
   if(!l.length)o.append(el('p','Noch kein Rezept. Füge oben den Link einer Seite ein, auf der eines steht.','leise'));
   l.forEach((r,i)=>o.append(zeile(r.titel,r.zutaten.length+' Zutaten',()=>location.hash='rezepte/'+i)));return}
  const r=l[+arg];if(!r){location.hash='rezepte';return}
  g('name').textContent=r.titel;if(r.portionen)o.append(el('p','Für '+r.portionen+(r.portionen===1?' Portion':' Portionen'),'leise'));
  const an=r.zutaten.map(z=>{const d=el('label',null,'zl'),i=el('input');i.type='checkbox';i.checked=true;d.append(i,el('span',z));o.append(d);return[i,z]});
  o.append(knopf('Auf die Einkaufsliste',async()=>{const l=(await frag('napi/einkauf')).listen||[];if(!l.length)throw new Error('In Home Assistant gibt es noch keine Liste.');
   const w=an.filter(x=>x[0].checked).map(x=>({id:id(),liste:l[0].id,was:'dazu',zeile:id(),text:x[1],herkunft:r.titel}));
   const j=await frag('napi/einkauf',{aenderungen:w});sagt((j.getan||[]).length+' Zutaten stehen auf „'+l[0].name+'“.')}));
  const n=await frag('napi/notizen?name='+encodeURIComponent(decodeURIComponent(r.pfad.split('/').pop()))).catch(()=>null);
  if(n&&n.html){const t=el('div',null,'text');t.innerHTML=n.html;o.append(t)}},
 async notizen(o,_,arg){
  if(arg===undefined||arg===''){
   const zeigen=j=>{o.querySelectorAll('.zl,.leise').forEach(e=>e.remove());if(!(j.notizen||[]).length)o.append(el('p',j.hinweis||'Noch keine Notiz.','leise'));for(const n of j.notizen||[])o.append(zeile(n.titel,n.text,()=>location.hash='notizen/'+encodeURIComponent(n.name)))};
   o.append(knopf('Neue Notiz',async()=>{location.hash='notizen/+'}),feld('Notizen durchsuchen','Suchen',async t=>zeigen(await frag('napi/notizen?q='+encodeURIComponent(t)))));zeigen(await frag('napi/notizen'));return}
  const neu=arg==='+',n=neu?{titel:'',text:''}:await frag('napi/notizen?name='+encodeURIComponent(decodeURIComponent(arg)));
  g('name').textContent=neu?'Neue Notiz':n.titel;
  const schreiben=()=>{o.textContent='';const t=el('input'),x=el('textarea');t.placeholder='Titel';t.setAttribute('aria-label','Titel');x.setAttribute('aria-label','Text');x.value=n.text;if(neu)o.append(t);
   o.append(x,knopf('Speichern',async()=>{const j=await frag('napi/notizen',neu?{tun:'neu',titel:t.value,text:x.value}:{tun:'speichern',name:n.name,text:x.value,stand:n.stand});sagt(j.satz||'Gespeichert.');const h='notizen/'+encodeURIComponent(j.name);if(location.hash.slice(1)===h)los(true);else location.replace('#'+h)}))};
  if(neu){schreiben();return}
  const t=el('div',null,'text');t.innerHTML=n.html;o.append(t);
  if(n.fest){o.append(el('p',n.fest,'leise'));return}
  let sicher=false;const r=el('div',null,'reihe');r.append(knopf('Ändern',async()=>schreiben()),knopf('Löschen',async()=>{if(!sicher){sicher=true;sagt('Wirklich löschen? Tippe noch einmal auf „Löschen“.');return}
   const j=await frag('napi/notizen',{tun:'loeschen',name:n.name,stand:n.stand});o.textContent='';sagt(j.satz||'Gelöscht.');if(j.korb)o.append(knopf('Rückgängig',async()=>{await frag('napi/notizen',{tun:'zurueckholen',id:j.korb});los()}))}));o.append(r)},
 async hoeren(o,_,arg,rest){
  if(arg==='podcast'){const feed=decodeURIComponent(rest),alle=await frag('napi/hoeren/podcasts'),p=(alle.podcasts||[]).find(p=>p.feed===feed);if(p)g('name').textContent=p.titel;
   const j=await frag('folgen?feed='+encodeURIComponent(feed));
   for(const f of j.folgen){const s=(alle.stellen||[]).find(s=>s.feed===feed&&s.folge===f.id),t=[];if(f.am)t.push(tag(f.am));if(s&&s.fertig)t.push('gehört');else if(s)t.push('weiter bei '+zeit(s.sekunden));else if(f.dauer)t.push(zeit(f.dauer));
    o.append(zeile(f.titel,t.join(' · '),()=>spiel({feed,folge:f.id,titel:f.titel,teile:[{src:f.klang,dauer:f.dauer||0}],url:f.klang,ab:s&&!s.fertig?s.sekunden:0,von:p&&p.titel})))}
   if(j.mehr)o.append(el('p','Die neuesten 100 Folgen.','leise'));
   let sicher=false;o.append(knopf('Podcast entfernen',async()=>{if(!sicher){sicher=true;sagt('Wirklich entfernen? Tippe noch einmal.');return}const a=await frag('napi/hoeren/podcasts/beenden',{feed});location.hash='hoeren';setTimeout(()=>sagt(a.satz),300)}));return}
  const [pods,buch]=await Promise.all([frag('napi/hoeren/podcasts'),frag('napi/hoeren/buecher').catch(e=>({buecher:[],aus:e.message}))]);
  const treffer=el('div');
  o.append(feld('Podcast suchen, Name oder Link','Suchen',async t=>{const j=await frag('napi/hoeren/podcasts/suche?q='+encodeURIComponent(t));treffer.textContent='';if(!j.treffer.length)treffer.append(el('p','Dazu gibt es keinen Podcast.','leise'));
   for(const x of j.treffer){const z=el('div',null,'zl');if(x.bild){const b=el('img',null,'bu');b.alt='';b.src='napi/hoeren/podcasts/bild?i='+encodeURIComponent(x.bild);z.append(b)}const s=el('span',x.titel);if(x.von)s.append(el('small',x.von));z.append(s,x.da?el('small','schon da'):knopf('Dazu',async()=>{await frag('napi/hoeren/podcasts',{link:x.feed});await los();sagt('„'+x.titel+'“ steht jetzt unter Podcasts.')}));treffer.append(z)}}),treffer,el('h2','Podcasts'));
  if(!pods.podcasts.length)o.append(el('p','Noch kein Podcast. Such oben nach einem Namen.','leise'));
  for(const p of pods.podcasts)o.append(zeile(p.titel,'',()=>location.hash='hoeren/podcast/'+encodeURIComponent(p.feed)));
  o.append(el('h2','Hörbücher'));
  if(!buch.buecher.length)o.append(el('p',buch.aus||'Noch keins. Leg Hörbücher in Home Assistant unter Medien in den Ordner „hoerbuecher“.','leise'));
  for(const b of buch.buecher){const s=b.stelle,z=zeile(b.titel,[b.autor,s&&!s.fertig?'noch '+zeit(b.dauer-s.sekunden):s?'gehört':zeit(b.dauer)].filter(Boolean).join(' · '),async()=>{try{const x=await frag('napi/hoeren/buecher/'+b.id);
    spiel({buch:b.id,titel:b.titel,von:b.autor,url:'buch:'+b.id,teile:x.dateien.map(d=>({src:'napi/hoeren/buecher/'+b.id+'/datei/'+d.id,dauer:d.dauer})),ab:s&&!s.fertig?s.sekunden:0})}catch(e){sagt(e.message)}});
   const i=el('img',null,'bu');i.alt='';i.loading='lazy';i.src='napi/hoeren/buecher/'+b.id+'/bild';i.addEventListener('error',()=>i.remove());z.prepend(i);o.append(z)}},
 async wer(o){const l=(await frag('wer')).leute;if(!l.length)o.append(el('p','In Home Assistant ist noch niemand als Person angelegt.','leise'));
  for(const m of l)o.append(zeile(m.name,m.wo+(m.seit?' · seit '+new Date(m.seit).toLocaleString('de',{weekday:'short',hour:'2-digit',minute:'2-digit'}):'')))},
 async tags(o){const j=await frag('napi/ausloeser/tags');
  o.append(el('p','Halte einen neuen Tag an ein Handy mit der App von Home Assistant, dann steht er hier.','leise'));
  for(const t of j.tags||[]){const a=(t.automationen||[]).map(a=>a.name).join(', ');const s=el('section',null,'karte');s.append(el('b',t.name||'Noch ohne Namen'),el('p',a?'Startet: '+a:'Startet noch nichts. Eine Automation dafür legst du in Home Assistant an.','leise'),feld('Neuer Name','Benennen',async n=>{await frag('napi/ausloeser/tag',{tag:t.tag,name:n});await los();sagt('Gespeichert.')}));o.append(s)}},
 async musik(o,_,arg){const j=await frag('napi/hoeren/musik'),L=j.lieder||[];
  const lied=(l,liste)=>zeile(l.titel,[l.von,l.album].filter(Boolean).join(' · '),()=>spiel({lied:l.id,titel:l.titel,von:l.von,dann:liste,teile:[{src:'napi/hoeren/musik/lied/'+l.id,dauer:l.dauer||0}]}));
  if(arg){const p=(j.playlists||[]).find(p=>p.id===arg),a=p?p.lieder.map(i=>L.find(l=>l.id===i)).filter(Boolean):L.filter(l=>l.album_id===arg);g('name').textContent=p?p.name:a.length?a[0].album:'Musik';for(const l of a)o.append(lied(l,a));return}
  if(!L.length){o.append(el('p','In Jellyfin liegt noch keine Musik.','leise'));return}
  const t=el('div');o.append(feld('Lied, Band oder Album','Suchen',async q=>{q=q.toLowerCase();const f=L.filter(l=>(l.titel+' '+l.von+' '+l.album).toLowerCase().includes(q)).slice(0,60);t.textContent='';if(!f.length)t.append(el('p','Dazu gibt es nichts.','leise'));for(const l of f)t.append(lied(l,f))}),t);
  if((j.playlists||[]).length){o.append(el('h2','Playlists'));for(const p of j.playlists)o.append(zeile(p.name,p.lieder.length+' Lieder',()=>location.hash='musik/'+p.id))}
  o.append(el('h2','Alben'));const s=new Set();for(const l of L)if(l.album_id&&!s.has(l.album_id)){s.add(l.album_id);const z=zeile(l.album,l.von,()=>location.hash='musik/'+l.album_id),i=el('img',null,'bu');i.alt='';i.loading='lazy';i.src='napi/hoeren/musik/bild/'+l.album_id;i.addEventListener('error',()=>i.remove());z.prepend(i);o.append(z)}},
 async dokumente(o){const t=el('div'),zeigen=j=>{t.textContent='';if(!(j.dokumente||[]).length)t.append(el('p',j.hinweis||'Hier ist noch nichts abgelegt.','leise'));for(const d of j.dokumente||[])t.append(zeile(d.titel,d.text,d.link?()=>open(d.link,'_blank','noopener'):null))};
  o.append(feld('Dokumente durchsuchen','Suchen',async q=>zeigen(await frag('napi/dokumente?q='+encodeURIComponent(q)))),t);zeigen(await frag('napi/dokumente'))},
 async kontakte(o){const j=await frag('napi/kontakte');let n=0;for(const t of j.teile||[]){if(!(t.kontakte||[]).length)continue;n+=t.kontakte.length;if(t.titel)o.append(el('h2',t.titel));
   for(const k of t.kontakte){const d=el('details'),s=el('summary',k.name);s.className='zl';d.append(s);for(const z of k.zeilen||[]){const w={telefon:'tel:',mail:'mailto:'}[z.art],a=el(w?'a':'p',z.wert);if(w){a.href=w+z.wert;a.target='_top';a.style.cssText='display:flex;align-items:center;min-height:44px'}d.append(a)}o.append(d)}}
  if(!n)o.append(el('p','Im gemeinsamen Adressbuch steht noch niemand.','leise'))},
 async fragen(o){const j=await frag('fragen'),v=el('div');let ge='';o.append(el('p',j.name?'Es antwortet „'+j.name+'“, so wie in Home Assistant eingestellt.':'In Home Assistant ist noch kein Sprachassistent eingerichtet.','leise'),v);if(!j.name)return;
  o.append(feld('Frag etwas oder sag, was passieren soll','Fragen',async(t,i)=>{i.value='';v.append(el('p',t,'ich'));try{const a=await frag('fragen',{text:t,gespraech:ge});ge=a.gespraech||'';const p=el('p',a.antwort,'karte');v.append(p);p.scrollIntoView({block:'nearest'})}catch(e){i.value=t;v.lastChild.remove();throw e}}))},
 async dienste(o){const j=await frag('dienste');o.append(el('p','Läuft bei dir schon einer dieser Dienste? Verbinde ihn, dann kommt seine Kachel dazu.','leise'));
  const warten=async()=>{sagt('Homes startet neu …');for(let i=0;i<40;i++){await new Promise(f=>setTimeout(f,1500));try{const a=await fetch('wer',{cache:'no-store'});if(a.ok){location.hash='';location.reload();return}}catch(e){}}sagt(STUMM)};
  for(const d of j.dienste){const s=el('section',null,'karte');s.append(el('b',d.name),el('p',d.wofuer+(d.da?' · verbunden':d.gefunden?' · läuft auf diesem Gerät':''),'leise'));
   if(d.da){let sicher=false;s.append(knopf('Trennen',async()=>{if(!sicher){sicher=true;sagt('Wirklich trennen? Tippe noch einmal.');return}await frag('dienste',{tun:'trennen',id:d.id});await warten()}));o.append(s);continue}
   const sag=el('p',null,'leise');sag.setAttribute('role','alert');const f=(w,art)=>{const i=el('input');i.type=art||'text';i.placeholder=w;i.setAttribute('aria-label',d.name+': '+w);i.autocomplete='off';i.style.cssText='display:block;width:100%;min-height:48px;margin:8px 0';s.append(i);return i};
   const a=d.gefunden?null:f('Adresse, http://…'),n=f('Name'),p=f('Passwort','password');
   s.append(knopf('Verbinden',async()=>{sag.textContent='';try{await frag('dienste',{tun:'verbinden',id:d.id,adresse:a?a.value:'',port:d.gefunden||'',web:d.gefunden?'http://'+location.hostname+':'+d.gefunden:a.value,name:n.value,passwort:p.value})}catch(e){sag.textContent=e.message;return}await warten()}),sag);o.append(s)}},
 async gaeste(o){let j=await frag('napi/gaeste');
  const malen=()=>{o.textContent='';karten(o,j.karten,'napi/gaeste',n=>{j=n;malen()});
   if(j.link){const s=el('section',null,'karte');s.append(el('b','Der Link für deinen Gast'),el('p',j.link,'text'),el('p','Er geht nur in deinem WLAN.','leise'));o.prepend(s)}
   const f=el('section',null,'karte'),n=el('input'),b=el('select'),r=[];n.style.cssText='display:block;width:100%;min-height:48px;margin:12px 0';n.placeholder='Name des Gasts';n.setAttribute('aria-label','Name des Gasts');f.append(el('b','Gast einladen'),n,el('p','Was darf der Gast schalten?','leise'));
   for(const x of j.raeume||[]){const l=el('label',null,'zl'),i=el('input');i.type='checkbox';i.value=x.wert;l.append(i,el('span',x.name));r.push(i);f.append(l)}
   if(!r.length)f.append(el('p','In keinem Raum gibt es etwas, das ein Gast schalten darf.','leise'));
   f.append(knopf('Link erstellen',async()=>{j=await frag('napi/gaeste',{tun:'neu',name:n.value,raum:r.filter(i=>i.checked).map(i=>i.value),geraet:[],musik:[],liste:[],bis:''});malen();sagt(j.satz||'')}));o.append(f)};
  malen()}};
const namen={raeume:'Räume',personen:'Personen',fragen:'Fragen',einkauf:'Einkauf',rezepte:'Rezepte',notizen:'Notizen',hoeren:'Hören',wer:'Wer ist da',tags:'NFC-Tags',gaeste:'Gäste',musik:'Musik',dokumente:'Dokumente',kontakte:'Kontakte',dienste:'Dienste'};
// One entry of Home Assistant's own menu: these parts only, as words above, and no way to an overview.
const Q=new URLSearchParams(location.search),EIN=(Q.get('teile')||'').split(',').filter(t=>namen[t]&&document.querySelector('#blatt a[href="#'+t+'"]'));
const VON=Q.get('von')==='setup';
if(['dark','light'].includes(Q.get('aussehen')))document.documentElement.dataset.theme=Q.get('aussehen');
if(EIN.length>1){const n=el('nav',null,'worte');n.setAttribute('aria-label','Bereiche');for(const t of EIN){const a=el('a',namen[t]);a.href='#'+t;n.append(a)}T.before(n)}
const los=async still=>{const ich=++lauf;if(EIN.length&&!EIN.includes(location.hash.slice(1).split('/')[0]))history.replaceState(null,'','#'+EIN[0]);
 const h=location.hash.slice(1),[was,arg,...r]=h.split('/'),da=namen[was];
 g('blatt').hidden=!!da;T.hidden=!da;const hz=document.querySelector('.hz');g('name').textContent=EIN.length?(arg?da:Q.get('name')||da):da||'Homes';hz.hidden=EIN.length?!arg&&!VON:!da;if(EIN.length){hz.href=arg||!VON?'#'+was:'setup/';hz.setAttribute('aria-label','Zurück zu '+(arg||!VON?da:'Homes Setup'));
  const n=document.querySelector('.worte');if(n){n.hidden=!!arg;for(const a of n.children)a.hash==='#'+was?a.setAttribute('aria-current','page'):a.removeAttribute('aria-current')}}
 if(!still)sagt('');
 if(!da){g('karten').textContent='';frag('napi/fuer-dich').then(j=>{if(ich===lauf)karten(g('karten'),j.karten,'napi/fuer-dich',()=>los())}).catch(()=>{});return}
 const o=el('div');T.textContent='';T.append(el('p','Lädt …','leise'));
 try{await teile[was](o,still,arg,r.join('/'))}catch(e){if(ich!==lauf)return;o.textContent='';o.append(el('p',e instanceof TypeError?'Diese Seite ließ sich nicht zeigen.':e.message),knopf('Noch einmal',async()=>los()))}
 if(ich===lauf){T.textContent='';T.append(o)}};
addEventListener('hashchange',()=>los());

const ton=g('ton');let S=null,teil=0,box=null,uhr=0,gemerkt=0;
const vor=()=>S.teile.slice(0,teil).reduce((s,t)=>s+t.dauer,0),wo=()=>S?vor()+(ton.currentTime||0):0,ganz=()=>S.teile.length>1?S.teile.reduce((s,t)=>s+t.dauer,0):(isFinite(ton.duration)&&ton.duration)||S.teile[0].dauer;
const merken=(fertig,sek)=>{if(!S||S.lied)return;gemerkt=Date.now();const s={titel:S.titel,sekunden:sek===undefined?wo():sek,dauer:ganz()||0,fertig:!!fertig,am_ms:Date.now()};if(S.buch)s.buch=S.buch;else{s.feed=S.feed;s.folge=S.folge}frag('napi/hoeren/stelle',s).catch(()=>sagt('Die Stelle ließ sich gerade nicht merken.'))};
const auf=(sek,los)=>{let i=0;while(i<S.teile.length-1&&S.teile[i].dauer&&sek>=S.teile[i].dauer){sek-=S.teile[i].dauer;i++}
 const hin=()=>{ton.currentTime=Math.max(0,sek);if(los)ton.play().catch(()=>sagt('Tippe auf Wiedergabe, dann geht es los.'))};
 if(i===teil&&ton.src&&ton.readyState>0&&ton.dataset.von===S.url){hin();return}teil=i;ton.dataset.von=S.url;ton.src=S.teile[i].src;ton.addEventListener('loadedmetadata',hin,{once:true});ton.load()};
const spiel=s=>{if(!s.url)s.url='lied:'+s.lied;g('spl').hidden=!!s.lied;if(S&&!ton.paused){ton.pause();merken()}S=s;teil=0;box=null;g('spwo').hidden=true;g('sptitel').textContent=s.titel+(s.von?' · '+s.von:'');g('spieler').hidden=false;auf(s.ab||0,true)};
ton.addEventListener('timeupdate',()=>{if(!ton.paused&&Date.now()-gemerkt>15000)merken()});
ton.addEventListener('pause',()=>{if(!ton.ended&&!box)merken()});
ton.addEventListener('ended',()=>{if(teil<S.teile.length-1)auf(vor()+S.teile[teil].dauer,true);else if(S.lied){const i=S.dann.findIndex(l=>l.id===S.lied),l=S.dann[i+1];if(l)spiel({lied:l.id,titel:l.titel,von:l.von,dann:S.dann,teile:[{src:'napi/hoeren/musik/lied/'+l.id,dauer:l.dauer||0}]})}else merken(true)});
ton.addEventListener('error',()=>sagt('Das lässt sich hier gerade nicht abspielen.'));
g('spz').addEventListener('click',()=>springen(-30));g('spv').addEventListener('click',()=>springen(30));
const springen=async um=>{if(!S)return;if(!box){auf(Math.max(0,wo()+um),!ton.paused);return}try{const j=await steuern('stand');await steuern('springen',Math.max(0,(j.sekunden||0)+um))}catch(e){sagt(e.message)}};
const steuern=(was,wert)=>frag('napi/hoeren/lautsprecher/steuern',{entity_id:box.entity_id,url:S.url,was,wert:wert||0});
g('spl').addEventListener('click',async()=>{const w=g('spwo');if(!w.hidden&&!box){w.hidden=true;return}w.hidden=false;if(box)return;w.textContent='läuft …';
 try{const l=(await frag('napi/hoeren/lautsprecher')).lautsprecher||[];w.textContent='';if(!l.length)w.append(el('p','Home Assistant kennt keinen Lautsprecher, der das abspielen kann.','leise'));
  for(const b of l)w.append(zeile(b.name,b.raum,async()=>{const ab=wo();w.textContent='Startet auf '+b.name+' …';box=b;ton.pause();
   try{await frag('napi/hoeren/lautsprecher',{entity_id:b.entity_id,url:S.url,sekunden:ab,titel:S.titel,von:S.von||''});w.textContent='';w.append(el('p','Läuft auf '+b.name+'.'));const r=el('div',null,'reihe');
    r.append(knopf('Pause',()=>steuern('pause')),knopf('Weiter',()=>steuern('weiter')),knopf('Wieder hier hören',async()=>{const j=await frag('napi/hoeren/lautsprecher/holen',{entity_id:b.entity_id,url:S.url});box=null;w.hidden=true;auf(j.sekunden===undefined?ab:j.sekunden,true)}));w.append(r)
   }catch(e){box=null;w.hidden=true;sagt(e.message)}}))
 }catch(e){w.hidden=true;sagt(e.message)}});
addEventListener('pagehide',()=>{if(S&&!ton.paused)merken()});
los()})()`
