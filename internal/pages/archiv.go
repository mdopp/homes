package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/plugin"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// The archive card (homes ADR 0005 §2, §3, §7, §8): the person's own
// archive, published and live. Closed, it says what the archive offers,
// each „nur wenn das Archiv offen ist“, what it did for her (the signed
// report, „Was dein Archiv für dich getan hat“, with „seit dem letzten
// Mal“ against the counts she saw here last) and what works without it,
// with one button „Archiv öffnen“, which comes back here. Open, „offen
// bis 23:40 · schließen“ and the live parts: Steht nahe and Lange nichts
// gehört, the number of suggestions waiting in Wer ist wer? and Fürs
// Telefonbuch. Live parts are asked for the viewer's own instance only,
// shown, and never kept (no-store, no file, no log line with a name).
// Homes knows the archive by its contract (a plugin with a report), not
// by name. On Meine Daten the card without the live parts.
const (
	ArchivPath     = MeineDatenPath + "/archiv"
	ArchivLivePath = ArchivPath + "/live"
)

const archivStyle = `<style>.archiv ul{margin:6px 0 10px;padding-left:20px}.archiv li{margin:4px 0}.archiv h3{margin:14px 0 4px;font-size:.95rem}.archiv .k{color:var(--muted)}.archiv form{margin:12px 0 0}</style>`

// archivPlugin is the viewer's archive as kept (frisch: asked now).
func archivPlugin(r *http.Request, cfg StartConfig, frisch bool) (plugin.Stand, bool) {
	me := r.Header.Get("Remote-User")
	ss := cfg.Plugins.Gemerkt(me)
	if frisch {
		fetch(r, func(ctx context.Context) { ss = cfg.Plugins.Lesen(ctx, me) })
	}
	for _, s := range ss {
		if s.Neu != nil && cfg.Archive[me] {
			return s, true
		}
	}
	return plugin.Stand{}, false
}

// tausend is n with thousands' dots: 252.105.
func tausend(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

// archivKarte is the card; live: with the place for the live parts.
func archivKarte(r *http.Request, cfg StartConfig, s plugin.Stand, live bool) string {
	now, loc := cfg.clock()
	neu, alt := s.Berichte()
	jetzt, namen := map[string]int{}, archivNamen(r, cfg)
	var b strings.Builder
	b.WriteString(`<section class="karte archiv" id=archiv-karte><h2>` + esc(s.Name) + `</h2>`)
	if neu.Offen && neu.OffenBis != nil {
		fmt.Fprintf(&b, `<p>Offen bis %s · <a href="%s">schließen</a></p>`, neu.OffenBis.In(loc).Format("15:04"), esc(cfg.ArchivURL+"/tresor"))
	} else {
		b.WriteString(`<p class=k>Abgeschlossen · Stand: ` + esc(wann(neu.Stand, now, loc)) + `</p>`)
	}
	var zeilen []string
	for i, z := range append(neu.Zeilen, alt...) {
		if archivNennt(z.Text, namen) {
			continue // a row that names one of her contacts is refused (ADR 0005 §3)
		}
		t := esc(z.Text)
		if z.Zahl != nil {
			t, jetzt[z.ID] = "<b>"+tausend(*z.Zahl)+"</b> "+t, *z.Zahl
		} else {
			t += " vom " + esc(z.Datum[8:10]+"."+z.Datum[5:7]+".")
		}
		if i >= len(neu.Zeilen) {
			t += ` <span class=k>Stand: ` + esc(dayWord(z.Stand, now, loc)) + `</span>`
		}
		zeilen = append(zeilen, t)
	}
	vorher := cfg.Plugins.Gesehen(s.Plugin, r.Header.Get("Remote-User"), jetzt)
	for i, z := range append(neu.Zeilen, alt...) {
		if d := jetzt[z.ID] - vorher[z.ID]; vorher != nil && z.Zahl != nil && d > 0 && i < len(zeilen) {
			zeilen[i] += ` <span class=k>+` + tausend(d) + ` seit dem letzten Mal</span>`
		}
	}
	if len(zeilen) > 0 {
		b.WriteString(`<h3>Was dein Archiv für dich getan hat</h3><ul><li>` + strings.Join(zeilen, "</li><li>") + `</li></ul>`)
	}
	switch {
	case neu.Offen && live:
		b.WriteString(nachladen(ArchivLivePath, `<p class=k>Archiv wird gefragt …</p>`, `<p>Dein Archiv antwortet nicht. Lade die Seite gleich noch einmal.</p>`))
	case neu.Offen:
		b.WriteString(`<p><a href="` + ArchivPath + `">Was jetzt geht ›</a></p>`)
	default:
		warten := ""
		if n := jetzt["vorschlaege"]; n > 0 {
			warten = fmt.Sprintf(" · %d warten", n)
		}
		b.WriteString(`<h3>Nur wenn das Archiv offen ist</h3><ul><li>Nachrichten durchsuchen</li><li>Vorschläge aus Nachrichten` + warten +
			`</li><li>Steht nahe und Lange nichts gehört</li><li>Vorschläge fürs Telefonbuch</li></ul><p class=k>Jedes davon nur, wenn das Archiv offen ist.</p>`)
		fmt.Fprintf(&b, `<form method=get action="%s"><input type=hidden name=zurueck value="%s"><button data-laeuft="Öffnet dein Archiv …">Archiv öffnen</button></form>`,
			esc(cfg.ArchivURL+"/tresor"), esc(strings.TrimRight(cfg.PublicURL, "/")+ArchivPath))
	}
	b.WriteString(`<h3>Geht immer, auch ohne Archiv</h3><p><a href="` + FamiliePath + `">Familie</a> · <a href="` + WerIstWerPath + `">Wer ist wer?</a> · <a href="` + fehltPfad + `">Kontakte aufräumen</a></p></section>`)
	return b.String()
}

// archivNamen are the names on the viewer's own phone contacts, which no row may say.
func archivNamen(r *http.Request, cfg StartConfig) (out []string) {
	if cfg.Contacts == nil {
		return nil
	}
	fetch(r, func(ctx context.Context) {
		cs, _ := kontaktantwort.Eigene(ctx, cfg.Contacts, r.Header.Get("Remote-User"))
		for _, c := range cs {
			out = append(out, c.Name)
		}
	})
	return out
}

func archivNennt(text string, namen []string) bool {
	for _, n := range namen {
		for _, w := range strings.Fields(n) {
			if len([]rune(w)) >= 3 && strings.Contains(strings.ToLower(text), strings.ToLower(w)) {
				return true
			}
		}
	}
	return false
}

// Archiv is the card's own page and its live part.
func Archiv(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !showOnly(w, r, "Dein Archiv") {
			return
		}
		w.Header().Set("Cache-Control", "no-store") // live parts are never kept, not even by the browser
		if r.URL.Path == ArchivLivePath {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(archivLive(r, cfg)))
			return
		}
		s, ok := archivPlugin(r, cfg, true)
		b := familyHead(r, cfg, "Dein Archiv")
		b.WriteString(archivStyle + `<h1>Dein Archiv</h1>`)
		if !ok {
			b.WriteString(`<p>Du hast hier kein Archiv, oder es hat noch nicht geantwortet.</p><p><a href="` + MeineDatenPath + `">Zurück zu Meine Daten</a></p>`)
		} else {
			b.WriteString(archivKarte(r, cfg, s, true))
		}
		writePage(w, http.StatusOK, b)
	}
}

// archivLive is what the open archive shows here now, or why not.
func archivLive(r *http.Request, cfg StartConfig) string {
	me := r.Header.Get("Remote-User")
	var nahe, bez, tel []plugin.Vorschlag
	var err error
	fetch(r, func(ctx context.Context) { nahe, err = cfg.Plugins.Vorschlaege(ctx, me, "naehe") },
		func(ctx context.Context) { bez, _ = cfg.Plugins.Vorschlaege(ctx, me, "beziehung") },
		func(ctx context.Context) { tel, _ = cfg.Plugins.Vorschlaege(ctx, me, "telefonbuch") })
	switch {
	case errors.Is(err, plugin.ErrZu):
		return `<p>Das Archiv ist noch zu, oder du hast ihm nicht erlaubt, Vorschläge in Homes zu zeigen. Öffne es und erlaube „Vorschläge in Homes zeigen“, dann siehst du sie hier.</p>`
	case err != nil:
		protokoll.Printf("homes: archive live for %s: %v", me, err) // the error, never a row
		return `<p>Dein Archiv antwortet nicht. Lade die Seite gleich noch einmal; hilft das nicht, öffne das Archiv selbst.</p>`
	}
	var b strings.Builder
	var nah, still []string
	for _, v := range nahe {
		if v.Zuletzt != "" {
			still = append(still, esc(v.X.Name)+` <span class=k>`+esc(v.Zuletzt)+`</span>`)
		} else if len(nah) < 12 {
			nah = append(nah, esc(v.X.Name)+` <span class=k>`+esc(v.Stufe)+`</span>`)
		}
	}
	for _, l := range []struct {
		titel string
		xs    []string
	}{{"Steht dir nahe", nah}, {"Lange nichts gehört", still}} {
		if len(l.xs) > 0 {
			b.WriteString(`<h3>` + l.titel + `</h3><ul><li>` + strings.Join(l.xs, "</li><li>") + `</li></ul>`)
		}
	}
	if len(bez) > 0 {
		fmt.Fprintf(&b, `<p><a href="%s">%s aus deinem Archiv ›</a></p>`, WerIstWerPath, texte.Anzahl(len(bez), "Vorschlag", "Vorschläge"))
	}
	if len(tel) > 0 {
		fmt.Fprintf(&b, `<p><a href="%s">%s fürs Telefonbuch ›</a></p>`, TelefonbuchPath, texte.Anzahl(len(tel), "Vorschlag", "Vorschläge"))
	}
	b.WriteString(`<p class=k>Nur für dich, solange dein Archiv offen ist. Homes speichert davon nichts.</p>`)
	return b.String()
}

func esc(s string) string { return html.EscapeString(s) }
