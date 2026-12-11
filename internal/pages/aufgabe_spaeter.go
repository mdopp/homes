package pages

import (
	"context"
	"errors"
	"html"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/laib"
)

// spaeter is a task just put off: its id and the day, or rejected; zero for none.
type spaeter struct {
	id        int
	bis       string
	abgelehnt bool // rejected just now (aufgabe_ablehnen.go)
}

const (
	saysSpaeterNoTool = "Homes darf das noch nicht – die Freigabe liegt in Laibs Inbox beim Besitzer."
	saysSpaeterWeg    = "Diese Aufgabe gibt es nicht mehr. Lade die Seite neu."
	saysSpaeterAdmins = "Diese Aufgabe ist für die Admins: zurückstellen kann sie nur ein Admin."
)

// aufgabeSpaeter is Deine Aufgaben's POST: a Laib task put off (owner
// 2026-11-29: „wenigstens … die Möglichkeit, Aufgaben zurückzustellen“).
// id and bis (JJJJ-MM-TT) put it off through Laib's aufgabe
// zurueckstellen, id and rueckgaengig bring it back today, as Laib has no
// other way to lift it. Only the task's own may: a person's that person,
// the admins' an admin, everyone's anyone (Laib lets Homes put off any
// task it sees, so Homes asks). Done: the page with the row folded in
// place; refused: Laib's sentence, the button as it was.
func aufgabeSpaeter(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	if !fromHomes(r) {
		http.Error(w, "Das geht nur von Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	r.ParseForm()
	id, err := strconv.Atoi(r.PostForm.Get("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Welche Aufgabe? Die Nummer fehlt.", http.StatusBadRequest)
		return
	}
	now, _ := cfg.clock()
	heute, bis, zurueck := now.Format(time.DateOnly), r.PostForm.Get("bis"), r.PostForm.Get("rueckgaengig") != ""
	if _, err := time.Parse(time.DateOnly, bis); !zurueck && (err != nil || bis <= heute) {
		http.Error(w, "Bis wann? Ein Tag nach heute fehlt.", http.StatusBadRequest)
		return
	} else if zurueck {
		bis = heute
	}
	user := r.Header.Get("Remote-User")
	ctx, cancel := context.WithTimeout(r.Context(), aufgabeWait)
	defer cancel()
	if said, code := aufgabeDarf(ctx, cfg.Laib, id, user, isAdmin(r), saysSpaeterAdmins); said != "" {
		http.Error(w, said, code)
		return
	}
	if _, err := cfg.Laib.AufgabeSpaeter(ctx, id, bis, user); err != nil {
		said, code := spaeterProblem(err)
		http.Error(w, said, code)
		return
	}
	log.Printf("homes: aufgabe #%d bis %s by %s", id, bis, user)
	deineAufgabenSeite(w, r, cfg, map[bool]spaeter{false: {id: id, bis: bis}}[zurueck])
}

// aufgabeDarf: may user put off or reject open task id? "" when so, else
// the sentence (nurAdmins for the admins' one) and its code.
func aufgabeDarf(ctx context.Context, c *laib.Client, id int, user string, admin bool, nurAdmins string) (string, int) {
	la, err := c.MeineAufgaben(ctx, user)
	if err != nil {
		return spaeterProblem(err)
	}
	for _, t := range la.Aufgaben {
		if t.ID == id && !t.Zu() && fuerDich(t, user, admin) {
			return "", 0
		} else if t.ID == id && !t.Zu() && !strings.HasPrefix(t.Fuer, "person:") {
			return nurAdmins, http.StatusForbidden
		}
	}
	return saysSpaeterWeg, http.StatusConflict
}

// spaeterProblem is aufgabeProblem, with what Homes may not yet said for this button.
func spaeterProblem(err error) (string, int) {
	if errors.Is(err, laib.ErrNoTool) {
		return saysSpaeterNoTool, http.StatusForbidden
	}
	return aufgabeProblem(err)
}

// fuerDich: is a Laib task the viewer's — the admins' for an admin, everyone's, their own?
func fuerDich(t laib.Aufgabe, user string, admin bool) bool {
	switch t.Fuer {
	case "", "admins":
		return admin
	case "alle":
		return true
	}
	return t.Fuer == "person:"+user
}

// nochOffen counts the open rows, the one folded just now not among them.
func nochOffen(open []aufgabe) (n int) {
	for _, a := range open {
		if a.bis == "" && !a.abgelehnt {
			n++
		}
	}
	return n
}

// spaeterKnopf is a Laib task's „Später“: a button (class klappt, the
// script's) opening a week, a month and a day of one's own below it, each
// pressed saying „Stellt zurück …“; without script the choices stand there
// plain (spaeterStyle's noscript); it lies over the row's own link, which
// covers the whole row (.karte li a::after). "" for a row that is no Laib
// task of the viewer's.
func spaeterKnopf(a aufgabe) string {
	heute, err := time.Parse(time.DateOnly, a.heute)
	if err != nil || a.laib <= 0 {
		return ""
	}
	id := `<input type=hidden name=id value=` + strconv.Itoa(a.laib) + `>`
	wahl := func(d time.Time, sagt string) string {
		return `<button name=bis value=` + d.Format(time.DateOnly) + ` data-laeuft="Stellt zurück …">` + sagt + `</button>`
	}
	wo := `spaeter-` + strconv.Itoa(a.laib)
	return `<div class=spaeter><button type=button class=klappt aria-expanded=false aria-controls=` + wo + `>Später</button><div id=` + wo + ` class=aufgabe-tun hidden><form method=post action=` + aufgabenPath + `>` + id +
		wahl(heute.AddDate(0, 0, 7), "In einer Woche") + wahl(heute.AddDate(0, 1, 0), "In einem Monat") + `</form>` +
		`<form method=post action=` + aufgabenPath + `>` + id + `<label>Datum … <input type=date name=bis min=` + heute.AddDate(0, 0, 1).Format(time.DateOnly) +
		` required></label><button data-laeuft="Stellt zurück …">Zurückstellen</button></form></div></div>`
}

// spaeterGefaltet is the row put off just now: its title, until when, and Rückgängig.
func spaeterGefaltet(a aufgabe) string {
	return `<li id=aufgabe-` + strconv.Itoa(a.laib) + ` class=gefaltet><span class=text><b>` + html.EscapeString(a.titel) + `</b>Zurückgestellt bis ` + kurzerTag(a.bis) +
		`</span><form method=post action=` + aufgabenPath + `><input type=hidden name=id value=` + strconv.Itoa(a.laib) +
		`><input type=hidden name=rueckgaengig value=1><button data-laeuft="Holt zurück …">Rückgängig</button></form></li>`
}

// kurzerTag is a JJJJ-MM-TT day as a sentence says it: „6. Dez.“
func kurzerTag(s string) string {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return s
	}
	m := []rune(months[t.Month()-1])
	if len(m) > 4 {
		m = append(m[:3], '.')
	}
	return strconv.Itoa(t.Day()) + ". " + string(m)
}

const spaeterStyle = `<style>.aufgaben .spaeter{position:relative;z-index:1}.aufgaben .spaeter>.klappt{display:block;min-height:44px;margin:4px 0 0;padding:0;background:none;border:0;color:var(--muted);font:inherit;cursor:pointer}.aufgaben .spaeter>[hidden]{display:none}
.aufgaben form.ablehnen{margin:0}.aufgaben form.ablehnen .leise{display:block;min-height:44px;padding:0;font:inherit;text-decoration:none;color:var(--muted)}.aufgaben .gefaltet{display:flex;flex-wrap:wrap;gap:4px 12px;align-items:center}.aufgaben .gefaltet b{display:inline;margin-right:8px}.aufgaben .gefaltet form{margin:0}</style><noscript><style>.aufgaben .spaeter>.klappt{display:none}.aufgaben .spaeter>[hidden]{display:flex}</style></noscript>`
