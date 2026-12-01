package pages

import (
	"fmt"
	"html"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/texte"
)

// wartet is what waits for the viewer (owner 2026-11-08: „alles auf dem
// Kontakt, damit weniger Listen“), answered on the contact's page and
// counted on its row: answers by contact key (<buch>/<uid>, the oldest),
// and for the Immich key's owner „Ist das …?“ by key and the pairs by
// either person's Immich page.
type wartet struct {
	antworten map[string]kontaktantwort.Frage
	fragen    map[string][]gesichter.Frage
	paare     map[string][]gesichter.Paar
}

func offenFuer(r *http.Request, cfg StartConfig) wartet {
	o := wartet{map[string]kontaktantwort.Frage{}, map[string][]gesichter.Frage{}, map[string][]gesichter.Paar{}}
	if cfg.pruefenAn() {
		for _, f := range slices.Backward(cfg.Antworten.ZuPruefen(r.Header.Get("Remote-User"))) {
			if !f.Neu { // a new person's has no card yet: AntwortenPath/<id>
				o.antworten[f.Buch+"/"+f.UID] = f
			}
		}
	}
	if privatEigen(r, cfg) {
		for _, f := range cfg.Gesichter.Fragen() {
			o.fragen[f.Key] = append(o.fragen[f.Key], f)
		}
		for _, p := range cfg.Gesichter.Paare() {
			a, b := cfg.Gesichter.PersonSeite(p.A.ID), cfg.Gesichter.PersonSeite(p.B.ID)
			o.paare[a], o.paare[b] = append(o.paare[a], p), append(o.paare[b], p)
		}
	}
	return o
}

// bei is what waits about the contact uid of buch named name.
func (o wartet) bei(cfg StartConfig, buch, uid, name string) (*kontaktantwort.Frage, []gesichter.Frage, []gesichter.Paar) {
	key := buch + "/" + uid
	a, da := o.antworten[key]
	return map[bool]*kontaktantwort.Frage{true: &a}[da], o.fragen[key], o.paare[cfg.Gesichter.Link(key, name)]
}

// zahl is how many things wait about the contact, its row's count.
func (o wartet) zahl(cfg StartConfig, buch, uid, name string) int {
	a, f, p := o.bei(cfg, buch, uid, name)
	return len(f) + len(p) + map[bool]int{true: 1}[a != nil]
}

// entschieden is what a POST to a contact's page ended with; antwort the
// review just decided, with what became of each change.
type entschieden struct {
	said, problem string
	antwort       *kontaktantwort.Frage
}

// kontaktPost takes an answer given on a contact's page: a review (id,
// aktion, nimm) or a question of Immich's (immichAntwort); a GET passes.
// ok false: answered already.
func kontaktPost(w http.ResponseWriter, r *http.Request, cfg StartConfig, nurZeigen bool) (e entschieden, ok bool) {
	if r.Method != http.MethodPost || nurZeigen {
		return e, showOnly(w, r, "Der Kontakt")
	}
	if !fromHomes(r) {
		http.Error(w, "Nur von Homes' eigener Seite.", http.StatusForbidden)
		return e, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	r.ParseForm()
	switch { // Kennengelernt and Namen aufräumen (owner 2026-11-29), one's own contacts
	case r.PostForm.Has("name-konflikt") || r.PostForm.Has("wert-konflikt"): // the phone has another name or value: both, one tap (Namen-Entwurf 2026-11-30, owner 2026-12-01)
		e.said, e.problem = konfliktSetzen(r, cfg)
		return e, true
	case r.PostForm.Has("kennen"):
		e.said, e.problem = kennenAendern(r, cfg)
		return e, true
	case r.PostForm.Has("aufraeumen") || r.PostForm.Has("alle-passt"):
		e.said, e.problem = aufraeumenPost(r, cfg)
		return e, true
	}
	if r.PostForm.Has("gruppe-dazu") || r.PostForm.Has("gruppe-weg") { // Gruppen (owner 2026-11-10)
		e.said, e.problem = gruppeAendern(r, cfg)
		return e, true
	}
	if id := r.PostForm.Get("id"); id != "" && cfg.pruefenAn() {
		e.problem = texte.Von(r).T(texte.AntwortWeg)
		if f, err := cfg.Antworten.Eine(id, r.Header.Get("Remote-User")); err == nil {
			f, e.said, e.problem = antwortEntscheiden(r, cfg, f)
			e.antwort = &f
		}
		return e, true
	}
	e.said, e.problem, ok = immichAntwort(w, r, cfg)
	return e, ok
}

// kontaktOffen writes the outcome of e and what waits about the contact,
// each posted to its page (action).
func kontaktOffen(b *strings.Builder, r *http.Request, cfg StartConfig, buch, uid, name, action string, e entschieden) {
	o := offenFuer(r, cfg)
	antwort, fragen, paare := o.bei(cfg, buch, uid, name)
	if e.antwort != nil {
		antwort = e.antwort
	}
	if antwort == nil && buch == kontaktantwort.Privat && cfg.pruefenAn() { // reloaded: where the phone stands with it (field bug 2026-11-29)
		if f, ok := cfg.Antworten.AmHandy(r.Header.Get("Remote-User"), uid); ok {
			antwort = &f
		}
	}
	b.WriteString(werGesagtZeile(r, e.said, e.problem, action) + pruefenStyle + dieselbeStyle + werKarten(r, cfg, werDann(r, cfg, e.problem), nil, action))
	if buch == kontaktantwort.Privat && cfg.pruefenAn() && !kontaktantwort.NamenAnsTelefon { // a name held (HOMES_NAMEN_ANS_TELEFON=aus)
		if n, ok := cfg.Antworten.NameGehalten(r.Header.Get("Remote-User"), uid); ok {
			b.WriteString(namenPauseZeile(r, n))
		}
	}
	switch {
	case antwort != nil && antwort.Alt(): // from before the name redesign (owner 2026-12-01): one line, the details on a tap
		b.WriteString(`<details class=aelter><summary>` + html.EscapeString(aelterZeile(r, *antwort)) + `</summary>` + amHandy(r, *antwort))
		antwortFelder(b, *antwort, action)
		b.WriteString(`</details>`)
	case antwort != nil:
		b.WriteString("<h2>" + wort(texte.KontaktAntwort) + "</h2>" + amHandy(r, *antwort))
		antwortFelder(b, *antwort, action)
	}
	b.WriteString(istFragen(cfg, fragen, action))
	for i, p := range paare {
		b.WriteString(map[bool]string{true: "<h2>" + wort(texte.Dieselbe) + "</h2>"}[i == 0] + paarKarte(cfg, p, action))
	}
}

// aelterZeile is the one line of an answer from before the name redesign: „Ältere Antwort vom 30.11. – erledigt“.
func aelterZeile(r *http.Request, f kontaktantwort.Frage) string {
	am := f.Am
	if f.Beantwortet != nil {
		am = *f.Beantwortet
	}
	id := texte.AntwortAelter
	if f.ZuPruefen() {
		id = texte.AntwortAelterOffen
	}
	return fmt.Sprintf(texte.Von(r).T(id), am.Local().Format("02.01."))
}

// kartenZeile says how fresh the viewer's contact uid's page is (owner 2026-12-01): with the phone's
// app online it is asked for the card now — „aktualisiert gerade …“, the page follows when it comes
// (KarteLive), and says how old it is if nothing came; else „Stand vom …“, one muted line. "" fresh.
func kartenZeile(r *http.Request, cfg StartConfig, uid string) string {
	wer := r.Header.Get("Remote-User")
	if !cfg.pruefenAn() || wer == "" || uid == "" {
		return ""
	}
	sp, st := texte.Von(r), cfg.Antworten.KarteHolen(wer, uid)
	switch {
	case st.Frisch:
		return ""
	case st.Gefragt:
		return `<p class="k karte-stand" role=status data-karte="` + kontaktantwort.KarteLive(wer, uid) + `">` + html.EscapeString(sp.T(texte.KarteAktualisiert)) + `</p>` + liveRefresh("seite", 5)
	case st.Am.IsZero():
		return `<p class="k karte-stand">` + html.EscapeString(sp.T(texte.KarteStandSicherung)) + `</p>`
	}
	return `<p class="k karte-stand">` + html.EscapeString(fmt.Sprintf(sp.T(texte.KarteStand), st.Am.Local().Format("02.01., 15:04"))) + `</p>`
}

// KorrekturLive is the pages' push id of answer id while its way to the
// phone changes (Live.Tell, kontaktantwort.Store.Beobachten).
func KorrekturLive(id string) string { return "homes.korrektur." + id }

// amHandy says where a Handy-Kontakt's taken changes stand (field bug
// 2026-11-29): while they wait, „Dein Telefon trägt es ein …“ and the page
// follows (the phone's report is told on /live); written, the tick.
func amHandy(r *http.Request, f kontaktantwort.Frage) string {
	n := map[string]int{}
	for _, a := range f.Aenderungen {
		n[a.Stand]++
	}
	sp := texte.Von(r)
	switch {
	case f.Buch != kontaktantwort.Privat || f.Entschieden == nil:
		return ""
	case f.WartetAufsHandy():
		return `<div class=gut role=status data-korrektur="` + html.EscapeString(KorrekturLive(f.ID)) + `"><p>` + html.EscapeString(sp.T(texte.HandyTraegtEin)) + `</p></div>` + liveRefresh("seite", 30)
	case f.Handy == nil:
		return ""
	case n[kontaktantwort.Uebernommen] > 0:
		return `<div class=gut role=status><span class=punkt></span><p>` + html.EscapeString(sp.T(texte.HandyEingetragen)) + `</p></div>`
	case n[kontaktantwort.Uebersprungen] > 0:
		return `<div class=achtung role=status><p>` + html.EscapeString(sp.T(texte.HandyNichts)) + `</p></div>`
	}
	return ""
}
