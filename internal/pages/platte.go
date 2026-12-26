package pages

import (
	"context"
	"errors"
	"html"
	"net/http"
	"strconv"

	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/platte"
)

// Platte erfassen (owner 2026-10-25): 1–4 photos of a record — the back
// with its barcode, the front, the label, the spine — and Homes finds the
// pressing on Discogs; the owner confirms, and it goes into the collection.
// The phone reads the barcode itself (the browser's BarcodeDetector) and
// makes the photos small before they go; the box's model reads the rest
// (catalogue number, label, artist, title) only when there is no barcode.
// Nothing is added without "Das ist sie".
const (
	PlattePath     = "/platte"
	PlatteBildPath = "/platte/bild"

	saysPlatteHow = "Fotos der Platte: die Rückseite mit dem Barcode zuerst, dazu Vorderseite, Etikett oder Rücken. Homes sucht die Pressung bei Discogs; du bestätigst, dann kommt sie in deine Sammlung."
)

// Platte is the page and its POSTs: tun=suchen (foto…, barcode,
// katalognummer), tun=hinzufuegen (release, kuenstler, titel).
func Platte(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Discogs == nil {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/start", "Zur Startseite"}.write(w, r, cfg)
			return
		}
		rg, connected := cfg.Discogs.For(r.Header.Get("Remote-User"))
		if r.URL.Path == PlatteBildPath {
			if !connected {
				http.NotFound(w, r)
				return
			}
			platteBild(w, r, rg)
			return
		}
		if r.URL.Path != PlattePath {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/start", "Zur Startseite"}.write(w, r, cfg)
			return
		}
		if r.Method != http.MethodPost {
			if showOnly(w, r, "Platte erfassen") {
				writePlatte(w, r, cfg, "", nil)
			}
			return
		}
		if !connected {
			http.Error(w, saysDiscogsFirst, http.StatusConflict)
			return
		}
		if platteNein(w, platte.Formular(w, r)) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), platte.Frist)
		defer cancel()
		switch r.FormValue("tun") {
		case "suchen":
			platteSuchen(ctx, w, r, cfg, rg)
		case "hinzufuegen":
			platteHinzu(ctx, w, r, cfg, rg)
		default:
			http.Error(w, "Das geht hier nicht.", http.StatusBadRequest)
		}
	}
}

// platteSuchen shows what was read and Discogs's best releases to confirm.
func platteSuchen(ctx context.Context, w http.ResponseWriter, r *http.Request, cfg StartConfig, rg *discogs.Regal) {
	g, err := cfg.erfassen().Suchen(ctx, rg, r)
	if platteNein(w, err) {
		return
	}
	writePlatte(w, r, cfg, "", &g)
}

// platteHinzu adds the confirmed release and says what came of it.
func platteHinzu(ctx context.Context, w http.ResponseWriter, r *http.Request, cfg StartConfig, rg *discogs.Regal) {
	id, _ := strconv.Atoi(r.FormValue("release"))
	said, err := cfg.erfassen().Hinzufuegen(ctx, rg, id, r.FormValue("kuenstler"), r.FormValue("titel"))
	if platteNein(w, err) {
		return
	}
	writePlatte(w, r, cfg, said, nil)
}

func (cfg StartConfig) erfassen() platte.Erfassen {
	return platte.Erfassen{Modell: cfg.Judge, Wuensche: cfg.Wuensche}
}

// platteNein answers a refusal with its sentence; true when there was one.
func platteNein(w http.ResponseWriter, err error) bool {
	n := (*platte.Nein)(nil)
	if errors.As(err, &n) {
		http.Error(w, n.Satz, n.Code)
	}
	return err != nil
}

// platteBild is a release's cover through Homes: the phone never asks
// Discogs itself.
func platteBild(w http.ResponseWriter, r *http.Request, rg *discogs.Regal) {
	if showOnly(w, r, "Das Bild") {
		platte.Bild(w, r, rg)
	}
}

const platteStyle = `<style>.karte form.platte-form{display:block}.platte-form .knopf{margin:4px 0 0}.platte-form label{display:block;font-size:.85rem;color:var(--muted);margin:12px 0 6px}
.platte-form input[type=text]{width:100%;min-height:48px;font:inherit;color:var(--ink);background:var(--card);border:1px solid var(--edge);border-radius:var(--radius-s);padding:0 14px}
.platte-form .knopf{position:relative;display:inline-flex;align-items:center;min-height:48px;padding:0 20px;border-radius:var(--radius-s);background:var(--accent);color:var(--card);font-weight:600;cursor:pointer}
.platte-form .knopf input{position:absolute;inset:0;opacity:0;cursor:pointer}.platte-form button{margin:16px 0 0;min-height:48px}
.treffer{list-style:none;margin:12px 0 0;padding:0;display:grid;gap:10px}.treffer li{display:flex;gap:12px;align-items:flex-start;padding:12px;border:1px solid var(--edge);border-radius:var(--radius-m);background:var(--card)}
.treffer img{width:72px;height:72px;border-radius:var(--radius-s);object-fit:cover;flex:none;background:var(--line)}.treffer .was{flex:1;min-width:0;overflow-wrap:anywhere}.treffer b{display:block}
.treffer small{display:block;color:var(--muted)}.treffer .grund{display:inline-block;margin:4px 0;padding:2px 10px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-size:.8rem;font-weight:600}
.treffer form{margin:8px 0 0}.treffer button{min-height:44px}</style>`

// writePlatte is the page: what was just done, what the photos said, the
// releases to choose from, and the form for the (next) record.
func writePlatte(w http.ResponseWriter, r *http.Request, cfg StartConfig, said string, g *platte.Gefunden) {
	h := discogs.Hinweise{}
	b := familyHead(r, cfg, "Platte erfassen")
	b.WriteString(platteStyle + "<h1>Platte erfassen</h1><p class=k>" + html.EscapeString(saysPlatteHow) + "</p>")
	if _, ok := cfg.Discogs.For(r.Header.Get("Remote-User")); !ok {
		b.WriteString("<div class=\"achtung selbst\" role=status><p>" + html.EscapeString(saysDiscogsFirst) + "</p></div><p class=wege><a class=knopf href=" + DiscogsPath + ">Discogs verbinden</a></p>")
		writePage(w, http.StatusOK, b)
		return
	}
	b.WriteString(gesagt(said, ""))
	if g != nil {
		h = g.Hinweise
		for _, n := range g.Notizen {
			b.WriteString("<div class=\"achtung selbst\" role=status><p>" + html.EscapeString(n) + "</p></div>")
		}
		b.WriteString(`<section class=karte aria-labelledby=k-treffer><h2 id=k-treffer>Ist es eine davon?</h2>`)
		if g.Gelesen != "" {
			b.WriteString("<p class=k>Gelesen: " + html.EscapeString(g.Gelesen) + "</p>")
		}
		if len(g.Treffer) == 0 {
			b.WriteString("<p class=k>" + platte.SagtKeine + "</p>")
		}
		b.WriteString("<ul class=treffer>")
		for _, t := range g.Treffer {
			id := strconv.Itoa(t.Release)
			b.WriteString(`<li><img src="` + PlatteBildPath + `?r=` + id + `" alt="" loading=lazy><div class=was><b>` + html.EscapeString(t.Name) + `</b>` +
				`<small>` + html.EscapeString(t.Text) + `</small><span class=grund>` + html.EscapeString(t.Grund) + `</span>` +
				`<form method=post action=` + PlattePath + ` enctype=multipart/form-data><input type=hidden name=tun value=hinzufuegen><input type=hidden name=release value=` + id + `>` +
				`<input type=hidden name=kuenstler value="` + html.EscapeString(t.Kuenstler) + `"><input type=hidden name=titel value="` + html.EscapeString(t.Titel) + `">` +
				`<button data-laeuft="Trägt ein …">Das ist sie</button></form></div></li>`)
		}
		b.WriteString("</ul></section>")
	}
	b.WriteString(`<section class=karte aria-labelledby=k-erfassen><h2 id=k-erfassen>` + map[bool]string{true: "Nächste Platte", false: "Fotos"}[said != ""] + `</h2>` +
		`<form class=platte-form method=post action=` + PlattePath + ` enctype=multipart/form-data><input type=hidden name=tun value=suchen>` +
		`<label class=knopf>Fotos machen<input type=file id=platte-fotos name=foto accept="image/*" capture=environment multiple></label>` +
		`<p id=platte-gewaehlt class=k role=status></p>` +
		`<label for=barcode>Barcode (liest das Handy selbst vom Foto der Rückseite)</label><input type=text id=barcode name=barcode inputmode=numeric autocomplete=off value="` + html.EscapeString(h.Barcode) + `">` +
		`<label for=katalognummer>Katalognummer, wenn es keinen Barcode gibt</label><input type=text id=katalognummer name=katalognummer autocomplete=off placeholder="z. B. PB 011" value="` + html.EscapeString(h.Katalognummer) + `">` +
		`<button data-laeuft="Sucht die Platte … (bis zu einer Minute)">Platte suchen</button></form></section>`)
	b.WriteString(platteScript)
	writePage(w, http.StatusOK, b)
}

// platteScript makes each chosen photo small (1600 px, JPEG) before it
// goes, and reads a barcode from it with the browser's BarcodeDetector
// when the phone has one; it says what it has.
const platteScript = `<script>(function(){var i=document.getElementById('platte-fotos');if(!i||i.dataset.an)return;i.dataset.an=1;
var out=document.getElementById('platte-gewaehlt'),bc=document.getElementById('barcode'),form=i.form;
var det=('BarcodeDetector' in window)?new BarcodeDetector({formats:['ean_13','ean_8','upc_a','upc_e']}):null;
function lies(src){return det?det.detect(src).then(function(c){return c.length?c[0].rawValue:''},function(){return ''}):Promise.resolve('')}
i.addEventListener('change',function(){var fs=Array.prototype.slice.call(i.files,0,4);if(!fs.length)return;out.textContent='Bereitet '+fs.length+' Foto(s) vor …';
Promise.all(fs.map(function(f){return createImageBitmap(f).then(function(bm){var s=Math.min(1,1600/Math.max(bm.width,bm.height));
var c=document.createElement('canvas');c.width=Math.round(bm.width*s);c.height=Math.round(bm.height*s);c.getContext('2d').drawImage(bm,0,0,c.width,c.height);
return lies(bm).then(function(v){return v||lies(c)}).then(function(v){if(v&&!bc.value)bc.value=v;
return new Promise(function(ok){c.toBlob(function(b){ok(new File([b],f.name.replace(/\.[^.]*$/,'')+'.jpg',{type:'image/jpeg'}))},'image/jpeg',0.85)})})}).catch(function(){return f})}))
.then(function(small){try{var dt=new DataTransfer();small.forEach(function(f){dt.items.add(f)});i.files=dt.files}catch(e){}
out.textContent=small.length+' Foto(s) bereit. '+(bc.value?'Barcode '+bc.value+' gelesen.':(det?'Auf den Fotos hat das Handy keinen Barcode gefunden; Homes liest sie selbst.':'Dieses Handy liest keinen Barcode selbst; Homes liest die Fotos.'));
if(form.requestSubmit)form.requestSubmit(form.querySelector('button'));else form.submit()})})})()</script>`
