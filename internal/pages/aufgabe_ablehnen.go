package pages

import (
	"context"
	"html"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/laib"
)

// „Ablehnen“, not „Nicht für mich“: it closes the task for everyone it was
// for, and Laib never raises it again (laib Ablauf L-166), where „Nicht für
// mich“ would promise that someone else gets it; it is also the word of
// Laib's Inbox for a no.
const (
	saysAblehnenAdmins = "Diese Aufgabe ist für die Admins: ablehnen kann sie nur ein Admin."
	saysAblehnenAlt    = "Laib kann Aufgaben noch nicht ablehnen; das kommt mit dem nächsten Laib-Update. Die Aufgabe ist unverändert."
	ablehnenLaeuft     = `data-laeuft="Lehnt ab …"`
)

// ablehnenFrage is the once-only question before a no (the house's data-frage).
func ablehnenFrage(titel string) string {
	return `data-frage="` + html.EscapeString("Nicht mehr fragen? „"+titel+"“ ist dann abgelehnt und kommt nicht wieder.") + `"`
}

// aufgabeAblehnen is Deine Aufgaben's „Ablehnen“ (owner 2026-12-11: „Ich
// sollte auch die Möglichkeit haben, eine Aufgabe zu ‚ignorieren‘ oder
// abzulehnen.“): Laib's aufgabe ablehnen for the viewer, asked once on the
// page. Only the task's own may, as for Später. Done: the row folded in
// its place, „Abgelehnt“; refused: the sentence, the button as it was.
func aufgabeAblehnen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	if !fromHomes(r) {
		http.Error(w, "Das geht nur von Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	id, err := strconv.Atoi(r.PostForm.Get("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Welche Aufgabe? Die Nummer fehlt.", http.StatusBadRequest)
		return
	}
	user := r.Header.Get("Remote-User")
	ctx, cancel := context.WithTimeout(r.Context(), aufgabeWait)
	defer cancel()
	if said, code := aufgabeDarf(ctx, cfg.Laib, id, user, isAdmin(r), saysAblehnenAdmins); said != "" {
		http.Error(w, said, code)
		return
	}
	if _, err := cfg.Laib.AufgabeAblehnen(ctx, id, user); err != nil {
		said, code := ablehnenProblem(err)
		http.Error(w, said, code)
		return
	}
	log.Printf("homes: aufgabe #%d abgelehnt by %s", id, user)
	deineAufgabenSeite(w, r, cfg, spaeter{id: id, abgelehnt: true})
}

// ablehnenProblem is spaeterProblem, and a Laib from before ablehnen said so.
func ablehnenProblem(err error) (string, int) {
	if strings.Contains(err.Error(), "usage:") || strings.Contains(err.Error(), "unknown aufgabe") {
		return saysAblehnenAlt, http.StatusConflict
	}
	return spaeterProblem(err)
}

// ablehnenKnopf is a Laib task's „Ablehnen“, quiet beside Später: it asks
// once, then posts; "" for a row that is no Laib task of the viewer's.
func ablehnenKnopf(a aufgabe) string {
	if a.heute == "" || a.laib <= 0 {
		return ""
	}
	return `<form class=ablehnen method=post action=` + aufgabenPath + ` ` + ablehnenFrage(a.titel) + `><input type=hidden name=tun value=ablehnen><input type=hidden name=id value=` +
		strconv.Itoa(a.laib) + `><button class=leise ` + ablehnenLaeuft + `>Ablehnen</button></form>`
}

// ablehnenGefaltet is the row rejected just now: its title and that Laib asks no more.
func ablehnenGefaltet(a aufgabe) string {
	return `<li id=aufgabe-` + strconv.Itoa(a.laib) + ` class=gefaltet><span class=text><b>` + html.EscapeString(a.titel) + `</b>Abgelehnt. Laib fragt nicht mehr danach.</span></li>`
}

// boxAblehnen is the Box filter's „Ablehnen“ for task a.
func boxAblehnen(a laib.Aufgabe) string {
	return `<form method=post action=` + AufgabenPath + ` ` + ablehnenFrage(a.Titel) + `><input type=hidden name=tun value=ablehnen><input type=hidden name=id value=` +
		strconv.Itoa(a.ID) + `><button class=leise ` + ablehnenLaeuft + `>Ablehnen</button></form>`
}
