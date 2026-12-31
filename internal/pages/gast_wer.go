package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/warten"
)

// Who the guest is (owner 2026-12-26: „sollten wir ihn nach einem Namen
// fragen und die Anmeldezeit merken … einzelne Gäste raus schmeißen“): the
// link asks for a name once per browser and gives it a token of its own, in a
// cookie; without it, and an admin's yes, nothing is shown or switched.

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
		wert, ok := gastWert(r, e.ID)
		if !ok {
			return e, gast.Person{}, errGastNeu
		}
		in, p, gErr := b.Gast(wert)
		if errors.Is(gErr, gast.ErrWeg) {
			return e, gast.Person{}, errGastNeu
		}
		return in, p, gErr
	}
	if errors.Is(err, gast.ErrWeg) {
		werte := []string{}
		if bearer, ok := gastWert(r, "-"); ok {
			werte = append(werte, bearer)
		}
		for _, c := range r.Cookies() {
			if strings.HasPrefix(c.Name, gastCookie) {
				werte = append(werte, c.Value)
			}
		}
		for _, wert := range werte {
			if in, p, gErr := b.Gast(wert); gErr == nil || errors.Is(gErr, gast.ErrRaus) || errors.Is(gErr, gast.ErrWartet) {
				return in, p, gErr
			}
		}
	}
	return e, gast.Person{}, err
}

// gastWert is what says who the guest is: the cookie of invitation id, or the
// app's own header, which carries the same (homes ADR 0007 §9).
func gastWert(r *http.Request, id string) (string, bool) {
	if wert, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		return wert, true
	}
	c, err := r.Cookie(gastCookie + id)
	if err != nil {
		return "", false
	}
	return c.Value, true
}

// gastAnmelden asks for the name, and takes it.
func gastAnmelden(w http.ResponseWriter, r *http.Request, cfg StartConfig, d *gastDrossel, e gast.Einladung, token, nonce string) {
	sp := texte.Von(r)
	if r.Method != http.MethodPost {
		gastName(w, r, sp, http.StatusOK, token, nonce, "")
		return
	}
	if herkunft(r) == andere {
		gastName(w, r, sp, http.StatusForbidden, token, nonce, "gast.name.fehlt")
		return
	}
	if !d.darf("n "+anschluss(clientIP(r)), gastNeuPro, gastNeuTakt) {
		w.Header().Set("Retry-After", "60")
		gastName(w, r, sp, http.StatusTooManyRequests, token, nonce, "gast.zu-viele")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	eigen, p, err := cfg.Gaeste.Anmelden(e.ID, r.PostFormValue("name"))
	switch {
	case errors.Is(err, gast.ErrForm):
		gastName(w, r, sp, http.StatusBadRequest, token, nonce, "gast.name.fehlt")
		return
	case errors.Is(err, gast.ErrVoll), errors.Is(err, gast.ErrVorbei), errors.Is(err, gast.ErrWeg):
		gastHinweis(w, r, sp, nonce, http.StatusTooManyRequests, "gast.voll", "gast.voll.text")
		return
	case err != nil:
		protokoll.Printf("homes: gast %s: signing in: %v", protokoll.Wort(e.ID), err)
		gastName(w, r, sp, http.StatusInternalServerError, token, nonce, "gast.name.nicht")
		return
	}
	protokoll.Printf("homes: gast %s: %s asks to be let in", protokoll.Wort(e.ID), protokoll.Wort(p.ID)) // the id, not the name
	if cfg.Notify != nil {
		go gastMelden(cfg, e, p)
	}
	c := &http.Cookie{Name: gastCookie + e.ID, Value: eigen, Path: GastPrefix, MaxAge: 400 * 24 * 3600, HttpOnly: true, Secure: !cfg.AlsHAApp /* the house's door has no certificate */, SameSite: http.SameSiteLaxMode}
	if !e.Bis.IsZero() {
		c.MaxAge = max(int(e.Bis.Sub(p.Seit).Seconds()), 1)
	}
	http.SetCookie(w, c)
	if gastInApp(r) {
		gastWartet(w, r, sp, p, nonce)
		return
	}
	http.Redirect(w, r, GastPrefix+token, http.StatusSeeOther)
}

// gastMelden tells the admin who made the invitation through bote-notify, as
// the phone's „Für dich“ is silent; not sent, the question waits there.
func gastMelden(cfg StartConfig, e gast.Einladung, p gast.Person) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := cfg.Notify.Tell(ctx, e.Von, fmt.Sprintf(texte.T("gast.meldung"), p.Name, strings.TrimRight(cfg.PublicURL, "/")+warten.Pfad)); err != nil {
		protokoll.Printf("homes: gast %s: telling who invited about %s: %v", protokoll.Wort(e.ID), protokoll.Wort(p.ID), err)
	}
}

// gastWartet is the page until an admin said yes: it asks again by itself.
func gastWartet(w http.ResponseWriter, r *http.Request, sp texte.Sprache, p gast.Person, nonce string) {
	if gastInApp(r) {
		gastSagen(w, gastAntwort{Stand: "wartet", Titel: fmt.Sprintf(sp.T("gast.hallo"), p.Name), Text: sp.T("gast.wartet")})
		return
	}
	b := gastKopf(sp, nonce, sp.T("gast.wartet"))
	b.WriteString("<meta http-equiv=refresh content=5>" + gastOben + "<h1>" + html.EscapeString(fmt.Sprintf(sp.T("gast.hallo"), p.Name)) + "</h1><p role=status>" +
		html.EscapeString(sp.T("gast.wartet")) + "</p><p class=k>" + html.EscapeString(sp.T("gast.wartet.text")) + "</p>")
	writePage(w, http.StatusOK, b)
}

// gastName is the question; the field starts empty, as one link may be many people's.
func gastName(w http.ResponseWriter, r *http.Request, sp texte.Sprache, code int, token, nonce string, problem texte.ID) {
	if gastInApp(r) {
		a := gastAntwort{Stand: "name", Titel: sp.T("gast.willkommen"), Text: sp.T("gast.name.wozu")}
		if problem != "" {
			a.Fehler = sp.T(problem)
		}
		gastSagen(w, a)
		return
	}
	t := func(id texte.ID) string { return html.EscapeString(sp.T(id)) }
	b := gastKopf(sp, nonce, sp.T("gast.willkommen"))
	b.WriteString(gastOben + "<h1>" + t("gast.willkommen") + "</h1><p>" + t("gast.name.wozu") + "</p>")
	if problem != "" {
		b.WriteString(`<div class=achtung role=alert><p>` + t(problem) + `</p></div>`)
	}
	b.WriteString(`<form class=gname method=post data-ganz action="` + html.EscapeString(GastPrefix+token) + `"><label>` + t("gast.name") +
		`<input type=text name=name required maxlength=40 autocomplete=given-name></label><button>` + t("gast.los") + `</button></form>` + gastApp(sp, r))
	writePage(w, code, b)
}

// gastApp offers the app on an Android phone: it scans the same QR code. The
// guest's page needs none.
func gastApp(sp texte.Sprache, r *http.Request) string {
	if !strings.Contains(r.UserAgent(), "Android") {
		return ""
	}
	return `<section class=karte><h2>` + html.EscapeString(sp.T("gast.app")) + `</h2><p class=k>` + html.EscapeString(sp.T("gast.app.wozu")) + `</p><p><a class=button href="` +
		app.Quelle + `/releases/latest/download/app-release.apk">` + html.EscapeString(sp.T("gast.app.laden")) + `</a></p></section>`
}
