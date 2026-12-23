package pages

import (
	"encoding/json"
	"strings"
)

// sprechenScript is Sprechen's one script (haus#63; owner 2026-12-06: as
// simple as the app), on /sprechen right after its form and on Start
// after the tiles when the Sprechen tile can listen. Without it the form
// is a plain post and the tile a link, and both still work.
//
// Sending: the sentence shows at once, marked „wird gesendet …“, and the
// field is empty at once; once Homes says it arrived the mark goes and
// „… denkt nach“ runs with the seconds, then the reply in pieces, and at
// the end the exchange as a reload would show it (Markdown, the choices as
// buttons). What never arrived keeps its bubble, says why, offers
// „Nochmal senden“, and only then puts the text back into the field. A
// reply that grows keeps a reader at the page's end there, and leaves one
// who scrolled up where he is.
//
// One round button: the arrow with text, the microphone on an empty field,
// the stop square while it records. The microphone records in the browser
// (Web Audio, no browser speech service), makes a 16 kHz mono WAV and
// sends it to Homes (HoerenPath), which asks the box's speech-to-text; the
// words then go like typed ones. At most 30 s. On Start a tap on the tile
// listens at once, the tile says „Hört zu … 0:03“ and shows the stop
// square, a second tap sends; the reply appears under the tiles. The first
// time the tile's line says how („Tippen, sprechen, noch einmal tippen.“).
// Its words are not lines the page shows (Counted leaves scripts out).
var sprechenScript = strings.NewReplacer("HOEREN", jsString(HoerenPath), "STOPP", jsString(stoppSVG), "MIKRO", jsString(mikroSVG), "STUMM", jsString(saysDown(""))).Replace(sprechenScriptSrc)

// The round button's pictures while it records and while it listens.
const (
	stoppSVG = `<rect x="7" y="7" width="10" height="10" rx="2"/>`
	mikroSVG = `<rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5.5 11a6.5 6.5 0 0 0 13 0M12 17.5V21"/>`
)

const sprechenScriptSrc = `<script>(function(){
var me=document.currentScript;
if(!window.fetch||!window.TextDecoder||!window.JSON||!me)return;
var f=me.previousElementSibling&&me.previousElementSibling.matches('form.sprechen')?me.previousElementSibling:null,tile=f?null:document.querySelector('a[data-hoeren]'),host=f||tile;
if(!host)return;
var wer=host.getAttribute('data-wer'),denktWort=host.getAttribute('data-denkt'),stumm=wer+STUMM;
var i=f&&f.elements.nachricht,send=f&&f.querySelector('.senden'),mic=f&&f.querySelector('.mikro'),note=f&&f.querySelector('.hinweis');
var laeuft=false,rec=null;
function el(tag,cls,text){var e=document.createElement(tag);if(cls)e.className=cls;if(text!=null)e.textContent=text;return e}
function say(t){if(note)note.textContent=t||''}
function unten(){var d=document.documentElement;return window.innerHeight+window.scrollY>=d.scrollHeight-80}
function halten(fn){var u=unten();fn();if(u)window.scrollTo(0,document.documentElement.scrollHeight)}
function knopf(){if(!f)return;var leer=!i.value.trim();if(mic&&!mic.dataset.aus){mic.hidden=!(rec||leer);send.hidden=!mic.hidden}send.disabled=laeuft;if(mic)mic.disabled=laeuft&&!rec}
function weg(n){if(n&&n.parentNode)n.parentNode.removeChild(n)}
function ask(text,ort){
 var sec=el('section','gespraech');sec.setAttribute('aria-label','Gespräch');sec.setAttribute('aria-live','polite');
 var q=el('p','frage');q.appendChild(el('span','wer','Du'));q.appendChild(document.createTextNode(text));
 var mark=el('small','mark','wird gesendet …');q.appendChild(mark);sec.appendChild(q);
 ort(sec);
 var olds=document.querySelectorAll('.gespraech');for(var k=0;k<olds.length;k++)if(olds[k]!==sec)weg(olds[k]);
 if(sec.scrollIntoView)sec.scrollIntoView({block:'nearest'});
 laeuft=true;knopf();
 var ctl=window.AbortController?new AbortController():null,sent=false,done=false,ans=null,para=null,wait=null,prog=null,tick=0;
 var guard=setTimeout(function(){if(!sent&&ctl)ctl.abort()},20000);
 function denkt(){wait=el('p','denkt');var secs=el('span','sek','');wait.appendChild(el('span','laeuft'));wait.appendChild(document.createTextNode(denktWort+' '));wait.appendChild(secs);sec.appendChild(wait);prog=el('div','fortschritt');sec.appendChild(prog);
  var t0=Date.now();tick=setInterval(function(){var s=Math.round((Date.now()-t0)/1000);secs.textContent=s>=3?s+' s':''},1000)}
 function event(raw){raw.split('\n').forEach(function(l){
  if(l.indexOf('data:')!==0)return;var j;try{j=JSON.parse(l.slice(5))}catch(e){return}
  if(j.angekommen&&!sent){sent=true;clearTimeout(guard);weg(mark);denkt()}
  if(j.stueck)halten(function(){if(!ans){ans=el('div','antwort');ans.appendChild(el('span','wer',wer));para=el('p');ans.appendChild(para);sec.insertBefore(ans,wait)}para.textContent+=j.stueck});
  if(j.schritt&&prog)halten(function(){schritt(prog,j.schritt)});
  if(j.fertig)halten(function(){done=true;var box=document.createElement('div');box.innerHTML=j.fertig;var n=box.firstElementChild;if(n){n.setAttribute('aria-live','polite');sec.parentNode.replaceChild(n,sec);sec=n}});
 })}
 fetch('/sprechen',{method:'POST',credentials:'same-origin',signal:ctl?ctl.signal:undefined,headers:{'Accept':'text/event-stream','Content-Type':'application/x-www-form-urlencoded;charset=UTF-8'},body:'nachricht='+encodeURIComponent(text)})
 .then(function(r){
  if(!r.ok||!r.body||!r.body.getReader)throw new Error('kein Strom');
  var rd=r.body.getReader(),dec=new TextDecoder(),buf='';
  function pump(){return rd.read().then(function(x){
   if(x.done)return;buf+=dec.decode(x.value,{stream:true});
   for(var k=buf.indexOf('\n\n');k>=0;k=buf.indexOf('\n\n')){event(buf.slice(0,k));buf=buf.slice(k+2)}
   return pump()})}
  return pump()})
 .catch(function(){})
 .then(function(){
  clearTimeout(guard);clearInterval(tick);laeuft=false;
  if(!sent){
   mark.textContent='nicht gesendet';mark.className='mark nein';
   sec.appendChild(el('p','keine',navigator.onLine===false?'Nicht gesendet: dieses Gerät ist gerade offline. Deine Nachricht ist noch hier.':'Nicht gesendet: Homes hat nicht geantwortet. Deine Nachricht ist noch hier.'));
   var again=el('button','nochmal','Nochmal senden');again.type='button';
   again.addEventListener('click',function(){if(i&&i.value===text)i.value='';knopf();ask(text,function(n){sec.parentNode.replaceChild(n,sec)})});
   var p=el('p','nochmal-zeile');p.appendChild(again);sec.appendChild(p);
   if(i&&!i.value.trim())i.value=text;
  }else if(!done){weg(wait);weg(prog);sec.appendChild(el('p','keine',stumm))}
  knopf();
 })
}
// schritt shows the turn's step now and its count, the steps before it
// folded away, and once it runs long, that it may be left.
function schritt(prog,s){prog.textContent='';
 prog.appendChild(el('p','jetzt',s.jetzt+(s.schritt>0?' · Schritt '+s.schritt:'')));
 if(s.zuletzt&&s.zuletzt.length){var d=el('details','zuletzt');d.appendChild(el('summary',null,'Letzte Schritte'));var ol=el('ol');s.zuletzt.forEach(function(x){ol.appendChild(el('li',null,x))});d.appendChild(ol);prog.appendChild(d)}
 if(s.lang)prog.appendChild(el('p','lang',s.lang))}
var AC=window.AudioContext||window.webkitAudioContext,kannHoeren=!!(AC&&navigator.mediaDevices&&navigator.mediaDevices.getUserMedia);
var fail='Die Spracherkennung antwortet gerade nicht. Tippe deine Frage lieber ein.';
function wav(parts,len,rate){
 var R=16000,ratio=rate/R,n=Math.floor(len/ratio),all=new Float32Array(len),o=0;
 parts.forEach(function(p){all.set(p,o);o+=p.length});
 var v=new DataView(new ArrayBuffer(44+n*2));
 function s(off,str){for(var k=0;k<str.length;k++)v.setUint8(off+k,str.charCodeAt(k))}
 s(0,'RIFF');v.setUint32(4,36+n*2,true);s(8,'WAVE');s(12,'fmt ');v.setUint32(16,16,true);v.setUint16(20,1,true);v.setUint16(22,1,true);
 v.setUint32(24,R,true);v.setUint32(28,R*2,true);v.setUint16(32,2,true);v.setUint16(34,16,true);s(36,'data');v.setUint32(40,n*2,true);
 for(var k=0;k<n;k++){var a=Math.floor(k*ratio),b=Math.min(len,Math.floor((k+1)*ratio)),sum=0;for(var m=a;m<b;m++)sum+=all[m];
  var x=b>a?sum/(b-a):(all[a]||0);x=Math.max(-1,Math.min(1,x));v.setInt16(44+k*2,x<0?x*32768:x*32767,true)}
 return new Blob([v.buffer],{type:'audio/wav'})}
function zeit(s){return 'Hört zu … '+Math.floor(s/60)+':'+('0'+s%60).slice(-2)}
// aufnehmen: listens until rec() or 30 s; an(sekunden) while it runs, then fertig(text) or fehler(satz).
function aufnehmen(an,fertig,fehler){
 navigator.mediaDevices.getUserMedia({audio:{channelCount:1,echoCancellation:true,noiseSuppression:true}}).then(function(st){
  var ac=new AC(),src=ac.createMediaStreamSource(st),pr=ac.createScriptProcessor(4096,1,1),parts=[],len=0,t0=Date.now(),uhr;
  if(ac.resume)ac.resume();
  pr.onaudioprocess=function(e){var d=e.inputBuffer.getChannelData(0);parts.push(new Float32Array(d));len+=d.length};
  src.connect(pr);pr.connect(ac.destination);
  an(0);uhr=setInterval(function(){an(Math.floor((Date.now()-t0)/1000))},1000);
  var timer=setTimeout(function(){if(rec)rec()},30000);
  rec=function(){
   clearTimeout(timer);clearInterval(uhr);rec=null;
   st.getTracks().forEach(function(t){t.stop()});pr.disconnect();src.disconnect();var rate=ac.sampleRate;if(ac.close)ac.close();
   if(len<rate*0.3){fehler('Das war zu kurz. Tippe, sprich, und tippe dann noch einmal.');return}
   an(-1);
   fetch(HOEREN,{method:'POST',credentials:'same-origin',headers:{'Content-Type':'audio/wav'},body:wav(parts,len,rate)})
   .then(function(r){return r.json()})
   .then(function(j){if(j&&j.ok&&j.text)fertig(j.text);else fehler((j&&j.says)||fail)})
   .catch(function(){fehler(fail)})};
 }).catch(function(){fehler('Das Mikrofon ist nicht freigegeben. Erlaube es im Browser für diese Seite, oder tippe deine Frage ein.')});
}
document.addEventListener('click',function(e){
 var b=e.target&&e.target.closest&&e.target.closest('form.wahl button');if(!b)return;
 e.preventDefault();if(laeuft)return;var sec=b.closest('.gespraech'),text=b.value;weg(b.form);
 ask(text,function(n){sec.parentNode.insertBefore(n,sec.nextSibling)});
});
if(f){
 var nachForm=function(n){me.parentNode.insertBefore(n,me.nextSibling)};
 f.addEventListener('submit',function(e){
  var text=i.value.trim();if(!text||laeuft){e.preventDefault();return}
  e.preventDefault();i.value='';knopf();ask(text,nachForm);
 });
 i.addEventListener('input',knopf);
 if(!mic||!kannHoeren){if(mic)mic.dataset.aus='1';knopf();return}
 var mikroBild=mic.querySelector('svg');
 function zurueck(){mic.setAttribute('aria-pressed','false');mic.classList.remove('an');mikroBild.innerHTML=MIKRO;mic.setAttribute('aria-label','Sprechen statt tippen');knopf()}
 mic.addEventListener('click',function(){
  if(rec){rec();return}
  aufnehmen(function(s){
   if(s<0){zurueck();say('Wird in Text verwandelt …');laeuft=true;knopf();return}
   if(s===0){mic.setAttribute('aria-pressed','true');mic.classList.add('an');mikroBild.innerHTML=STOPP;mic.setAttribute('aria-label','Aufnahme beenden und senden');knopf()}
   say(zeit(s)+' – zum Senden noch einmal tippen.')
  },function(text){laeuft=false;say('');i.value=text;if(f.requestSubmit)f.requestSubmit();else{i.value='';knopf();ask(text,nachForm)}},
  function(satz){laeuft=false;zurueck();say(satz)});
 });
 knopf();
 return;
}
// Start: the tile listens in place.
if(!kannHoeren)return;
var zeile=tile.querySelector('small'),bild=tile.querySelector('svg'),wort=zeile?zeile.textContent:'',vorher=bild?bild.innerHTML:'',ort=tile.closest('section,header')||tile;
var gesehen=true;try{gesehen=!!localStorage.getItem('homes.sprechen.tippen')}catch(e){}
tile.setAttribute('role','button');
if(!gesehen&&zeile)zeile.textContent='Tippen, sprechen, noch einmal tippen.';
function line(t){if(zeile)zeile.textContent=t}
function still(){tile.classList.remove('an');tile.removeAttribute('aria-pressed');if(bild)bild.innerHTML=vorher;line(wort)}
function unterDenKacheln(n){ort.parentNode.insertBefore(n,ort.nextSibling)}
function hinweis(satz){var sec=el('section','gespraech');var p=el('p','keine',satz+' ');var a=el('a',null,'Lieber tippen');a.href='/sprechen';p.appendChild(a);sec.appendChild(p);
 var olds=document.querySelectorAll('.gespraech');for(var k=0;k<olds.length;k++)weg(olds[k]);unterDenKacheln(sec)}
tile.addEventListener('click',function(e){
 e.preventDefault();
 if(rec){rec();return}
 if(laeuft)return;
 try{localStorage.setItem('homes.sprechen.tippen','1')}catch(x){}
 aufnehmen(function(s){
  if(s<0){line('Wird in Text verwandelt …');laeuft=true;return}
  if(s===0){tile.classList.add('an');tile.setAttribute('aria-pressed','true');if(bild)bild.innerHTML=STOPP}
  line(zeit(s))
 },function(text){laeuft=false;still();ask(text,unterDenKacheln)},function(satz){laeuft=false;still();hinweis(satz)});
});
})();</script>`

// jsString is s as a script's string literal.
func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
