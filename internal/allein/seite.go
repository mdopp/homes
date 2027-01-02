package allein

import (
	"crypto/rand"
	"io"
	"net/http"

	"github.com/mdopp/gestaltung"
)

// sagt are the sentences the page may open with.
var sagt = map[string]string{
	"admin":   "Dieses Konto darf Homes nicht einrichten. Nimm das Konto, mit dem du Home Assistant eingerichtet hast.",
	"nochmal": "Die Anmeldung hat nicht geklappt. Versuch es noch einmal.",
	"spaeter": "Gerade melden sich zu viele an. Versuch es in zehn Minuten noch einmal.",
}

func seite(w http.ResponseWriter, was string) {
	n := rand.Text()
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; style-src 'unsafe-inline'; script-src 'nonce-"+n+"'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	io.WriteString(w, `<!doctype html><html lang=de><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>Homes</title><style>`+gestaltung.CSS+stil+`</style>
<main><h1>Homes</h1><p id=sag role=alert>`+sagt[was]+`</p><div id=seite aria-live=polite><p>Einen Moment …</p></div></main><script nonce=`+n+`>`+skript+`</script>`)
}

const stil = `body{margin:0;background:var(--bg);color:var(--text);font-family:var(--font);line-height:1.5}main{max-width:560px;margin:0 auto;padding:16px 24px 48px}h1{font-size:30px;margin:8px 0 24px}p{margin:0 0 16px}
#sag:empty{display:none}#sag{background:var(--card);border-radius:12px;padding:12px 16px}ol{list-style:none;margin:0 0 24px;padding:0}li{padding:8px 0;color:var(--muted)}li[data-da]{color:var(--text)}li[aria-current]{color:var(--text);font-weight:600}
.knopf{display:inline-flex;align-items:center;min-height:48px;padding:0 20px;border-radius:12px;background:var(--accent);color:var(--accent-ink);font-weight:600;text-decoration:none}`

const skript = `(()=>{
const S=document.getElementById('seite');let war='';
const el=(n,t,c)=>{const e=document.createElement(n);if(t)e.textContent=t;if(c)e.className=c;return e};
const W={warten:[1,'Home Assistant startet noch. Beim ersten Mal dauert das ein paar Minuten; die Seite geht von selbst weiter.'],
konto:[1,'Lege zuerst dein Konto in Home Assistant an. Komm danach hierher zurück.','Home Assistant öffnen',''],
anmeld:[2,'Melde dich mit deinem Konto von Home Assistant an. Homes bekommt damit Zugang zu Geräten und Räumen und steht danach dort im Menü.','Anmelden','hier'],
laeuft:[3,'Homes trägt sich in Home Assistant ein. Home Assistant startet dafür einmal neu, das dauert etwa eine Minute.'],
fertig:[4,'Homes ist fertig und steht jetzt im Menü von Home Assistant.','Home Assistant öffnen',''],
hakt:[3,'Homes konnte sich nicht in Home Assistant eintragen. Starte Homes neu, dann versucht es das noch einmal.']};
const malen=j=>{const w=W[j.stand]||W.warten,o=el('div'),l=el('ol');['Konto in Home Assistant','Anmelden','Ins Menü eintragen'].forEach((t,i)=>{const z=el('li',(i+1<w[0]?'✓ ':'')+t);if(i+1<w[0])z.dataset.da=1;if(i+1===w[0])z.setAttribute('aria-current','step');l.append(z)});
 o.append(l,el('p',w[1]));if(w[2]){const a=el('a',w[2],'knopf');a.href=w[3]==='hier'?'/anmelden':j.ha;if(j.stand==='konto')a.target='_blank';o.append(a)}S.replaceChildren(o)};
const holen=async()=>{try{const j=await(await fetch('/stand',{cache:'no-store'})).json(),t=JSON.stringify(j);if(t!==war){war=t;malen(j)}if(j.stand==='fertig')return}catch(e){}setTimeout(holen,3000)};
holen()})()`
