package pages

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/familie"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Kontakte as the app's own screen (owner 2026-12-26: the people in the
// middle): the household's, one's own Handy-Kontakte, an admin's guests,
// each with everything its page there shows, so that it opens at once.
type (
	koAntwort struct {
		Teile []koTeil `json:"teile"`
		Satz  string   `json:"satz,omitempty"` // what a button did
		gaListe
	}
	koTeil struct {
		Titel    string      `json:"titel"`
		Kontakte []koKontakt `json:"kontakte"`
		Hinweis  string      `json:"hinweis,omitempty"` // why there is nobody
		Fragen   bool        `json:"fragen,omitempty"`  // this person may have them checked („Daten prüfen lassen“)
		Gruppen  []string    `json:"gruppen,omitempty"` // to choose from, for who may change a contact's
		Gaeste   bool        `json:"gaeste,omitempty"`  // who visits: their buttons are on „Einladen“
		Wege     []fdZeile   `json:"wege,omitempty"`    // what else is done with one's own: names, groups, faces, Familie (seite_app.go)
	}
	koKontakt struct {
		UID     string    `json:"uid,omitempty"`
		Name    string    `json:"name"`
		Text    string    `json:"text,omitempty"` // the quieter second line
		Seite   string    `json:"seite,omitempty"`
		Zeilen  []koZeile `json:"zeilen,omitempty"`
		Gruppen []string  `json:"gruppen,omitempty"`
		Fehlt   string    `json:"fehlt,omitempty"`   // what the link would ask for, where this person may ask
		Antwort *koOffen  `json:"antwort,omitempty"` // came back on a link, not decided
		Knoepfe []fdKnopf `json:"knoepfe,omitempty"` // photos, documents, messages: only where there is something
	}
	// koOffen is the review: what is ticked goes back as nimm with a button's tun and name.
	koOffen struct {
		Text     string        `json:"text"`
		Hinweise []string      `json:"hinweise,omitempty"`
		Zeilen   []koAenderung `json:"zeilen,omitempty"`
		Knoepfe  []fdKnopf     `json:"knoepfe"`
	}
	koAenderung struct {
		Nr      int    `json:"nr"`
		Text    string `json:"text"` // which field
		Vorher  string `json:"vorher,omitempty"`
		Wert    string `json:"wert,omitempty"` // none: it is taken away
		Bild    []byte `json:"bild,omitempty"`
		Hinweis string `json:"hinweis,omitempty"`
		An      bool   `json:"an,omitempty"` // ticked at first
	}
	// koFrage is a button: a group (gruppe-dazu, gruppe-weg: name the contact, wert the group) or an answer's (name its id).
	koFrage struct {
		Tun  string `json:"tun"`
		Name string `json:"name"`
		Wert string `json:"wert"`
		Nimm []int  `json:"nimm"`
	}
	// koZeile is one thing known: art telefon, mail and adresse are tapped, spitzname stands under the name.
	koZeile struct {
		Art  string `json:"art,omitempty"`
		Wert string `json:"wert"`
		Text string `json:"text"`
	}
)

// KontakteApp answers GET /napi/kontakte and POST /napi/kontakte/tun for the
// device's person: their own Handy-Kontakte only, the guests only an admin.
func KontakteApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		r = alsPerson(r, cfg, person)
		sp, satz := texte.Von(r), ""
		if r.Method == http.MethodPost {
			var code int
			if satz, code = koTun(r, cfg); code != http.StatusOK {
				fdSagen(w, code, map[string]string{"fehler": satz})
				return
			}
		}
		var haus, eigen []caldav.Contact
		var hErr, eErr error
		meine := meineDa(r, cfg)
		fetch(r, func(ctx context.Context) { haus, _, hErr = cfg.Contacts.Contacts(ctx) }, func(ctx context.Context) {
			if meine {
				eigen, eErr = meineKontakte(ctx, cfg, person)
			}
		})
		if err := cmp.Or(hErr, eErr); err != nil {
			protokoll.Printf("homes: kontakte app: %v", err)
			fdSagen(w, http.StatusServiceUnavailable, map[string]string{"fehler": saysNoContacts})
			return
		}
		out := koAntwort{Satz: satz, Teile: []koTeil{koBuch(r, cfg, sp.T(texte.KontakteHaushalt), sp.T(texte.KontakteLeer), kontaktantwort.Haushalt, haus)}}
		if meine {
			t := koBuch(r, cfg, sp.T(texte.KontakteMeine), sp.T(texte.MeineKontakteLeer), kontaktantwort.Privat, eigen)
			t.Wege = koWege(r, cfg, eigen)
			out.Teile = append(out.Teile, t)
		}
		if cfg.Gaeste != nil && isAdmin(r) {
			t, alle := koGaeste(sp, cfg)
			now, loc := cfg.clock()
			out.Teile, out.gaListe = append(out.Teile, t), gaSortiert(sp, alle, now, loc)
		}
		fdSagen(w, http.StatusOK, out)
	}
}

// koBuch is one book's people, by name as the family reads it.
func koBuch(r *http.Request, cfg StartConfig, titel, leer, buch string, all []caldav.Contact) koTeil {
	t := koTeil{Titel: titel, Kontakte: []koKontakt{}, Fragen: pruefenDarf(r, cfg, buch, "-")}
	offen, knoepfe, haus := offenFuer(r, cfg), koSpruenge(r, cfg), buch == kontaktantwort.Haushalt
	if haus && isAdmin(r) {
		t.Gruppen = haushalt.AlleGruppen(all)
	}
	for _, ct := range all {
		k := koKarte(ct, buch)
		if f, ok := offen.antworten[buch+"/"+ct.UID]; ok {
			k.Antwort = koReview(texte.Von(r), f)
		}
		if haus && k.UID != "" { // the links are the shared card's, as on its page
			k.Gruppen, k.Knoepfe = haushalt.Gruppen(ct), knoepfe(ct)
		}
		if k.UID != "" && t.Fragen {
			k.Fehlt = strings.Join(kontaktantwort.FehltWorte(texte.Von(r), kontaktantwort.Fehlt(ct, cfg.PhoneCountry)), " · ")
		}
		if k.UID != "" && !ct.IsFirm() && seiteMitFamilie(r, cfg) {
			key := map[bool]string{true: familie.Haushalt, false: familie.Handy}[haus] + "/" + k.UID
			k.Knoepfe = append(k.Knoepfe, saSeite(texte.Von(r).T(texte.FamilieTitel), seiteFamilie, key))
		}
		t.Kontakte = append(t.Kontakte, k)
	}
	slices.SortStableFunc(t.Kontakte, func(a, b koKontakt) int { return cmp.Compare(namen.Plain(a.Name), namen.Plain(b.Name)) })
	if len(all) == 0 {
		t.Hinweis = leer
	}
	return t
}

// koWege are the pages that tidy one's own contacts, each only where there is one; what waits is counted.
func koWege(r *http.Request, cfg StartConfig, all []caldav.Contact) (out []fdZeile) {
	sp, arten := texte.Von(r), seitenArten()
	weg := func(art, wort, text string) {
		if arten[art].da(r, cfg) {
			out = append(out, fdZeile{Titel: wort, Text: text, Knoepfe: []fdKnopf{saSeite(wort, art, "")}})
		}
	}
	offen := func(n int) string {
		return map[bool]string{true: texte.Anzahl(n, "Vorschlag wartet", "Vorschläge warten")}[n > 0]
	}
	weg(seiteFamilie, sp.T(texte.FamilieTitel), "Wer wie zu dir steht")
	weg(seiteGruppen, sp.T(texte.GruppenTitel), texte.Anzahl(len(kontaktantwort.Gruppenliste(all)), "Gruppe", "Gruppen"))
	if seiteEigene(r, cfg) {
		vs, stand := aufraeumenVorschlaege(r, cfg, all)
		n := len(aufraeumenGehalten(r, cfg, all))
		for _, v := range vs {
			if stand[v.UID] != kontaktantwort.Angenommen {
				n++
			}
		}
		if n > 0 || len(aufraeumenErledigt(r, cfg, all)) > 0 {
			weg(seiteAufraeumen, sp.T(texte.Aufraeumen), offen(n))
		}
	}
	if privatEigen(r, cfg) {
		if n := len(cfg.Gesichter.Paare()) + len(cfg.Gesichter.Fragen()) + len(cfg.Gesichter.Wer()); n > 0 {
			weg(seiteGesichter, "Gesichter auf deinen Fotos", offen(n))
		}
	}
	weg(seiteWer, sp.T(texte.WerIstWer), "Zwei Karten, ein Mensch?")
	weg(seiteTelefonbuch, "Fürs Telefonbuch", "Vorschläge aus deinem Archiv")
	return out
}

var koArten = map[string]string{"mobil": "Mobil", "privat": "Privat", "geschaeftlich": "Geschäftlich"}

// koKarte is one contact with all its page says of them.
func koKarte(ct caldav.Contact, buch string) koKontakt {
	k := koKontakt{UID: strings.TrimSpace(ct.UID), Name: kontaktName(ct)}
	if k.UID != "" {
		k.Seite = kontaktPfad(buch, k.UID)
	}
	dazu := func(art, wert, text string) {
		if wert = trimRunes(oneLine(wert), 200); wert != "" {
			k.Zeilen = append(k.Zeilen, koZeile{art, wert, text})
		}
	}
	art := func(arten []string, i int, sonst string) string {
		if i < len(arten) {
			return cmp.Or(koArten[arten[i]], sonst)
		}
		return sonst
	}
	for i, p := range ct.Phones {
		dazu("telefon", p, art(ct.PhoneKinds, i, "Telefon"))
	}
	for i, m := range ct.Emails {
		dazu("mail", m, art(ct.EmailKinds, i, "E-Mail"))
	}
	for _, a := range ct.Addresses {
		dazu("adresse", a, "Adresse")
	}
	if ct.Birthday != "" {
		dazu("", haushalt.BirthdayText(ct.Birthday), "Geburtstag")
	}
	for _, n := range ct.Nicknames {
		dazu("spitzname", n, "Spitzname")
	}
	for _, p := range ct.Profile {
		dazu("", kontaktantwort.Profil(p).Text(), "Profil")
	}
	if org := trimRunes(oneLine(ct.Org), 120); org != "" && org != k.Name {
		k.Text = org
		dazu("", org, "Firma")
	}
	return k
}

// koGaeste are the people of the open invitations; one nobody opened yet by its name.
func koGaeste(sp texte.Sprache, cfg StartConfig) (koTeil, []gast.Einladung) {
	t := koTeil{Titel: sp.T("gaeste.titel"), Kontakte: []koKontakt{}, Gaeste: true}
	alle, err := cfg.Gaeste.Alle()
	if err != nil {
		protokoll.Printf("homes: kontakte app: guests: %v", err)
		t.Hinweis = sp.T("gaeste.liste-weg")
		return t, nil
	}
	now, loc := cfg.clock()
	dazu := func(row cards.Row) { t.Kontakte = append(t.Kontakte, koKontakt{Name: row.Text, Text: row.Detail}) }
	for _, e := range alle {
		if !e.Gilt(now) {
			continue
		}
		if len(e.Leute) == 0 {
			dazu(gaesteEinladung(sp, e, now, loc))
		}
		for _, p := range e.Leute {
			if p.Raus.IsZero() {
				dazu(gaestePerson(sp, e, p, true, loc))
			}
		}
	}
	return t, alle
}

// koTun does a button of a contact's page with the page's own functions: what to say, 200 or why not.
func koTun(r *http.Request, cfg StartConfig) (string, int) {
	var f koFrage
	if json.NewDecoder(http.MaxBytesReader(nil, r.Body, 8<<10)).Decode(&f) != nil {
		return "Das geht hier nicht.", http.StatusBadRequest
	}
	satz, nein := "", texte.Von(r).T(texte.AntwortWeg)
	switch f.Tun {
	case "gruppe-dazu", "gruppe-weg":
		r.PostForm = url.Values{"uid": {f.Name}, f.Tun: {f.Wert}}
		satz, nein = gruppeAendern(r, cfg)
	case "auswahl", "alle", "verwerfen":
		r.PostForm = url.Values{"aktion": {f.Tun}}
		for _, i := range f.Nimm {
			r.PostForm.Add("nimm", strconv.Itoa(i))
		}
		if !cfg.pruefenAn() {
			break
		}
		if a, err := cfg.Antworten.Eine(f.Name, r.Header.Get("Remote-User")); err == nil && !a.Neu && a.ZuPruefen() {
			_, satz, nein = antwortEntscheiden(r, cfg, a)
		}
	default:
		return "Das geht hier nicht.", http.StatusBadRequest
	}
	if nein != "" {
		return strings.TrimSpace(satz + " " + nein), http.StatusConflict
	}
	return satz, http.StatusOK
}

// koReview is an answer to a link as its card: each change with its tick, and the ways to end it.
func koReview(sp texte.Sprache, f kontaktantwort.Frage) *koOffen {
	knopf := func(wort, laeuft texte.ID, tun string) fdKnopf {
		return fdKnopf{Wort: sp.T(wort), Laeuft: sp.T(laeuft), Tun: tun, Name: f.ID, Haupt: true}
	}
	if len(f.Aenderungen) == 0 {
		return &koOffen{Text: fmt.Sprintf(sp.T(texte.AntwortNurBestaetigt), f.Name()), Hinweise: f.Hinweise, Knoepfe: []fdKnopf{knopf(texte.AntwortErledigt, texte.AntwortLaeuft, "alle")}}
	}
	weg := knopf(texte.AntwortVerwerfen, texte.AntwortVerwirft, "verwerfen")
	weg.Haupt, weg.Frage = false, sp.T(texte.AntwortVerwerfenFrage)
	o := &koOffen{Text: fmt.Sprintf(sp.T("antwort.app"), f.Name()), Hinweise: f.Hinweise, Knoepfe: []fdKnopf{knopf("antwort.uebernehmen", texte.AntwortLaeuft, "auswahl"), weg}}
	for i, a := range f.Aenderungen {
		z := koAenderung{Nr: i, Text: sp.T(artText[a.Art]), Vorher: wertText(a, a.Vorher, a.VorherArt, a.VorherHaupt), Wert: wertText(a, a.Nachher, a.NachherArt, a.NachherHaupt),
			Bild: a.Bild, Hinweis: strings.Join(a.Hinweise, " "), An: vorgewaehlt(a)}
		if a.Art == "notiz" {
			z.Text = sp.T(texte.AntwortNotiz)
		}
		o.Zeilen = append(o.Zeilen, z)
	}
	return o
}

// koSpruenge says a contact's buttons to their photos, documents and messages, each only where there is something of them.
func koSpruenge(r *http.Request, cfg StartConfig) func(caldav.Contact) []fdKnopf {
	var absender map[string]bool
	if cfg.Docs != nil {
		var err error
		if fetch(r, func(ctx context.Context) { absender, err = cfg.Docs.Absender(ctx) }); err != nil {
			protokoll.Printf("homes: kontakte app: Paperless's correspondents: %v", err)
		}
	}
	sp, archiv := texte.Von(r), cfg.Archive[r.Header.Get("Remote-User")]
	hat := func(n string) bool { return absender[strings.ToLower(strings.TrimSpace(n))] }
	return func(ct caldav.Contact) (out []fdKnopf) {
		for _, s := range cfg.spruenge() {
			if cfg.sprungLeer(s.was, ct) || s.was == sprungNachrichten && !archiv || s.was == sprungDokumente && !hat(oneLine(ct.Name)) && !hat(oneLine(ct.Org)) {
				continue
			}
			out = append(out, fdKnopf{Wort: sp.T(s.kurz), Link: strings.TrimRight(cfg.PublicURL, "/") + cards.ContactPage(ct.UID) + "/" + s.was, Tun: s.was})
		}
		return out
	}
}
