package pages

import (
	"cmp"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/texte"
)

// Geraete lists the paired phones with Entfernen and says how to pair one:
// type the address into the app (it pairs itself through /pair-device), or
// make a one-time code here and put the setup URI into a QR code the app scans. The
// public origin is what the phone will call.
func Geraete(store *devices.Store, publicURL string, family StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Header.Get("Remote-User")
		origin := publicURL
		if origin == "" {
			origin = "https://" + r.Host
		}
		telefone := texte.T("box.telefone") // the paired phones; „Geräte“ are Home Assistant's (owner 2026-12-06)
		b := adminHead(r, family, telefone)
		b.WriteString(unterNav("Haushalt") + "<h1>" + telefone + "</h1>")
		if r.Method == http.MethodPost {
			r.ParseForm()
			if id := r.Form.Get("entfernen"); id != "" {
				store.Revoke(id)
				http.Redirect(w, r, "/box/geraete", http.StatusSeeOther)
				return
			}
			if user == "" {
				http.Error(w, "kein Remote-User: diese Seite gehört hinter Authelia", http.StatusForbidden)
				return
			}
			// a code, not the token, but one no secret is bound to: this page knows no phone yet (ADR 0011 §4)
			qr := app.Scheme + "://setup?server=" + url.QueryEscape(origin) + "&code=" + store.Anbieten(r.Form.Get("name"), user, "")
			fmt.Fprintf(b, "<h2>Zugang für %s</h2><p>Inhalt für einen QR-Code, den die Homes-App scannt. Er gilt %d Minuten und für ein einziges Telefon:</p><p class=k><code>%s</code></p>",
				html.EscapeString(cmp.Or(strings.TrimSpace(r.Form.Get("name")), "ein Telefon")), int(devices.CodeGilt.Minutes()), html.EscapeString(qr))
		}
		fmt.Fprintf(b, "<h2>Neues Telefon</h2><p>In der App die Adresse <b>%s</b> eingeben. Die App öffnet die Anmeldung und koppelt sich selbst.</p>", html.EscapeString(origin))
		b.WriteString("<p class=k>Oder hier einen Zugang für einen QR-Code anlegen. Er gehört dir (" + html.EscapeString(user) + "): das Telefon eines anderen koppelt die Person selbst über die Adresse, sonst sieht es dein Zuhause.</p><form method=post action=/box/geraete><input name=name placeholder='Name, z.B. dein Tablet'> <button data-laeuft='Legt an …'>Anlegen</button></form>") // onboarding 2026-11-30: the token is the viewer's
		b.WriteString("<h2>Verbunden</h2><table>")
		for _, d := range store.List() {
			b.WriteString(telefonZeile(r, d, "/box/geraete", d.UID))
		}
		b.WriteString("</table>")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(b.String()))
	}
}
