package pages

import (
	"context"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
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

// MeineKontakte is each own contact's page and its „Fotos“; the list is the app's.
func MeineKontakte(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid := strings.TrimPrefix(r.URL.Path, MeineKontaktePath+"/")
		e, ok := kontaktPost(w, r, cfg, false)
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
		kontaktWeg(w, r, cfg, e, kontaktantwort.Privat, uid, texte.Von(r).T(texte.MeineKontakteWeg))
	}
}

// meineSeite writes the page of one's own contact uid of all; false when there is none.
func meineSeite(w http.ResponseWriter, r *http.Request, cfg StartConfig, all []caldav.Contact, uid string, e entschieden) bool {
	for _, ct := range all {
		if ct.UID != uid {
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
