package pages

import (
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/texte"
)

// MeineKontaktePath is Meine Kontakte (owner 2026-11-06): the viewer's own
// Handy-Kontakte, read only, never mixed with the household's book, each
// with its page (…/<uid>); for the Immich key's owner (gesichter.Merke)
// with „Fotos“, its person in Immich (gesichter.Link), and its questions.
const MeineKontaktePath = KontaktePath + "/privat"

// privatEigen: the viewer is the Immich key's owner.
func privatEigen(r *http.Request, cfg StartConfig) bool {
	u := r.Header.Get("Remote-User")
	cfg.Gesichter.Merke(u, r.Header.Get("Remote-Email"))
	return cfg.fotosAn() && u != "" && cfg.Gesichter.Wessen() == u
}

// meineDa: the viewer has Meine Kontakte, for their photos or to have
// them checked.
func meineDa(r *http.Request, cfg StartConfig) bool {
	return privatEigen(r, cfg) || cfg.pruefenAn() && r.Header.Get("Remote-User") != ""
}

// meineKontakte is the viewer's own Handy-Kontakte.
func meineKontakte(ctx context.Context, cfg StartConfig, person string) ([]caldav.Contact, error) {
	return kontaktantwort.Eigene(ctx, cfg.Contacts, person)
}

// MeineKontakte is the list, each one's page and its „Fotos“.
func MeineKontakte(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid := strings.TrimPrefix(r.URL.Path, MeineKontaktePath+"/")
		e, ok := kontaktPost(w, r, cfg, r.URL.Path == MeineKontaktePath)
		if !ok {
			return
		}
		if !meineDa(r, cfg) || cfg.Contacts == nil {
			http.Redirect(w, r, KontaktePath, http.StatusSeeOther)
			return
		}
		var all []caldav.Contact
		var err error
		fetch(r, func(ctx context.Context) { all, err = meineKontakte(ctx, cfg, r.Header.Get("Remote-User")) })
		if err == nil && meineSeite(w, r, cfg, all, uid, e) {
			return
		}
		if r.URL.Path != MeineKontaktePath {
			kontaktWeg(w, r, cfg, e, kontaktantwort.Privat, uid, texte.Von(r).T(texte.MeineKontakteWeg))
			return
		}
		b := kontakteHead(r, cfg, texte.Von(r).T(texte.MeineKontakte), MeineKontaktePath, texte.Von(r).T(texte.KontakteMeine))
		b.WriteString(kontakteStyle + "<h1>" + wort(texte.MeineKontakte) + "</h1>")
		if privatEigen(r, cfg) && cfg.Gesichter.Fehlt() != "" {
			b.WriteString(gesagt("", fmt.Sprintf(texte.Von(r).T(texte.MeineKontakteRecht), cfg.Gesichter.Fehlt())))
		}
		if err != nil {
			log.Printf("homes: meine kontakte: %v", err)
			b.WriteString("<p class=k>" + saysNoContacts + "</p>")
		} else {
			meineListe(b, r, cfg, all)
		}
		b.WriteString(wieDas(texte.MeineKontakteHinweis))
		writePage(w, http.StatusOK, b)
	}
}

// meineListe is Meine Kontakte's list: the groups as chips, one picked (Kennengelernt bei, owner
// 2026-11-29), „Namen aufräumen (n)“, the rows.
func meineListe(b *strings.Builder, r *http.Request, cfg StartConfig, all []caldav.Contact) {
	gruppe, leer := oneLine(r.URL.Query().Get("gruppe")), texte.MeineKontakteLeer // Kennengelernt bei (owner 2026-11-29): one group picked
	if gs := haushalt.AlleGruppen(all); len(gs) > 0 {
		b.WriteString(gruppenStyle + `<ul class=chips>` + strings.ReplaceAll(gruppenChips(append([]string{""}, gs...), gruppe, false), `href="`+KontaktePath, `href="`+MeineKontaktePath) + `</ul>`)
	}
	if gruppe != "" {
		leer, all = texte.GruppenLeer, slices.DeleteFunc(slices.Clone(all), func(ct caldav.Contact) bool { return !haushalt.InGruppe(ct, gruppe) })
	}
	b.WriteString(aufraeumenLink(r, cfg, all) + werIstWerLink(r, cfg))
	if len(all) == 0 && gruppe == "" {
		b.WriteString(meineLeer(r, cfg))
		return
	}
	kontakteListe(b, kontaktZeilen(r, cfg, all, kontaktantwort.Privat), leer)
}

// meineLeer is Meine Kontakte before the phone sent any (onboarding
// 2026-11-30): when they come, in one line, and the one way there — the
// Homes app's setup while no phone is paired, else the app itself.
func meineLeer(r *http.Request, cfg StartConfig) string {
	sp, esc := texte.Von(r), html.EscapeString
	a, ok := cfg.Einrichtung.Eine(r.Header.Get("Remote-User"), einrichten.Homes)
	satz, knopf, href := texte.MeineKontakteLeer, texte.ID(""), ""
	switch {
	case ok && a.Erledigt == nil:
		satz, knopf, href = "meine-kontakte.leer.ohne", "meine-kontakte.leer.einrichten", einrichtenHref(einrichten.Homes)
	case ok && offenAuf(r) == "android": // the app's launcher screen; „Dieses Telefon“ is one tap from there
		knopf, href = "meine-kontakte.leer.app", "intent:#Intent;action=android.intent.action.MAIN;category=android.intent.category.LAUNCHER;package="+app.Paket+";end"
	}
	out := "<p class=k>" + esc(sp.T(satz)) + "</p>"
	if href != "" {
		out += `<p><a class=knopf href="` + esc(href) + `">` + esc(sp.T(knopf)) + `</a></p>`
	}
	return out
}

// meineSeite writes Namen aufräumen or the page of one's own contact uid of all; false when it is neither.
func meineSeite(w http.ResponseWriter, r *http.Request, cfg StartConfig, all []caldav.Contact, uid string, e entschieden) bool {
	if r.URL.Path == MeineAufraeumenPath { // Namen aufräumen (owner 2026-11-29)
		aufraeumenSeite(w, r, cfg, all, e)
		return true
	}
	for _, ct := range all {
		if r.URL.Path == MeineKontaktePath || ct.UID != uid {
			continue
		}
		fotos := ""
		if privatEigen(r, cfg) {
			if l := cfg.Gesichter.Link("privat/"+uid, oneLine(ct.Name)); l != "" && !ct.IsFirm() {
				fotos = "<p class=weiter-in>" + immichLink(l, texte.Von(r).T(texte.KontaktFotos), wort(texte.KontaktFotosKurz)) + "</p>"
			}
		}
		kontaktSeite(w, r, cfg, ct, kontaktantwort.Privat, MeineKontaktePath, fotos, kennenTeil(r, cfg, ct, all, r.URL.RequestURI()), e)
		return true
	}
	return false
}
