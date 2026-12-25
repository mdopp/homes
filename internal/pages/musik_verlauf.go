package pages

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/protokoll"
)

// The person's YouTube Music history for „Musik für dich“ (owner
// 2026-12-25: „Mach erst den YouTube verlauf“). The Google export is opened
// by verlaufScript on the person's own device; only what was heard in
// YouTube Music comes here, each song once: title, channel, how often, when
// last. The file itself never leaves the device.

const (
	saysVerlaufWas   = "Nimm die Zip-Datei von Google, so wie sie ist. Sie wird nur auf deinem Gerät gelesen. Homes bekommt daraus Band, Lied, wie oft und wann zuletzt, andere YouTube-Videos nicht."
	saysVerlaufLeer  = "Darin war kein Lied aus YouTube Music. Nimm den Export, in dem dein Wiedergabeverlauf steckt."
	saysVerlaufNicht = "Der Verlauf ließ sich gerade nicht übernehmen. Versuch es in ein paar Minuten noch einmal."
	saysVerlaufWeg   = "Dein YouTube-Music-Verlauf ist gelöscht. Deine Bands bleiben, wie sie sind."
)

// mixVerlauf answers tun=verlauf (keep what the script read) and
// tun=vergessen (forget it).
func mixVerlauf(ctx context.Context, r *http.Request, cfg StartConfig, person, tun string) (code int, done, problem string) {
	if tun == "vergessen" {
		if err := cfg.Mix.VerlaufSetzen(person, nil); err != nil {
			protokoll.Printf("homes: mix: forgetting %s's history: %v", person, err)
			return http.StatusServiceUnavailable, "", saysMixSpeich
		}
		return http.StatusOK, saysVerlaufWeg, ""
	}
	var zeilen []struct {
		Titel, Kanal string
		Mal          int
		Zuletzt      int64 // seconds
	}
	if err := json.Unmarshal([]byte(r.PostForm.Get("lieder")), &zeilen); err != nil || len(zeilen) == 0 {
		return http.StatusOK, "", saysVerlaufLeer
	}
	es := make([]mix.Eintrag, len(zeilen))
	for i, z := range zeilen {
		es[i] = mix.Eintrag{Titel: z.Titel, Kanal: z.Kanal, Mal: z.Mal, Zuletzt: time.Unix(z.Zuletzt, 0)}
	}
	if err := cfg.Mix.Uebernehmen(ctx, person, es); errors.Is(err, mix.ErrKeinVerlauf) {
		return http.StatusOK, "", saysVerlaufLeer
	} else if err != nil {
		protokoll.Printf("homes: mix: taking %s's history: %v", person, err)
		return http.StatusServiceUnavailable, "", saysVerlaufNicht
	}
	return http.StatusOK, "Übernommen: " + verlaufZahl(cfg, person) + ". Deine meistgehörten Bands sind schon angetippt. Schau kurz drüber und tippe auf „Fertig“.", ""
}

// verlaufZahl is „812 Lieder von 143 Bands“, "" without a history.
func verlaufZahl(cfg StartConfig, person string) string {
	ls, err := cfg.Mix.Verlauf(person)
	if err != nil {
		protokoll.Printf("homes: mix: reading %s's history: %v", person, err)
	}
	if len(ls) == 0 {
		return ""
	}
	l, b := mix.Verlaufen(ls)
	return zahlwort(l, "Lied", "Lieder") + " von " + zahlwort(b, "Band", "Bands")
}

func zahlwort(n int, eins, viele string) string {
	if n == 1 {
		return "1 " + eins
	}
	return strconv.Itoa(n) + " " + viele
}

// verlaufTeil is the fold on „Was magst du?“ that takes the history, or
// says what is kept of it.
func verlaufTeil(cfg StartConfig, person string) string {
	if z := verlaufZahl(cfg, person); z != "" {
		return `<div class=mf-verlauf data-teil=verlauf-da><p class=k>Aus YouTube Music zählt mit: ` + z + `.</p><form method=post action="` + mixBands +
			`" data-frage="Deinen YouTube-Music-Verlauf aus Homes löschen?"><input type=hidden name=tun value=vergessen><button class=leise data-laeuft="Löscht …">Löschen</button></form></div>`
	}
	return `<details class=mf-verlauf data-teil=verlauf><summary>Aus YouTube Music übernehmen</summary><p class=k>` + saysVerlaufWas + `</p>` +
		`<form method=post action="` + mixBands + `" id=mf-verlauf><input type=hidden name=tun value=verlauf><input type=hidden name=lieder>` +
		`<label class=knopf><span id=mf-verlauf-wort>Datei auswählen</span><input type=file accept=".zip,.json,application/zip,application/json" multiple></label><button hidden data-laeuft="Übernimmt …">Übernehmen</button></form>` +
		`<p id=mf-verlauf-sagt role=alert hidden></p></details>` + verlaufScript
}

// verlaufScript opens the export in the browser: a ZIP by its directory at
// the end (ZIP64 too), so only the history's bytes are read of however
// large a file; then it counts each song and sends the form.
const verlaufScript = `<script>(function(){
async function teil(f,a,n){return new DataView(await f.slice(a,a+n).arrayBuffer())}
function gross(v,p){return Number(v.getBigUint64(p,true))}
async function inhalt(f){
if(!/\.zip$/i.test(f.name)&&!/zip/.test(f.type))return [{name:f.name,text:function(){return f.text()}}];
var von=Math.max(0,f.size-65600),v=await teil(f,von,65600),i=v.byteLength-22;
while(i>=0&&v.getUint32(i,true)!==0x06054b50)i--;if(i<0)throw 'zip';
var n=v.getUint32(i+12,true),ab=v.getUint32(i+16,true);
if(ab===0xffffffff){var z=await teil(f,gross(v,i-12),56);n=gross(z,40);ab=gross(z,48)}
var d=await teil(f,ab,n),aus=[],p=0;
while(p+46<=d.byteLength&&d.getUint32(p,true)===0x02014b50){(function(){
var art=d.getUint16(p+10,true),lang=d.getUint32(p+20,true),roh=d.getUint32(p+24,true),nl=d.getUint16(p+28,true),xl=d.getUint16(p+30,true),wo=d.getUint32(p+42,true);
var name=new TextDecoder().decode(new Uint8Array(d.buffer,p+46,nl)),x=p+46+nl,ende=x+xl;
while(x+4<=ende){var y=x+4;if(d.getUint16(x,true)===1){if(roh===0xffffffff)y+=8;if(lang===0xffffffff){lang=gross(d,y);y+=8}if(wo===0xffffffff)wo=gross(d,y)}x+=4+d.getUint16(x+2,true)}
aus.push({name:name,text:async function(){var k=await teil(f,wo,30),s=wo+30+k.getUint16(26,true)+k.getUint16(28,true),b=f.slice(s,s+lang);
return new Response(art?b.stream().pipeThrough(new DecompressionStream('deflate-raw')):b).text()}});
p=ende+d.getUint16(p+32,true)})()}
return aus}
async function lesen(fs){var html=false,je=new Map(),da=false;
for(var f of fs)for(var e of await inhalt(f)){
if(/(verlauf|history)[^/]*\.html$/i.test(e.name))html=true;
if(!/\.json$/i.test(e.name)||(/\//.test(e.name)&&!/youtube/i.test(e.name)))continue;
var l;try{l=JSON.parse(await e.text())}catch(x){continue}if(!Array.isArray(l))continue;
l.forEach(function(o){if(!o||o.header!=='YouTube Music'||!o.title||!(o.subtitles&&o.subtitles[0]&&o.subtitles[0].name))return;da=true;
var t=String(o.title),k=String(o.subtitles[0].name),s=t+'\n'+k,m=je.get(s),z=Math.floor(Date.parse(o.time)/1000);if(!(z>0))z=0;
if(!m)je.set(s,m={Titel:t,Kanal:k,Mal:0,Zuletzt:0});m.Mal++;m.Zuletzt=Math.max(m.Zuletzt,z)})}
if(!da)throw html?'html':'leer';return Array.from(je.values())}
var sagt={html:'In dieser Datei steht dein Verlauf als Webseite (HTML). Homes braucht ihn als JSON: Stell das bei Google unter „Mehrere Formate“ beim Verlauf um und lade ihn noch einmal herunter.',
leer:'` + saysVerlaufLeer + `',zip:'Diese Zip-Datei ist nicht vollständig. Lade sie noch einmal herunter.'};
document.addEventListener('change',function(ev){var i=ev.target,f=document.getElementById('mf-verlauf');if(!f||i.type!=='file'||i.form!==f||!i.files.length)return;
var w=document.getElementById('mf-verlauf-wort'),s=document.getElementById('mf-verlauf-sagt');s.hidden=true;w.textContent='Liest …';i.disabled=true;
lesen(Array.from(i.files)).then(function(l){f.elements.lieder.value=JSON.stringify(l);f.requestSubmit(f.querySelector('button'))})
.catch(function(x){s.textContent=sagt[x]||'Die Datei ließ sich auf deinem Gerät nicht lesen. Lade sie noch einmal herunter und versuch es dann wieder.';s.hidden=false})
.finally(function(){w.textContent='Datei auswählen';i.disabled=false;i.value=''})})})()</script>`
