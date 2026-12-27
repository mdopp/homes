package pages

import (
	"html"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/laib"
)

// The way in for somebody new (gestaltung ADR 0003, owner 2026-12-27): the
// admin shows a code, the new phone's app scans it and is in, without a
// password. The code is the household's one-time code (homes ADR 0011 §6),
// and only for an account that has no password yet: nobody gets into an
// account in use this way, not even an admin.
const (
	saysCodeWhat = "In der Homes-App auf „Code scannen“ tippen und das Handy hierher halten. Danach ist %s angemeldet, ohne Passwort."
	saysCodeLife = "Der Code gilt 10 Minuten und für ein einziges Handy. Zeig ihn nur %s."
	saysCodeApp  = "Noch keine App? Auf dem neuen Handy diese Seite öffnen: "
	saysCodeWait = "Wartet auf das Handy …"
	saysCodeDa   = "Das Handy von %s ist dabei. War es das falsche, entfernst du es unter „Telefone“."
	saysCodeWeg  = "Der Code ist abgelaufen. Tippe unten auf „Code zeigen“ für einen neuen."
	saysCodeNein = "Einen Code gibt es nur, solange die Person noch kein Passwort hat. Mit Passwort meldet sie sich in der App selbst an."
)

// einladeCode is the code for user, "" when none is asked for. pending is
// Laib's word on who has no password yet: whoever is not in it gets none.
func einladeCode(r *http.Request, cfg BoxConfig, user string, pending []laib.Pending) string {
	if user == "" || cfg.Devices == nil {
		return ""
	}
	i := slices.IndexFunc(pending, func(p laib.Pending) bool { return p.User == user })
	if i < 0 {
		return "<p class=problem role=alert>" + saysCodeNein + "</p>"
	}
	first := vornameVon(pending[i])
	origin := cfg.Origin
	if origin == "" {
		origin = "https://" + r.Host
	}
	uri := app.Scheme + "://setup?server=" + url.QueryEscape(origin) + "&code=" + cfg.Devices.Einladen("Handy von "+first, user) + "&name=" + url.QueryEscape(first)
	wer := html.EscapeString(first)
	mit := func(s string) string { return strings.ReplaceAll(s, "%s", wer) }
	laden := app.Quelle + "/releases/latest"
	return `<style>.code svg{display:block;width:min(100%,260px);margin:14px 0;border-radius:var(--radius-s)}</style><div class="erfolg code" data-wer="` + html.EscapeString(user) + `" data-seit=` + strconv.FormatInt(time.Now().Unix(), 10) + `><h3>Code für ` + wer + "</h3><p>" + mit(saysCodeWhat) + "</p>" +
		qrBild(uri, "Code für "+first) + "<p role=status data-da=\"" + mit(saysCodeDa) + "\" data-weg=\"" + saysCodeWeg + "\">" + saysCodeWait + "</p><p class=k>" + mit(saysCodeLife) + "</p><p class=k>" + saysCodeApp +
		`<a href="` + laden + `">` + strings.TrimPrefix(laden, "https://") + "</a></p></div>" + codeScript
}

// codeScript says it on the page as soon as the phone is in, and when the
// code has run out; a used or old code goes from the screen.
const codeScript = `<script>(()=>{const k=document.querySelector('.code'),s=k.querySelector('[role=status]'),bis=Date.now()+6e5;
const ende=t=>{s.textContent=t;k.querySelector('svg')?.remove()};
const frag=async()=>{if(Date.now()>bis)return ende(s.dataset.weg);
try{const a=await fetch('` + invitePath + `?dabei='+encodeURIComponent(k.dataset.wer)+'&seit='+k.dataset.seit);if((await a.json()).da)return ende(s.dataset.da)}catch{}
setTimeout(frag,3e3)};setTimeout(frag,3e3)})()</script>`

// einladenStand answers a GET: whether the phone is in (?dabei=<user>&seit=…),
// else the page the form is on.
func einladenStand(w http.ResponseWriter, r *http.Request, cfg BoxConfig) {
	q := r.URL.Query()
	if wer := q.Get("dabei"); wer != "" {
		rundgangAntwort(w, http.StatusOK, map[string]bool{"da": handyDabei(cfg.Devices, wer, q.Get("seit"))})
		return
	}
	http.Redirect(w, r, "/box/personen", http.StatusSeeOther)
}

// codeKnopf is „Code zeigen“ on the row of somebody without a password.
func codeKnopf(store *devices.Store, user, name string) string {
	if store == nil {
		return ""
	}
	return "<form method=post action=" + invitePath + "><input type=hidden name=tun value=code><input type=hidden name=benutzer value=\"" + html.EscapeString(user) + "\">" +
		"<button aria-label=\"Code für " + html.EscapeString(name) + " zeigen\" data-laeuft=\"Lädt …\">Code zeigen</button></form>"
}

// handyDabei says whether a phone of user's came in with a code shown at seit
// (seconds) or later.
func handyDabei(store *devices.Store, user, seit string) bool {
	ab, err := strconv.ParseInt(seit, 10, 64)
	return err == nil && store != nil && slices.ContainsFunc(store.List(), func(d devices.Device) bool {
		return d.Neu && d.UID == user && d.Created.Unix() >= ab
	})
}

func vornameVon(p laib.Pending) string {
	if f := strings.Fields(p.Name); len(f) > 0 {
		return f[0]
	}
	return p.User
}
