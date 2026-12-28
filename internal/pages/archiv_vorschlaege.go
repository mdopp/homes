package pages

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/mdopp/homes/internal/familie"
	kontaktnetz "github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/plugin"
	"github.com/mdopp/homes/internal/protokoll"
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
	WerIstWerArchivPath = WerIstWerPath + "/archiv"
)

var archivQuelle = map[string]string{"nachrichten": "aus euren Nachrichten", "gruppe": "aus einer gemeinsamen Gruppe", "karte": "aus einer Karte", "mail": "aus einer Mail", "fotos": "aus Fotos"}

func archivEnde(e *plugin.Ende) string {
	switch {
	case e.Haushalt != "":
		return familie.Haushalt + "/" + e.Haushalt
	case e.Handy != "":
		return familie.Handy + "/" + e.Handy
	}
	return familie.Neu + e.Name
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
		protokoll.Printf("homes: archive suggestion for %s, %s: %v", me, antwort, err)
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
				protokoll.Printf("homes: Fürs Telefonbuch for %s: the archive was not told: %v", me, e) // taken: the archive sees it on the card
			}
		}
	})
	if err != nil {
		protokoll.Printf("homes: Fürs Telefonbuch for %s: %v", me, err)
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

func telWorte(q url.Values) (said, problem string) {
	n, _ := strconv.Atoi(q.Get("n"))
	nicht, _ := strconv.Atoi(q.Get("nicht"))
	said = map[string]string{"nehmen": fmt.Sprintf("%d übernommen. Sie kommen beim nächsten Abgleich auf dein Handy.", n), "nein": fmt.Sprintf("Gemerkt: %d kommen nicht wieder.", n)}[q.Get("m")]
	problem = map[string]string{"zu": "Dein Archiv ist inzwischen zu. Öffne es, dann geht es weiter.", "nichts": "Hake zuerst an, was du übernehmen willst.",
		"fehler": "Homes erreicht dein Adressbuch gerade nicht. Versuch es gleich noch einmal."}[q.Get("m")]
	if nicht > 0 {
		problem = fmt.Sprintf("%d gingen nicht: Die Karte hat sich inzwischen geändert, oder es wartet schon eine Änderung fürs Handy.", nicht)
	}
	return said, problem
}
