package pages

import (
	"cmp"
	"context"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// KontaktePath is the household's address book as a list.
const KontaktePath = "/kontakte"

// kontakteBuchstaben: from this many contacts on, a card per first letter.
const kontakteBuchstaben = 16

// kontaktZeile is one contact in the list: its name, its page, the first
// number or e-mail to tap, what the search finds it by, what waits about
// it and its „Daten prüfen lassen“.
type kontaktZeile struct {
	name, seite, ziel, zielText, suche, knopf string
	fehlt                                     string // what it lacks, Unvollständig's grey line
	zahl                                      int
}

// Kontakte is the household's address book (owner 2026-11-05: „Web zeigt,
// Handy bearbeitet“): the cards /napi/gemeinsam/kontakte serves, by name,
// each leading to its page (Kontakt) with its first number or e-mail to
// tap; a search by name, number and e-mail while typing. Where to
// change them is folded away at the end; Radicale not answering is
// Kontakt's plain line (haus#33). Above the list the area's segments
// (kontakte_nav.go) and the search; on a row what waits about it and,
// for an admin, „Daten prüfen lassen“; above the search the groups, one to pick (?gruppe=).
func Kontakte(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !showOnly(w, r, "Die Kontakte") {
			return
		}
		if cfg.Contacts == nil {
			notSetContacts.write(w, r, cfg, "Kontakte")
			return
		}
		var all []caldav.Contact
		var err error
		fetch(r, func(ctx context.Context) { all, _, err = cfg.Contacts.Contacts(ctx) })
		b := kontakteHead(r, cfg, "Kontakte", KontaktePath)
		b.WriteString(kontakteStyle + "<h1>Kontakte</h1>" + antwortenZeile(r, cfg))
		if err != nil {
			protokoll.Printf("homes: kontakte page: %v", err)
			b.WriteString("<p class=k>" + saysNoContacts + "</p>")
			writePage(w, http.StatusOK, b)
			return
		}
		leer, gruppe, offen := texte.KontakteLeer, oneLine(r.URL.Query().Get("gruppe")), unvollstaendig(r, cfg, all)
		fehlt := r.URL.Query().Has("fehlt") && cfg.pruefenAn() && isAdmin(r)
		chips := kontakteChips(haushalt.AlleGruppen(all), gruppe, len(offen), fehlt)
		zeilen := kontaktZeilen
		switch {
		case fehlt: // Unvollständig (owner 2026-11-28): those alone, each with „Fragen“ and what it lacks
			leer, all, zeilen = texte.FehltAlleVollstaendig, offen, fehltZeilen
		case gruppe != "": // Gruppen (owner 2026-11-10): one picked, its contacts alone
			leer, all = texte.GruppenLeer, slices.DeleteFunc(all, func(ct caldav.Contact) bool { return !haushalt.InGruppe(ct, gruppe) })
		}
		kontakteListe(b, zeilen(r, cfg, all, kontaktantwort.Haushalt), leer, chips)
		b.WriteString(`<div class=wege>` + kontaktTeilen(r, cfg) + einladenKnopf(r, cfg) + netzImArchiv(r, cfg) + `</div>`)
		b.WriteString(wieDas(texte.EinladenWozu, texte.KontakteBearbeiten))
		writePage(w, http.StatusOK, b)
	}
}

// kontaktZeilen are the contacts of buch as rows, by name as the family
// reads it, each leading to its page, with how many things wait about it
// and its „Daten prüfen lassen“.
func kontaktZeilen(r *http.Request, cfg StartConfig, all []caldav.Contact, buch string) []kontaktZeile {
	var out []kontaktZeile
	o := offenFuer(r, cfg)
	for _, ct := range all {
		z := kontaktZeile{name: kontaktName(ct)}
		if uid := strings.TrimSpace(ct.UID); uid != "" {
			z.seite = kontaktPfad(buch, uid) // a card without one has no page of its own
			z.zahl, z.knopf = o.zahl(cfg, buch, uid, z.name), pruefenKnopf(r, cfg, buch, uid, z.name, true)
		}
		hay := append([]string{z.name, ct.Org}, ct.Nicknames...) // a nickname or a tag finds it too (owner 2026-11-29)
		for _, p := range ct.Profile {
			hay = append(hay, p.Name)
		}
		for _, p := range ct.Phones {
			if p = oneLine(p); p != "" && z.ziel == "" {
				z.ziel, z.zielText = telHref(p), p
			}
			hay = append(hay, p)
		}
		for _, m := range ct.Emails {
			if m = oneLine(m); m != "" && z.ziel == "" {
				z.ziel, z.zielText = mailHref(m), m
			}
			hay = append(hay, m)
		}
		z.suche = namen.Plain(strings.Join(hay, " "))
		out = append(out, z)
	}
	slices.SortStableFunc(out, func(a, b kontaktZeile) int { return cmp.Compare(namen.Plain(a.name), namen.Plain(b.name)) })
	return out
}

// kontakteListe writes the search, filtering while typing, and the rows
// as cards: one, or from kontakteBuchstaben on one per first letter;
// without any, leer.
func kontakteListe(b *strings.Builder, zeilen []kontaktZeile, leer texte.ID, chips string) {
	buchstaben := len(zeilen) >= kontakteBuchstaben
	if len(zeilen) == 0 {
		b.WriteString(chips + "<p class=k>" + wort(leer) + "</p>")
		return
	}
	b.WriteString(`<div class=suche>` + suchEingabe(texte.T(texte.KontakteSuchen), " id=kontakte-suche") + `</div>` + chips + `<p class=k id=kontakte-keiner data-vorlage="` +
		wort(texte.SucheKeine) + `" hidden></p>`)
	defer b.WriteString(kontakteScript)
	titel := texte.T(texte.KontakteAdressbuch)
	for i, z := range zeilen {
		if buchstaben {
			titel = buchstabe(z.name)
		}
		if i == 0 || buchstaben && titel != buchstabe(zeilen[i-1].name) {
			id := cards.Card{Title: titel}.ID()
			b.WriteString(map[bool]string{true: "</ul></section>"}[i > 0] + "<section class=\"karte kontakte\" aria-labelledby=" + id + "><h2 id=" + id + ">" + html.EscapeString(titel) + "</h2><ul>")
		}
		b.WriteString(`<li data-suche="` + html.EscapeString(z.suche) + `">`)
		if z.seite != "" {
			b.WriteString(`<a href="` + html.EscapeString(z.seite) + `">` + html.EscapeString(z.name) + zahl(z.zahl) + "</a>")
		} else {
			b.WriteString("<span>" + html.EscapeString(z.name) + "</span>")
		}
		if z.ziel != "" {
			b.WriteString(` <a class=ruf href="` + html.EscapeString(z.ziel) + `">` + html.EscapeString(z.zielText) + "</a>")
		}
		if z.fehlt != "" {
			b.WriteString(`<small class=fehlt-zeile>` + html.EscapeString(z.fehlt) + `</small>`)
		}
		b.WriteString(z.knopf + "</li>")
	}
	b.WriteString("</ul></section>")
}

// buchstabe is a name's letter in the list: its first letter without its
// accent, # for anything else.
func buchstabe(name string) string {
	if c := []rune(namen.Plain(name)); len(c) > 0 && unicode.IsLetter(c[0]) && c[0] < utf8.RuneSelf {
		return strings.ToUpper(string(c[0]))
	}
	return "#"
}

// The row's number or e-mail is a tap of its own above the row's link.
const kontakteStyle = `<style>ul.spitz{display:flex;flex-wrap:wrap;gap:6px;margin:-4px 0 12px;padding:0;list-style:none}ul.spitz .chip{padding:2px 10px;border-radius:var(--radius-s);background:var(--accent-soft);color:var(--accent);font-weight:600;font-size:.9rem}.kontakte li a.ruf{display:inline-block;position:relative;z-index:1;margin-top:2px;padding:4px 0;font-size:.9rem;color:var(--accent)}.kontakte li a.ruf::after{content:none}</style>`

// kontakteScript filters the rows while typing, by the same plain words
// as the server (namen.Plain); a letter's card with no row left hides.
const kontakteScript = `<script>(function(){if(window.homesKontakte)return;window.homesKontakte=1;
var um={'ä':'a','ö':'o','ü':'u','ß':'ss','é':'e','è':'e','á':'a','à':'a','ó':'o','í':'i','&':'und'};
function plain(s){return s.toLowerCase().replace(/[äöüßéèáàóí&]/g,function(c){return um[c]}).replace(/[^\p{L}\p{N}]/gu,'')}
document.addEventListener('input',function(e){if(e.target.id!=='kontakte-suche')return;var q=plain(e.target.value),n=0;
document.querySelectorAll('.kontakte li').forEach(function(li){li.hidden=li.dataset.suche.indexOf(q)<0;if(!li.hidden)n++});
document.querySelectorAll('section.kontakte').forEach(function(s){s.hidden=!s.querySelector('li:not([hidden])')});
var k=document.getElementById('kontakte-keiner');if(k){k.hidden=n>0;k.textContent=n?'':k.dataset.vorlage.replace('%s',e.target.value)}})})()</script>`

// telHref is a card's number as a link: tel: and its digits, + and * alone, so nothing a contact
// typed adds to it. mailHref is an address as one: mailto: and the address percent-encoded where
// RFC 6068 wants it (a ? or # in it starts no cc, subject or body).
func telHref(p string) string {
	return "tel:" + strings.Map(func(r rune) rune {
		return map[bool]rune{true: r, false: -1}[r == '+' || r == '*' || r >= '0' && r <= '9']
	}, p)
}

func mailHref(m string) string { return "mailto:" + url.PathEscape(strings.TrimPrefix(m, "mailto:")) }
