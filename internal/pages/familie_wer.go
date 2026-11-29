package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/familie"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/texte"
)

// WerIstWerPath is „Wer ist wer?“ (homes ADR 0005 §5): the links between
// the viewer's book „Familie“ and her household's and her phone's cards
// that Homes did not make by itself, one question each — „Ist Thomas Roth
// auf deinem Handy derselbe wie Thomas Roth in deiner Familie?“ — with Ja,
// „Nein, zwei Menschen“ and Später, and „Bist das du?“ for her own card.
// Only the viewer's own: an admin sees hers, never another's.
const WerIstWerPath = KontaktePath + "/wer-ist-wer"

const werIstWerStyle = `<style>.paar dl{display:grid;grid-template-columns:1fr 1fr;gap:12px;margin:12px 0 0}.paar dl div{min-width:0;overflow-wrap:anywhere}.paar dt{color:var(--muted);font-size:.85rem}.paar dd{margin:2px 0 0}.paar dd b{display:block}.paar dd span{display:block;color:var(--muted);font-size:.85rem}.paar h2{margin:0;font-size:1.05rem}.paar .warum{margin:8px 0 0;color:var(--muted);font-size:.85rem}</style>`

// WerIstWer is the page, and its answers (POST frage, antwort ja|nein|spaeter).
func WerIstWer(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		me, email := r.Header.Get("Remote-User"), r.Header.Get("Remote-Email")
		if cfg.Familie == nil || me == "" {
			http.Redirect(w, r, KontaktePath, http.StatusSeeOther)
			return
		}
		said, problem := "", ""
		if r.Method == http.MethodPost {
			if !fromHomes(r) {
				http.Error(w, "Das geht nur von Homes' eigener Seite.", http.StatusForbidden)
				return
			}
			r.ParseForm()
			said, problem = werIstWerAntwort(r, cfg, me, email)
		} else if !showOnly(w, r, texte.Von(r).T(texte.WerIstWer)) {
			return
		}
		var st familie.Stand
		var err error
		fetch(r, func(ctx context.Context) { st, err = cfg.Familie.Abgleichen(ctx, me, email) })
		sp := texte.Von(r)
		b := kontakteHead(r, cfg, sp.T(texte.WerIstWer), MeineKontaktePath, sp.T(texte.KontakteMeine), MeineKontaktePath, sp.T(texte.WerIstWer))
		if a, ok := archivGesagt[r.URL.Query().Get("archiv")]; ok && said+problem == "" {
			said, problem = a[0], a[1]
		}
		b.WriteString(dieselbeStyle + werIstWerStyle + "<h1>" + html.EscapeString(sp.T(texte.WerIstWer)) + "</h1>" + gesagt(said, problem))
		switch {
		case err != nil:
			log.Printf("homes: wer ist wer: %s: %v", me, err)
			b.WriteString(gesagt("", sp.T(texte.WerIstWerNicht)))
		case len(st.Fragen) == 0:
			b.WriteString("<p class=k>" + html.EscapeString(sp.T(texte.WerIstWerLeer)) + "</p>")
		default:
			for _, q := range st.Fragen {
				b.WriteString(werIstWerFrage(r, q))
			}
		}
		if err == nil && st.Verknuepft > 0 {
			b.WriteString("<p class=k>" + html.EscapeString(fmt.Sprintf(sp.T(texte.WerIstWerSelbst), st.Verknuepft)) + "</p>")
		}
		if cfg.Archive[me] && cfg.Plugins != nil { // the archive's suggestions, live, after the page (ADR 0005 §4)
			b.WriteString(nachladen(WerIstWerArchivPath, `<p class=k>Archiv wird gefragt …</p>`, `<p class=k>Dein Archiv antwortet nicht.</p>`))
		}
		b.WriteString(wieDas(texte.WerIstWerWie))
		writePage(w, http.StatusOK, b)
	}
}

// werIstWerAntwort passes the viewer's answer on, and says how it went.
func werIstWerAntwort(r *http.Request, cfg StartConfig, me, email string) (said, problem string) {
	sp, antwort := texte.Von(r), r.PostForm.Get("antwort")
	var q familie.Frage
	var err error
	fetch(r, func(ctx context.Context) {
		q, err = cfg.Familie.Antworten(ctx, me, email, r.PostForm.Get("frage"), antwort)
	})
	switch {
	case errors.Is(err, familie.ErrFrageWeg):
		return "", sp.T(texte.WerIstWerWeg)
	case err != nil:
		log.Printf("homes: wer ist wer: %s antwortet %s: %v", me, antwort, err)
		return "", sp.T(texte.WerIstWerNichtGespeichert)
	case antwort == familie.Spaeter:
		return sp.T(texte.WerIstWerSpaeterGesagt), ""
	case antwort == familie.Nein:
		return fmt.Sprintf(sp.T(texte.WerIstWerNeinGesagt), q.Kandidat.Name), ""
	case q.Art == familie.FrageIch:
		return fmt.Sprintf(sp.T(texte.WerIstWerIchGesagt), q.Kandidat.Name), ""
	}
	return fmt.Sprintf(sp.T(texte.WerIstWerJaGesagt), q.Kandidat.Name, q.Karte.Name), ""
}

// werIstWerFrage is one question's card: the sentence, the two cards side
// by side with what tells them apart, why Homes asks, and the three answers.
func werIstWerFrage(r *http.Request, q familie.Frage) string {
	sp, esc := texte.Von(r), html.EscapeString
	wo := map[string]texte.ID{familie.Haushalt: texte.WerIstWerImHaushalt, familie.Handy: texte.WerIstWerAufDemHandy}[q.Buch()]
	var b strings.Builder
	b.WriteString(`<section class=paar>`)
	nein := texte.WerIstWerNein
	if q.Art == familie.FrageIch {
		nein = texte.WerIstWerNichtIch
		b.WriteString("<h2>" + esc(fmt.Sprintf(sp.T(texte.WerIstWerIch), q.Kandidat.Name, sp.T(wo))) + "</h2><dl>" + wiwKarte(sp.T(wo), q.Kandidat) + "</dl>")
	} else {
		b.WriteString("<h2>" + esc(fmt.Sprintf(sp.T(texte.WerIstWerDieselbe), q.Kandidat.Name, sp.T(wo), q.Karte.Name)) + "</h2><dl>" +
			wiwKarte(sp.T(wo), q.Kandidat) + wiwKarte(sp.T(texte.WerIstWerInFamilie), caldav.Contact{Name: q.Karte.Name, Phones: q.Karte.Tel, Emails: q.Karte.Mail}) + "</dl>")
	}
	var gs []string
	for _, g := range q.Gruende {
		gs = append(gs, sp.T(texte.ID("wer-ist-wer.grund."+g)))
	}
	b.WriteString(`<p class=warum>` + esc(fmt.Sprintf(sp.T(texte.WerIstWerWarum), strings.Join(gs, ", "))) + `</p>`)
	laeuft := esc(sp.T(texte.WerIstWerLaeuft))
	fmt.Fprintf(&b, `<form method=post action="%s"><input type=hidden name=frage value="%s"><button name=antwort value=ja data-laeuft="%s">%s</button><button name=antwort value=nein data-laeuft="%s">%s</button><button name=antwort value=spaeter class=leise data-laeuft="%s">%s</button></form></section>`,
		WerIstWerPath, esc(q.ID), laeuft, esc(sp.T(texte.WerIstWerJa)), laeuft, esc(sp.T(nein)), laeuft, esc(sp.T(texte.WerIstWerSpaeter)))
	return b.String()
}

// wiwKarte is one side: where the card is, its name, and what tells two
// of one name apart — the end of a number, an address, a place.
func wiwKarte(wo string, ct caldav.Contact) string {
	esc := html.EscapeString
	var zeilen []string
	for _, t := range ct.Phones {
		if d := namen.Ziffern(t); len(d) >= 4 {
			zeilen = append(zeilen, "… "+d[len(d)-4:])
		}
	}
	zeilen = append(zeilen, ct.Emails...)
	if len(ct.Addresses) > 0 {
		zeilen = append(zeilen, ct.Addresses[0])
	}
	out := "<div><dt>" + esc(wo) + "</dt><dd><b>" + esc(ct.Name) + "</b>"
	for _, z := range zeilen[:min(len(zeilen), 3)] {
		out += "<span>" + esc(z) + "</span>"
	}
	return out + "</dd></div>"
}

// werIstWerLink is the quiet way to the page on Meine Kontakte.
func werIstWerLink(r *http.Request, cfg StartConfig) string {
	if cfg.Familie == nil || r.Header.Get("Remote-User") == "" {
		return ""
	}
	return `<p class=weiter-in><a href="` + WerIstWerPath + `">` + html.EscapeString(texte.Von(r).T(texte.WerIstWer)) + `</a></p>`
}
