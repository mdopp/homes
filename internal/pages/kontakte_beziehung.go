package pages

import (
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/mdopp/homes/internal/texte"
)

// A contact's „Beziehungen“ (owner 2026-11-09), for the key's owner: shown
// as the phone books say them, each a line. They are changed in one place,
// the person's archive (owner 2026-11-29, decision 6): „Im Archiv ändern ›“
// opens that person there. The questions „Wie steht X zu Y?“ live there too
// (archiv#27, ADR 0002).

const beziehungStyle = `<style>.bzeile{list-style:none;margin:0;padding:0}.bzeile li{display:flex;gap:10px;padding:8px 0;border-bottom:1px solid var(--edge)}.bzeile li:last-child{border-bottom:0}.bzeile span{flex:1 1 auto;min-width:0;overflow-wrap:anywhere}.bzeile .k{flex:0 1 auto;text-align:right}</style>`

// netzDa: the viewer is the key's owner and there is a net.
func netzDa(r *http.Request, cfg StartConfig) bool { return cfg.Netz != nil && privatEigen(r, cfg) }

// archivDa: the viewer has an archive Homes can link to.
func archivDa(r *http.Request, cfg StartConfig) bool {
	return cfg.ArchivURL != "" && cfg.Archive[r.Header.Get("Remote-User")]
}

// netzImArchiv is the one way to the contact net, which lives in the
// person's archive (ADR 0002; owner 2026-11-11): „Dein Netzwerk im Archiv ›“
// to the workplace's „Steht nahe“, on Kontakte and a contact's page, for
// whom has an archive. A closed vault is the archive's to ask for.
func netzImArchiv(r *http.Request, cfg StartConfig) string {
	if !archivDa(r, cfg) {
		return ""
	}
	return `<p class="weiter-in netz-archiv"><style>.netz-archiv a::after{content:none}</style><a href="` + html.EscapeString(cfg.ArchivURL+"/tresor?tab=nahe") + `">` + wort(texte.NetzImArchiv) + "</a></p>"
}

// netzBeziehungen is „Beziehungen“ on a contact's page, for the key's
// owner: one line per relation, the other and the word, and „Im Archiv
// ändern ›“ to this person in the viewer's archive.
func netzBeziehungen(r *http.Request, cfg StartConfig, buch, uid string) string {
	if !netzDa(r, cfg) {
		return ""
	}
	id := cfg.Netz.Von(buch + "/" + uid)
	bs := cfg.Netz.Beziehungen(id)
	if len(bs) == 0 {
		return ""
	}
	esc, b := html.EscapeString, strings.Builder{}
	b.WriteString(beziehungStyle + "<h2>" + wort(texte.NetzBeziehungen) + "</h2><ul class=bzeile>")
	for _, z := range bs {
		b.WriteString("<li><span>" + esc(z.Mit.Name) + "</span><span class=k>" + esc(z.Wie) + "</span></li>")
	}
	b.WriteString("</ul>")
	if archivDa(r, cfg) {
		b.WriteString(`<p class=weiter-in><a href="` + esc(cfg.ArchivURL+"/tresor/umfeld?mitte="+url.QueryEscape(id)) + `">` + wort(texte.NetzImArchivAen) + "</a></p>")
	}
	return b.String()
}
