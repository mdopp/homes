package pages

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/json"
	"errors"
	"html"
	"io"
	"maps"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// An old e-reader becomes a display (owner 2026-12-30: „Wir müssen dann noch
// einen Weg finden, wie wir in Zukunft solche devices Flashen. Und ein Benutzer
// weiß dass es möglich ist“). /gast/kobo is the page for the computer it is
// plugged into: which make it is, the Wi-Fi, and the files put where they
// belong by the browser itself, or by hand. At home only, like all of /gast/;
// it holds no secret, and what is typed there never leaves the browser.
const (
	koboSeite = "kobo"
	koboDatei = "KoboRoot.tgz"
	koboOrt   = "usr/local/homes/"
)

// lesegeraet is a make somebody may have in a drawer. The phone and the page
// for the computer show the same list; a make is Geht once it was tried on a
// real one.
type lesegeraet struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Woran string `json:"woran"` // how to tell it
	Geht  bool   `json:"geht,omitempty"`
	Wort  string `json:"wort"`           // „Geht“ or „Noch nicht“, seen before anything is chosen (owner 2026-12-30)
	Satz  string `json:"satz,omitempty"` // why not
	Teil  string `json:"-"`              // the end of its .kobo/version, by which the page checks it
	Stand string `json:"-"`              // Kobo's own software it was tried with
}

func lesegeraete(sp texte.Sprache) []lesegeraet {
	nein := sp.T("leser.nein")
	alle := []lesegeraet{
		{ID: "kobo-touch", Name: "Kobo Touch", Woran: sp.T("leser.touch"), Geht: true, Teil: "310", Stand: "4.38"},
		{ID: "kobo-touch-c", Name: "Kobo Touch N905C", Woran: sp.T("leser.touch-c"), Satz: nein},
		{ID: "kobo", Name: sp.T("leser.kobo"), Woran: "Clara, Libra, Aura, Glo, Mini …", Satz: nein},
		{ID: "anderer", Name: sp.T("leser.anderer"), Woran: "Kindle, Tolino, PocketBook …", Satz: nein},
	}
	for i := range alle {
		alle[i].Wort = sp.T("leser.noch")
		if alle[i].Geht {
			alle[i].Wort = sp.T("leser.geht")
		}
	}
	return alle
}

// Wurzel are the files beside the Kobo's program, name to content, from the
// tar the Containerfile makes of kobo/wurzel; nil without one.
func Wurzel(r io.Reader) (map[string][]byte, error) {
	out := map[string][]byte{}
	for t := tar.NewReader(r); ; {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		if out[path.Clean(h.Name)], err = io.ReadAll(t); err != nil {
			return nil, err
		}
	}
}

// packen writes what the Kobo unpacks over itself, as kobo/bauen.sh does: the
// program, what starts it, and where its Homes is.
func (p *Programm) packen(w io.Writer, server string) error {
	z, err := gzip.NewReader(bytes.NewReader(p.Gz))
	if err != nil {
		return err
	}
	kobo, err := io.ReadAll(z)
	if err != nil {
		return err
	}
	g := gzip.NewWriter(w)
	t := tar.NewWriter(g)
	da := map[string]bool{".": true}
	var ordner func(string) error
	ordner = func(o string) error {
		if da[o] {
			return nil
		}
		da[o] = true
		return errors.Join(ordner(path.Dir(o)), t.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: "./" + o + "/", Mode: 0o755, ModTime: p.Vom, Format: tar.FormatGNU}))
	}
	datei := func(name string, was []byte) error {
		mode := int64(0o644)
		if strings.HasPrefix(name, koboOrt) && path.Ext(name) == "" {
			mode = 0o755
		}
		if err := errors.Join(ordner(path.Dir(name)), t.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "./" + name, Mode: mode, Size: int64(len(was)), ModTime: p.Vom, Format: tar.FormatGNU})); err != nil {
			return err
		}
		_, err := t.Write(was)
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(p.Wurzel)) {
		if err := datei(name, p.Wurzel[name]); err != nil {
			return err
		}
	}
	return errors.Join(datei(koboOrt+"kobo", kobo), datei(koboOrt+"server.txt", []byte(server+"\n")), t.Close(), g.Close())
}

// koboDazu answers /gast/kobo and the file it copies.
func koboDazu(w http.ResponseWriter, r *http.Request, sp texte.Sprache, nonce, rest string, cfg StartConfig) {
	if rest == koboDatei {
		var b bytes.Buffer
		if err := cfg.Programm.packen(&b, cmp.Or(cfg.PublicURL, "https://"+r.Host)); err != nil {
			protokoll.Printf("homes: kobo: %v", err)
			http.Error(w, sp.T("gast.nicht"), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream") // gzip a browser would unpack on its way
		w.Header().Set("Content-Disposition", `attachment; filename="`+koboDatei+`"`)
		http.ServeContent(w, r, koboDatei, time.Time{}, bytes.NewReader(b.Bytes()))
		return
	}
	t := func(id texte.ID) string { return html.EscapeString(sp.T(id)) }
	b := gastKopf(sp, nonce, sp.T("kobo.titel"))
	b.WriteString(koboStil + gastOben + "<h1>" + t("kobo.titel") + "</h1><p>" + t("kobo.wozu") + "</p><h2>1. " + t("kobo.welcher") + "</h2><div class=leser>")
	var pruefen []map[string]string
	for _, l := range lesegeraete(sp) {
		b.WriteString(`<label><input type=radio name=leser value="` + l.ID + `" data-nein="` + html.EscapeString(l.Satz) + `"><span class=was><b>` + html.EscapeString(l.Name) + "</b><br><small>" + html.EscapeString(l.Woran) + "</small></span><span class=" + map[bool]string{true: "geht", false: "noch"}[l.Geht] + ">" + html.EscapeString(l.Wort) + "</span></label>")
		if l.Geht {
			pruefen = append(pruefen, map[string]string{"id": l.ID, "teil": l.Teil, "stand": l.Stand})
		}
	}
	b.WriteString("</div><p id=nein role=status hidden></p><div id=dann hidden><h2>2. " + t("kobo.wlan") + "</h2><p>" + t("kobo.wlan.was") + `</p><p><label>` + t("kobo.wlan.name") + ` <input id=netz autocomplete=off autocapitalize=off spellcheck=false maxlength=32></label></p><p><label>` +
		t("kobo.wlan.wort") + ` <input id=wort type=password autocomplete=off maxlength=63></label></p><h2>3. ` + t("kobo.kopieren") + "</h2><p>" + t("kobo.kopieren.was") + `</p><p><button id=los type=button>` + t("kobo.waehlen") +
		`</button></p><p id=stand role=status aria-live=polite></p><details id=hand><summary>` + t("kobo.hand") + "</summary><ol><li><a href=\"" + GastPrefix + koboSeite + "/" + koboDatei + `" download>` + t("kobo.hand.programm") + "</a> " + t("kobo.hand.programm.wohin") +
		`</li><li><a id=wlan href="#" download="wlan.txt">` + t("kobo.hand.wlan") + "</a> " + t("kobo.hand.wlan.wohin") + "</li></ol></details><h2>4. " + t("kobo.fertig") + "</h2><p>" + t("kobo.fertig.was") + "</p></div>")
	worte := map[string]any{"geht": pruefen, "datei": GastPrefix + koboSeite + "/" + koboDatei}
	for _, id := range []texte.ID{"kann-nicht", "moment", "kein-kobo", "falscher", "ging-nicht", "da", "alt", "netz-kurz"} {
		worte[string(id)] = sp.T("kobo.sagt." + id)
	}
	j, _ := json.Marshal(worte) // escapes < and >, so it ends no script
	b.WriteString(`<script nonce="` + nonce + `">const W=` + string(j) + ";" + koboSkript + "</script>")
	writePage(w, http.StatusOK, b)
}

const koboStil = `<style>.leser .was{flex:1}.leser .geht{color:var(--ok);font-weight:600}.leser .noch{color:var(--muted)}.leser label{display:flex;gap:12px;align-items:center;padding:10px 0;min-height:44px}.leser input{width:22px;height:22px;flex:none}#dann input{display:block;width:100%;max-width:24rem;margin-top:6px}#hand li{margin:10px 0}#hand summary{min-height:44px;display:flex;align-items:center}h2{margin-top:32px}</style>`

const koboSkript = `(()=>{
const g=i=>document.getElementById(i),sagt=(w,x)=>{g('stand').textContent=w.replace('{x}',x||'')};
let wahl=null;
document.querySelectorAll('[name=leser]').forEach(r=>r.addEventListener('change',()=>{
 wahl=W.geht.find(x=>x.id===r.value)||null;
 g('dann').hidden=!wahl;g('nein').hidden=!!wahl;g('nein').textContent=r.dataset.nein;
}));
const wlan=()=>{const n=g('netz').value.trim(),w=g('wort').value;
 if(!n&&!w)return '';
 if(!n||w.length<8){sagt(W['netz-kurz']);return null}
 return n+'\n'+w+'\n'};
g('wlan').addEventListener('click',e=>{const t=wlan();
 if(!t){e.preventDefault();sagt(W['netz-kurz']);return}
 const u=URL.createObjectURL(new Blob([t],{type:'text/plain'}));g('wlan').href=u;setTimeout(()=>URL.revokeObjectURL(u),60000)});
const kann='showDirectoryPicker' in window;
if(!kann){g('los').hidden=true;g('hand').open=true;sagt(W['kann-nicht'])}
const legen=async(o,name,was)=>{const f=await o.getFileHandle(name,{create:true}),s=await f.createWritable();
 await s.write(was);await s.close();
 if((await f.getFile()).size!==was.size)throw new Error('size')};
g('los').addEventListener('click',async()=>{
 const netz=wlan();if(netz===null)return;
 let o;try{o=await showDirectoryPicker({id:'kobo',mode:'readwrite'})}catch(e){if(e.name!=='AbortError'){sagt(W['ging-nicht']);g('hand').open=true}return}
 g('los').disabled=true;sagt(W.moment);
 try{
  let k,v;try{k=await o.getDirectoryHandle('.kobo');v=(await(await(await k.getFileHandle('version')).getFile()).text()).trim().split(',')}catch(e){sagt(W['kein-kobo']);return}
  if(!v[v.length-1].endsWith(wahl.teil)){sagt(W.falscher);return}
  const a=await fetch(W.datei);if(!a.ok)throw new Error(a.status);
  const p=await a.blob();
  await legen(k,'KoboRoot.tgz',p);
  if(netz)await legen(o,'wlan.txt',new Blob([netz])); // last: nothing else can fail and leave it there
  const s=v[2]||'';
  sagt(W.da+(s.startsWith(wahl.stand+'.')?'':' '+W.alt),s);
  g('wort').value='';
 }catch(e){sagt(W['ging-nicht']);g('hand').open=true}finally{g('los').disabled=false}
});
})()`

// neue says whether a new Kobo can be set up from here.
func (p *Programm) neue() bool { return p != nil && len(p.Wurzel) > 0 }

// geraetSeite serves the two words that stand where a guest's token does, and
// their pages: a tablet's and a Kobo's. False when it is neither.
func geraetSeite(w http.ResponseWriter, r *http.Request, sp texte.Sprache, nonce, token, rest string, cfg StartConfig) bool {
	switch {
	case token == anzeigeSeite && rest == "":
		anzeigeHolen(w, sp, nonce, cfg)
	case token == koboSeite && (rest == "" || rest == koboDatei) && cfg.Programm.neue():
		koboDazu(w, r, sp, nonce, rest, cfg)
	default:
		return false
	}
	return true
}
