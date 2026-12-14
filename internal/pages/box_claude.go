package pages

import (
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/mdopp/homes/internal/werkstatt"
)

// ClaudePath is Box → „Claude neu anmelden“ (laib#1561): the Werkstatt's
// Claude login ended on 2026-12-11 and the owner, away from a computer,
// reached no session for two days. Here an admin logs it in again from the
// phone: Homes asks the Werkstatt to start the login, shows him Claude's
// link, he signs in there and types Claude's code here; the Werkstatt takes
// it only for its own Claude account and restarts its sessions, and the page
// follows them until the Claude app reaches them. The link and the code pass
// through, nothing keeps or logs them.
const ClaudePath = "/box/claude"

// claudeWait bounds a start and a code: the door waits up to 45 s for
// Claude. claudeFolgen is how long the page follows the restarted sessions.
var (
	claudeWait   = 75 * time.Second
	claudeFolgen = 3 * time.Minute
)

const saysClaudeSchweigt = "Die Werkstatt antwortet gerade nicht. Läuft sie? Versuch es in ein paar Minuten noch einmal."

// ClaudeAnmelden is the page: GET the state, POST was=starten the link,
// POST was=code the code; done goes to GET ?neu=<time> (the sessions follow).
func ClaudeAnmelden(cfg BoxConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !adminOnly(w, r) {
			return
		}
		a := cfg.Anmeldung
		if a == nil {
			missing{http.StatusNotFound, "Diese Box hat keine Werkstatt, die Homes anmelden kann.", "Box", "/box", "Box"}.write(w, r, cfg.Family)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Method != http.MethodPost {
			claudeSeite(w, r, cfg, claudeStand(r.Context(), a, r.URL.Query().Get("neu")))
			return
		}
		if !fromHomes(r) || r.ParseForm() != nil {
			http.Error(w, "Das geht nur von Homes' eigener Seite.", http.StatusForbidden)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), claudeWait)
		defer cancel()
		user := r.Header.Get("Remote-User")
		if r.PostForm.Get("was") == "code" {
			got, err := a.Starten(ctx, r.PostForm.Get("code"))
			log.Printf("homes: claude-anmeldung: code by %s: ok=%v", user, got.OK) // never the code
			if err == nil && got.OK {
				http.Redirect(w, r, ClaudePath+"?neu="+strconv.FormatInt(time.Now().Unix(), 10), http.StatusSeeOther)
				return
			}
			claudeSeite(w, r, cfg, "<p class=rot>"+html.EscapeString(claudeSatz(got, err))+"</p>"+claudeKnopf("Neu anfangen"))
			return
		}
		got, err := a.Starten(ctx)
		log.Printf("homes: claude-anmeldung: started by %s: ok=%v", user, got.OK) // never the link
		if err != nil || !got.OK {
			claudeSeite(w, r, cfg, "<p class=rot>"+html.EscapeString(claudeSatz(got, err))+"</p>"+claudeKnopf("Noch einmal versuchen"))
			return
		}
		claudeSeite(w, r, cfg, `<ol class=zeilen><li><span class=was><b>1. Bei Claude anmelden</b><span class=text>Mit dem Claude-Konto der Werkstatt. Der Link gilt eine Viertelstunde.</span>`+
			`<a href="`+html.EscapeString(got.Link)+`" target=_blank rel="noopener noreferrer">Claude öffnen</a></span></li>`+
			`<li><span class=was><b>2. Code hier einfügen</b><span class=text>Claude zeigt dir nach der Anmeldung einen Code. Kopier ihn ganz.</span>`+
			`<form method=post action=`+ClaudePath+`><input type=hidden name=was value=code><input name=code aria-label="Code von Claude" autocomplete=off autocapitalize=off spellcheck=false required> `+
			`<button data-laeuft="Meldet an …">Anmelden</button></form></span></li></ol>`)
	}
}

// claudeSatz is a refusal as the door said it, or why it said nothing.
func claudeSatz(got werkstatt.Antwort, err error) string {
	if got.Satz != "" {
		return got.Satz
	}
	if err != nil {
		return saysClaudeSchweigt
	}
	return "Das hat nicht geklappt. Versuch es noch einmal."
}

// claudeKnopf starts a login (again).
func claudeKnopf(word string) string {
	return `<form method=post action=` + ClaudePath + `><input type=hidden name=was value=starten><button data-laeuft="Startet die Anmeldung …">` + word + `</button></form>`
}

// claudeStand is the state's card; neu (a login's time) follows the sessions
// back into the Claude app for claudeFolgen, then says how far they came.
func claudeStand(ctx context.Context, a *werkstatt.Anmeldung, neu string) string {
	ctx, cancel := context.WithTimeout(ctx, boxPartWait)
	defer cancel()
	s, err := a.Stand(ctx)
	if err != nil {
		return "<p class=gelb>" + saysClaudeSchweigt + "</p>"
	}
	out := ""
	switch {
	case s.Abgelaufen:
		out = "<p class=rot>Die Anmeldung der Werkstatt bei Claude ist abgelaufen. Bis du sie erneuerst, erreichst du keine Werkstatt-Sitzung in der Claude-App.</p>"
	case s.Angemeldet && s.BisText != "":
		out = "<p class=gruen>Angemeldet bis " + html.EscapeString(s.BisText) + ".</p>"
	case s.Angemeldet:
		out = "<p class=gruen>Angemeldet.</p>"
	default:
		out = "<p class=gelb>Die Werkstatt ist nicht bei Claude angemeldet.</p>"
	}
	sessions := fmt.Sprintf("%d von %d Sitzungen in der Claude-App erreichbar", s.Erreichbar, s.Sitzungen)
	if t, e := strconv.ParseInt(neu, 10, 64); e == nil && s.Angemeldet {
		switch since := time.Since(time.Unix(t, 0)); {
		case s.Erreichbar >= s.Sitzungen:
			return out + "<p class=gruen>Fertig: " + sessions + ".</p>"
		case since < claudeFolgen:
			return out + "<p aria-live=polite>Die Sitzungen starten neu: " + sessions + " …</p><div hidden data-auffrischen=5></div>"
		default:
			return out + "<p class=gelb>Nach drei Minuten sind erst " + sessions + ". Sieh in ein paar Minuten wieder hier nach; auf Signal zeigt „Werkstatt-Sitzungen“, welche hängt.</p>"
		}
	}
	return out + "<p class=k>" + sessions + ".</p>" + claudeKnopf("Claude neu anmelden")
}

// claudeSeite is the page around its card.
func claudeSeite(w http.ResponseWriter, r *http.Request, cfg BoxConfig, card string) {
	b := adminHead(r, cfg.Family, "Claude in der Werkstatt")
	b.WriteString(unterNav("Übersicht") + "<h1>Claude in der Werkstatt</h1>" + card)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(b.String()))
}

// claudeCard is the Übersicht's line: until when, or that it ended, and the way here.
func claudeCard(ctx context.Context, a *werkstatt.Anmeldung) string {
	s, err := a.Stand(ctx)
	switch {
	case err != nil:
		return "<h2>Claude in der Werkstatt</h2><p class=gelb>" + saysClaudeSchweigt + "</p>"
	case s.Abgelaufen || !s.Angemeldet:
		return `<h2>Claude in der Werkstatt</h2><p class=rot>Nicht angemeldet: keine Werkstatt-Sitzung erreicht die Claude-App. <a href=` + ClaudePath + `>Claude neu anmelden</a></p>`
	}
	return `<h2>Claude in der Werkstatt</h2><p class=k>Angemeldet` + map[bool]string{true: " bis " + html.EscapeString(s.BisText), false: ""}[s.BisText != ""] +
		`. <a href=` + ClaudePath + `>Ansehen</a></p>`
}
