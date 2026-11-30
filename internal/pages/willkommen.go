package pages

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/qr"
	"github.com/mdopp/homes/internal/texte"
)

// The Willkommen page (haus#56): where a new person lands after the first
// login. Since onboarding 2026-11-30 (owner: „gerne eine Anleitung, aber auch
// gerne so, dass sie keine braucht“) a guided first run, one step at a
// time: the Homes app on the phone, its pairing, what Homes holds, done —
// and then one task as „Als Nächstes“, the rest folded under „Mehr“. A step
// Homes knows is done (the phone paired) is skipped.
const (
	willkommenPath = "/willkommen"
	welcomeCookie  = "homes_willkommen"
)

// The steps, in their order; ?schritt= names one.
const (
	schrittApp     = "app"
	schrittKoppeln = "koppeln"
	schrittFinden  = "finden"
	schrittFertig  = "fertig"
)

type schritt struct {
	name     string
	erledigt bool
}

// willkommenSchritte are the person's steps: the app's two while Homes has
// the app's task (a box with an address), both done once a phone is paired.
func willkommenSchritte(a einrichten.Aufgabe, mitApp bool) []schritt {
	var s []schritt
	if mitApp {
		s = append(s, schritt{schrittApp, a.Erledigt != nil}, schritt{schrittKoppeln, a.Erledigt != nil})
	}
	return append(s, schritt{schrittFinden, false}, schritt{schrittFertig, false})
}

// offenAuf is what the page is open on: the Android phone the app is for,
// an iPhone (no app: the home-screen link), or a computer (the QR code).
func offenAuf(r *http.Request) string {
	ua := r.Header.Get("User-Agent")
	switch {
	case strings.Contains(ua, "Android"):
		return "android"
	case strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad"):
		return "iphone"
	}
	return "computer"
}

// Willkommen is the welcome page. It shows, it changes nothing; it notes
// in a cookie that this device has seen it, so Start sends there only once.
// ?stand=1 answers whether a phone is paired now (the pairing step asks).
func Willkommen(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !showOnly(w, r, "Die Willkommensseite") {
			return
		}
		user, sp := r.Header.Get("Remote-User"), texte.Von(r)
		fetch(r, func(ctx context.Context) { cfg.Einrichtung.Pruefen(ctx, user) })
		a, mitApp := cfg.Einrichtung.Eine(user, einrichten.Homes)
		if r.URL.Query().Get("stand") != "" {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			fmt.Fprintf(w, `{"gekoppelt":%t}`, a.Erledigt != nil)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: welcomeCookie, Value: "gesehen", Path: "/", MaxAge: 5 * 365 * 24 * 3600, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
		steps := willkommenSchritte(a, mitApp)
		i := welcherSchritt(steps, r.URL.Query().Get("schritt"))
		b := familyHead(r, cfg, "Willkommen", "")
		name := user
		if first := strings.Fields(r.Header.Get("Remote-Name")); len(first) > 0 {
			name = first[0]
		}
		esc := html.EscapeString
		b.WriteString(willkommenStyle + "<h1>" + esc(strings.TrimSpace(fmt.Sprintf(sp.T(texte.Hallo), name))) + "</h1>")
		if user != "" {
			b.WriteString("<p class=k>" + esc(sp.T(texte.Benutzername)) + ` <span class=adresse>` + esc(user) + "</span></p>")
		}
		b.WriteString(fortschritt(sp, steps, i))
		b.WriteString(`<section class="karte schritt" id=schritt-` + steps[i].name + `><h2>` + esc(sp.T(texte.ID("willkommen."+steps[i].name))) + `</h2>`)
		if steps[i].erledigt {
			b.WriteString(`<p class=erledigt>✓ ` + esc(sp.T("willkommen.schon")) + `</p>`)
		}
		switch steps[i].name {
		case schrittApp:
			b.WriteString(schrittAppHTML(r, a.Einrichtung.Store, a.Einrichtung.Web))
		case schrittKoppeln:
			b.WriteString(schrittKoppelnHTML(r, a.Einrichtung.Web))
		case schrittFinden:
			b.WriteString(schrittFindenHTML(r, cfg))
		default:
			b.WriteString(schrittFertigHTML(r, cfg))
		}
		b.WriteString(weiterHTML(sp, steps, i))
		b.WriteString(`</p></section>` + willkommenScript)
		writePage(w, http.StatusOK, b)
	}
}

// welcherSchritt is the step asked for by name, else the first not done.
func welcherSchritt(steps []schritt, name string) int {
	i := 0
	for i < len(steps)-1 && steps[i].erledigt {
		i++
	}
	for j, s := range steps {
		if s.name == name {
			i = j
		}
	}
	return i
}

// fortschritt is „Schritt 2 von 4“ and a bar per step: done, now, to come.
func fortschritt(sp texte.Sprache, steps []schritt, i int) string {
	b := `<p class=fortschritt>` + html.EscapeString(fmt.Sprintf(sp.T("willkommen.schritt"), i+1, len(steps))) + `</p><ol class=punkte aria-hidden=true>`
	for j, s := range steps {
		cls := map[bool]string{true: "war"}[s.erledigt || j < i]
		if j == i {
			cls = "jetzt"
		}
		b += `<li class="` + cls + `"></li>`
	}
	return b + `</ol>`
}

// weiterHTML is the way on (the next step not done; after the last, the
// start page) and back to the step before.
func weiterHTML(sp texte.Sprache, steps []schritt, i int) string {
	weiter, wort := "/start", sp.T(texte.ZurStartseite)
	for j := i + 1; j < len(steps); j++ {
		if !steps[j].erledigt {
			weiter, wort = willkommenPath+"?schritt="+steps[j].name, sp.T(texte.ID("willkommen.weiter."+steps[i].name))
			break
		}
	}
	b := `<p class=wege><a class="knopf haupt" id=weiter href="` + weiter + `">` + html.EscapeString(wort) + `</a>`
	if i > 0 {
		b += ` <a href="` + willkommenPath + `?schritt=` + steps[i-1].name + `">` + html.EscapeString(sp.T("willkommen.zurueck")) + `</a>`
	}
	return b
}

// schrittAppHTML is „Homes aufs Handy“: on Android the download and the
// three questions Android asks, each a line with its picture; on an
// iPhone the home-screen link; on a computer a QR code of the download.
func schrittAppHTML(r *http.Request, store, web string) string {
	sp, esc := texte.Von(r), html.EscapeString
	adresse := `<span class=adresse>` + esc(strings.TrimPrefix(web, "https://")) + `</span>`
	switch offenAuf(r) {
	case "iphone":
		return `<p>` + strings.Replace(esc(sp.T("schritt.homes-iphone")), "{adresse}", adresse, 1) + `</p>`
	case "computer":
		svg := ""
		if c, err := qr.Encode(store); err == nil {
			svg = `<div class=qr>` + c.SVG(sp.T("willkommen.qr")) + `</div>`
		}
		return `<p>` + esc(sp.T("willkommen.app.computer")) + `</p>` + svg + `<p class=k>` + esc(sp.T("willkommen.app.danach")) + `</p>`
	}
	var b strings.Builder
	b.WriteString(`<p><a class="knopf haupt gross" href="` + esc(store) + `" data-laeuft="` + esc(sp.T("willkommen.laedt")) + `">` + esc(sp.T(texte.Laden)) + `</a></p>` +
		`<p>` + esc(sp.T("willkommen.app.oeffnen")) + `</p><ol class=fragen>`)
	bilder := []string{ // what Android shows, drawn small: the tap is the accent
		`<span class=bild><span>Chrome</span><span class=tipp>` + esc(sp.T("willkommen.app.einstellungen")) + `</span></span>`,
		`<span class=bild><span>` + esc(sp.T("willkommen.app.quelle")) + `</span><span class=kipp></span></span>`,
		`<span class=bild><span>Homes</span><span class=tipp>` + esc(sp.T("willkommen.app.installieren")) + `</span></span>`,
	}
	for k, bild := range bilder {
		b.WriteString(`<li>` + bild + `<span>` + esc(sp.T(texte.ID("willkommen.app."+strconv.Itoa(k+1)))) + `</span></li>`)
	}
	return b.String() + `</ol>`
}

// schrittKoppelnHTML is „Handy koppeln“: on Android one tap opens the app
// with Homes' address filled in (cloud.dopp.homes://koppeln, the app asks
// before it goes there); the taps that follow; elsewhere the address to type.
// The page asks Homes every few seconds whether the phone is paired and says so.
func schrittKoppelnHTML(r *http.Request, web string) string {
	sp, esc := texte.Von(r), html.EscapeString
	adresse := `<span class=adresse>` + esc(strings.TrimPrefix(web, "https://")) + `</span>`
	var b strings.Builder
	erst := strings.Replace(esc(sp.T("willkommen.koppeln.tippen")), "{adresse}", adresse, 1)
	if offenAuf(r) == "android" {
		link := "intent://koppeln?server=" + url.QueryEscape(web) + "#Intent;scheme=" + app.Scheme + ";package=" + app.Paket +
			";S.browser_fallback_url=" + url.QueryEscape(web+willkommenPath+"?schritt="+schrittApp) + ";end"
		b.WriteString(`<p><a class="knopf haupt gross" href="` + esc(link) + `" data-laeuft="` + esc(sp.T("willkommen.oeffnet")) + `">` + esc(sp.T("willkommen.koppeln.knopf")) + `</a></p>`)
		erst = esc(sp.T("willkommen.koppeln.1"))
	}
	b.WriteString(`<ol class=fragen><li><span>` + erst + `</span></li>`)
	for _, k := range []string{"2", "3", "4"} {
		b.WriteString(`<li><span>` + esc(sp.T(texte.ID("willkommen.koppeln."+k))) + `</span></li>`)
	}
	b.WriteString(`</ol>`)
	if offenAuf(r) == "android" {
		b.WriteString(`<p class=k>` + strings.Replace(esc(sp.T("willkommen.koppeln.selbst")), "{adresse}", adresse, 1) + `</p>`)
	}
	if isAdmin(r) { // Box → Geräte is the admins' (pair.go)
		b.WriteString(`<p class=k>` + esc(sp.T("willkommen.koppeln.admin")) + `</p>`)
	}
	return b.String() + `<p class=erledigt id=gekoppelt role=status hidden>✓ ` + esc(sp.T("willkommen.gekoppelt")) + `</p>`
}

// schrittFindenHTML is „Was du hier findest“: at most three of the areas
// this box has, each a tile with one sentence.
func schrittFindenHTML(r *http.Request, cfg StartConfig) string {
	sp, esc := texte.Von(r), html.EscapeString
	var b strings.Builder
	b.WriteString(`<ul class=finden>`)
	for _, t := range [][2]string{{"geraete", "/raeume"}, {"kalender", "/kalender"}, {"energie", "/energie"}} {
		if cfg.Module != nil && cfg.Module.An(t[0]) {
			b.WriteString(`<li><a href="` + t[1] + `"><b>` + esc(sp.T(texte.ID("willkommen.finden."+t[0]))) + `</b><span>` + esc(sp.T(texte.ID("willkommen.finden."+t[0]+".satz"))) + `</span></a></li>`)
		}
	}
	return b.String() + `</ul><p class=k>` + esc(sp.T("willkommen.finden.stern")) + `</p>`
}

// schrittFertigHTML is „Fertig“: the person's next open task as „Als
// Nächstes“, the others folded under „Mehr“ (never all at once).
func schrittFertigHTML(r *http.Request, cfg StartConfig) string {
	sp, esc := texte.Von(r), html.EscapeString
	var open []aufgabe
	for _, a := range offen(einrichtung(r, cfg)) {
		if a.modul != einrichten.Homes {
			open = append(open, a)
		}
	}
	if len(open) == 0 {
		return `<p>` + esc(sp.T(texte.AllesFertig)) + `</p>`
	}
	b := &strings.Builder{}
	b.WriteString(`<p>` + esc(sp.T("willkommen.fertig.satz")) + `</p><h3>` + esc(sp.T("willkommen.naechstes")) + `</h3><p class=naechstes><a href="` + esc(open[0].ziel()) + `"><b>` +
		esc(open[0].titel) + `</b><span>` + esc(open[0].sagt()) + `</span></a></p>`)
	if len(open) > 1 {
		b.WriteString(`<details class=spaeter><summary>` + esc(fmt.Sprintf(sp.T("willkommen.mehr"), len(open)-1)) + `</summary><ul>`)
		for _, a := range open[1:] {
			b.WriteString(`<li><a href="` + esc(a.ziel()) + `">` + esc(a.titel) + `</a></li>`)
		}
		b.WriteString(`</ul></details>`)
	}
	return b.String()
}

const willkommenStyle = `<style>.fortschritt{margin:16px 0 4px;color:var(--muted);font-size:.9rem}.punkte{display:flex;gap:6px;list-style:none;margin:0 0 12px;padding:0}
.punkte li{flex:1;height:6px;border-radius:3px;background:var(--line)}.punkte li.war{background:var(--accent-soft)}.punkte li.jetzt{background:var(--accent)}
.schritt p,.schritt ol,.schritt ul{margin:10px 0 0}.adresse{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;overflow-wrap:anywhere}
.schritt .knopf{display:inline-flex;align-items:center;justify-content:center;min-height:44px;padding:0 18px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:600;text-decoration:none}
.schritt .knopf.haupt{background:var(--accent);color:var(--accent-ink)}.schritt .knopf.gross{width:100%;min-height:56px;font-size:1.1rem}.schritt .wege{display:flex;flex-wrap:wrap;align-items:center;gap:8px 20px;margin-top:20px}
.fragen{list-style:none;padding:0;counter-reset:f}.fragen li{counter-increment:f;display:flex;gap:12px;align-items:center;padding:10px 0;border-top:1px solid var(--line)}.fragen li:first-child{border-top:0}
.fragen li>span:last-child::before{content:counter(f) ". ";font-weight:600}.bild{flex:none;display:flex;flex-direction:column;gap:4px;width:116px;padding:6px;border-radius:8px;border:1px solid var(--edge);background:var(--panel);font-size:.7rem;color:var(--muted)}
.bild .tipp{align-self:flex-end;white-space:nowrap;padding:2px 6px;border-radius:999px;background:var(--accent);color:var(--accent-ink);font-weight:600}.bild .kipp{align-self:flex-end;width:26px;height:14px;border-radius:7px;background:var(--accent)}
.qr{max-width:240px;margin:12px auto 0}.qr svg{display:block;width:100%;height:auto;border-radius:8px}.erledigt{color:var(--ok);font-weight:600}
.finden{list-style:none;padding:0;display:grid;gap:8px}.finden a,.naechstes a{display:flex;flex-direction:column;gap:2px;padding:12px 14px;border-radius:14px;background:var(--panel);color:var(--ink);text-decoration:none;border:1px solid var(--edge)}
.finden span,.naechstes span{color:var(--muted);font-size:.9rem}.schritt h3{margin:16px 0 0;font-size:1rem}.spaeter summary{min-height:44px;display:flex;align-items:center;color:var(--accent);cursor:pointer}.spaeter li{padding:6px 0}</style>`

// willkommenScript: a link that starts a download or opens the app says so
// on itself for a few seconds; on the pairing step Homes is asked every
// three seconds whether the phone is paired, and the page says it is.
const willkommenScript = `<script>document.querySelectorAll('a[data-laeuft]').forEach(function(a){a.addEventListener('click',function(){var t=a.textContent;a.textContent=a.getAttribute('data-laeuft');setTimeout(function(){a.textContent=t},5000)})});
(function(){var g=document.getElementById('gekoppelt');if(!g)return;var t=setInterval(function(){if(document.hidden)return;fetch('/willkommen?stand=1',{cache:'no-store'}).then(function(r){return r.json()}).then(function(j){if(j.gekoppelt){g.hidden=false;clearInterval(t)}}).catch(function(){})},3000)})()</script>`

// firstVisit is Start sending a person to the Willkommen page the first
// time this device opens Homes (haus#56).
func firstVisit(w http.ResponseWriter, r *http.Request, cfg StartConfig) bool {
	if !cfg.Welcome || r.Header.Get("Remote-User") == "" || r.URL.RawQuery != "" {
		return false
	}
	if _, err := r.Cookie(welcomeCookie); err == nil {
		return false
	}
	http.Redirect(w, r, willkommenPath, http.StatusSeeOther)
	return true
}
