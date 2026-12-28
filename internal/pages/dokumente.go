package pages

import (
	"net/http"
	"net/mail"
	"regexp"
	"strings"

	"github.com/mdopp/homes/internal/daheim"
)

// DokumentePath is the Dokumente page (haus#68); a document's own page is
// below it (cards.DocumentPages, Dokument).

// What the Dokumente page says (haus#68), in the family's words.
const (
	saysDocsLead     = "Briefe, Rechnungen, Verträge: alles, was aufgehoben werden soll, kommt ins Archiv des Hauses."
	saysMailHow      = "Die Anhänge werden abgelegt, der Betreff wird der Titel."
	saysUploadHow    = "Fotos und PDFs, bis 25 MB. Ohne Titel heißt es wie die Datei. Es gehört dir; die Familie sieht es, wenn es ein Haushaltsdokument ist."
	saysFiled        = "Liegt in Paperless und wird gerade gelesen (Texterkennung). Das dauert ein paar Minuten."
	saysFiledMany    = " Dokumente liegen in Paperless und werden gerade gelesen (Texterkennung). Das dauert ein paar Minuten."
	saysSeeFiled     = "Im Paperless ansehen"
	saysSeeNewest    = "Die neuesten in Paperless ansehen"
	saysPaperlessLAN = "Paperless öffnet sich nur zu Hause im WLAN; gerade bist du unterwegs. Ablegen geht hier auch von unterwegs."
	saysOnlyAtHome   = "Nur zu Hause im WLAN."
)

// MailAddress is an address from the config as a mailto takes it: one
// plain address (name@host), no display name, nothing a mailto would read
// as more (?, &, %); anything else is "" (no button rather than a wrong one).
func MailAddress(raw string) string {
	a, err := mail.ParseAddress(strings.TrimSpace(raw))
	if err != nil || a.Name != "" || strings.ContainsAny(a.Address, "?&%#/ \"<>") || strings.Count(a.Address, "@") != 1 {
		return ""
	}
	return a.Address
}

// paperless is Paperless as Dokumente hands over to it.
func (cfg StartConfig) paperless() App { return App{"Paperless", cfg.PaperlessPublicURL} }

// newestPath is Paperless's document list, the newest added first: what
// a family member looks for there (its list's sort and reverse
// parameters).
const newestPath = "/documents?sort=added&reverse=1"

// FiledPages is where a filed file's link goes: /dokumente/abgelegt/<mark>
// asks Paperless which document it became (Dokument, haus#68).
const FiledPages = "/dokumente/abgelegt/"

// markRE is the random part napi puts in a placed file's name,
// <stem>-<mark>.<ext>.
var markRE = regexp.MustCompile(`^[0-9a-f]{8}$`)

// paperlessOpens says the person can open Paperless from where they are.
func (cfg StartConfig) paperlessOpens(r *http.Request) bool {
	return cfg.paperless().Set() && (!cfg.PaperlessLANOnly || atHome(r))
}

// atHome says whether a link that opens at home only is shown as one. No
// address at all counts as at home: then it is shown, with the hint.
func atHome(r *http.Request) bool {
	return r.Header.Get("X-Forwarded-For") == "" || daheim.Zuhause(r)
}

const dokStyle = `<style>.lead{color:var(--muted)}.ablegen{margin:18px 0 0}.ablegen .vorne{margin:0;cursor:pointer;background:var(--accent-soft);color:var(--accent)}.ablegen .vorne input{position:absolute;width:1px;height:1px;opacity:0}.ablegen .danach{display:none}.ablegen:has(input[type=file]:valid) .danach{display:block}
.ablegen label[for]{display:block;font-size:.85rem;color:var(--muted);margin:12px 0 6px}.ablegen input[type=text]{width:100%}.ablegen button{margin:12px 0 0}.ablegen p.k{font-size:.85rem}
.weg{margin:22px 0 0;padding:14px;background:var(--card);border-radius:var(--radius-m)}.weg h2{margin:0;font-size:1rem}
.weg p.k{font-size:.85rem;margin:8px 0 0}.knopf{display:inline-flex;align-items:center;margin:12px 0 0;min-height:44px;padding:0 18px;border-radius:var(--radius-s);background:var(--accent-soft);color:var(--accent);font-weight:600;text-decoration:none}
.weg label{display:block;font-size:.85rem;color:var(--muted);margin:12px 0 6px}.weg input[type=text]{width:100%;font:inherit;color:var(--ink);background:var(--panel);border:1px solid var(--edge);border-radius:var(--radius-s);padding:0 14px;min-height:44px}
.weg input[type=file]{width:100%;font:inherit;color:var(--muted)}.weg button{margin:14px 0 0;width:100%}@media (min-width:36rem){.weg button{width:auto}}
.adresse{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:.9rem;color:var(--ink);overflow-wrap:anywhere}</style>`
