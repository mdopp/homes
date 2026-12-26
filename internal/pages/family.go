package pages

import (
	"context"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/gestaltung"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// The family's pages (haus#12): Start, Räume, Kalender, Notizen and what
// Mehr holds. They read one config (StartConfig), share one nav, and
// show without changing anything (haus#1). A page whose backend is not set
// has no tab and, reached anyway, says what is missing (notSet, laib#418).
// A path Homes does not serve at all is
// a 404 with the way to Start (Elsewhere).

// What a family page says, in one plain line where the rows would be,
// when a backend does not answer (haus#12, haus#33): what is missing, in
// the family's words, never the backend's name or its error (laib ADR
// 0021), which go to the log; once a page, and the page a 200. Inside a
// card when the card has other rows or names what is missing (Start's
// Jetzt and Haushalt, Kalender's Erinnerungen), else on its own where the
// cards would be; an item page is the line and the way back (missing).
const (
	saysNoHouse    = "Licht und Geräte antworten gerade nicht."
	saysNoRooms    = "Die Räume werden gerade gelesen — gleich nochmal versuchen."
	saysNoCalendar = "Der Kalender antwortet gerade nicht."
	saysNoContacts = "Die Kontakte lassen sich gerade nicht lesen."
	saysNoNotes    = "Die Notizen lassen sich gerade nicht lesen."
	saysWordsOnly  = "Die Suche nach Bedeutung geht gerade nicht; gesucht wird nur nach den Wörtern."
	saysNoMatch    = "Keine Notiz passt wirklich zu deiner Frage."
	byWordsTitle   = "Notizen mit Wörtern aus deiner Frage"
	// with the documents in the library (haus#13)
	saysNothingMatches = "Keine Notiz und kein Dokument passt wirklich zu deiner Frage."
	docsByWordsTitle   = "Dokumente mit Wörtern aus deiner Frage"
	saysNoDocuments    = "Die Dokumente antworten gerade nicht."
	// what to do when a search finds nothing (haus#13): no example word,
	// since every word of the query has just failed
	saysNoFavorites = "Deine Favoriten lassen sich gerade nicht lesen."
	saysFavsUnseen  = "Deine Favoriten sind gerade nicht zu sehen."
)

// gestaltungCSS is the shared look without its comments, which are for whoever edits gestaltung.
var gestaltungCSS = regexp.MustCompile(`/\*[^*]*\*+(?:[^/*][^*]*\*+)*/\n?`).ReplaceAllString(gestaltung.CSS, "")

// frame is the family pages' look (haus#35): mdopp/gestaltung's shared look (its ADR 0001), dark
// first, light when the phone is; the phone's own font (gestaltung's --font, as in the app; owner
// 2026-12-06 „Schrift: Systemschrift“); orange for
// what you can do, amber (--warn) for what is on, green and red only for a state, never alone.
// Homes' own rules use its tokens only: scripts/farben.py fails CI on a colour literal.
var frame = `<style>` + gestaltungCSS + `
*{box-sizing:border-box}html{background:var(--bg)}
body{margin:0 auto;max-width:40rem;padding:0 24px calc(40px + env(safe-area-inset-bottom));background:var(--bg);color:var(--ink);font:16px/1.5 var(--font);-webkit-text-size-adjust:100%;overflow-wrap:break-word}
h1{font-size:var(--text-section);font-weight:700;letter-spacing:-.01em;line-height:1.2;overflow-wrap:anywhere}.marke{display:flex;align-items:center;gap:14px;margin:22px 0 10px}.marke svg{width:52px;height:52px;flex:none}.marke h1{margin:0}.marke .claim{margin:2px 0 0;color:var(--muted);font-size:.95rem}
p{margin:12px 0}a{color:var(--accent)}.k{color:var(--muted)}
button{font:inherit;font-size:.85rem;font-weight:600;color:var(--accent);background:var(--accent-soft);border:0;border-radius:var(--radius-s);padding:0 16px;min-height:44px;cursor:pointer;white-space:nowrap}
input:is(:not([type]),[type=text],[type=url],[type=email],[type=tel],[type=password],[type=number],[type=search]):where(:not(.field input)),select,textarea{max-width:100%;font:inherit;color:var(--ink);background:var(--panel);border:1px solid var(--edge);border-radius:var(--radius-s);padding:0 14px;min-height:44px}
h2{font-size:var(--text-section);font-weight:700;line-height:1.25;margin:32px 0 8px}h3{font-size:var(--text-name);font-weight:700;margin:24px 0 8px}.suche{margin:16px 0}#treffer[aria-busy=true]{opacity:.6}
.sprechen{margin:20px 0 0}.sprechen label{display:block;font-size:.95rem;font-weight:700;color:var(--muted);margin:0 0 8px}
.sprechen .zeile{display:flex;align-items:flex-end;gap:4px;padding:2px 2px 2px 16px;background:var(--card);border:1px solid var(--edge);border-radius:var(--radius-m)}.sprechen input{flex:1;min-width:0;font:inherit;color:var(--ink);background:none;border:0;padding:0;min-height:44px;outline:0}
.rund{width:44px;min-height:44px;padding:0;display:inline-flex;align-items:center;justify-content:center;flex:none;background:none;color:var(--accent)}.rund[hidden]{display:none}.rund svg{width:22px;height:22px;fill:none;stroke:currentColor;stroke-width:2;stroke-linecap:round;stroke-linejoin:round}
.gespraech{display:flex;flex-direction:column;gap:4px;margin:16px 0 0;overflow-wrap:anywhere}.gespraech .wer{display:block;font-size:.72rem;font-weight:600;letter-spacing:.04em;color:var(--muted);margin:0 0 2px}
.gespraech .frage{align-self:flex-end;max-width:85%;margin:0;padding:8px 12px;background:var(--accent-soft);border-radius:var(--radius-m);white-space:pre-wrap}.gespraech .frage .wer{display:none}.gespraech .mark{display:block;font-size:.72rem;color:var(--muted)}.gespraech .mark.nein{color:var(--bad)}
.antwort{align-self:flex-start;max-width:85%;margin:8px 0 0;padding:8px 12px;background:var(--card);border-radius:var(--radius-m)}.gespraech .keine{margin:8px 0 0;color:var(--muted)}.antwort p{margin:6px 0 0}.antwort .wer+*{margin-top:0}
.antwort ul,.antwort ol{margin:6px 0;padding-left:1.3em}.antwort li{margin:2px 0}.antwort h2,.antwort h3,.antwort h4,.antwort h5,.antwort h6{font-size:1rem;margin:10px 0 2px}.antwort blockquote{margin:6px 0;padding:0 10px;border-left:3px solid var(--edge);color:var(--muted)}
.antwort code{font:.85em ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;background:var(--panel);border-radius:6px;padding:0 4px}.antwort pre code{background:none;padding:0}
.antwort pre{margin:8px 0 0;padding:10px 12px;overflow-x:auto;background:var(--panel);border:1px solid var(--line);border-radius:var(--radius-s);font:.8rem/1.45 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;overflow-wrap:normal}.notiz{white-space:pre-wrap;overflow-wrap:anywhere}
.wahl{display:flex;flex-wrap:wrap;gap:8px;margin:8px 0 0}.wahl button{white-space:normal;text-align:left}.nochmal-zeile{margin:6px 0 0}
.notiz-md{overflow-wrap:anywhere}.notiz-md h2{font-size:1.2rem;margin:20px 0 6px}.notiz-md h3{font-size:1.05rem;margin:16px 0 4px}.notiz-md h4,.notiz-md h5,.notiz-md h6{font-size:.95rem;margin:12px 0 4px}
.notiz-md ul,.notiz-md ol{margin:8px 0;padding-left:1.4em}.notiz-md li{margin:3px 0}.notiz-md li.aufgabe{list-style:none;margin-left:-1.2em}
.notiz-md .kasten{display:inline-block;width:1em;height:1em;margin:0 .45em -.12em 0;border:2px solid var(--muted);border-radius:4px}.notiz-md .kasten.an{background:var(--ok);border-color:var(--ok)}
.notiz-md code{font:.85em ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;background:var(--panel);border:1px solid var(--line);border-radius:6px;padding:0 4px}
.notiz-md pre{margin:10px 0;padding:10px 12px;overflow-x:auto;background:var(--panel);border:1px solid var(--line);border-radius:var(--radius-s)}.notiz-md pre code{border:0;padding:0;background:none}
.notiz-md blockquote{margin:10px 0;padding:2px 12px;border-left:3px solid var(--edge);color:var(--muted)}.notiz-md hr{border:0;border-top:1px solid var(--line);margin:16px 0}
.achtung{margin:16px 0 0;padding:12px 14px;background:var(--bad-soft);border-radius:var(--radius-m)}.achtung p{margin:0}.achtung p+p{margin-top:4px;color:var(--muted)}
.achtung p:first-child::before{content:"";display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--bad);margin-right:8px;vertical-align:1px}
div.gut{display:flex;gap:8px;align-items:flex-start;margin:16px 0 0;padding:12px 14px;background:var(--ok-soft);border-radius:var(--radius-m)}div.gut p{margin:0}.achtung.selbst{background:var(--warn-soft)}.achtung.selbst p:first-child::before{background:var(--warn)}
.zustand{display:flex;gap:8px;margin:14px 2px 0;color:var(--muted)}.ruhig{display:flex;gap:8px;align-items:flex-start;margin:26px 2px 0;color:var(--muted);font-size:.8rem}.punkt{width:8px;height:8px;margin-top:.45em;border-radius:50%;background:var(--ok);flex:none}.punkt.grau{background:var(--faint)}.punkt.gelb{background:var(--warn)}
.weiter-in{margin:18px 2px 0;font-size:.9rem}.weiter-in a{font-weight:600;text-decoration:none}.weiter-in a::after{content:" ↗"}.weiter-in .k{display:block;font-size:.8rem;margin-top:2px}
summary{padding:10px 0;cursor:pointer}.stern{margin:20px 0 0}.stern p{margin:6px 2px 0;font-size:.85rem}
.anzahl{display:inline-block;min-width:1.5em;padding:0 .4em;border-radius:999px;background:var(--accent);color:var(--bg);font-size:.72rem;font-weight:700;line-height:1.5em;text-align:center;vertical-align:.2em}
.wie{margin:32px 0 0;color:var(--muted)}.wie summary{min-height:44px;cursor:pointer}.zurueck{flex:none}.zurueck a{display:flex;align-items:center;justify-content:center;width:44px;min-height:44px;margin:0 -10px 0 -12px;color:var(--muted);font-size:1.3rem;text-decoration:none}
.konto{margin:32px 2px 0;font-size:.8rem;color:var(--muted)}.konto .wer{font-weight:600;color:var(--ink)}
button[disabled]{opacity:.55;cursor:default}button.leise{background:none;color:var(--muted);font-weight:400;text-decoration:underline;padding:0 8px}.sprechen .hinweis{margin:8px 4px 0;font-size:.82rem;color:var(--muted)}.sprechen .hinweis:empty{display:none}
.mikro{color:var(--muted)}.mikro.an{color:var(--accent)}.mikro.an svg{fill:currentColor}
.gespraech .denkt{display:flex;align-items:center;gap:8px;margin:8px 0 0;color:var(--muted)}.denkt .sek{font-size:.8rem;font-variant-numeric:tabular-nums}.fortschritt{margin:2px 0 0;color:var(--muted);font-size:.85rem}.fortschritt p{margin:2px 0 0}.fortschritt .jetzt{color:var(--ink)}.fortschritt summary{cursor:pointer}.fortschritt ol{margin:2px 0 0;padding-left:20px}.fortschritt .lang{margin-top:6px}
.laeuft{flex:none;width:14px;height:14px;border-radius:50%;border:2px solid var(--accent-soft);border-top-color:var(--accent);animation:dreht 1s linear infinite}@keyframes dreht{to{transform:rotate(360deg)}}
@media (prefers-reduced-motion:reduce){.laeuft{animation:none;background:var(--accent)}}
@media (min-width:900px){body{max-width:none;margin:0;padding:0 40px 48px;display:grid;grid-template-columns:repeat(2,minmax(0,32rem));column-gap:24px;align-content:start;align-items:start;justify-content:center}
body>*{grid-column:1/-1}body>.karte{grid-column:auto}body>.karte:is(.geraete,.bereiche,.jetzt){grid-column:1/-1}}</style>`

// familyHead opens a family page: its title, the frame, the cards' style
// and, on every page but Start, the way back to Start (owner 2026-12-06: no
// bar; who is signed in and Abmelden are Start's last line). The page
// writes its own h1.
func familyHead(r *http.Request, cfg StartConfig, title string) *strings.Builder {
	cfg.Gesichter.Merke(r.Header.Get("Remote-User"), r.Header.Get("Remote-Email")) // whose Handy-Kontakte go to Immich
	cfg.Einrichtung.SahAdmin(r.Header.Get("Remote-User"), isAdmin(r))              // the app's Für dich: an admin's rows too (homes#362)
	b, sp := &strings.Builder{}, texte.Von(r)                                      // the reader's language (owner 2026-11-18)
	if title != "Homes" {
		title = navWortIn(sp, title) + " · Homes"
	}
	b.WriteString("<!doctype html><html lang=" + string(sp) + "><meta charset=utf-8><meta name=viewport content='width=device-width,initial-scale=1,viewport-fit=cover'>" +
		"<meta name=color-scheme content='dark light'><meta name=theme-color content='" + themeColor + "'><title>" + html.EscapeString(title) + "</title>" + symbolHead)
	b.WriteString(frame)
	b.WriteString(cards.Style + homesStyle + homesScript + nachladenScript) // in the head: a page swapped in keeps it
	if title != "Homes" {
		b.WriteString(zurueckZuStart(r))
	}
	return b
}

// showOnly answers anything but GET and HEAD with 405: a page shows; what
// changes something has its own form and path (/schalten, a thing's ☆).
func showOnly(w http.ResponseWriter, r *http.Request, what string) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	http.Error(w, what+" zeigt nur, ändert nichts.", http.StatusMethodNotAllowed)
	return false
}

// notSet is what a page says when this box does not have its backend
// (laib#418): one sentence for the family, in their words, and for an
// admin what to set up. The nav already hides such a page's tab; a link,
// a bookmark or a widget still reaches it, and then it says so instead of
// landing on Start without a word.
type notSet struct{ say, admin string }

var (
	notSetHA       = notSet{"Licht und Geräte sind hier noch nicht eingerichtet.", "Für Admins: Home Assistant ist nicht verbunden (HOMES_HA_TOKEN, das home-assistant beim Einrichten erzeugt)."}
	notSetCalendar = notSet{"Der Kalender ist hier noch nicht eingerichtet.", "Für Admins: Homes hat kein Radicale-Konto (RADICALE_USER in services/homes/values.yml, das Passwort HOMES_RADICALE_PASSWORD)."}
	notSetContacts = notSet{"Die Kontakte sind hier noch nicht eingerichtet.", notSetCalendar.admin}
	notSetNotes    = notSet{"Die Notizen sind hier noch nicht eingerichtet.", "Für Admins: Homes hat keinen Notizen-Ordner (HOMES_NOTES_DIR, von file-share)."}
	notSetDocs     = notSet{"Die Dokumente sind hier noch nicht eingerichtet.", "Für Admins: Paperless ist nicht verbunden (HOMES_PAPERLESS_TOKEN)."}
)

// write is the page: its name, the sentence, for an admin what is missing,
// and the way to Start; a 200, like every page that answers in words.
func (n notSet) write(w http.ResponseWriter, r *http.Request, cfg StartConfig, page string) {
	tab := page
	if tab == "Sprechen" { // Start's field, no tab (haus#12)
		tab = "Start"
	}
	b := familyHead(r, cfg, page)
	b.WriteString("<h1>" + html.EscapeString(page) + "</h1><p>" + html.EscapeString(n.say) + "</p>")
	if isAdmin(r) {
		b.WriteString("<p class=k>" + html.EscapeString(n.admin) + "</p>")
	}
	b.WriteString("<p><a href=/start>Zur Startseite</a></p>")
	writePage(w, http.StatusOK, b)
}

// clock is the page's now, in the house's time zone.
func (cfg StartConfig) clock() (time.Time, *time.Location) {
	loc := cfg.Loc
	if loc == nil {
		loc = time.Local
	}
	now := time.Now()
	if cfg.Now != nil {
		now = cfg.Now()
	}
	return now.In(loc), loc
}

// jetzt is the page's now in the house's time zone (clock).
func (cfg StartConfig) jetzt() time.Time {
	now, _ := cfg.clock()
	return now
}

// slowFetch is how long a page may wait for its backends before Homes'
// log says so (haus#184): the page's time, readable with laib logs homes.
// A quarter second (2026-11-03): a page that waits that long is a candidate
// for a part after the page (nachladen), and only the log can say which.
var slowFetch = 250 * time.Millisecond

// fetch runs each backend read at once, each within backendWait: a slow
// one is left out, the page still comes. A wait over slowFetch is logged.
func fetch(r *http.Request, reads ...func(context.Context)) {
	began := time.Now()
	defer func() {
		if took := time.Since(began); took > slowFetch && r.URL != nil {
			protokoll.Printf("homes: %s waited %.2fs for its backends", protokoll.Wort(r.Pattern), took.Seconds())
		}
	}()
	var wg sync.WaitGroup
	for _, f := range reads {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(r.Context(), backendWait)
			defer cancel()
			f(ctx)
		}()
	}
	wg.Wait()
}

// logErrs puts a page's backend errors in Homes' log, not on the page.
func logErrs(page string, errs map[string]error) {
	for what, err := range errs {
		if err != nil {
			protokoll.Printf("homes: %s page: %s: %v", protokoll.Wort(page), protokoll.Wort(what), err)
		}
	}
}

// namenHoch moves the page's name into its head (zurueckZuStart), wherever the page wrote it.
func namenHoch(seite string) string {
	vor, rest, ok := strings.Cut(seite, "</svg></header>")
	i := strings.Index(rest, "<h1")
	if !ok || i < 0 || strings.Contains(rest[:i], "class=mf-kopf") {
		return seite
	}
	n := i + strings.Index(rest[i:], "</h1>") + len("</h1>")
	return vor + "</svg>" + rest[i:n] + "</header>" + rest[:i] + rest[n:]
}

// writePage sends the page.
func writePage(w http.ResponseWriter, code int, b *strings.Builder) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	w.Write([]byte(namenHoch(b.String())))
}

// missing is an item's page for something that is not there (404), or
// whose backend does not answer (haus#28, haus#33: a 200 with the page's
// plain line, like Start): one plain sentence and the way back, never
// Start pretending all is well.
type missing struct {
	code     int
	say      string // the one sentence
	page     string // the page's name, and the nav entry it marks
	back     string // where back leads
	backText string
}

func (m missing) write(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	tab := m.page
	if tab == "Homes" || tab == "Sprechen" { // Sprechen is Start's field, no tab (haus#12)
		tab = "Start"
	}
	b := familyHead(r, cfg, m.page)
	b.WriteString("<h1>" + html.EscapeString(m.page) + "</h1><p>" + html.EscapeString(m.say) + "</p>")
	b.WriteString("<p><a href=" + m.back + ">" + html.EscapeString(m.backText) + "</a></p>")
	writePage(w, m.code, b)
}

// more closes a cut list: how many were left out.
func more(c *cards.Card, n int) {
	if n > 0 {
		c.Add("und "+strconv.Itoa(n)+" weitere", "")
	}
}
