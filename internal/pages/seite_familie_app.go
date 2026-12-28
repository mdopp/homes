package pages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/familie"
	"github.com/mdopp/homes/internal/namen"
	kontaktnetz "github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/plugin"
	"github.com/mdopp/homes/internal/texte"
)

// Familie and „Wer ist wer?“ on the app's screen (seite_app.go), with the
// pages' own functions (familie.go, familie_person.go, familie_wer.go).

func istZu(err error) bool { return errors.Is(err, plugin.ErrZu) }

// --- Wer ist wer? ---

func saWerTun(r *http.Request, cfg StartConfig, _ string) (string, string) {
	me := r.Header.Get("Remote-User")
	if r.PostForm.Get("id") == "" {
		return werIstWerAntwort(r, cfg, me, r.Header.Get("Remote-Email"))
	}
	if !cfg.Archive[me] || cfg.Plugins == nil {
		return "", archivGesagt["weg"][1]
	}
	vs, err := saVorschlaege(r, cfg, "beziehung")
	a := archivGesagt[archivAntwort(r, cfg, vs, err)]
	return a[0], a[1]
}

func saWer(r *http.Request, cfg StartConfig, _ string) fdAntwort {
	sp, me := texte.Von(r), r.Header.Get("Remote-User")
	titel := sp.T(texte.WerIstWer)
	var st familie.Stand
	var err error
	fetch(r, func(ctx context.Context) { st, err = cfg.Familie.Abgleichen(ctx, me, r.Header.Get("Remote-Email")) })
	if err != nil {
		return saSagt(titel, sp.T(texte.WerIstWerNicht))
	}
	offen := fdKarte{}
	for _, q := range st.Fragen {
		offen.Zeilen = append(offen.Zeilen, saWerFrage(sp, q))
	}
	if len(offen.Zeilen) == 0 {
		offen.Zeilen = []fdZeile{{Text: sp.T(texte.WerIstWerLeer)}}
	}
	if st.Verknuepft > 0 {
		offen.Zeilen = append(offen.Zeilen, fdZeile{Text: fmt.Sprintf(sp.T(texte.WerIstWerSelbst), st.Verknuepft)})
	}
	out := fdAntwort{Titel: titel, Karten: []fdKarte{offen}}
	if cfg.Archive[me] && cfg.Plugins != nil {
		out.Karten = append(out.Karten, fdKarte{Titel: "Vorschläge aus deinem Archiv", Zeilen: saArchivFragen(r, cfg)})
	}
	return out
}

func saWerFrage(sp texte.Sprache, q familie.Frage) fdZeile {
	wo := sp.T(map[string]texte.ID{familie.Haushalt: texte.WerIstWerImHaushalt, familie.Handy: texte.WerIstWerAufDemHandy}[q.Buch()])
	nein, z := texte.WerIstWerNein, fdZeile{Titel: fmt.Sprintf(sp.T(texte.WerIstWerDieselbe), q.Kandidat.Name, wo, q.Karte.Name), Text: saKarte(wo, q.Kandidat)}
	if q.Art == familie.FrageIch {
		nein, z.Titel = texte.WerIstWerNichtIch, fmt.Sprintf(sp.T(texte.WerIstWerIch), q.Kandidat.Name, wo)
	} else {
		z.Text += "\n" + saKarte(sp.T(texte.WerIstWerInFamilie), caldav.Contact{Name: q.Karte.Name, Phones: q.Karte.Tel, Emails: q.Karte.Mail})
	}
	var gs []string
	for _, g := range q.Gruende {
		gs = append(gs, sp.T(texte.ID("wer-ist-wer.grund."+g)))
	}
	z.Text += "\n" + fmt.Sprintf(sp.T(texte.WerIstWerWarum), strings.Join(gs, ", "))
	z.Knoepfe = []fdKnopf{saKnopf(sp, texte.WerIstWerJa, texte.WerIstWerLaeuft, "frage", q.ID, "antwort", "ja").haupt(),
		saKnopf(sp, nein, texte.WerIstWerLaeuft, "frage", q.ID, "antwort", "nein"), saKnopf(sp, texte.WerIstWerSpaeter, texte.WerIstWerLaeuft, "frage", q.ID, "antwort", "spaeter")}
	return z
}

// saKarte is one side: where the card is, its name, and what tells two of one name apart.
func saKarte(wo string, ct caldav.Contact) string {
	was := []string{ct.Name}
	for _, t := range ct.Phones {
		if d := namen.Ziffern(t); len(d) >= 4 {
			was = append(was, "… "+d[len(d)-4:])
		}
	}
	was = append(was, ct.Emails...)
	if len(ct.Addresses) > 0 {
		was = append(was, ct.Addresses[0])
	}
	return wo + ": " + strings.Join(was[:min(len(was), 4)], " · ")
}

func saArchivFragen(r *http.Request, cfg StartConfig) []fdZeile {
	vs, err := saVorschlaege(r, cfg, "beziehung")
	if zu := saArchivZu(r, cfg, err); zu != nil {
		return zu
	}
	var out []fdZeile
	for _, v := range vs {
		if v.Y == nil {
			continue
		}
		knopf := func(wort, laeuft, antwort string) fdKnopf {
			return fdKnopf{Wort: wort, Laeuft: laeuft, Mit: url.Values{"id": {v.ID}, "antwort": {antwort}}}
		}
		z := fdZeile{Titel: fmt.Sprintf("Ist %s %s von %s?", v.X.Name, kontaktnetz.Rolle{Art: v.Rolle}.Wort(), v.Y.Name), Text: archivQuelle[v.Quelle],
			Knoepfe: []fdKnopf{knopf("Ja", "Trägt ein …", "ja").haupt(), knopf("Nein", "Merkt es …", "nein"), knopf("Später", "Merkt es …", "spaeter"), knopf("Weiß ich nicht", "Merkt es …", "weissnicht")}}
		if v.Warum != "" {
			z.Knoepfe = append(z.Knoepfe, fdKnopf{Wort: "Warum? Im Archiv ansehen", Link: v.Warum})
		}
		out = append(out, z)
	}
	if len(out) == 0 {
		out = []fdZeile{{Text: "Gerade schlägt dein Archiv nichts vor."}}
	}
	return out
}

// --- Familie ---

func saFamilieTun(r *http.Request, cfg StartConfig, name string) (string, string) {
	me, email, f := r.Header.Get("Remote-User"), r.Header.Get("Remote-Email"), r.PostForm
	if f.Get("tu") == "ich" {
		var err error
		fetch(r, func(ctx context.Context) { err = cfg.Familie.IchSetzen(ctx, me, email, f.Get("k")) })
		if p := familieFehler(r, "ich", me, err); p != "" {
			return "", p
		}
		return texte.Von(r).T(texte.FamilieIchGesagt), ""
	}
	x := cmp.Or(f.Get("k"), name)
	if n := strings.Join(strings.Fields(f.Get("neu")), " "); n != "" {
		x = familie.Neu + n
	}
	if f.Get("yneu") != "" {
		f.Set("y", "neu")
	}
	weiter, problem := familiePost(r, cfg, me, email, x)
	if problem != "" {
		return "", problem
	}
	u, _ := url.Parse(weiter)
	return familieGesagt(r, u.Query().Get("gesagt")), ""
}

func saFamilie(r *http.Request, cfg StartConfig, name string) fdAntwort {
	sp := texte.Von(r)
	var bm familie.Baum
	var err error
	fetch(r, func(ctx context.Context) {
		bm, err = cfg.Familie.Lesen(ctx, r.Header.Get("Remote-User"), r.Header.Get("Remote-Email"))
	})
	if err != nil {
		return saSagt(sp.T(texte.FamilieTitel), sp.T(texte.WerIstWerNicht))
	}
	if name != "" {
		return saMensch(r, cfg, bm, name)
	}
	out := fdAntwort{Titel: sp.T(texte.FamilieTitel)}
	if bm.Fragen > 0 {
		out.Karten = append(out.Karten, fdKarte{Zeilen: []fdZeile{{Titel: sp.T(texte.WerIstWer), Text: texte.Anzahl(bm.Fragen, "offene Frage", "offene Fragen"), Knoepfe: []fdKnopf{saSeite(sp.T(texte.WerIstWer), seiteWer, "")}}}})
	}
	if bm.Ich == "" {
		var wahl []fdWahl
		for _, p := range bm.Waehlbar {
			if p.Buch() != "familie" {
				wahl = append(wahl, saPerson(sp, p))
			}
		}
		out.Karten = append(out.Karten, fdKarte{Zeilen: []fdZeile{{Titel: sp.T(texte.FamilieDasBinIch), Text: sp.T(texte.FamilieIchFrage),
			Knoepfe: []fdKnopf{saKnopf(sp, texte.FamilieDasBinIch, texte.WerIstWerLaeuft, "tu", "ich").haupt().fragt(fdFeld{Name: "k", Wort: sp.T(texte.FamilieIchFrage), Wahl: wahl})}}}})
		return out
	}
	out.Karten = append(out.Karten, saBaum(r, bm)...)
	return out
}

// saPerson is somebody to pick: the name, what they are, where the card is.
func saPerson(sp texte.Sprache, p familie.Person) fdWahl {
	w := fdWahl{Wert: p.Key, Wort: p.Name}
	if p.Fuer != "" {
		w.Wort += " · " + p.Fuer
	}
	if wo := map[string]texte.ID{familie.Haushalt: texte.FamilieImHaushalt, familie.Handy: texte.FamilieAufDemHandy}[p.Buch()]; wo != "" {
		w.Wort += " (" + sp.T(wo) + cmp.Or(map[bool]string{true: ", " + p.Hinweis}[p.Hinweis != ""], "") + ")"
	}
	return w
}

// saBaum is the tree: a part per generation, partners side by side, the others, and the way to add someone.
func saBaum(r *http.Request, bm familie.Baum) []fdKarte {
	sp := texte.Von(r)
	reihen, weitere := map[int][]familie.Person{}, []familie.Person{}
	for _, p := range bm.Personen {
		switch {
		case p.Weg:
			reihen[p.Gen] = append(reihen[p.Gen], p)
		case slices.ContainsFunc(bm.Linien, func(l familie.Linie) bool { return l.X == p.Key || l.Y == p.Key }):
			weitere = append(weitere, p)
		}
	}
	teil := func(titel string, ps []familie.Person) fdKarte {
		k := fdKarte{Titel: titel}
		for _, p := range ps {
			z := fdZeile{Titel: p.Name + map[bool]string{true: " †"}[p.Tot], Text: p.Fuer, Knoepfe: []fdKnopf{saSeite(p.Name, seiteFamilie, p.Key)}}
			if p.Key == bm.Ich {
				z.Text = sp.T(texte.FamilieDu)
			}
			k.Zeilen = append(k.Zeilen, z)
		}
		return k
	}
	var out []fdKarte
	gens := make([]int, 0, len(reihen))
	for g := range reihen {
		gens = append(gens, g)
	}
	slices.Sort(gens)
	for _, g := range gens {
		out = append(out, teil(generationWort(r, g), nebeneinander(reihen[g], bm)))
	}
	if len(weitere) > 0 {
		out = append(out, teil(sp.T(texte.FamilieWeitere), weitere))
	}
	dazu := fdKarte{Titel: sp.T(texte.FamilieDazu), Dazu: true}
	if len(gens) == 1 && len(reihen[0]) == 1 {
		out = append(out, fdKarte{Zeilen: []fdZeile{{Text: "Noch steht niemand hier. Trag ein, wie jemand zu dir steht."}}})
	}
	var wer []fdWahl
	for _, p := range bm.Waehlbar {
		if p.Key != bm.Ich && !p.Weg {
			wer = append(wer, saPerson(sp, p))
		}
	}
	if len(wer) > 0 {
		dazu.Zeilen = append(dazu.Zeilen, fdZeile{Titel: "Jemanden aus deinen Kontakten", Knoepfe: []fdKnopf{
			saBogen(sp, bm, "", append([]fdFeld{{Name: "k", Wort: "Wer?", Wahl: wer}}, saRolle(sp, "Steht zu dir als")...)...)}})
	}
	dazu.Zeilen = append(dazu.Zeilen, fdZeile{Titel: "Jemanden, der noch nirgends steht", Knoepfe: []fdKnopf{
		saBogen(sp, bm, "", append([]fdFeld{{Name: "neu", Wort: sp.T(texte.FamilieNeuName)}}, saRolle(sp, "Steht zu dir als")...)...)}})
	return append(out, dazu, fdKarte{Zeilen: []fdZeile{{Text: sp.T(texte.FamilieWie)}}})
}

// saRolle asks for a role, the family's first, and for früher, Stief- and Halb-.
func saRolle(sp texte.Sprache, wort string) []fdFeld {
	ja := func(name string, id texte.ID) fdFeld {
		return fdFeld{Name: name, Wahl: []fdWahl{{Wert: "1", Wort: sp.T(id)}}, Viele: true}
	}
	return []fdFeld{{Name: "art", Wort: wort, Wahl: saArten()}, ja("ex", texte.FamilieFrueher), ja("stief", texte.FamilieStief), ja("halb", texte.FamilieHalb)}
}

func saArten() (out []fdWahl) {
	for _, a := range append(slices.Clone(familieChips), kontaktnetz.Arten...) {
		if a != "expartner" && !slices.ContainsFunc(out, func(w fdWahl) bool { return w.Wert == a }) {
			out = append(out, fdWahl{Wert: a, Wort: kontaktnetz.Kurz(a)})
		}
	}
	return out
}

// saBogen is the button that writes a relation: of whom the fields say (k, neu), else of the page's person; y: to the viewer.
func saBogen(sp texte.Sprache, bm familie.Baum, wort string, fs ...fdFeld) fdKnopf {
	k := saKnopf(sp, texte.FamilieEintragen, texte.WerIstWerLaeuft, "tu", "setzen", "y", bm.Ich).haupt().fragt(fs...)
	k.Wort = cmp.Or(wort, k.Wort)
	return k
}

// saMensch is one person: what they are for the viewer, their lines, and what can be said of them.
func saMensch(r *http.Request, cfg StartConfig, bm familie.Baum, key string) fdAntwort {
	sp := texte.Von(r)
	p, ok := bm.Von(key)
	if !ok {
		return saSagt(sp.T(texte.FamilieTitel), sp.T(texte.FamilieWeg))
	}
	if bm.Ich == "" {
		return fdAntwort{Titel: p.Name, Karten: []fdKarte{{Zeilen: []fdZeile{{Text: sp.T(texte.FamilieErstIch), Knoepfe: []fdKnopf{saSeite(sp.T(texte.FamilieTitel), seiteFamilie, "")}}}}}}
	}
	out := fdAntwort{Titel: p.Name}
	switch {
	case p.Key == bm.Ich:
		out.Karten = append(out.Karten, fdKarte{Zeilen: []fdZeile{{Text: sp.T(texte.FamilieDu)}}})
	case p.Fuer != "":
		out.Karten = append(out.Karten, fdKarte{Zeilen: []fdZeile{{Text: fmt.Sprintf(sp.T(texte.FamilieFuerDich), p.Fuer)}}})
	}
	linien := fdKarte{Titel: sp.T(texte.NetzBeziehungen)}
	for _, q := range bm.Personen {
		if rs := bm.Zwischen(p.Key, q.Key); q.Key != p.Key && len(rs) > 0 {
			satz := fmt.Sprintf(sp.T(texte.FamilieIstVon), kontaktnetz.Worte(rs), q.Name)
			weg := saKnopf(sp, texte.FamilieEntfernen, texte.FamilieEntferntLaeuft, "tu", "weg", "y", q.Key)
			weg.Frage = p.Name + " " + satz + ": diese Beziehung entfernen?"
			linien.Zeilen = append(linien.Zeilen, fdZeile{Titel: satz, Knoepfe: []fdKnopf{saSeite(q.Name+" ansehen", seiteFamilie, q.Key), weg}})
		}
	}
	if len(linien.Zeilen) > 0 {
		out.Karten = append(out.Karten, linien)
	}
	out.Karten = append(out.Karten, saSagen(r, cfg, bm, p))
	return out
}

// saSagen is what can be said of p: the role, one's own words, a relation to somebody else, „Weiß ich nicht“ and „Später“.
func saSagen(r *http.Request, cfg StartConfig, bm familie.Baum, p familie.Person) fdKarte {
	sp := texte.Von(r)
	var andere []fdWahl
	for _, q := range bm.Waehlbar {
		if q.Key != p.Key && q.Key != bm.Ich {
			andere = append(andere, saPerson(sp, q))
		}
	}
	k := fdKarte{Titel: "Etwas eintragen"}
	ist := fmt.Sprintf(sp.T(texte.FamilieIst), p.Name)
	if p.Key != bm.Ich {
		k.Zeilen = append(k.Zeilen,
			fdZeile{Titel: "Wie " + p.Name + " zu dir steht", Knoepfe: []fdKnopf{saBogen(sp, bm, "", append(saRolle(sp, ist), fdFeld{Name: "auch", Wort: sp.T(texte.FamilieAuch), Wahl: append([]fdWahl{{Wort: "–"}}, saArten()...)})...)}},
			fdZeile{Titel: "In deinen eigenen Worten", Text: sp.T(texte.FamilieNurHandy), Knoepfe: []fdKnopf{saBogen(sp, bm, "", fdFeld{Name: "text", Wort: sp.T(texte.FamilieAndere), Hinweis: sp.T(texte.FamilieAnderePlatz)})}})
	}
	zu := saBogen(sp, bm, "", append(saRolle(sp, ist), fdFeld{Name: "y", Wort: sp.T(texte.FamilieVonWem), Wahl: andere}, fdFeld{Name: "yneu", Wort: "oder " + sp.T(texte.FamilieNeuName)})...)
	delete(zu.Mit, "y")
	k.Zeilen = append(k.Zeilen, fdZeile{Titel: "Wie " + p.Name + " zu jemand anderem steht", Text: sp.T(texte.FamilieVonBeispiel), Knoepfe: []fdKnopf{zu}})
	if p.Key == bm.Ich || p.Fuer != "" {
		return k
	}
	if cfg.Familie.Gesagt(r.Header.Get("Remote-User"), p.Key, bm.Ich) == "weissnicht" {
		k.Zeilen = append(k.Zeilen, fdZeile{Text: sp.T(texte.FamilieWeissNichtGesagt)})
		return k
	}
	return fdKarte{Titel: k.Titel, Zeilen: append(k.Zeilen, fdZeile{Titel: "Gerade nicht", Knoepfe: []fdKnopf{
		saKnopf(sp, texte.FamilieWeissNicht, texte.WerIstWerLaeuft, "tu", "weissnicht", "y", bm.Ich), saKnopf(sp, texte.WerIstWerSpaeter, texte.WerIstWerLaeuft, "tu", "spaeter", "y", bm.Ich)}})}
}
