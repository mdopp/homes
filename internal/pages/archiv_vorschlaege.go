package pages

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/familie"
	kontaktnetz "github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/plugin"
	"github.com/mdopp/homes/internal/uebernahme"
)

// The archive's live suggestions in Homes (ADR 0005 §2, §4): relations
// in Wer ist wer?'s one question list, one at a time, marked „Vorschlag
// aus deinem Archiv · aus euren Nachrichten“ with „Warum? Im Archiv
// ansehen ›“; and Fürs Telefonbuch, a page of at most 50 lines with ticks
// and one Übernehmen. Asked live for the viewer's own archive only, never
// kept: a tap asks again for the row by its id, Homes writes the fact
// (the relation sheet's writer, the phone corrections /intern/telefonbuch
// writes), then tells the archive. A nein is kept as the opaque id only.
const (
	TelefonbuchPath     = KontaktePath + "/telefonbuch"
	WerIstWerArchivPath = WerIstWerPath + "/archiv"
)

var archivQuelle = map[string]string{"nachrichten": "aus euren Nachrichten", "gruppe": "aus einer gemeinsamen Gruppe", "karte": "aus einer Karte", "mail": "aus einer Mail", "fotos": "aus Fotos"}

// archivZu is what a page says while the archive is closed: how many
// wait (the report's count, with its date) and the way to open it.
func archivZu(r *http.Request, cfg StartConfig, zurueck string) string {
	now, loc := cfg.clock()
	out := ""
	if s, ok := archivPlugin(r, cfg, false); ok {
		neu, alt := s.Berichte()
		if i := slices.IndexFunc(append(neu.Zeilen, alt...), func(z plugin.BerichtZeile) bool { return z.ID == "vorschlaege" && z.Zahl != nil }); i >= 0 {
			z := append(neu.Zeilen, alt...)[i]
			out = fmt.Sprintf(`<p>%d Vorschläge warten in deinem Archiv <span class=k>(Stand %s)</span>.</p>`, *z.Zahl, esc(dayWord(z.Stand, now, loc)))
		}
	}
	return out + fmt.Sprintf(`<p>Öffne dein Archiv, dann siehst du sie hier.</p><form method=get action="%s"><input type=hidden name=zurueck value="%s"><button data-laeuft="Öffnet dein Archiv …">Archiv öffnen</button></form>`,
		esc(cfg.ArchivURL+"/tresor"), esc(strings.TrimRight(cfg.PublicURL, "/")+zurueck))
}

// archivLiveFehler is a live read's failure in plain words; "" none.
func archivLiveFehler(r *http.Request, cfg StartConfig, err error, zurueck string) string {
	switch {
	case errors.Is(err, plugin.ErrZu):
		return archivZu(r, cfg, zurueck)
	case err != nil:
		log.Printf("homes: archive live for %s: %v", r.Header.Get("Remote-User"), err)
		return `<p>Dein Archiv antwortet nicht. Lade die Seite gleich noch einmal.</p>`
	}
	return ""
}

func archivEnde(e *plugin.Ende) string {
	switch {
	case e.Haushalt != "":
		return familie.Haushalt + "/" + e.Haushalt
	case e.Handy != "":
		return familie.Handy + "/" + e.Handy
	}
	return familie.Neu + e.Name
}

// WerIstWerArchiv is the question list's live part (GET) and her answer (POST).
func WerIstWerArchiv(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		me := r.Header.Get("Remote-User")
		w.Header().Set("Cache-Control", "no-store")
		if !cfg.Archive[me] || cfg.Plugins == nil { // only her own archive's (ADR 0005 §4)
			http.Error(w, "", http.StatusNotFound)
			return
		}
		var vs []plugin.Vorschlag
		var err error
		fetch(r, func(ctx context.Context) { vs, err = cfg.Plugins.Vorschlaege(ctx, me, "beziehung") })
		if r.Method == http.MethodPost {
			if !fromHomes(r) || cfg.Familie == nil {
				http.Error(w, "Das geht nur von Homes' eigener Seite.", http.StatusForbidden)
				return
			}
			http.Redirect(w, r, WerIstWerPath+"?archiv="+url.QueryEscape(archivAntwort(r, cfg, vs, err)), http.StatusSeeOther)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if f := archivLiveFehler(r, cfg, err, WerIstWerPath); f != "" || len(vs) == 0 {
			w.Write([]byte(`<section class=paar><h2>Vorschläge aus deinem Archiv</h2>` + f + map[bool]string{true: `<p class=k>Gerade schlägt dein Archiv nichts vor.</p>`}[f == ""] + `</section>`))
			return
		}
		v := vs[0]
		fmt.Fprintf(w, `<section class=paar><p class=k>Vorschlag aus deinem Archiv · %s</p><h2>Ist %s %s von %s?</h2><form method=post action="%s" class=knoepfe><input type=hidden name=id value="%s">`+
			`<button name=antwort value=ja data-laeuft="Trägt ein …">Ja</button><button name=antwort value=nein data-laeuft="Merkt es …">Nein</button><button name=antwort value=spaeter class=leise>Später</button><button name=antwort value=weissnicht class=leise>Weiß ich nicht</button></form>`,
			esc(archivQuelle[v.Quelle]), esc(v.X.Name), esc(kontaktnetz.Rolle{Art: v.Rolle}.Wort()), esc(v.Y.Name), WerIstWerArchivPath, esc(v.ID))
		if v.Warum != "" {
			fmt.Fprintf(w, `<p class=warum><a href="%s">Warum? Im Archiv ansehen ›</a></p>`, esc(v.Warum))
		}
		if len(vs) > 1 {
			fmt.Fprintf(w, `<p class=k>Noch %d danach.</p>`, len(vs)-1)
		}
		w.Write([]byte(`</section>`))
	}
}

// archivAntwort writes what she said about the live row id, then tells the archive; the outcome's key.
func archivAntwort(r *http.Request, cfg StartConfig, vs []plugin.Vorschlag, err error) string {
	me, email, antwort := r.Header.Get("Remote-User"), r.Header.Get("Remote-Email"), r.PostFormValue("antwort")
	i := slices.IndexFunc(vs, func(v plugin.Vorschlag) bool { return v.ID == r.PostFormValue("id") })
	switch {
	case err != nil:
		return "zu"
	case i < 0 || vs[i].Y == nil || !slices.Contains([]string{"ja", "nein", "spaeter", "weissnicht"}, antwort):
		return "weg"
	}
	v := vs[i]
	fetch(r, func(ctx context.Context) {
		if antwort == "ja" {
			if _, _, err = cfg.Familie.Setzen(ctx, me, email, archivEnde(&v.X), archivEnde(v.Y), familie.Bogen{Rollen: []kontaktnetz.Rolle{{Art: v.Rolle}}}); err != nil {
				return // not written: the archive is not told, the question stays
			}
		}
		if e := cfg.Plugins.Entscheiden(ctx, v.Plugin, me, []plugin.Entscheid{{ID: v.ID, Antwort: antwort}}); e != nil && antwort != "ja" && antwort != "nein" {
			err = e // a ja is in her book, a nein kept by Homes; später and weiß nicht need the archive
		}
	})
	if err != nil {
		log.Printf("homes: archive suggestion for %s, %s: %v", me, antwort, err)
		return "fehler"
	}
	return antwort
}

// archivGesagt is the answer's sentence on Wer ist wer?.
var archivGesagt = map[string][2]string{
	"ja": {"Eingetragen. Homes hat die Beziehung in dein Adressbuch geschrieben.", ""}, "nein": {"Gemerkt: Dein Archiv schlägt das nicht wieder vor.", ""},
	"spaeter": {"Später: Der Vorschlag kommt wieder.", ""}, "weissnicht": {"Gemerkt: Dein Archiv fragt das nicht wieder.", ""},
	"zu": {"", "Dein Archiv ist inzwischen zu. Öffne es, dann geht es weiter."}, "weg": {"", "Diesen Vorschlag gibt es nicht mehr."},
	"fehler": {"", "Das ging gerade nicht. Versuch es gleich noch einmal."},
}

// Telefonbuch is Fürs Telefonbuch: the live lines, and her ticks (POST tu nehmen|nein, id …).
func Telefonbuch(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		me := r.Header.Get("Remote-User")
		if me == "" || !cfg.Archive[me] || cfg.Plugins == nil {
			http.Redirect(w, r, KontaktePath, http.StatusSeeOther)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		var vs []plugin.Vorschlag
		var err error
		fetch(r, func(ctx context.Context) { vs, err = cfg.Plugins.Vorschlaege(ctx, me, "telefonbuch") })
		if r.Method == http.MethodPost {
			if !fromHomes(r) {
				http.Error(w, "Das geht nur von Homes' eigener Seite.", http.StatusForbidden)
				return
			}
			r.ParseForm()
			http.Redirect(w, r, TelefonbuchPath+"?"+telNehmen(r, cfg, vs, err).Encode(), http.StatusSeeOther)
			return
		}
		b := familyHead(r, cfg, "Fürs Telefonbuch", "Kontakte")
		b.WriteString(archivStyle + `<h1>Fürs Telefonbuch</h1>` + telGesagt(r.URL.Query()))
		if f := archivLiveFehler(r, cfg, err, TelefonbuchPath); f != "" {
			b.WriteString(`<section class="karte archiv">` + f + `</section>`)
		} else if len(vs) == 0 {
			b.WriteString(`<p class=k>Gerade schlägt dein Archiv nichts fürs Telefonbuch vor.</p>`)
		} else {
			b.WriteString(`<form method=post action="` + TelefonbuchPath + `" class="karte archiv"><p class=k>Aus deinem Archiv, nur für dich, solange es offen ist. Was du übernimmst, kommt auf dein Handy.</p><ul>`)
			for _, v := range vs {
				fmt.Fprintf(b, `<li><label class=haken><input type=checkbox name=id value="%s"> %s <span class=k>%s</span></label></li>`, esc(v.ID), esc(telSatz(v)), esc(archivQuelle[v.Quelle]))
			}
			b.WriteString(`</ul><p class=knoepfe><button name=tu value=nehmen data-laeuft="Überträgt …">Übernehmen</button> <button name=tu value=nein class=leise data-laeuft="Merkt es …">Nicht vorschlagen</button></p></form>`)
		}
		writePage(w, http.StatusOK, b)
	}
}

// telSatz is a line as she reads it: „Thomas Roth: in die Gruppe „Kita““.
func telSatz(v plugin.Vorschlag) string {
	switch {
	case v.Gruppe != "":
		return v.X.Name + ": in die Gruppe „" + v.Gruppe + "“"
	case v.Ueber != "":
		return v.X.Name + ": kennengelernt über " + v.Ueber
	}
	return v.X.Name + ": Zusatz „" + v.Zusatz + "“"
}

// telNehmen takes or refuses the ticked lines; what happened, for the page.
func telNehmen(r *http.Request, cfg StartConfig, vs []plugin.Vorschlag, err error) url.Values {
	me, tu := r.Header.Get("Remote-User"), r.PostFormValue("tu")
	if err != nil {
		return url.Values{"m": {"zu"}}
	}
	var gewaehlt []plugin.Vorschlag
	for _, v := range vs {
		if slices.Contains(r.PostForm["id"], v.ID) && v.X.Handy != "" {
			gewaehlt = append(gewaehlt, v)
		}
	}
	if len(gewaehlt) == 0 {
		return url.Values{"m": {"nichts"}}
	}
	var es []plugin.Entscheid
	nicht := 0
	fetch(r, func(ctx context.Context) {
		if tu != "nehmen" {
			for _, v := range gewaehlt {
				es = append(es, plugin.Entscheid{ID: v.ID, Antwort: "nein"})
			}
		} else if es, nicht, err = telUebernehmen(ctx, cfg, me, gewaehlt); err != nil {
			return
		}
		if len(es) > 0 {
			if e := cfg.Plugins.Entscheiden(ctx, gewaehlt[0].Plugin, me, es); e != nil {
				log.Printf("homes: Fürs Telefonbuch for %s: the archive was not told: %v", me, e) // taken: the archive sees it on the card
			}
		}
	})
	if err != nil {
		log.Printf("homes: Fürs Telefonbuch for %s: %v", me, err)
		return url.Values{"m": {"fehler"}}
	}
	return url.Values{"m": {tu}, "n": {strconv.Itoa(len(es))}, "nicht": {strconv.Itoa(nicht)}}
}

// telUebernehmen keeps the lines gewaehlt as corrections for me's phone;
// the ones taken (or there already) as a ja each, and how many did not go.
func telUebernehmen(ctx context.Context, cfg StartConfig, me string, gewaehlt []plugin.Vorschlag) (es []plugin.Entscheid, nicht int, err error) {
	var zs []uebernahme.TelefonbuchZeile
	for _, v := range gewaehlt {
		art := map[bool]string{true: "gruppe", false: map[bool]string{true: "ueber", false: "zusatz"}[v.Ueber != ""]}[v.Gruppe != ""]
		zs = append(zs, uebernahme.TelefonbuchZeile{UID: v.X.Handy, Name: v.X.Name, Art: art, Vorher: v.Vorher, Nachher: v.Gruppe + v.Ueber + v.Zusatz})
	}
	st, err := (&uebernahme.Telefonbuch{Kontakte: cfg.Contacts, Handy: cfg.Antworten}).Nehmen(ctx, me, zs)
	for i, s := range st {
		if s.Stand == uebernahme.Angenommen || s.Stand == uebernahme.Schon {
			es = append(es, plugin.Entscheid{ID: gewaehlt[i].ID, Antwort: "ja"})
		} else {
			nicht++
		}
	}
	return es, nicht, err
}

// telGesagt is what the last tap did, in plain words.
func telGesagt(q url.Values) string {
	n, _ := strconv.Atoi(q.Get("n"))
	nicht, _ := strconv.Atoi(q.Get("nicht"))
	said := map[string]string{"nehmen": fmt.Sprintf("%d übernommen. Sie kommen beim nächsten Abgleich auf dein Handy.", n), "nein": fmt.Sprintf("Gemerkt: %d kommen nicht wieder.", n)}[q.Get("m")]
	problem := map[string]string{"zu": "Dein Archiv ist inzwischen zu. Öffne es, dann geht es weiter.", "nichts": "Hake zuerst an, was du übernehmen willst.",
		"fehler": "Homes erreicht dein Adressbuch gerade nicht. Versuch es gleich noch einmal."}[q.Get("m")]
	if nicht > 0 {
		problem = fmt.Sprintf("%d gingen nicht: Die Karte hat sich inzwischen geändert, oder es wartet schon eine Änderung fürs Handy.", nicht)
	}
	return gesagt(said, problem)
}
