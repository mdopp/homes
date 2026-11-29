package pages

import (
	"cmp"
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/familie"
	kontaktnetz "github.com/mdopp/homes/internal/netz"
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
const FamiliePath = "/familie"

const familieStyle = `<style>.baum{margin:18px 0 0}.reihe{margin:0 0 14px}.reihe h2{margin:0 0 6px;font-size:.85rem;font-weight:600;color:var(--muted)}.reihe ul{display:flex;flex-wrap:wrap;gap:8px;list-style:none;margin:0;padding:0}
.reihe li{flex:0 1 auto;min-width:0}.reihe li.paar-mit{margin-left:-6px}.mensch{display:flex;flex-direction:column;justify-content:center;min-height:44px;padding:8px 12px;border-radius:14px;background:var(--card);border:1px solid var(--edge);color:var(--ink);text-decoration:none;overflow-wrap:anywhere}
.mensch b{font-weight:600}.mensch span{color:var(--muted);font-size:.85rem}.mensch.ich{border-color:var(--accent);background:var(--accent-soft)}.linien{list-style:none;margin:8px 0 0;padding:0}.linien li{padding:8px 0;border-bottom:1px solid var(--edge);overflow-wrap:anywhere}.linien li:last-child{border-bottom:0}
form.dazu{display:flex;flex-wrap:wrap;gap:8px;margin:10px 0 0}form.dazu select,form.dazu input{flex:1 1 100%;min-width:0;min-height:44px;font:inherit;color:var(--ink);background:var(--bg);border:1px solid var(--edge);border-radius:10px;padding:0 12px}form.dazu button{flex:1 1 auto}</style>`

// Familie is the page; its one post is „Das bin ich“ (tu=ich, k).
func Familie(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		me, email := r.Header.Get("Remote-User"), r.Header.Get("Remote-Email")
		if cfg.Familie == nil || me == "" {
			http.Redirect(w, r, KontaktePath, http.StatusSeeOther)
			return
		}
		sp := texte.Von(r)
		said, problem := "", ""
		if r.Method == http.MethodPost {
			if !fromHomes(r) {
				http.Error(w, "Das geht nur von Homes' eigener Seite.", http.StatusForbidden)
				return
			}
			r.ParseForm()
			var err error
			fetch(r, func(ctx context.Context) { err = cfg.Familie.IchSetzen(ctx, me, email, r.PostForm.Get("k")) })
			if said, problem = sp.T(texte.FamilieIchGesagt), familieFehler(r, "ich", me, err); problem != "" {
				said = ""
			}
		} else if !showOnly(w, r, sp.T(texte.FamilieTitel)) {
			return
		}
		var bm familie.Baum
		var err error
		fetch(r, func(ctx context.Context) { bm, err = cfg.Familie.Lesen(ctx, me, email) })
		b := kontakteHead(r, cfg, sp.T(texte.FamilieTitel), FamiliePath)
		b.WriteString(familieStyle + "<h1>" + html.EscapeString(sp.T(texte.FamilieTitel)) + "</h1>" + gesagt(said, problem))
		if err != nil {
			log.Printf("homes: familie: %s: %v", me, err)
			b.WriteString(gesagt("", sp.T(texte.WerIstWerNicht)))
			writePage(w, http.StatusOK, b)
			return
		}
		if bm.Fragen > 0 {
			b.WriteString(`<p class=weiter-in><a href="` + WerIstWerPath + `">` + html.EscapeString(fmt.Sprintf(sp.T(texte.FamilieFragen), bm.Fragen)) + `</a></p>`)
		}
		if bm.Ich == "" {
			b.WriteString(familieIchWahl(r, bm))
		} else {
			b.WriteString(familieBaum(r, bm))
		}
		b.WriteString(familieDazu(r, bm) + wieDas(texte.FamilieWie))
		writePage(w, http.StatusOK, b)
	}
}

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
	log.Printf("homes: familie: %s %s: %v", me, was, err)
	return texte.Von(r).T(texte.WerIstWerNichtGespeichert)
}

// familieIchWahl asks which card is hers, while none is: the tree starts there.
func familieIchWahl(r *http.Request, bm familie.Baum) string {
	sp, esc := texte.Von(r), html.EscapeString
	var b strings.Builder
	b.WriteString(`<p>` + esc(sp.T(texte.FamilieIchFrage)) + `</p><form method=post class=dazu><select name=k aria-label="` + esc(sp.T(texte.FamilieIchFrage)) + `">`)
	for _, p := range bm.Waehlbar {
		if p.Buch() != "familie" {
			b.WriteString(personOption(r, p, ""))
		}
	}
	b.WriteString(`</select><button data-laeuft="` + esc(sp.T(texte.WerIstWerLaeuft)) + `">` + esc(sp.T(texte.FamilieDasBinIch)) + `</button></form>`)
	return b.String()
}

// personOption is one person to pick: the name, where the card is, what tells it apart.
func personOption(r *http.Request, p familie.Person, gewaehlt string) string {
	sp := texte.Von(r)
	text := p.Name
	if p.Fuer != "" {
		text += " · " + p.Fuer
	}
	if wo := map[string]texte.ID{familie.Haushalt: texte.FamilieImHaushalt, familie.Handy: texte.FamilieAufDemHandy}[p.Buch()]; wo != "" {
		text += " (" + sp.T(wo) + cmp.Or(map[bool]string{true: ", " + p.Hinweis}[p.Hinweis != ""], "") + ")"
	}
	return `<option value="` + html.EscapeString(p.Key) + `"` + map[bool]string{true: " selected"}[p.Key == gewaehlt] + `>` + html.EscapeString(text) + `</option>`
}

// familieBaum is the tree: one row per generation of those her lines
// reach, partners side by side; then the ones tied in elsewhere, and every line.
func familieBaum(r *http.Request, bm familie.Baum) string {
	sp, esc := texte.Von(r), html.EscapeString
	reihen, weitere := map[int][]familie.Person{}, []familie.Person{}
	for _, p := range bm.Personen {
		switch {
		case p.Weg:
			reihen[p.Gen] = append(reihen[p.Gen], p)
		case slices.ContainsFunc(bm.Linien, func(l familie.Linie) bool { return l.X == p.Key || l.Y == p.Key }):
			weitere = append(weitere, p)
		}
	}
	var b strings.Builder
	b.WriteString(`<section class=baum>`)
	gens := make([]int, 0, len(reihen))
	for g := range reihen {
		gens = append(gens, g)
	}
	slices.Sort(gens)
	for _, g := range gens {
		b.WriteString(`<div class=reihe><h2>` + esc(generationWort(r, g)) + `</h2><ul>`)
		for _, p := range nebeneinander(reihen[g], bm) {
			b.WriteString(`<li>` + menschLink(r, p, bm.Ich) + `</li>`)
		}
		b.WriteString(`</ul></div>`)
	}
	if len(gens) == 1 && len(reihen[0]) == 1 {
		b.WriteString(`<p class=k>` + esc(sp.T(texte.FamilieLeer)) + `</p>`)
	}
	if len(weitere) > 0 {
		b.WriteString(`<div class=reihe><h2>` + esc(sp.T(texte.FamilieWeitere)) + `</h2><ul>`)
		for _, p := range weitere {
			b.WriteString(`<li>` + menschLink(r, p, bm.Ich) + `</li>`)
		}
		b.WriteString(`</ul></div>`)
	}
	b.WriteString(`</section>`)
	if len(bm.Linien) > 0 {
		b.WriteString(`<details class=wie><summary>` + esc(fmt.Sprintf(sp.T(texte.FamilieAlleLinien), len(bm.Linien))) + `</summary><ul class=linien>`)
		for _, l := range bm.Linien {
			x, _ := bm.Von(l.X)
			y, _ := bm.Von(l.Y)
			b.WriteString(`<li><a href="` + esc(personPfad(l.X)) + `">` + esc(x.Name) + `</a> ` + esc(fmt.Sprintf(sp.T(texte.FamilieIstVon), l.Rolle.Wort(), y.Name)) + `</li>`)
		}
		b.WriteString(`</ul></details>`)
	}
	return b.String()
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

// menschLink is one person's box: the name, what she is for the viewer.
func menschLink(r *http.Request, p familie.Person, ich string) string {
	sp, esc := texte.Von(r), html.EscapeString
	fuer := p.Fuer
	if p.Key == ich {
		fuer = sp.T(texte.FamilieDu)
	}
	name := p.Name
	if p.Tot {
		name += " †"
	}
	return `<a class="mensch` + map[bool]string{true: " ich"}[p.Key == ich] + `" href="` + esc(personPfad(p.Key)) + `"><b>` + esc(name) + `</b>` +
		map[bool]string{true: `<span>` + esc(fuer) + `</span>`}[fuer != ""] + `</a>`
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

// familieDazu is „Jemanden hinzufügen“: a card of hers, or someone new by name.
func familieDazu(r *http.Request, bm familie.Baum) string {
	sp, esc := texte.Von(r), html.EscapeString
	var b strings.Builder
	b.WriteString(`<h2>` + esc(sp.T(texte.FamilieDazu)) + `</h2><form class=dazu action="` + FamiliePersonPath + `"><select name=k aria-label="` + esc(sp.T(texte.FamilieDazu)) + `">`)
	for _, p := range bm.Waehlbar {
		if p.Key != bm.Ich && !p.Weg {
			b.WriteString(personOption(r, p, ""))
		}
	}
	b.WriteString(`</select><button data-laeuft="` + esc(sp.T(texte.FamilieOeffnet)) + `">` + esc(sp.T(texte.FamilieWeiter)) + `</button></form>`)
	b.WriteString(`<form class=dazu action="` + FamiliePersonPath + `"><input name=neu maxlength=80 autocomplete=off placeholder="` + esc(sp.T(texte.FamilieNeuName)) + `" aria-label="` + esc(sp.T(texte.FamilieNeuName)) +
		`"><button data-laeuft="` + esc(sp.T(texte.FamilieOeffnet)) + `">` + esc(sp.T(texte.FamilieNeu)) + `</button></form>`)
	return b.String()
}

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
