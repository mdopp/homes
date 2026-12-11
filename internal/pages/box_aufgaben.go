package pages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/laib"
)

// AufgabenPath is where Deine Aufgaben's Box filter ticks off a Box-Aufgabe
// or moves its reminder (haus#115, laib#667): the box's own to-dos — a
// second disk, the off-box backup, flashing the Voice PE — that are box
// topics, not code. Admins only; laib records homes:<who> as who did it.
// A GET (the Box tab's old address) leads to the filter (homes#362).
const AufgabenPath = "/box/aufgaben"

// boxAufgabenPfad is the Box filter of Deine Aufgaben.
const boxAufgabenPfad = aufgabenPath + "?nur=box"

// aufgabeWait is how long a tick may take before the page says so.
var aufgabeWait = 20 * time.Second

const (
	saysAufgabenNone   = "Keine offene Box-Aufgabe."
	saysAufgabenNoTool = "Homes darf die Box-Aufgaben noch nicht lesen: Laib gibt dem Homes-Zugang das Verb aufgabe mit dem Vorschlag der Standard-Verben, den der Besitzer in der Inbox freigibt."
	saysAufgabeDown    = "Laib antwortet gerade nicht; die Aufgabe ist unverändert. Versuch es gleich noch einmal."
	aufgabenDone       = 7 // days a ticked-off one is still shown
)

// aufgabeRef is "Box-Aufgabe #N" in a line laib wrote: a link to it.
var aufgabeRef = regexp.MustCompile(`Box-Aufgabe #(\d+)`)

// linkAufgaben makes each "Box-Aufgabe #N" in escaped text a link to its
// place on the page (a finding deferred to it, laib#667).
func linkAufgaben(escaped string) string {
	return aufgabeRef.ReplaceAllString(escaped, `<a href="`+boxAufgabenPfad+`#aufgabe-$1">Box-Aufgabe #$1</a>`)
}

// Aufgaben answers the card's three POSTs: tun=erledigt (id), tun=spaeter
// (id, erinnern JJJJ-MM-TT) and tun=ablehnen (id, asked once on the page). Done: the Box page with the card saying so;
// refused or failed: laib's sentence, the page as it was (homesScript).
func Aufgaben(cfg BoxConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, boxAufgabenPfad, http.StatusFound)
			return
		}
		if !adminOnly(w, r) {
			return
		}
		if !fromHomes(r) {
			http.Error(w, "Das geht nur von Homes' eigener Seite.", http.StatusForbidden)
			return
		}
		r.ParseForm()
		id, err := strconv.Atoi(r.PostForm.Get("id"))
		if err != nil || id <= 0 {
			http.Error(w, "Welche Box-Aufgabe? Die Nummer fehlt.", http.StatusBadRequest)
			return
		}
		who := r.Header.Get("Remote-User")
		ctx, cancel := context.WithTimeout(r.Context(), aufgabeWait)
		defer cancel()
		var said string
		switch r.PostForm.Get("tun") {
		case "erledigt":
			said, err = cfg.Laib.AufgabeErledigt(ctx, id, who)
		case "spaeter":
			day := r.PostForm.Get("erinnern")
			t, perr := time.ParseInLocation("2006-01-02", day, time.Local)
			if perr != nil {
				http.Error(w, "Wann soll Laib wieder erinnern? Ein Datum fehlt.", http.StatusBadRequest)
				return
			}
			if !t.After(time.Now()) {
				http.Error(w, "Das Datum muss nach heute liegen.", http.StatusBadRequest)
				return
			}
			said, err = cfg.Laib.AufgabeSpaeter(ctx, id, day, who)
		case "ablehnen": // laib Ablauf L-169
			if said, err = cfg.Laib.AufgabeAblehnen(ctx, id, who); err != nil {
				said, code := ablehnenProblem(err)
				http.Error(w, said, code)
				return
			}
		default:
			http.Error(w, "Das geht hier nicht.", http.StatusBadRequest)
			return
		}
		if err != nil {
			said, code := aufgabeProblem(err)
			http.Error(w, said, code)
			return
		}
		log.Printf("homes: box-aufgabe #%d %s by %s", id, r.PostForm.Get("tun"), who)
		fam := cfg.Family
		fam.Laib = cfg.Laib
		boxAufgabenSeite(w, r, fam, said)
	}
}

// aufgabeProblem is laib's refusal as laib says it ("Box-Aufgabe #9 gibt es
// nicht"), else a sentence for what did not answer, and its status code.
func aufgabeProblem(err error) (string, int) {
	switch {
	case errors.Is(err, laib.ErrNoTool):
		return saysAufgabenNoTool, http.StatusForbidden
	case strings.HasPrefix(err.Error(), "laib aufgabe: "):
		return strings.TrimPrefix(err.Error(), "laib aufgabe: "), http.StatusConflict
	}
	log.Printf("homes: box-aufgabe: %v", err)
	return saysAufgabeDown, http.StatusBadGateway
}

// day is a JJJJ-MM-TT date as the page says it: "25.10.".
func day(s string) string {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return s
	}
	return t.Format("02.01.")
}

// aufgabenCard is the Box filter: the keys the box waits for (laib#1195),
// each to its form and back to homes (Homes' address); the open tasks, the
// due first, then those without a reminder, then the deferred by date;
// each with Erledigt and Später; below, those ticked off in the last week,
// a person's tick apart from Laib's own. said is a POST's outcome on top.
func aufgabenCard(ctx context.Context, c *laib.Client, now time.Time, homes, said, problem string) string {
	var b strings.Builder
	all, err := c.BoxAufgaben(ctx)
	if err != nil {
		if errors.Is(err, laib.ErrNoTool) {
			b.WriteString("<p class=k>" + html.EscapeString(saysAufgabenNoTool) + "</p>")
		} else {
			log.Printf("homes: box-aufgaben: %v", err)
			b.WriteString("<p class=rot>" + html.EscapeString(saysAufgabeDown) + "</p>")
		}
		return b.String()
	}
	today := now.Format("2006-01-02")
	var open, done []laib.Aufgabe
	for _, a := range all.Aufgaben {
		if a.Fuer != "" && a.Fuer != "admins" { // the household's and a person's are under Einrichtung (laib#878, haus#188)
			continue
		}
		if !a.Zu() {
			open = append(open, a)
		} else if t, err := time.Parse("2006-01-02", zuAm(a)); err == nil && now.Sub(t) < aufgabenDone*24*time.Hour {
			done = append(done, a)
		}
	}
	rank := func(a laib.Aufgabe) int {
		switch {
		case a.Erinnern != "" && a.Erinnern <= today:
			return 0
		case a.Erinnern == "":
			return 1
		}
		return 2
	}
	sort.SliceStable(open, func(i, j int) bool {
		ri, rj := rank(open[i]), rank(open[j])
		if ri != rj {
			return ri < rj
		}
		if open[i].Erinnern != open[j].Erinnern {
			return open[i].Erinnern < open[j].Erinnern
		}
		return open[i].ID < open[j].ID
	})
	due := 0
	for _, a := range open {
		if rank(a) == 0 {
			due++
		}
	}
	extra := fmt.Sprintf("%d offen", len(open))
	if due > 0 {
		extra += fmt.Sprintf(" · <span class=gelb>%d fällig</span>", due)
	}
	b.WriteString("<p class=k>" + extra + "</p>") // the page's h1 names it
	b.WriteString(gesagt(said, problem))
	zurueck := "&zurueck=" + url.QueryEscape(homes+boxAufgabenPfad)
	waits := boxSchluessel(&b, all.Schluessel, zurueck)
	if len(open) == 0 {
		b.WriteString("<p class=k>" + saysAufgabenNone + "</p>")
	}
	later := now.AddDate(0, 0, 7).Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")
	b.WriteString("<ul class=aufgaben>")
	for _, a := range open {
		id := strconv.Itoa(a.ID)
		fmt.Fprintf(&b, "<li id=aufgabe-%s><b>%s</b>", id, boxTitel(a, cmp.Or(waits[a.ID], keyWay(a, zurueck))))
		if a.Warum != "" {
			b.WriteString("<span class=text>" + mitLinks(a.Warum) + "</span>")
		}
		meta := "#" + id + " · seit " + day(a.Seit)
		switch rank(a) {
		case 0:
			meta += " · <span class=gelb>fällig seit " + day(a.Erinnern) + "</span>"
		case 2:
			meta += " · erinnert am " + day(a.Erinnern)
		}
		if a.FertigWenn != "" {
			meta += " · Laib hakt sie selbst ab, wenn der Befund (" + html.EscapeString(a.FertigWenn) + ") weg ist"
		}
		b.WriteString("<span class=wann>" + meta + "</span><div class=aufgabe-tun>")
		b.WriteString(`<form method=post action=` + AufgabenPath + `><input type=hidden name=tun value=erledigt><input type=hidden name=id value=` + id +
			`><button data-laeuft="Hakt ab …">Erledigt</button></form>`)
		b.WriteString(`<form method=post action=` + AufgabenPath + ` class=spaeter><input type=hidden name=tun value=spaeter><input type=hidden name=id value=` + id +
			`><label>Erinnern am <input type=date name=erinnern value=` + later + ` min=` + tomorrow + ` required></label><button data-laeuft="Stellt zurück …">Später</button></form>`)
		b.WriteString(boxAblehnen(a) + "</div></li>")
	}
	b.WriteString("</ul>")
	if len(done) > 0 {
		b.WriteString("<details><summary>Zuletzt erledigt oder abgelehnt (" + strconv.Itoa(len(done)) + ")</summary><ul class=zeilen>")
		for _, a := range done {
			var who string
			switch { // Laib prefixes the actor with the hand's name: "homes:"
			case a.Abgelehnt != nil:
				who = "abgelehnt von " + html.EscapeString(strings.TrimPrefix(a.Abgelehnt.Von, "homes:"))
			case a.Erledigt.Von == "laib":
				who = "Laib: erledigt, der Befund ist weg"
			default:
				who = "von " + html.EscapeString(strings.TrimPrefix(a.Erledigt.Von, "homes:"))
			}
			fmt.Fprintf(&b, "<li id=aufgabe-%d><span class=was><b>%s</b><span class=wann>#%d · %s · %s</span></span></li>", a.ID, html.EscapeString(a.Titel), a.ID, day(zuAm(a)), who)
		}
		b.WriteString("</ul></details>")
	}
	return aufgabenStyle + b.String()
}

// zuAm is the day a closed task was done or rejected.
func zuAm(a laib.Aufgabe) string {
	if a.Abgelehnt != nil {
		return a.Abgelehnt.Am
	}
	return a.Erledigt.Am
}

// boxSchluessel writes the keys the box waits for that no task names, each
// to its form; the others are their task's way, by its id.
func boxSchluessel(b *strings.Builder, keys []laib.Schluessel, zurueck string) map[int]string {
	waits := map[int]string{}
	for _, k := range keys {
		if k.Aufgabe > 0 {
			waits[k.Aufgabe] = k.Link + zurueck
		} else if k.Link != "" {
			b.WriteString(`<ul class=aufgaben>` + aufgabeZeile(aufgabe{titel: cmp.Or(k.Label, k.Name), warum: k.Warum, href: k.Link + zurueck, extern: "Schlüssel eintragen"}) + `</ul>`)
		}
	}
	return waits
}

// boxTitel is a task's title, a link to its key's form on Laib's page when weg is one.
func boxTitel(a laib.Aufgabe, weg string) string {
	if weg == "" {
		return html.EscapeString(a.Titel)
	}
	return `<a href="` + html.EscapeString(weg) + `">` + html.EscapeString(a.Titel) + `</a>`
}

// keyWay is a task's key form with the way back; "" for another way.
func keyWay(a laib.Aufgabe, zurueck string) string {
	if a.Weg != nil && a.Weg.Link != "" {
		return a.Weg.Link + zurueck
	}
	return ""
}

const aufgabenStyle = `<style>.aufgaben{list-style:none;margin:10px 0 0;padding:0}.aufgaben>li{padding:12px 0;border-top:1px solid var(--line)}.aufgaben b{display:block}
.aufgaben .text{display:block;font-size:.85rem;color:var(--muted);margin:2px 0 0;overflow-wrap:anywhere}.aufgaben .wann{display:block;font-size:.75rem;color:var(--muted);margin:4px 0 0}
.aufgabe-tun{display:flex;flex-wrap:wrap;gap:8px;align-items:flex-end;margin:8px 0 0}.aufgabe-tun form{display:flex;gap:8px;align-items:flex-end;flex-wrap:wrap;margin:0}
.aufgabe-tun label{display:flex;flex-direction:column;font-size:.75rem;color:var(--muted)}.aufgabe-tun input[type=date]{min-height:44px;min-width:9.5rem;font:inherit;color:var(--ink);background:var(--card);border:1px solid var(--edge);border-radius:12px;padding:0 10px}</style>`
