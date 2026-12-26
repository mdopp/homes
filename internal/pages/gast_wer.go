package pages

import (
	"errors"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Who the guest is (owner 2026-12-26: „sollten wir ihn nach einem Namen
// fragen und die Anmeldezeit merken … einzelne Gäste raus schmeißen“): the
// link asks for a name once per browser and gives it a token of its own, in a
// cookie; without it nothing is shown or switched.

// gastCookie begins the cookie's name; the invitation's id ends it, so one
// phone may be a guest on two.
const gastCookie = "homes_gast_"

// One address may sign in this often: a burst, then one each takt.
const gastNeuPro, gastNeuTakt = 6, time.Minute

var errGastNeu = errors.New("not signed in yet")

// gastWer is the invitation and the person: errGastNeu when the link is good
// and the browser said no name yet. A person who is in stays in when the link
// was renewed, by their cookie alone.
func gastWer(b *gast.Buch, r *http.Request, token string) (gast.Einladung, gast.Person, error) {
	e, err := b.Zum(token)
	if err == nil {
		c, cErr := r.Cookie(gastCookie + e.ID)
		if cErr != nil {
			return e, gast.Person{}, errGastNeu
		}
		in, p, gErr := b.Gast(c.Value)
		if errors.Is(gErr, gast.ErrWeg) {
			return e, gast.Person{}, errGastNeu
		}
		return in, p, gErr
	}
	if errors.Is(err, gast.ErrWeg) {
		for _, c := range r.Cookies() {
			if strings.HasPrefix(c.Name, gastCookie) {
				if in, p, gErr := b.Gast(c.Value); gErr == nil || errors.Is(gErr, gast.ErrRaus) {
					return in, p, gErr
				}
			}
		}
	}
	return e, gast.Person{}, err
}

// gastAnmelden asks for the name, and takes it.
func gastAnmelden(w http.ResponseWriter, r *http.Request, cfg StartConfig, d *gastDrossel, e gast.Einladung, token, nonce string) {
	sp := texte.Von(r)
	if e.Zu {
		gastHinweis(w, sp, nonce, http.StatusForbidden, "gast.zu", "gast.abgelaufen.text")
		return
	}
	if r.Method != http.MethodPost {
		gastName(w, sp, http.StatusOK, token, nonce, "")
		return
	}
	if herkunft(r) == andere {
		gastName(w, sp, http.StatusForbidden, token, nonce, "gast.name.fehlt")
		return
	}
	if !d.darf("n "+anschluss(clientIP(r)), gastNeuPro, gastNeuTakt) {
		w.Header().Set("Retry-After", "60")
		gastName(w, sp, http.StatusTooManyRequests, token, nonce, "gast.zu-viele")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	eigen, p, err := cfg.Gaeste.Anmelden(e.ID, r.PostFormValue("name"))
	switch {
	case errors.Is(err, gast.ErrForm):
		gastName(w, sp, http.StatusBadRequest, token, nonce, "gast.name.fehlt")
		return
	case errors.Is(err, gast.ErrVoll), errors.Is(err, gast.ErrZu), errors.Is(err, gast.ErrVorbei), errors.Is(err, gast.ErrWeg):
		gastHinweis(w, sp, nonce, http.StatusForbidden, "gast.zu", "gast.abgelaufen.text")
		return
	case err != nil:
		protokoll.Printf("homes: gast %s: signing in: %v", protokoll.Wort(e.ID), err)
		gastName(w, sp, http.StatusInternalServerError, token, nonce, "gast.name.nicht")
		return
	}
	protokoll.Printf("homes: gast %s: %s signed in", protokoll.Wort(e.ID), protokoll.Wort(p.ID)) // the id, not the name
	c := &http.Cookie{Name: gastCookie + e.ID, Value: eigen, Path: GastPrefix, MaxAge: 400 * 24 * 3600, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}
	if !e.Bis.IsZero() {
		c.MaxAge = max(int(e.Bis.Sub(p.Seit).Seconds()), 1)
	}
	http.SetCookie(w, c)
	http.Redirect(w, r, GastPrefix+token, http.StatusSeeOther)
}

// gastName is the question; the field starts empty, as one link may be many people's.
func gastName(w http.ResponseWriter, sp texte.Sprache, code int, token, nonce string, problem texte.ID) {
	t := func(id texte.ID) string { return html.EscapeString(sp.T(id)) }
	b := gastKopf(sp, nonce, sp.T("gast.willkommen"))
	b.WriteString("<h1>" + t("gast.willkommen") + "</h1><p>" + t("gast.name.wozu") + "</p>")
	if problem != "" {
		b.WriteString(`<div class=achtung role=alert><p>` + t(problem) + `</p></div>`)
	}
	b.WriteString(`<form class=gname method=post data-ganz action="` + html.EscapeString(GastPrefix+token) + `"><label>` + t("gast.name") +
		`<input type=text name=name required maxlength=40 autocomplete=given-name></label><button>` + t("gast.los") + `</button></form>`)
	writePage(w, code, b)
}

// gastApp offers the app on an Android phone, and says whom it is for: the
// guest's page needs none.
func gastApp(sp texte.Sprache, r *http.Request) string {
	if !strings.Contains(r.UserAgent(), "Android") {
		return ""
	}
	return `<section class=karte><h2>` + html.EscapeString(sp.T("gast.app")) + `</h2><p class=k>` + html.EscapeString(sp.T("gast.app.wozu")) + `</p><p><a class=knopf href="` +
		app.Quelle + `/releases/latest/download/app-release.apk">` + html.EscapeString(sp.T("gast.app.laden")) + `</a></p></section>`
}
