package pages

const haPanelStil = `<style>.hz{display:grid;place-items:center;width:48px;height:48px;margin-left:-12px;color:var(--text)}.hz[hidden]{display:none}#liste{display:grid;gap:12px;margin:16px 0}.dp{background:var(--card);border-radius:var(--radius-m);padding:14px 16px;display:grid;gap:10px}.dp b{font-size:var(--text-m)}.dp small,.leise{color:var(--muted)}.dp label{display:flex;gap:12px;align-items:center;justify-content:space-between}.dp select{min-height:44px;max-width:60%}.dp label{min-height:44px}.dp input[type=checkbox]{width:24px;height:24px;margin:0;flex:none}#zeigen{margin-top:32px}#neues{display:grid;gap:12px;justify-items:start}#neues img{width:220px;height:220px;image-rendering:pixelated;border-radius:var(--radius-m)}#ziffern{font-size:var(--text-xl);letter-spacing:.15em;font-variant-numeric:tabular-nums}</style>`

const haPanelSeite = `<p>Ein altes Tablet, ein E-Reader oder ein Browser zeigt, was in einem Raum los ist: Lampen, Timer, Wetter, Einkaufsliste.</p>` +
	`<p><button id=neu type=button>Neues Display</button></p><section id=neues hidden><p id=wie></p><img id=qr alt="QR-Code für das neue Display"><p id=ziffern></p><p class=leise>Gilt zehn Minuten, für ein Display.</p></section>` +
	`<div id=liste></div><p id=stand role=status aria-live=polite></p><section id=zeigen hidden><h2>Was jedes Display zeigt</h2><p class=leise>Das sieht jeder, der im Raum steht.</p><div class=dp id=was></div></section>`

const haPanelSkript = `(()=>{
const g=i=>document.getElementById(i),sagt=t=>g('stand').textContent=t||'';
let zahl='',wie=0;
const frag=async was=>{
 const o=was?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(was)}:{};
 const a=await fetch('displays',o),j=await a.json().catch(()=>({}));
 if(!a.ok)throw new Error(j.fehler||'Homes antwortet gerade nicht. Versuch es gleich noch einmal.');
 return j};
const el=(t,x,k)=>{const e=document.createElement(t);if(x)e.textContent=x;if(k)e.className=k;return e};
const zeigen=l=>{
 const da=l.anzeigen||[],o=g('liste');o.textContent='';
 if(!da.length)o.append(el('p','Noch kein Display verbunden.','leise'));
 for(const d of da){
  const k=el('section','','dp');k.append(el('b',d.raum||'Neu, noch ohne Raum'));
  const z=[];if(d.akku!=null)z.push('Akku '+d.akku+' %');if(d.gesehen)z.push('zuletzt da '+new Date(d.gesehen).toLocaleString('de',{weekday:'short',hour:'2-digit',minute:'2-digit'}));
  if(z.length)k.append(el('small',z.join(' · ')));
  const s=el('select');s.append(new Option('Raum wählen',''));for(const r of l.raeume)s.append(new Option(r,r,false,r===d.raum));
  s.addEventListener('change',()=>s.value&&tun({tun:'raum',id:d.id,name:s.value},'Gespeichert.'));
  const la=el('label','Steht in');la.append(s);k.append(la);
  const w=el('button','Display entfernen');w.type='button';let sicher=false;
  w.addEventListener('click',()=>{if(!sicher){sicher=true;w.textContent='Wirklich entfernen?';return}tun({tun:'weg',id:d.id},'Entfernt.')});
  k.append(w);o.append(k)}
 if(!l.raeume.length)sagt('In Home Assistant gibt es noch keinen Raum. Leg dort einen Bereich an, dann erscheint er hier.');
 if(zahl&&da.length>wie){zahl='';g('neues').hidden=true;sagt('Das Display ist verbunden. Sag noch, wo es steht.')}
 wie=da.length};
const tun=async(was,gut)=>{sagt('läuft …');try{zeigen(await frag(was));sagt(gut)}catch(e){sagt(e.message)}};
g('neu').addEventListener('click',async()=>{
 g('neu').disabled=true;sagt('läuft …');
 try{const l=await frag({tun:'neu'});zeigen(l);zahl=l.zahl;
  const h=location.hostname,adr='http://'+h+':'+W.port+W.pfad;
  g('wie').textContent='Scanne den Code mit dem Gerät. Oder öffne dort '+adr+' und schreib diese Zahl:';
  g('qr').src='qr.png?wo='+encodeURIComponent(h)+'&zahl='+zahl;g('ziffern').textContent=zahl;g('neues').hidden=false;sagt('')
 }catch(e){sagt(e.message)}finally{g('neu').disabled=false}});
const wahl=async neu=>{
 const o=neu?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(neu)}:{},a=await fetch('wahl',o),j=await a.json().catch(()=>({}));
 if(!a.ok)throw new Error(j.fehler||'Homes antwortet gerade nicht. Versuch es gleich noch einmal.');
 const w=g('was');w.textContent='';
 const merken=async()=>{sagt('läuft …');try{await wahl({kalender:[...w.querySelectorAll('input:checked')].map(i=>i.value),einkaufsliste:(w.querySelector('select')||{}).value||''});sagt('Gespeichert.')}catch(e){sagt(e.message)}};
 for(const k of j.kalender){const l=el('label',k.name),i=el('input');i.type='checkbox';i.value=k.id;i.checked=k.darin;i.addEventListener('change',merken);l.append(i);w.append(l)}
 if(j.listen.length){const l=el('label','Einkaufsliste'),s=el('select');for(const x of j.listen)s.append(new Option(x.name,x.id,false,x.darin));s.addEventListener('change',merken);l.append(s);w.append(l)}
 g('zeigen').hidden=!w.children.length};
wahl().catch(e=>sagt(e.message));
const holen=()=>frag().then(zeigen).catch(e=>sagt(e.message));
holen();setInterval(()=>{if(!document.hidden&&zahl)holen()},3000);
})()`

const displayStil = `<style>body{max-width:none;margin:0;padding:0;min-height:100vh;display:grid;grid-template-columns:1fr;justify-items:center;place-items:center;background:var(--bg)}#neu{max-width:26rem;padding:24px;text-align:center}#zahl{font-size:2rem;letter-spacing:.2em;text-align:center;width:9ch}#bild{display:block;height:100vh;height:100dvh;width:100%;object-fit:contain;touch-action:manipulation}#bild[hidden]{display:none}#sagt{position:fixed;left:0;right:0;bottom:12px;text-align:center;margin:0;pointer-events:none}#sagt:empty{display:none}</style>`

const displaySkript = `(()=>{
const g=i=>document.getElementById(i),sagt=t=>g('sagt').textContent=t||'',K='homes-display';
let key='',marke='',url='',seit=0,nr=0,uhr=0;
try{key=localStorage.getItem(K)||''}catch(e){}
const merke=k=>{key=k;try{k?localStorage.setItem(K,k):localStorage.removeItem(K)}catch(e){}};
const neu=t=>{merke('');g('bild').hidden=true;g('neu').hidden=false;sagt(t)};
const bild=async(pfad,was)=>{
 const ich=++nr,h={Authorization:'Bearer '+key},o={headers:h,cache:'no-store'};
 if(was){o.method='POST';h['Content-Type']='application/json';o.body=JSON.stringify(was)}else if(marke)h['If-None-Match']=marke;
 let naechst=30000;
 try{
  const a=await fetch(W.api+pfad,o);
  if(a.status===401){neu('Dieses Display ist abgemeldet. Hol dir in Homes eine neue Zahl.');return}
  if(ich!==nr)return;
  const w=+a.headers.get('X-Homes-Wieder');if(w>0)naechst=Math.min(naechst,Math.max(w,1000));
  if(a.status===200){marke=a.headers.get('ETag')||'';const u=URL.createObjectURL(await a.blob());g('bild').src=u;if(url)URL.revokeObjectURL(url);url=u;g('bild').hidden=false;g('neu').hidden=true}
  else if(a.status!==304)throw 0;
  seit=0;sagt('')
 }catch(e){if(ich!==nr)return;seit=seit||Date.now();const m=Math.floor((Date.now()-seit)/60000);naechst=5000;
  sagt('Homes ist gerade nicht erreichbar, seit '+(m<1?'weniger als einer Minute':m===1?'einer Minute':m+' Minuten')+'.')}
 clearTimeout(uhr);uhr=setTimeout(()=>bild('/bild.png'),naechst)};
let wach=()=>{};
const warten=async()=>{let stand='';for(;;){
 if(!key||document.hidden){await new Promise(f=>{wach=f;setTimeout(f,2000)});continue}
 try{const a=await fetch(W.api+'/warten?stand='+stand,{headers:{Authorization:'Bearer '+key},cache:'no-store'});if(a.status===401)bild('/bild.png');if(!a.ok)throw 0;
  const j=await a.json(),war=stand;stand=j.stand;if(war!==stand)bild('/bild.png')
 }catch(e){await new Promise(f=>setTimeout(f,5000))}}};
g('bild').addEventListener('click',e=>{const b=g('bild'),r=b.getBoundingClientRect(),m=Math.min(r.width/b.naturalWidth,r.height/b.naturalHeight);
 const x=Math.round((e.clientX-r.left-(r.width-b.naturalWidth*m)/2)/m),y=Math.round((e.clientY-r.top-(r.height-b.naturalHeight*m)/2)/m);
 if(x>=0&&y>=0&&x<b.naturalWidth&&y<b.naturalHeight)bild('/tipp',{x,y})});
const los=async()=>{const z=g('zahl').value.trim();if(!/^\d{6}$/.test(z)){sagt('Die Zahl hat sechs Ziffern.');return}
 g('los').disabled=true;sagt('Verbindet …');
 try{const a=await fetch(W.api+'/koppeln',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({code:z})}),j=await a.json();
  if(!a.ok){sagt(j.fehler);return}merke(j.token);marke='';sagt('');bild('/bild.png');wach()
 }catch(e){sagt('Homes ist gerade nicht erreichbar.')}finally{g('los').disabled=false}};
g('los').addEventListener('click',los);g('zahl').addEventListener('keydown',e=>e.key==='Enter'&&los());
warten();
const z=location.hash.slice(1);if(z)history.replaceState(null,'',location.pathname);
if(key)bild('/bild.png');else{g('neu').hidden=false;if(/^\d{6}$/.test(z)){g('zahl').value=z;los()}}
})()`
