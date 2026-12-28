package pages

import (
	"html"
	"net/http"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/warten"
)

// The app's alone (owner 2026-12-27: „Alles auf dem Handy. Alles Android.“):
// these areas have no web page any more, only the app's screen. Their
// addresses stay, as messages, notes and tags carry them: a phone with the
// app opens the screen (its App Links), a browser lands on InDerApp, which
// leads there or to the app's download.
const (
	DokumentePath       = "/dokumente"
	ZuordnenPath        = DokumentePath + "/zuordnen"
	EinkaufPath         = "/einkauf"
	RezeptePath         = "/rezepte"
	MixPath             = "/musik-fuer-dich"
	KontakteGruppenPath = KontaktePath + "/gruppen"
	DieselbePath        = KontaktePath + "/dieselbe"
	WerIstWerPath       = KontaktePath + "/wer-ist-wer"
	TelefonbuchPath     = KontaktePath + "/telefonbuch"
	AufraeumenPath      = MeineKontaktePath + "/aufraeumen"
	FamiliePath         = "/familie"
	HoerenSehenPath     = "/hoeren-sehen"
)

// nurApp are the areas' addresses without a page: no tile and no row of the web's leads there.
var nurApp = []string{"/raeume", "/energie", "/notizen", EinkaufPath, RezeptePath, DokumentePath, MixPath, KontaktePath, FamiliePath, HoerenSehenPath, warten.Pfad}

// InDerApp is what a browser finds at one of these addresses: one
// sentence and the way into the app; name is the module it belongs to
// ("" the core's), which says so itself while it is off.
func InDerApp(cfg StartConfig, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if m, da := cfg.Module.Eins(name); da && !m.An() {
			modulAus(w, r, cfg, name, r.URL.Path)
			return
		}
		cfg.Gesichter.Merke(r.Header.Get("Remote-User"), r.Header.Get("Remote-Email")) // as Start
		sp := texte.Von(r)
		titel := sp.T(texte.ID(bereichAn(r.URL.Path).Wort))
		b := familyHead(r, cfg, titel)
		laden := app.Quelle + "/releases/latest/download/app-release.apk"
		b.WriteString(`<style>a.knopf{display:inline-flex;align-items:center;min-height:48px;padding:0 20px;border-radius:var(--radius-s);background:var(--accent-soft);color:var(--accent-deep);font-weight:600;text-decoration:none}</style>` +
			"<h1>" + html.EscapeString(titel) + "</h1><p>" + html.EscapeString(sp.T("in-der-app.satz")) + "</p>" +
			`<p><a class=knopf href="` + html.EscapeString(inDerApp("seite"+r.URL.RequestURI(), laden)) + `">` + html.EscapeString(sp.T("in-der-app.oeffnen")) + `</a></p>` +
			`<p class=ruhig><a href="` + html.EscapeString(laden) + `">` + html.EscapeString(sp.T("in-der-app.laden")) + `</a></p>`)
		if r.URL.Path == DokumentePath && cfg.Laib != nil { // the scanner's setup and the separator sheets stay a page
			b.WriteString(`<p class=ruhig><a href=` + ScannenPath + `>` + html.EscapeString(sp.T("in-der-app.scanner")) + `</a></p>`)
		}
		writePage(w, http.StatusOK, b)
	}
}
