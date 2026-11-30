package pages

import (
	"cmp"
	"fmt"
	"html"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/texte"
)

// Ankunft per Signal, eine Karte (owner 2026-11-28: one channel for the
// household's news is Signal; the app gets no new notification kind). A
// new person's answer for one's own Handy-Kontakte — the link of
// Kontaktdaten eintragen lassen, an exchange's „Und du?“ — is told to the
// person who sent the link in one Signal line with this page's address
// (antwortMelden), and this page is the same arrival card as the
// exchange's in the app (napi's eingang, kontaktantwort.Ankunft): the
// initials and the name (karteKopf), what came as chips, one big „In meine
// Kontakte“, or for one of one's own cards that may be that person „Gehört
// zu X?“ with Zusammenführen and Neu anlegen; small „Später“ (nothing
// decided, it stays on Deine Aufgaben) and „Verwerfen“. Decided, the check
// and what the phone will do; the phone writes it (InsHandy), as the app's
// one tap. The sender's alone: anyone else's address is gone, as one that
// never was (Antworten).

// kontaktAnkunft is the arrival card of the viewer's own answer f: GET shows it, POST decides it
// (aktion anlegen | ergaenzen with ziel, the candidate's UID | verwerfen) and goes back to it.
func kontaktAnkunft(w http.ResponseWriter, r *http.Request, cfg StartConfig, f kontaktantwort.Frage) {
	w.Header().Set("Cache-Control", "no-store")
	sp, action, problem := texte.Von(r), AntwortenPath+"/"+f.ID, ""
	if r.Method == http.MethodPost {
		if !fromHomes(r) {
			http.Error(w, "Nur von Homes' eigener Seite.", http.StatusForbidden)
			return
		}
		var ok bool
		if f, problem, ok = ankunftEntscheiden(r, cfg, f); ok {
			http.Redirect(w, r, action, http.StatusSeeOther)
			return
		}
	}
	titel := sp.T(texte.AnkunftTitel)
	b := kontakteHead(r, cfg, titel, "", titel)
	b.WriteString(kontakteStyle + karteStyle + ankunftStyle + "<h1>" + html.EscapeString(titel) + "</h1>" + gesagt("", problem))
	if f.Beantwortet == nil {
		b.WriteString("<p>" + html.EscapeString(sp.T(texte.TeilenNichtsDa)) + "</p>")
		writePage(w, http.StatusOK, b)
		return
	}
	a := f.Ankunft()
	b.WriteString(`<section class="teil ankunft">` + karteKopf(cmp.Or(a.Name, sp.T(texte.AntwortMeldungJemand)), a.Initialen) + `<ul class=chips>`)
	for _, x := range a.Felder {
		b.WriteString(`<li><span class=k>` + html.EscapeString(sp.T(artText[x.Art])) + `</span> ` + html.EscapeString(x.Wert) + `</li>`)
	}
	b.WriteString(`</ul>`)
	if n := f.Eingetragen().Nachricht; n != "" {
		b.WriteString(`<blockquote>` + html.EscapeString(n) + `</blockquote>`)
	}
	b.WriteString(ankunftUnten(r, cfg, sp, f, a, action))
	if n, ok := f.NameGehalten(); ok { // Schutz 2026-11-30
		b.WriteString(namenPauseZeile(r, n))
	}
	b.WriteString(`</section>`)
	writePage(w, http.StatusOK, b)
}

// ankunftUnten is the card's foot: while open the choice, else what became of it.
func ankunftUnten(r *http.Request, cfg StartConfig, sp texte.Sprache, f kontaktantwort.Frage, a kontaktantwort.Ankunft, action string) string {
	ziel := cmp.Or(f.Vorher.Name(), a.Name) // the card it went into, else its own name
	switch a.Stand {
	case kontaktantwort.AnkunftWartet:
		id := map[bool]texte.ID{true: texte.NeuErgaenztEigen, false: texte.NeuAngelegtEigen}[f.UID != ""]
		return `<div class=fertig>` + haken + `</div><p role=status>` + html.EscapeString(fmt.Sprintf(sp.T(id), ziel)) + `</p>`
	case kontaktantwort.AnkunftFertig:
		return `<div class=fertig>` + haken + `</div><p role=status>` + html.EscapeString(fmt.Sprintf(sp.T(texte.AnkunftFertig), ziel)) + `</p>`
	case kontaktantwort.AnkunftVerworfen:
		return `<p role=status class=k>` + html.EscapeString(sp.T(texte.AnkunftVerworfen)) + `</p>`
	}
	knopf := func(aktion string, id texte.ID, gross bool) string {
		return `<button name=aktion value=` + aktion + map[bool]string{true: ` class=gross`}[gross] + ` data-laeuft="` + html.EscapeString(sp.T(texte.AnkunftLaeuft)) + `">` + html.EscapeString(sp.T(id)) + `</button>`
	}
	out := `<form method=post action="` + html.EscapeString(action) + `">`
	if ks := neuKandidaten(r, cfg, f); len(ks) > 0 {
		var gs []string
		for _, g := range ks[0].Gruende {
			gs = append(gs, sp.T(grundText[g]))
		}
		out += `<input type=hidden name=ziel value="` + html.EscapeString(ks[0].UID) + `"><p class=gehoert>` + html.EscapeString(fmt.Sprintf(sp.T(texte.AnkunftGehoert), kontaktName(ks[0].Contact))) +
			`<br><span class=k>` + html.EscapeString(strings.Join(gs, " · ")) + `</span></p><p class=knoepfe>` + knopf("ergaenzen", texte.AnkunftZusammen, false) + knopf("anlegen", texte.AnkunftNeu, false) + `</p>`
	} else {
		out += knopf("anlegen", texte.NeuAnlegenEigen, true)
	}
	return out + `<p class=unten><a href=` + KontaktePath + `>` + html.EscapeString(sp.T(texte.AnkunftSpaeter)) + `</a>` + verwerfenKnopf + `</p></form>`
}

// ankunftEntscheiden decides the open answer f as its form says, for the phone to write all that
// came (InsHandy, as the app's one tap): as a new contact, into the candidate, or nothing. The
// answer then, what went wrong ("" nothing), and whether it was decided.
func ankunftEntscheiden(r *http.Request, cfg StartConfig, f kontaktantwort.Frage) (kontaktantwort.Frage, string, bool) {
	sp := texte.Von(r)
	if !f.ZuPruefen() {
		return f, sp.T(texte.TeilenSchon), false
	}
	r.Body = http.MaxBytesReader(nil, r.Body, 8<<10)
	r.ParseForm()
	var ct *caldav.Contact
	var err error
	done := f
	switch r.PostFormValue("aktion") {
	case "anlegen":
	case "ergaenzen":
		ks := neuKandidaten(r, cfg, f)
		i := slices.IndexFunc(ks, func(k kontaktantwort.Kandidat) bool { return k.UID == r.PostFormValue("ziel") })
		if i < 0 {
			return f, sp.T(texte.TeilenZielWeg), false
		}
		ct = &ks[i].Contact
	default:
		done, err = cfg.Antworten.EntscheidenNeu(f.ID, f.Wer, "", f.Vorher, f.Aenderungen, kontaktantwort.Stand(f, false, nil))
	}
	if err == nil && done.ZuPruefen() {
		done, err = cfg.Antworten.InsHandy(f, ct, true, nil)
	}
	if err != nil {
		log.Printf("homes: kontakt-antwort %s: the arrival not decided: %v", f.ID, err)
		return f, sp.T(texte.AntwortNicht), false
	}
	log.Printf("homes: kontakt-antwort %s (ankunft) decided: %s", f.ID, cmp.Or(r.PostFormValue("aktion"), "verwerfen"))
	return done, "", true
}

// ankunftStyle is the card's own parts on a family page: the chips, the big button, the quiet foot.
const ankunftStyle = `<style>.ankunft .chips{list-style:none;display:flex;flex-wrap:wrap;gap:8px;margin:0 0 16px;padding:0}.ankunft .chips li{padding:6px 12px;border-radius:999px;border:1px solid var(--edge);overflow-wrap:anywhere}` +
	`.ankunft button.gross{width:100%;min-height:56px;font-size:1.08rem;border-radius:14px;background:var(--accent);color:var(--accent-ink)}.ankunft blockquote{margin:0 0 16px;padding:8px 12px;border-left:3px solid var(--line);overflow-wrap:anywhere}.ankunft .gehoert{font-size:1.08rem;margin:0 0 10px}.ankunft .knoepfe button{flex:1;min-height:48px;font-size:1rem}` +
	`.ankunft .knoepfe button:first-child{background:var(--accent);color:var(--accent-ink)}.ankunft .unten{display:flex;gap:18px;justify-content:center;align-items:center;margin:14px 0 0;font-size:.92rem}.ankunft .unten a{color:var(--muted)}</style>`
