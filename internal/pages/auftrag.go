package pages

import (
	"html"
	"net/http"
	"regexp"
	"strings"

	"github.com/mdopp/homes/internal/app"
)

// AuftragPath is a card's link outside the app (laib ADR 0038 §2): the
// Bote's nudge on Signal carries <HOMES_PUBLIC_URL>/auftraege/<id>. A
// phone with the Homes app opens the app's card (an App Link, as a tag's);
// a browser lands here and is only led to the app: there is no web page
// for the Aufträge (ADR 0038 §4).
const AuftragPath = "/auftraege/{id}"

var auftragID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Auftrag says the card opens in the app, its button the app's deep link.
func Auftrag(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		switch {
		case !cfg.Auftraege || !auftragID.MatchString(id):
			missing{http.StatusNotFound, "Diesen Auftrag kennt Homes nicht.", "Werkstatt", "/start", "Zum Start"}.write(w, r, cfg)
		case !isAdmin(r):
			missing{http.StatusForbidden, "Die Werkstatt gibt es nur für die Admins der Box.", "Werkstatt", "/start", "Zum Start"}.write(w, r, cfg)
		default:
			b := familyHead(r, cfg, "Werkstatt")
			b.WriteString("<h1>Auftrag " + html.EscapeString(id) + "</h1><p>Die Werkstatt öffnet sich in der Homes-App.</p>" +
				`<p><a class=knopf href="` + html.EscapeString(app.Scheme+"://auftrag/"+id) + `">In der Homes-App öffnen</a></p>`)
			writePage(w, http.StatusOK, b)
		}
	}
}

// AuftragBesprechenPath is „Mit der Box besprechen“ from Laib's Inbox
// (laib#1429): Laib's card links <HOMES_PUBLIC_URL>/auftraege/besprechen/<n>,
// which the Homes app opens (the same App Link) and files or finds the card
// for entry n. A browser lands here and is led to the app, as for a card;
// nothing is filed from a page (a GET changes nothing).
const AuftragBesprechenPath = "/auftraege/besprechen/{n}"

var inboxNr = regexp.MustCompile(`^[1-9][0-9]{0,8}$`)

// AuftragBesprechen says the talk opens in the app, its button the app's
// deep link, and where the entry is decided.
func AuftragBesprechen(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n := r.PathValue("n")
		switch {
		case !cfg.Auftraege || !inboxNr.MatchString(n):
			missing{http.StatusNotFound, "Diese Entscheidung kennt Homes nicht.", "Werkstatt", "/start", "Zum Start"}.write(w, r, cfg)
		case !isAdmin(r):
			missing{http.StatusForbidden, "Die Werkstatt gibt es nur für die Admins der Box.", "Werkstatt", "/start", "Zum Start"}.write(w, r, cfg)
		default:
			b := familyHead(r, cfg, "Werkstatt")
			b.WriteString("<h1>Vorschlag #" + n + " besprechen</h1><p>Das Gespräch öffnet sich in der Homes-App: dort erklärt dir die Box, was entschieden wird, warum, und wohin jede Wahl führt. Entschieden wird weiter in Laibs Inbox.</p>" +
				`<p><a class=knopf href="` + html.EscapeString(app.Scheme+"://auftrag/besprechen/"+n) + `">In der Homes-App öffnen</a></p>`)
			if cfg.LaibURL != "" {
				b.WriteString(`<p><a href="` + html.EscapeString(strings.TrimRight(cfg.LaibURL, "/")+"/inbox#"+n) + `">Zur Entscheidung</a></p>`)
			}
			writePage(w, http.StatusOK, b)
		}
	}
}
