package setup

import (
	"crypto/rand"
	"io"
	"net/http"

	"github.com/mdopp/gestaltung"
)

// seite is the one page; everything on it comes from /stand.
func seite(w http.ResponseWriter, homes bool) {
	n := rand.Text()
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; style-src 'unsafe-inline'; script-src 'nonce-"+n+"'; base-uri 'none'; form-action 'none'")
	io.WriteString(w, `<!doctype html><html lang=de><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>Homes Setup</title><style>`+gestaltung.CSS+stil+`</style>
<main><h1>Homes Setup</h1><p id=sag role=status></p><div id=seite><p class=leise>Einen Moment …</p></div>`+links(homes)+`</main><script nonce=`+n+`>`+skript+`</script>`)
}

// links are Homes' own pages for an admin, one row each.
func links(homes bool) string {
	if !homes {
		return ""
	}
	b := `<h2>Homes</h2><nav>`
	for _, l := range [][3]string{
		{"../?teile=personen&name=Personen&von=setup#personen", "Personen", "Wer was sehen und schalten darf"},
		{"../?teile=gaeste&name=G%C3%A4ste&von=setup#gaeste", "Gäste", "Ein Link für Besuch, mit den Räumen, die du erlaubst"},
		{"../anzeigen?von=setup", "Displays", "Ein altes Tablet oder ein E-Reader als Anzeige für einen Raum"},
		{"../?teile=dienste&name=Dienste&von=setup#dienste", "Dienste", "Jellyfin, Paperless und Radicale verbinden"},
	} {
		b += `<a class=zeile href="` + l[0] + `"><b>` + l[1] + `</b><small class=leise>` + l[2] + `</small></a>`
	}
	return b + `</nav>`
}

const stil = `body{margin:0;background:var(--bg);color:var(--text);font-family:var(--font,system-ui,sans-serif);line-height:1.4}main{max-width:720px;margin:0 auto;padding:16px 24px 48px}h1{font-size:var(--text-xl,30px);margin:8px 0 16px}h2{font-size:var(--text-l,22px);margin:32px 0 4px}
.leise{color:var(--muted);margin:4px 0 12px}.karte{background:var(--card);border-radius:var(--radius-m,16px);padding:16px;margin:12px 0}details.karte{padding:4px 16px}.karte summary{display:flex;align-items:center;gap:12px;min-height:52px;cursor:pointer;list-style:none}.karte summary::-webkit-details-marker{display:none}.karte summary span{flex:1;overflow-wrap:anywhere}.karte summary::after{content:'▸';color:var(--muted)}.karte[open] summary::after{content:'▾'}details.karte[open]{padding-bottom:16px}.karte b{display:block}.reihe{display:flex;gap:12px;flex-wrap:wrap;margin-top:12px}
button,.knopf{min-height:48px;padding:0 20px;border:0;border-radius:12px;background:color-mix(in srgb,var(--text) 12%,transparent);color:var(--text);font:inherit;font-weight:600;cursor:pointer;display:inline-flex;align-items:center;text-decoration:none}
.haupt{background:var(--accent);color:var(--accent-ink)}button:disabled{opacity:.5}input,select{display:block;width:100%;box-sizing:border-box;min-height:48px;margin:8px 0;font:inherit;border-radius:12px;padding:0 12px;border:1px solid var(--muted);background:var(--bg);color:var(--text)}
#sag:empty{display:none}#sag{background:var(--card);border-radius:12px;padding:12px 16px}.zeile{display:block;padding:12px 0;color:var(--text);text-decoration:none}.zeile b{display:block}ol{list-style:none;padding:0;margin:12px 0 0}li{padding:6px 0;color:var(--muted)}li[data-da]{color:var(--text)}li[aria-current]{color:var(--text);font-weight:600}`

const skript = `(()=>{
const S=document.getElementById('seite'),G=document.getElementById('sag');let zuletzt='',tippt=false,alle=false,beruehrt=false;S.addEventListener('input',()=>{beruehrt=true});
const el=(n,t,c)=>{const e=document.createElement(n);if(t!=null)e.textContent=t;if(c)e.className=c;return e};
const sagt=(t,link)=>{G.textContent=t||'';if(link){const a=el('a','Home Assistant öffnen','knopf');a.href=link;a.target='_top';const d=el('div',null,'reihe');d.append(a);G.append(d)}if(t)G.scrollIntoView({block:'nearest'})};
const frag=async(p,was)=>{let a,j;try{a=await fetch(p,was?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(was)}:{cache:'no-store'});j=await a.json()}catch(e){throw new Error('Homes Setup antwortet gerade nicht. Versuch es gleich noch einmal.')}if(!a.ok)throw new Error(j.fehler);return j};
const knopf=(wort,was,haupt)=>{const b=el('button',wort,haupt?'haupt':'');b.addEventListener('click',async()=>{const w=typeof was==='function'?was():was;if(!w)return;b.disabled=true;b.textContent='Läuft …';tippt=true;
 try{const j=await frag('tun',w);tippt=false;zuletzt='';malen(j);sagt(j.satz,j.link)}catch(e){tippt=false;b.disabled=false;b.textContent=wort;sagt(e.message)}});return b};
const feld=(name,wert)=>{const i=el('input');i.value=wert||'';i.setAttribute('aria-label',name);i.placeholder=name;i.maxLength=60;return i};
const malen=j=>{beruehrt=false;const o=el('div');
 if(j.gefunden.length||j.geraete.length)o.append(el('h2','Neu im Haus'));
 for(const f of j.gefunden){const k=el('section',null,'karte'),r=el('div',null,'reihe');k.append(el('b',f.name),el('span','Gefunden, aber noch nicht verbunden','leise'));r.append(knopf('Verbinden',{tun:'verbinden',id:f.id},true),knopf('Nicht meins',{tun:'ablehnen',id:f.id,name:f.name}));k.append(r);o.append(k)}
 const viele=j.geraete.length>3&&!alle;
 for(const g of viele?j.geraete.slice(0,3):j.geraete){const k=el('details',null,'karte'),u=el('summary'),t=el('span'),r=el('div',null,'reihe'),n=feld('Name',g.name),s=el('select'),neu=feld('Name des neuen Raums');s.setAttribute('aria-label','Raum');
  s.append(new Option('In welchem Raum steht es?',''));for(const x of j.raeume)s.append(new Option(x.name,x.id));s.append(new Option('Ein neuer Raum …','+'));neu.hidden=true;neu.style.display='none';
  s.addEventListener('change',()=>{const a=s.value==='+';neu.hidden=!a;neu.style.display=a?'':'none';if(a)neu.focus()});
  k.open=j.geraete.length===1;t.append(el('b',g.name),el('small',g.modell&&g.modell!==g.name?g.modell+' · noch ohne Raum':'Noch ohne Raum','leise'));u.append(t);k.append(u);
  r.append(knopf('Speichern',()=>{if(!n.value.trim()||!s.value||s.value==='+'&&!neu.value.trim()){sagt('Es fehlt noch der Name oder der Raum.');return null}return{tun:'raum',id:g.id,name:n.value,raum:s.value==='+'?'':s.value,neu:s.value==='+'?neu.value:''}},true),knopf('Braucht keinen Raum',{tun:'keinraum',id:g.id}));
  k.append(n,s,neu,r);o.append(k)}
 if(viele){const b=el('button','Noch '+(j.geraete.length-3)+' ohne Raum zeigen');b.addEventListener('click',()=>{alle=true;malen(j)});o.append(el('div',null,'reihe'));o.lastChild.append(b)}
 if(!j.gefunden.length&&!j.geraete.length)o.append(el('h2','Neu im Haus'),el('p','Gerade wartet nichts. Was Home Assistant im Haus findet, erscheint hier von selbst.','leise'));
 const a=el('a','Gerät von Hand hinzufügen','knopf');a.href='/config/integrations/dashboard';a.target='_top';o.append(a);
 const m=j.musik,k=el('section',null,'karte');o.append(el('h2','Musik auf den Lautsprechern'));k.append(el('span',m.satz));
 if(m.teil){const l=el('ol');['Laden','Starten','Einmal öffnen'].forEach((t,i)=>{const z=el('li',(i+1<m.teil?'✓ ':'')+t);if(i+1<m.teil)z.dataset.da=1;if(i+1===m.teil)z.setAttribute('aria-current','step');l.append(z)});k.append(l)}
 const r=el('div',null,'reihe');if(m.link){const b=el('a',m.stand==='du'?'Music Assistant öffnen':'Home Assistant öffnen','knopf haupt');b.href=m.link;b.target='_top';r.append(b)}
 if(!m.stand)r.append(knopf('Einrichten',{tun:'musik'},true));if(m.stand==='fehler'&&!m.link)r.append(knopf('Noch einmal versuchen',{tun:'musik'},true));
 if(r.children.length)k.append(r);o.append(k);S.replaceChildren(o)};
const holen=async()=>{let warte=15000;try{const j=await frag('stand');if(j.musik.teil)warte=3000;const t=JSON.stringify(j),f=document.activeElement;if(t!==zuletzt&&!tippt&&!(f&&/INPUT|SELECT/.test(f.tagName))&&!beruehrt){zuletzt=t;malen(j)}}catch(e){if(!zuletzt)S.replaceChildren(el('p',e.message))}setTimeout(holen,warte)};
holen()})()`
