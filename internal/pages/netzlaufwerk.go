package pages

import (
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/texte"
)

const netzlaufwerkPath = "/netzlaufwerk"

// Netzlaufwerk is the network drive's page: the person's own password,
// set by them; for an admin everyone's, to reset. The password goes to
// file-share's Samba through package samba's FIFO, never to a log or a
// disk, and is never written back into the page.
func Netzlaufwerk(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Samba == nil {
			modulAus(w, r, cfg, "netzlaufwerk", r.URL.Path)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		person, sp := r.Header.Get("Remote-User"), texte.Von(r)
		if person == "" {
			http.Error(w, "kein Remote-User: diese Seite gehört hinter Authelia", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			done := ""
			if who := r.URL.Query().Get("gespeichert"); who != "" {
				done = sp.T("netzlaufwerk.gespeichert")
				if who != person {
					done = fmt.Sprintf(sp.T("netzlaufwerk.gespeichert-fuer"), who) + " " + sp.T("netzlaufwerk.sag-es")
				}
			} else if who := r.URL.Query().Get("entfernt"); who != "" {
				done = fmt.Sprintf(sp.T("netzlaufwerk.entfernt"), who)
			}
			writeNetzlaufwerk(w, r, cfg, http.StatusOK, done, "")
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "GET, HEAD, POST")
			http.Error(w, "Nur Anzeigen und das Formular.", http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Das Formular ist nicht lesbar.", http.StatusBadRequest)
			return
		}
		who, do := r.PostForm.Get("wer"), r.PostForm.Get("tun")
		if who == "" {
			who = person
		}
		if who != person && !isAdmin(r) {
			writeNetzlaufwerk(w, r, cfg, http.StatusForbidden, "", sp.T("netzlaufwerk.nur-admin"))
			return
		}
		var err error
		switch do {
		case "setzen":
			pw := r.PostForm.Get("passwort")
			if pw != r.PostForm.Get("nochmal") {
				writeNetzlaufwerk(w, r, cfg, http.StatusBadRequest, "", sp.T("netzlaufwerk.ungleich"))
				return
			}
			err = cfg.Samba.Set(who, pw)
		case "entfernen":
			if !isAdmin(r) {
				writeNetzlaufwerk(w, r, cfg, http.StatusForbidden, "", sp.T("netzlaufwerk.nur-admin"))
				return
			}
			err = cfg.Samba.Clear(who)
		default:
			http.Error(w, "Unbekannter Knopf.", http.StatusBadRequest)
			return
		}
		if err == nil {
			key := "gespeichert"
			if do == "entfernen" {
				key = "entfernt"
			}
			http.Redirect(w, r, netzlaufwerkPath+"?"+key+"="+url.QueryEscape(who), http.StatusSeeOther)
			return
		}
		protokoll.Printf("homes: netzlaufwerk: %s for %s by %s: %v", protokoll.Wort(do), who, person, err) // the error, never the password
		code, say := http.StatusServiceUnavailable, sp.T("netzlaufwerk.weg")
		switch {
		case errors.Is(err, samba.ErrPassword):
			code, say = http.StatusBadRequest, sp.T("netzlaufwerk.laenge")
		case errors.Is(err, samba.ErrNotMember):
			code, say = http.StatusForbidden, sp.T("netzlaufwerk.nicht-frei")
		case errors.Is(err, samba.ErrUnconfirmed):
			say = sp.T("netzlaufwerk.unbestaetigt")
		case errors.Is(err, samba.ErrNoShare):
			say = sp.T("netzlaufwerk.gibts-nicht")
		}
		writeNetzlaufwerk(w, r, cfg, code, "", say)
	}
}

// netzStyle is the page's form: the fields as Sprechen's, a full-width
// button on the phone.
const netzStyle = `<style>.lead{color:var(--muted)}.feld{margin:14px 0 0}.feld label{display:block;font-size:.85rem;color:var(--muted);margin:0 0 6px}
.feld input,.feld select{width:100%;font:inherit;color:var(--ink);background:var(--card);border:1px solid var(--edge);border-radius:12px;padding:0 14px;min-height:44px}
.passwort{margin:22px 0 0;padding:14px;background:var(--card);border-radius:14px}.passwort h2{margin:0;font-size:1rem}
.passwort .feld:first-of-type{margin-top:10px}.passwort p.k{font-size:.85rem;margin:10px 0 0}.passwort button{margin:14px 0 0;width:100%}
@media (min-width:36rem){.passwort button{width:auto}}.kopie{display:flex;align-items:center;justify-content:space-between;gap:8px;margin-top:2px}.aendern{margin:18px 0 0}.aendern summary{color:var(--muted);text-decoration:underline}.adresse{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:.9rem;color:var(--ink)}</style>`

func writeNetzlaufwerk(w http.ResponseWriter, r *http.Request, cfg StartConfig, code int, done, problem string) {
	person, sp := r.Header.Get("Remote-User"), texte.Von(r)
	b := familyHead(r, cfg, "Netzlaufwerk")
	b.WriteString(netzStyle + gekoppeltStyle + "<h1>" + html.EscapeString(sp.Titel("netzlaufwerk")) + "</h1>")
	acc, err := cfg.Samba.Accounts()
	since, member := acc[person]
	if err != nil || since.IsZero() { // once set up, the addresses say it (the Mehr audit, owner 2026-11-04)
		b.WriteString("<p class=lead>" + html.EscapeString(sp.T("netzlaufwerk.was")) + "</p>")
	}
	b.WriteString(gesagt(done, problem))
	if err != nil {
		if !errors.Is(err, samba.ErrNoShare) {
			protokoll.Printf("homes: netzlaufwerk: status: %v", err)
		}
		b.WriteString("<p>" + html.EscapeString(sp.T("netzlaufwerk.gibts-nicht")) + "</p>")
		writePage(w, code, b)
		return
	}
	if !member {
		b.WriteString("<p>" + html.EscapeString(sp.T("netzlaufwerk.nicht-frei")) + "</p>")
		writePage(w, code, b)
		return
	}
	_, loc := cfg.clock()
	how := ""
	if h := cfg.SambaHost; h != "" { // each address with its copy button: what a set-up person comes back for
		c := cardsList(sp.T("netzlaufwerk.verbinden"))
		c.row(sp.T("netzlaufwerk.name"), person, true)
		c.raw("Windows", html.EscapeString(sp.T("netzlaufwerk.windows"))+" "+kopieren(`\\`+h))
		c.raw("Mac", html.EscapeString(sp.T("netzlaufwerk.mac"))+" "+kopieren("smb://"+h))
		c.raw(sp.T("netzlaufwerk.handy"), html.EscapeString(sp.T("netzlaufwerk.handy-wie"))+" "+kopieren(h))
		c.row(sp.T("netzlaufwerk.nur-hier"), "", false)
		d := cardsList(sp.T("netzlaufwerk.dort"))
		d.row("Meine Dateien", sp.T("netzlaufwerk.meine"), false)
		d.row("Gemeinsam", sp.T("netzlaufwerk.gemeinsam"), false)
		d.row("Papierkorb", sp.T("netzlaufwerk.papierkorb"), false)
		how = c.html() + d.html() + "<p class=lead>" + html.EscapeString(sp.T("netzlaufwerk.ehrlich")) + "</p><details class=aendern><summary>" +
			html.EscapeString(sp.T("netzlaufwerk.alt")) + "</summary><p>" + html.EscapeString(sp.T("netzlaufwerk.alt-wie")) + "</p></details>"
	}
	if since.IsZero() { // the password first, then how
		b.WriteString(zustand("gelb", sp.T("netzlaufwerk.keins")) + passwordForm(sp, sp.T("netzlaufwerk.festlegen"), person, nil, sp.T("netzlaufwerk.regel")) + how)
	} else {
		b.WriteString(how + zustand("", fmt.Sprintf(sp.T("netzlaufwerk.seit"), dayWords(since, loc))) + "<details class=aendern><summary>" + html.EscapeString(sp.T("netzlaufwerk.aendern")) + "</summary>" + passwordForm(sp, sp.T("netzlaufwerk.neues"), person, nil, sp.T("netzlaufwerk.regel")) + "</details>")
	}
	if isAdmin(r) {
		names := make([]string, 0, len(acc))
		for n := range acc {
			names = append(names, n)
		}
		sort.Strings(names)
		fam := cardsList(sp.T("netzlaufwerk.familie"))
		for _, n := range names {
			state := sp.T("netzlaufwerk.noch-keins")
			if !acc[n].IsZero() {
				state = fmt.Sprintf(sp.T("netzlaufwerk.seit-kurz"), dayWords(acc[n], loc))
			}
			row := "<div>" + html.EscapeString(n) + "<span class=k>" + html.EscapeString(state) + "</span></div>"
			if !acc[n].IsZero() {
				row += "<form method=post action=" + netzlaufwerkPath + " data-frage=\"" + html.EscapeString(fmt.Sprintf(sp.T("netzlaufwerk.entfernen-frage"), n)) + "\"><input type=hidden name=tun value=entfernen><input type=hidden name=wer value=\"" + html.EscapeString(n) + "\">" +
					"<button class=leise data-laeuft=\"" + sp.T("netzlaufwerk.entfernen-laeuft") + "\" aria-label=\"" + html.EscapeString(fmt.Sprintf(sp.T("netzlaufwerk.entfernen-von"), n)) + "\">" + sp.T("netzlaufwerk.entfernen") + "</button></form>"
			}
			fam.items = append(fam.items, "<li class=tu>"+row+"</li>")
		}
		b.WriteString(fam.html())
		b.WriteString(passwordForm(sp, sp.T("netzlaufwerk.fuer-jemand"), "", names, sp.T("netzlaufwerk.sag-es")))
	}
	writePage(w, code, b)
}

// passwordForm is the form that sets one: for who (a choice among names
// when who is ""), twice, never pre-filled.
func passwordForm(sp texte.Sprache, title, who string, names []string, hint string) string {
	var b strings.Builder
	b.WriteString("<form class=passwort method=post action=" + netzlaufwerkPath + "><h2>" + html.EscapeString(title) + "</h2><input type=hidden name=tun value=setzen>")
	id := "eigen"
	if who != "" {
		b.WriteString("<input type=hidden name=wer value=\"" + html.EscapeString(who) + "\">")
	} else {
		id = "fuer"
		b.WriteString("<div class=feld><label for=wer>" + sp.T("netzlaufwerk.fuer") + "</label><select id=wer name=wer>")
		for _, n := range names {
			b.WriteString("<option>" + html.EscapeString(n) + "</option>")
		}
		b.WriteString("</select></div>")
	}
	b.WriteString("<div class=feld><label for=" + id + "-pw>" + sp.T("netzlaufwerk.feld") + "</label><input id=" + id + "-pw name=passwort type=password autocomplete=new-password minlength=" + strconv.Itoa(samba.MinLen) + " maxlength=" + strconv.Itoa(samba.MaxLen) + " required></div>")
	b.WriteString("<div class=feld><label for=" + id + "-nochmal>" + sp.T("netzlaufwerk.nochmal") + "</label><input id=" + id + "-nochmal name=nochmal type=password autocomplete=new-password minlength=" + strconv.Itoa(samba.MinLen) + " maxlength=" + strconv.Itoa(samba.MaxLen) + " required></div>")
	b.WriteString("<p class=k>" + html.EscapeString(hint) + "</p><button data-laeuft=\"" + sp.T("netzlaufwerk.speichert") + "\">" + sp.T("netzlaufwerk.speichern") + "</button></form>")
	return b.String()
}

// a card in the cards' look, with rows of plain text or of the page's own markup
type netzCard struct {
	title string
	items []string
}

func cardsList(title string) *netzCard { return &netzCard{title: title} }

func (c *netzCard) row(text, detail string, strong bool) {
	t := html.EscapeString(text)
	if detail != "" {
		t += "<span class=k>" + html.EscapeString(detail) + "</span>"
	}
	if strong {
		t = "<span class=k>" + html.EscapeString(text) + "</span>" + html.EscapeString(detail)
	}
	c.items = append(c.items, "<li>"+t+"</li>")
}

func (c *netzCard) raw(label, markup string) {
	c.items = append(c.items, "<li>"+html.EscapeString(label)+"<span class=k>"+markup+"</span></li>")
}

func (c *netzCard) html() string {
	return "<section class=karte><h2>" + html.EscapeString(c.title) + "</h2><ul>" + strings.Join(c.items, "") + "</ul></section>"
}

// gesagt is what an action ended with, done or failed, at the page's top.
func gesagt(said, problem string) string {
	out := ""
	if said != "" {
		out = "<div class=gut role=status><span class=punkt></span><p>" + html.EscapeString(said) + "</p></div>"
	}
	if problem != "" {
		out += "<div class=achtung role=alert><p>" + html.EscapeString(problem) + "</p></div>"
	}
	return out
}

// A page once something is connected (owner 2026-11-04: „Ab dem Moment der Koppelung ist es
// aber das wichtigste“): what the person came for first and big (vorne), its state in one
// line (zustand), a step only while it is still needed, the quiet Trennen last.
const gekoppeltStyle = `<style>.vorne{display:flex;align-items:center;justify-content:center;min-height:52px;margin:18px 0 0;padding:0 20px;border-radius:999px;background:var(--accent);color:var(--card);font-size:1.05rem;font-weight:600;text-decoration:none}
.schritt{margin:14px 0 0;padding:12px 14px;border-radius:14px;background:var(--accent-soft)}.leise-weg{margin:40px 0 0;text-align:center}.leise-weg button{background:none;color:var(--muted);font-weight:400;text-decoration:underline}</style>`

func vorne(href, label string) string {
	return `<a class=vorne href="` + html.EscapeString(href) + `">` + html.EscapeString(label) + `</a>`
}

// zustand is the state's line; punkt "gelb" while something is still to do.
func zustand(punkt, text string) string {
	return `<p class=zustand role=status><span class="punkt ` + punkt + `"></span>` + html.EscapeString(text) + `</p>`
}

// leiseTrennen is the way out at the page's end, asked before it is done.
func leiseTrennen(action, frage string) string {
	return `<form class=leise-weg method=post action=` + action + ` data-frage="` + html.EscapeString(frage) + `"><input type=hidden name=tun value=trennen><button data-laeuft="Trennt …">Trennen</button></form>`
}

// kopieren is an address and its copy button, which says „Kopiert“ once done.
func kopieren(addr string) string {
	a := html.EscapeString(addr)
	return `<span class=kopie><span class=adresse>` + a + `</span><button type=button class=leise data-kopie="` + a + `" onclick="navigator.clipboard.writeText(this.dataset.kopie).then(()=>{this.textContent='Kopiert'})">Kopieren</button></span>`
}

// dayWords is a day as the family says it: "17. Oktober 2026".
func dayWords(t time.Time, loc *time.Location) string {
	t = t.In(loc)
	return strconv.Itoa(t.Day()) + ". " + months[t.Month()-1] + " " + strconv.Itoa(t.Year())
}

// whenWords is a moment as „heute, 06:30“ or the day's words.
func whenWords(t, now time.Time, loc *time.Location) string {
	t = t.In(loc)
	day := dayWords(t, loc)
	if y, m, d := now.In(loc).Date(); t.Year() == y && t.Month() == m && t.Day() == d {
		day = "heute"
	}
	return day + ", " + t.Format("15:04")
}
