package pages

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/familie"
	kontaktnetz "github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// FamiliePath is Familie (homes ADR 0005 §2, the module familie): the
// viewer's family tree, generations as rows with partners side by side,
// each person with what she is for the viewer, read from the lines of her
// book „Familie“ and of the household's book (internal/familie); under it
// everyone the lines tie in elsewhere, every line as a list, and a way to
// add someone. A tap on a person opens the relation sheet. Only the
// viewer's own book: another person and an admin see theirs. It works
// without the archive.

// familieFehler is what went wrong in German, logged; "" nothing did.
func familieFehler(r *http.Request, was, me string, err error) string {
	if err == nil {
		return ""
	}
	for _, e := range []error{familie.ErrPasstNicht, familie.ErrText, familie.ErrNurHandy, familie.ErrWer, familie.ErrNichts, familie.ErrKeinHandy} {
		if err == e {
			return e.Error()
		}
	}
	protokoll.Printf("homes: familie: %s %s: %v", me, was, err)
	return texte.Von(r).T(texte.WerIstWerNichtGespeichert)
}

// nebeneinander orders a row: each partner right after the other.
func nebeneinander(ps []familie.Person, bm familie.Baum) []familie.Person {
	slices.SortStableFunc(ps, func(a, b familie.Person) int { return strings.Compare(a.Name, b.Name) })
	var out []familie.Person
	for _, p := range ps {
		if slices.ContainsFunc(out, func(o familie.Person) bool { return o.Key == p.Key }) {
			continue
		}
		out = append(out, p)
		for _, q := range ps {
			if q.Key != p.Key && !slices.ContainsFunc(out, func(o familie.Person) bool { return o.Key == q.Key }) &&
				slices.ContainsFunc(bm.Zwischen(p.Key, q.Key), func(rl kontaktnetz.Rolle) bool { return rl.Art == "partner" && !rl.Ex }) {
				out = append(out, q)
			}
		}
	}
	return out
}

// generationWort names a row: Großeltern, Eltern, Deine Generation, Kinder, Enkel.
func generationWort(r *http.Request, g int) string {
	sp := texte.Von(r)
	if g >= -3 && g <= 2 {
		return sp.T(texte.ID(fmt.Sprintf("familie.generation.%d", g+3)))
	}
	return fmt.Sprintf(sp.T(texte.FamilieGeneration), g)
}

// personPfad is the relation sheet of the person at key.
func personPfad(key string) string { return FamiliePersonPath + "?k=" + url.QueryEscape(key) }

// familieLink is a contact's way to its relation sheet, for whoever is signed in (ADR 0005 §2).
func familieLink(r *http.Request, cfg StartConfig, buch, uid string) string {
	if cfg.Familie == nil || r.Header.Get("Remote-User") == "" || uid == "" {
		return ""
	}
	key := familie.Haushalt + "/" + uid
	if buch == "privat" {
		key = familie.Handy + "/" + uid
	}
	return `<p class=weiter-in><a href="` + html.EscapeString(personPfad(key)) + `">` + html.EscapeString(texte.Von(r).T(texte.FamilieEintragen)) + `</a></p>`
}
