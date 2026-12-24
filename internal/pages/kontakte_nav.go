package pages

import (
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/texte"
)

// The Kontakte area's own selection (owner 2026-11-08: „keine Struktur,
// keinen Pfad“), under the Haushalt pills on every Kontakte page: the
// segments Haushalt · Meine · Familie, Meine only where it applies (meineDa),
// Familie with the module familie (ADR 0005 §2), none while Haushalt would stand alone; and below Kontakte the path back,
// Kontakte › Meine › Oma Hilde. What waits about a contact is on the
// contact (kontakt_offen.go), not in a segment of its own.

// kontakteHead is a Kontakte page's head: seg (a segment's path) marked;
// weg the path below Kontakte, labels and their links in turn, the page
// itself last.
func kontakteHead(r *http.Request, cfg StartConfig, title, seg string, weg ...string) *strings.Builder {
	b := familyHead(r, cfg, title)
	b.WriteString(kontakteNavStyle + pfadStyle + pruefenScript)
	meine, fam := meineDa(r, cfg), cfg.Familie != nil && r.Header.Get("Remote-User") != ""
	if meine || fam {
		b.WriteString(segmente("Kontakte", seg, segment{KontaktePath, texte.KontakteHaushalt, true}, segment{MeineKontaktePath, texte.KontakteMeine, meine}, segment{FamiliePath, texte.FamilieTitel, fam}))
	}
	if len(weg) > 0 {
		b.WriteString(`<nav class=pfad aria-label="` + wort(texte.KontaktePfad) + `"><a href=` + KontaktePath + `>` + html.EscapeString(texte.Von(r).Titel("kontakte")) + `</a>`)
		for i := 0; i+1 < len(weg); i += 2 {
			b.WriteString(` › <a href="` + html.EscapeString(weg[i+1]) + `">` + html.EscapeString(weg[i]) + `</a>`)
		}
		b.WriteString(" › <span>" + html.EscapeString(weg[len(weg)-1]) + "</span></nav>")
	}
	return b
}

// segment is one tab of an area: its page, its word, whether this person has it.
type segment struct {
	pfad string
	id   texte.ID
	da   bool
}

// segmente is an area's row of tabs, the one at cur marked.
func segmente(name, cur string, ss ...segment) string {
	var b strings.Builder
	b.WriteString(segmenteStyle + "<nav class=segmente aria-label=" + name + ">")
	for _, s := range ss {
		if s.da {
			b.WriteString("<a href=" + s.pfad + map[bool]string{true: " aria-current=page"}[s.pfad == cur] + ">" + wort(s.id) + "</a>")
		}
	}
	return b.String() + "</nav>"
}

// kontaktTeilen is „Kontakt teilen“ (owner 2026-12-23: in Kontakte, no tile): the app's own screen, so on an Android phone
// alone; without the app the phone lands on the app's setup page, never on nothing.
func kontaktTeilen(r *http.Request, cfg StartConfig) string {
	if r.Header.Get("Remote-User") == "" || !strings.Contains(r.UserAgent(), "Android") {
		return ""
	}
	ziel := inDerApp("austausch", publicBase(r, cfg)+einrichten.Seite(einrichten.Homes))
	return `<p class=wege><a class=knopf href="` + html.EscapeString(ziel) + `">` + wort("bereich.austausch") + `</a></p>`
}

// inDerApp opens the app's own screen schirm from a page on an Android phone; a phone whose app has none lands on sonst.
func inDerApp(schirm, sonst string) string {
	return "intent://" + schirm + "#Intent;scheme=" + app.Scheme + ";package=" + app.Paket + ";S.browser_fallback_url=" + url.QueryEscape(sonst) + ";end"
}

// wieDas is a page's explanation, folded away at its end.
func wieDas(saetze ...texte.ID) string {
	var b strings.Builder
	for _, s := range saetze {
		b.WriteString("<p class=k>" + wort(s) + "</p>")
	}
	return "<details class=wie><summary>" + wort(texte.KontakteWie) + "</summary>" + b.String() + "</details>"
}

// The segments are a row of words, the current underlined in the accent;
// they wrap at a phone's width rather than scroll. The path is small. A
// row's „Daten prüfen lassen“ is a quiet icon at its right end.
const kontakteNavStyle = `<style>.wege .knopf{display:inline-flex;align-items:center;min-height:44px;padding:0 18px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:600;text-decoration:none}.oben form.teilen{margin-top:10px}form.einladen{margin:12px 0 0}form.einladen button{max-width:100%;white-space:normal;text-align:center;line-height:1.3;padding:8px 16px}.wozu{display:block;margin-top:4px;color:var(--muted);font-size:.85em}.kontakte li:has(form.teilen){padding-right:56px}.kontakte li .anzahl{margin-left:6px}.kontakte li form.teilen{position:absolute;right:4px;top:0;bottom:0;align-items:center}.kontakte li form.teilen button{min-width:44px;padding:0;justify-content:center;display:inline-flex;align-items:center;background:none;color:var(--muted)}</style>`

const segmenteStyle = `<style>.segmente{display:flex;flex-wrap:wrap;gap:0 20px;margin:18px 0 0;border-bottom:1px solid var(--line)}
.segmente a{display:inline-flex;align-items:center;gap:2px;min-height:44px;margin-bottom:-1px;border-bottom:2px solid transparent;color:var(--muted);text-decoration:none;font-size:.95rem}
.segmente a[aria-current]{color:var(--ink);font-weight:600;border-color:var(--accent)}</style>`

const pfadStyle = `<style>.pfad{margin:6px 0 -20px;font-size:.85rem;color:var(--muted);overflow-wrap:anywhere}.pfad a{display:inline-flex;align-items:center;min-height:44px;color:var(--muted)}
.oben{display:flex;flex-wrap:wrap;gap:0 18px}.oben .weiter-in{margin-top:10px}.wie{margin:26px 0 0;color:var(--muted)}</style>`
