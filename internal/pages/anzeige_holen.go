package pages

import (
	"html"
	"net/http"

	"github.com/mdopp/homes/internal/texte"
)

// anzeigeSeite is /gast/display: where a new display's QR code leads a
// tablet that has no Homes yet (owner 2026-12-28: „Den Link kann ich da ja
// niemals eingeben“). It hands out the app and nothing else; the one-time
// code stays behind the address's #, for the app, which reads the same QR
// code afterwards. No invitation's token is ever this word.
const anzeigeSeite = "display"

func anzeigeHolen(w http.ResponseWriter, sp texte.Sprache, nonce string, cfg StartConfig) {
	t := func(id texte.ID) string { return html.EscapeString(sp.T(id)) }
	b := gastKopf(sp, nonce, sp.T("anzeige.holen"))
	b.WriteString(gastOben + "<h1>" + t("anzeige.holen") + "</h1><p>" + t("anzeige.holen.wozu") + `</p><p><a class=button href="` +
		html.EscapeString(cfg.AppVersion.Datei()) + `">` + t("gast.app.laden") + "</a></p><p>" + t("anzeige.holen.dann") + "</p>")
	writePage(w, http.StatusOK, b)
}
