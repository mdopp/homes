package pages

import (
	"fmt"
	"html"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/texte"
)

// What a contact on the phone will say after a correction (owner 2026-11-30: „was in welchem Feld
// landet“): field by field as the phone's contact shows it, the family's words (artText), an
// unchanged value plain, a changed or new one marked, one taken away struck through; under it the
// name as the phone's list shows it (homes-android#311: „Vorname Nachname (Zusatz)“).

// feld is one line of the preview: its kind (artText), before and after.
type feld struct {
	art, vorher, nachher string
	neu                  bool // a value added beside the others (a group): „Kita (neu)“
}

// vorschauStyle is the preview's look, compact for a phone.
const vorschauStyle = `<style>.vorschau{display:grid;grid-template-columns:max-content 1fr;gap:2px 12px;margin:6px 0}.vorschau dt{color:var(--muted)}.vorschau dd{margin:0;overflow-wrap:anywhere}
.vorschau ins{text-decoration:none;font-weight:600;color:var(--accent);background:var(--accent-soft);border-radius:4px;padding:0 4px}.vorschau del{color:var(--muted)}.liste-name{margin:4px 0}</style>`

// vorschau is fs as the phone's contact will show them, and liste the name in its list ("" none).
func vorschau(r *http.Request, fs []feld, liste string) string {
	sp, esc := texte.Von(r), html.EscapeString
	var b strings.Builder
	b.WriteString(`<dl class=vorschau>`)
	for _, f := range fs {
		wert := `<span class=leer>—</span>`
		switch {
		case f.neu && f.nachher != "":
			wert = `<ins>` + esc(fmt.Sprintf(sp.T(texte.VorschauNeu), f.nachher)) + `</ins>`
		case f.vorher == f.nachher && f.nachher != "":
			wert = esc(f.nachher)
		case f.vorher != "" && f.nachher == "":
			wert = `<del>` + esc(f.vorher) + `</del>`
		case f.nachher != "":
			wert = `<ins>` + esc(f.nachher) + `</ins>`
		}
		b.WriteString(`<dt>` + esc(sp.T(artText[f.art])) + `</dt><dd>` + wert + `</dd>`)
	}
	b.WriteString(`</dl>`)
	if liste != "" {
		b.WriteString(`<p class="liste-name k">` + esc(fmt.Sprintf(sp.T(texte.VorschauListe), liste)) + `</p>`)
	}
	return b.String()
}

// listenName is the name the phone's list shows (homes-android#311): „Vorname Nachname (Zusatz)“.
func listenName(vorname, nachname, zusatz string) string {
	n := strings.Join(strings.Fields(vorname+" "+nachname), " ")
	if zusatz = strings.TrimSpace(zusatz); zusatz != "" && n != "" { // as the phone's (Kennen.anzeige): no name, no Zusatz
		return n + " (" + zusatz + ")"
	}
	return n
}

// aufraeumenFelder are v's fields before and after, as the preview shows them: the names, the
// Zusatz, each group added or taken away (owner 2026-11-30: only the change, never the groups she
// has), and the note a remark becomes.
func aufraeumenFelder(v kontaktantwort.Vorschlag) []feld {
	alt := kontaktantwort.FelderVon(v.Contact)
	if v.Given == "" && v.Family == "" { // a card of FN alone: the split is Homes', not a field the phone shows
		alt.Vorname, alt.Nachname = "", ""
	}
	fs := []feld{{art: "vorname", vorher: alt.Vorname, nachher: v.Vorname}, {art: "nachname", vorher: alt.Nachname, nachher: v.Nachname},
		{art: kontaktantwort.ArtZusatz, vorher: v.Suffix, nachher: v.Zusatz}}
	dazu, weg := v.GruppenAenderung()
	for _, g := range weg {
		fs = append(fs, feld{art: kontaktantwort.ArtGruppe, vorher: g})
	}
	for _, g := range dazu {
		fs = append(fs, feld{art: kontaktantwort.ArtGruppe, nachher: g, neu: true})
	}
	if v.Notiz != "" {
		fs = append(fs, feld{art: "notiz", nachher: v.Notiz})
	}
	return fs
}
